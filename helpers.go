package main

import (
	"os"
	"runtime"
)

const isWindows = runtime.GOOS == "windows"

func fileExists(p string) bool { _, err := os.Stat(p); return err == nil }

func exeName(n string) string {
	if isWindows {
		return n + ".exe"
	}
	return n
}

// safeName makes a string usable as a Windows file name.
func safeName(s string) string {
	out := []rune{}
	for _, r := range s {
		if r < 32 || r == '<' || r == '>' || r == ':' || r == '"' || r == '/' || r == '\\' || r == '|' || r == '?' || r == '*' {
			r = '_'
		}
		out = append(out, r)
	}
	if len(out) > 120 {
		out = out[:120]
	}
	if len(out) == 0 {
		return "Lumen"
	}
	return string(out)
}
