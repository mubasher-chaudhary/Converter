package main

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Progress struct {
	Percent float64 // 0..1, -1 if unknown
	ETA     time.Duration
}

// convert runs ffmpeg, reporting progress. On cancel or failure the partial
// output file is removed.
func convert(ctx context.Context, m *Media, f Format, output string, onProgress func(Progress)) error {
	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil {
		return fmt.Errorf("could not create output folder: %v", err)
	}
	cmd := exec.CommandContext(ctx, "ffmpeg", ffmpegArgs(m, f, output)...)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return err
	}
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	start := time.Now()
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start ffmpeg: %v", err)
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "out_time_ms=") && onProgress != nil {
			us, _ := strconv.ParseFloat(strings.TrimPrefix(line, "out_time_ms="), 64)
			doneSec := us / 1e6
			p := Progress{Percent: -1}
			if m.Duration > 0 {
				p.Percent = doneSec / m.Duration
				if p.Percent > 1 {
					p.Percent = 1
				}
				if p.Percent > 0.01 {
					elapsed := time.Since(start)
					p.ETA = time.Duration(float64(elapsed)/p.Percent) - elapsed
				}
			}
			onProgress(p)
		}
	}
	err = cmd.Wait()
	if err != nil {
		os.Remove(output)
		if ctx.Err() != nil {
			return fmt.Errorf("cancelled")
		}
		msg := strings.TrimSpace(stderr.String())
		if i := strings.LastIndex(msg, "\n"); i >= 0 {
			msg = strings.TrimSpace(msg[i+1:])
		}
		if msg == "" {
			msg = err.Error()
		}
		if len(msg) > 160 {
			msg = msg[:160]
		}
		return fmt.Errorf("conversion failed: %s", msg)
	}
	if onProgress != nil {
		onProgress(Progress{Percent: 1})
	}
	return nil
}
