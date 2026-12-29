package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// cleanPath turns whatever a paste / drag-and-drop / typed input produced
// into a real filesystem path.
func cleanPath(raw string) string {
	s := strings.TrimSpace(raw)
	// Multi-line paste: take the first non-empty line.
	for _, line := range strings.Split(s, "\n") {
		if strings.TrimSpace(line) != "" {
			s = strings.TrimSpace(line)
			break
		}
	}
	s = strings.Trim(s, "\r")
	// Strip surrounding quotes (single or double), possibly repeated.
	for len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			s = strings.TrimSpace(s[1 : len(s)-1])
		} else {
			break
		}
	}
	// file:// URL
	if strings.HasPrefix(strings.ToLower(s), "file://") {
		if u, err := url.Parse(s); err == nil {
			p := u.Path
			if runtime.GOOS == "windows" {
				p = strings.TrimPrefix(p, "/")
			}
			if dec, err := url.PathUnescape(p); err == nil {
				s = dec
			} else {
				s = p
			}
		}
	}
	// Escaped spaces and friends from drag-and-drop on unix shells.
	if runtime.GOOS != "windows" {
		s = strings.ReplaceAll(s, `\ `, " ")
		s = strings.ReplaceAll(s, `\(`, "(")
		s = strings.ReplaceAll(s, `\)`, ")")
		s = strings.ReplaceAll(s, `\'`, "'")
		s = strings.ReplaceAll(s, `\"`, `"`)
	}
	// ~ expansion
	if s == "~" || strings.HasPrefix(s, "~/") || strings.HasPrefix(s, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			s = filepath.Join(home, s[1:])
		}
	}
	return filepath.Clean(s)
}

// outputPath returns a non-existing output path inside dir for the given
// input file and target extension. Never overwrites: name.ext, name (1).ext...
func outputPath(dir, input, ext string) string {
	base := strings.TrimSuffix(filepath.Base(input), filepath.Ext(input))
	candidate := filepath.Join(dir, base+"."+ext)
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	for i := 1; ; i++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s (%d).%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
}

func defaultOutDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "Converter"
	}
	return filepath.Join(home, "Downloads", "Converter")
}
