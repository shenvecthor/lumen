//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"
)

// clipsDir is Videos\Lumen clips.
func clipsDir() string {
	vids, err := windows.KnownFolderPath(windows.FOLDERID_Videos, 0)
	if err != nil || vids == "" {
		home, _ := os.UserHomeDir()
		vids = filepath.Join(home, "Videos")
	}
	return filepath.Join(vids, "Lumen clips")
}

func lumenDataDir() string { return dataDir() }

// hideWindow keeps console tools (ffmpeg, yt-dlp) from flashing a window.
func hideWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}

// revealFile opens Explorer with the file selected.
func revealFile(p string) {
	exe := filepath.Join(os.Getenv("SystemRoot"), "explorer.exe")
	c := exec.Command(exe)
	c.SysProcAttr = &syscall.SysProcAttr{CmdLine: `"` + exe + `" /select,"` + p + `"`}
	c.Start()
}
