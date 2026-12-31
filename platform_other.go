//go:build !windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

// Development harness equivalents of the Windows folders.
func engineDir() string { return filepath.Join(os.TempDir(), "lumen-engine") }
func clipsDir() string  { return filepath.Join(os.TempDir(), "Lumen clips") }
func lumenDataDir() string {
	d := filepath.Join(os.TempDir(), "lumen-data")
	os.MkdirAll(d, 0o700)
	return d
}
func hideWindow(*exec.Cmd) {}
