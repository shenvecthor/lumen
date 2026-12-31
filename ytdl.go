package main

// yt-dlp helper: mpv's built-in yt-dlp hook turns a link to a web page (YouTube,
// Vimeo, Twitch …) into the real stream. yt-dlp isn't bundled (it changes every
// few weeks); Lumen downloads the official build into its data folder when the
// user asks, or uses a copy placed in the engine folder.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const ytdlURL = "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"

var ytdlMu sync.Mutex

func ytdlPath() string {
	for _, d := range []string{lumenDataDir(), engineDir()} {
		if p := filepath.Join(d, exeName("yt-dlp")); fileExists(p) {
			return p
		}
	}
	if !isWindows {
		if p, err := exec.LookPath("yt-dlp"); err == nil {
			return p
		}
	}
	return ""
}

type YtdlInfo struct {
	Installed bool   `json:"installed"`
	Path      string `json:"path,omitempty"`
	Version   string `json:"version,omitempty"`
	Removable bool   `json:"removable,omitempty"` // downloaded by Lumen (not placed in the engine folder by hand)
}

func ytdlInfo() YtdlInfo {
	p := ytdlPath()
	if p == "" {
		return YtdlInfo{}
	}
	info := YtdlInfo{Installed: true, Path: p, Removable: filepath.Dir(p) == lumenDataDir()}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	c := exec.CommandContext(ctx, p, "--version")
	hideWindow(c)
	if out, err := c.Output(); err == nil {
		info.Version = strings.TrimSpace(string(out))
	}
	return info
}

// ytdlDownload fetches the latest official yt-dlp.exe into Lumen's data folder.
func ytdlDownload(progress func(float64)) (string, error) {
	if !isWindows {
		return "", errors.New("download yt-dlp from your package manager on this system")
	}
	ytdlMu.Lock()
	defer ytdlMu.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", ytdlURL, nil)
	req.Header.Set("User-Agent", "Lumen media player")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("couldn't reach GitHub: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return "", fmt.Errorf("GitHub answered %s", resp.Status)
	}
	dst := filepath.Join(lumenDataDir(), exeName("yt-dlp"))
	tmp := dst + ".download"
	f, err := os.Create(tmp)
	if err != nil {
		return "", err
	}
	var got int64
	buf := make([]byte, 256<<10)
	last := time.Time{}
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			if _, werr := f.Write(buf[:n]); werr != nil {
				f.Close()
				os.Remove(tmp)
				return "", werr
			}
			got += int64(n)
			if resp.ContentLength > 0 && time.Since(last) > 200*time.Millisecond {
				last = time.Now()
				progress(float64(got) / float64(resp.ContentLength))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			os.Remove(tmp)
			return "", rerr
		}
	}
	f.Close()
	if got < 1<<20 { // a real yt-dlp.exe is well over 10 MB
		os.Remove(tmp)
		return "", errors.New("the download was incomplete")
	}
	os.Remove(dst)
	if err := os.Rename(tmp, dst); err != nil {
		return "", err
	}
	return dst, nil
}

func ytdlRemove() error {
	p := filepath.Join(lumenDataDir(), exeName("yt-dlp"))
	if !fileExists(p) {
		return nil
	}
	return os.Remove(p)
}

// ytdlOptions points mpv's hook at the helper, when there is one.
func ytdlOptions() [][2]string {
	if p := ytdlPath(); p != "" && !strings.ContainsAny(p, ",;") {
		return [][2]string{{"script-opts", "ytdl_hook-ytdl_path=" + p}}
	}
	return nil
}
