package main

// Clip export: saves part of a file with the engine's ffmpeg.exe (an LGPL
// build, see .github/workflows/engine.yml).
//
//   copy  original streams, no re-encoding: instant, starts at the keyframe before "from"
//   mp4   exact cut, H.264 (Windows Media Foundation, hardware when available) + AAC
//   gif   animated GIF with an optimised palette
//   audio the selected audio track as M4A (AAC)

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type ClipJob struct {
	Path   string  `json:"path"`
	From   float64 `json:"from"`
	To     float64 `json:"to"`
	Mode   string  `json:"mode"`   // copy | mp4 | gif | audio
	Height int     `json:"height"` // 0 = keep (mp4); GIF width when mode is gif
	Audio  int     `json:"audio"`  // audio stream index (0-based among audio streams), -1 = none
	Rotate int     `json:"rotate"` // 0 / 90 / 180 / 270, re-encoding modes only
	Flip   bool    `json:"flip"`
	Name   string  `json:"name"` // suggested file name stem
}

type ClipProgress struct {
	ID    string  `json:"id"`
	P     float64 `json:"p"`               // 0..1
	Done  bool    `json:"done,omitempty"`  // finished (successfully when Error is empty)
	Out   string  `json:"out,omitempty"`   // the saved file
	Error string  `json:"error,omitempty"` // why it failed
}

type clipRunner struct {
	mu   sync.Mutex
	jobs map[string]context.CancelFunc
	n    int
}

var clips = &clipRunner{jobs: map[string]context.CancelFunc{}}

// ffmpegPath: the engine's ffmpeg.exe on Windows; on other systems (the
// development harness) whatever ffmpeg is installed.
func ffmpegPath() (string, error) {
	p := filepath.Join(engineDir(), exeName("ffmpeg"))
	if fileExists(p) {
		return p, nil
	}
	if lp, err := exec.LookPath("ffmpeg"); err == nil && !isWindows {
		return lp, nil
	}
	return "", errors.New("clip export needs the extended engine's ffmpeg (engine folder)")
}

func clipAvailable() bool { _, err := ffmpegPath(); return err == nil }

var containerFor = map[string]string{".mkv": ".mkv", ".mp4": ".mp4", ".m4v": ".mp4", ".mov": ".mov", ".webm": ".webm", ".ts": ".ts", ".m2ts": ".ts", ".mts": ".ts"}

func clipArgs(j ClipJob, out, enc string) ([]string, error) {
	dur := j.To - j.From
	if !(dur > 0.05) {
		return nil, errors.New("the clip has no length")
	}
	ss, t := strconv.FormatFloat(j.From, 'f', 3, 64), strconv.FormatFloat(dur, 'f', 3, 64)
	a := []string{"-hide_banner", "-nostdin", "-y", "-loglevel", "error", "-progress", "pipe:1", "-nostats"}
	vf := []string{}
	switch j.Rotate {
	case 90:
		vf = append(vf, "transpose=1")
	case 180:
		vf = append(vf, "hflip", "vflip")
	case 270:
		vf = append(vf, "transpose=2")
	}
	if j.Flip {
		vf = append(vf, "hflip")
	}
	aMap := func() []string {
		if j.Audio < 0 {
			return []string{"-an"}
		}
		return []string{"-map", fmt.Sprintf("0:a:%d?", j.Audio)}
	}
	switch j.Mode {
	case "copy":
		a = append(a, "-ss", ss, "-i", j.Path, "-t", t, "-map", "0", "-c", "copy", "-avoid_negative_ts", "make_zero", "-map_chapters", "-1")
		if strings.HasSuffix(out, ".mp4") || strings.HasSuffix(out, ".mov") {
			a = append(a, "-movflags", "+faststart")
		}
	case "mp4":
		if j.Height > 0 {
			vf = append(vf, fmt.Sprintf("scale=-2:'min(%d,ih)'", j.Height))
		}
		venc := []string{"-c:v", "h264_mf", "-rate_control", "quality", "-quality", "80", "-hw_encoding", "1"}
		vf = append(vf, "format=nv12")
		if enc == "mpeg4" { // fallback when Media Foundation's encoder isn't there (Windows N editions)
			venc = []string{"-c:v", "mpeg4", "-q:v", "3"}
			vf[len(vf)-1] = "format=yuv420p"
		}
		a = append(a, "-ss", ss, "-i", j.Path, "-t", t, "-map", "0:v:0")
		a = append(a, aMap()...)
		a = append(a, "-vf", strings.Join(vf, ","))
		a = append(a, venc...)
		a = append(a, "-c:a", "aac", "-b:a", "192k", "-ac", "2", "-sn", "-movflags", "+faststart")
	case "gif":
		w := j.Height
		if w <= 0 {
			w = 480
		}
		vf = append(vf, "fps=15", fmt.Sprintf("scale='min(%d,iw)':-2:flags=lanczos", w), "split[a][b]", "[a]palettegen=stats_mode=diff[p]", "[b][p]paletteuse=dither=sierra2_4a")
		a = append(a, "-ss", ss, "-t", t, "-i", j.Path, "-filter_complex", "[0:v:0]"+joinGraph(vf), "-loop", "0")
	case "audio":
		if j.Audio < 0 {
			j.Audio = 0
		}
		a = append(a, "-ss", ss, "-i", j.Path, "-t", t, "-vn", "-sn", "-map", fmt.Sprintf("0:a:%d", j.Audio), "-c:a", "aac", "-b:a", "256k", "-movflags", "+faststart")
	default:
		return nil, errors.New("unknown clip format")
	}
	return append(a, out), nil
}

// joinGraph turns the filter list into one filter_complex chain, keeping the split's labels.
func joinGraph(f []string) string {
	var b strings.Builder
	for i, x := range f {
		if i > 0 && !strings.HasPrefix(x, "[") {
			b.WriteByte(',')
		} else if i > 0 {
			b.WriteByte(';')
		}
		b.WriteString(x)
	}
	return b.String()
}

func clipExt(j ClipJob) string {
	switch j.Mode {
	case "gif":
		return ".gif"
	case "audio":
		return ".m4a"
	case "mp4":
		return ".mp4"
	}
	if e, ok := containerFor[strings.ToLower(filepath.Ext(j.Path))]; ok {
		return e
	}
	return ".mkv"
}

func clipOutPath(j ClipJob) (string, error) {
	dir := clipsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	stem := safeName(j.Name)
	if stem == "Lumen" || stem == "" {
		stem = safeName(strings.TrimSuffix(filepath.Base(j.Path), filepath.Ext(j.Path)))
	}
	stamp := func(s float64) string { // 1h02m10s / 12m05s (no colons in file names)
		x := int(s)
		if x >= 3600 {
			return fmt.Sprintf("%dh%02dm%02ds", x/3600, x%3600/60, x%60)
		}
		return fmt.Sprintf("%dm%02ds", x/60, x%60)
	}
	stem += " (" + stamp(j.From) + "–" + stamp(j.To) + ")"
	ext := clipExt(j)
	p := filepath.Join(dir, stem+ext)
	for i := 2; fileExists(p); i++ {
		p = filepath.Join(dir, fmt.Sprintf("%s %d%s", stem, i, ext))
	}
	return p, nil
}

// Start runs a job in the background and reports progress through emit.
func (c *clipRunner) Start(j ClipJob, emit func(ClipProgress)) (string, error) {
	bin, err := ffmpegPath()
	if err != nil {
		return "", err
	}
	if !fileExists(j.Path) {
		return "", errors.New("the file isn't available")
	}
	out, err := clipOutPath(j)
	if err != nil {
		return "", err
	}
	args, err := clipArgs(j, out, "")
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithCancel(context.Background())
	c.mu.Lock()
	c.n++
	id := strconv.Itoa(c.n)
	c.jobs[id] = cancel
	c.mu.Unlock()
	go func() {
		defer func() { c.mu.Lock(); delete(c.jobs, id); c.mu.Unlock(); cancel() }()
		err := runFFmpeg(ctx, bin, args, j.To-j.From, func(p float64) { emit(ClipProgress{ID: id, P: p}) })
		// Media Foundation's H.264 encoder can be missing or refuse a size: fall back to MPEG-4.
		if err != nil && j.Mode == "mp4" && ctx.Err() == nil {
			if a2, e2 := clipArgs(j, out, "mpeg4"); e2 == nil {
				err = runFFmpeg(ctx, bin, a2, j.To-j.From, func(p float64) { emit(ClipProgress{ID: id, P: p}) })
			}
		}
		switch {
		case ctx.Err() != nil:
			os.Remove(out)
			emit(ClipProgress{ID: id, Done: true, Error: "cancelled"})
		case err != nil:
			os.Remove(out)
			emit(ClipProgress{ID: id, Done: true, Error: err.Error()})
		default:
			emit(ClipProgress{ID: id, P: 1, Done: true, Out: out})
		}
	}()
	return id, nil
}

func (c *clipRunner) Cancel(id string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if f := c.jobs[id]; f != nil {
		f()
	}
}

func (c *clipRunner) CancelAll() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, f := range c.jobs {
		f()
	}
}

func runFFmpeg(ctx context.Context, bin string, args []string, dur float64, progress func(float64)) error {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = filepath.Dir(bin)
	hideWindow(cmd)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr strings.Builder
	cmd.Stderr = &limitWriter{w: &stderr, n: 8 << 10}
	if err := cmd.Start(); err != nil {
		return err
	}
	last := time.Time{}
	sc := bufio.NewScanner(stdout)
	for sc.Scan() {
		k, v, ok := strings.Cut(sc.Text(), "=")
		if !ok || (k != "out_time_us" && k != "out_time_ms") || dur <= 0 {
			continue
		}
		us, _ := strconv.ParseFloat(v, 64)
		if p := us / 1e6 / dur; time.Since(last) > 150*time.Millisecond {
			last = time.Now()
			progress(min(max(p, 0), .99))
		}
	}
	if err := cmd.Wait(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndexByte(msg, '\n'); i >= 0 && len(msg)-i > 20 {
			msg = msg[i+1:]
		}
		if msg == "" {
			msg = err.Error()
		}
		return errors.New(msg)
	}
	return nil
}

type limitWriter struct {
	w interface{ WriteString(string) (int, error) }
	n int
}

func (l *limitWriter) Write(b []byte) (int, error) {
	if l.n > 0 {
		s := string(b)
		if len(s) > l.n {
			s = s[:l.n]
		}
		l.n -= len(s)
		l.w.WriteString(s)
	}
	return len(b), nil
}
