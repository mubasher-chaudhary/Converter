package main

import (
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// copyToClipboard copies the file itself (so it pastes into Explorer/Finder/
// chat apps). If that is not possible it falls back to copying the path as
// text. Returns a human description of what actually happened.
func copyToClipboard(path string) (string, error) {
	if err := copyFile(path); err == nil {
		return "Copied to clipboard — paste it anywhere.", nil
	}
	if err := copyText(path); err == nil {
		return "File copy not available here — copied the file path to clipboard instead.", nil
	}
	return "", fmt.Errorf("clipboard not available on this system")
}

func fileURI(path string) string {
	u := url.URL{Scheme: "file", Path: path}
	return u.String()
}

func copyFile(path string) error {
	switch runtime.GOOS {
	case "windows":
		script := fmt.Sprintf("Set-Clipboard -LiteralPath '%s'", strings.ReplaceAll(path, "'", "''"))
		return run("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	case "darwin":
		script := fmt.Sprintf("set the clipboard to POSIX file \"%s\"", strings.ReplaceAll(path, `"`, `\"`))
		return run("osascript", "-e", script)
	default: // linux
		uri := fileURI(path)
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if err := runStdin(uri+"\r\n", "wl-copy", "--type", "text/uri-list"); err == nil {
				return nil
			}
		}
		if os.Getenv("DISPLAY") != "" {
			// GNOME format first (Nautilus paste), then generic uri-list.
			if err := runStdin("copy\n"+uri, "xclip", "-selection", "clipboard", "-t", "x-special/gnome-copied-files"); err == nil {
				return nil
			}
			if err := runStdin(uri+"\r\n", "xclip", "-selection", "clipboard", "-t", "text/uri-list"); err == nil {
				return nil
			}
		}
		return fmt.Errorf("no clipboard tool (wl-copy/xclip) or display found")
	}
}

func copyText(text string) error {
	switch runtime.GOOS {
	case "windows":
		script := fmt.Sprintf("Set-Clipboard -Value '%s'", strings.ReplaceAll(text, "'", "''"))
		return run("powershell", "-NoProfile", "-NonInteractive", "-Command", script)
	case "darwin":
		return runStdin(text, "pbcopy")
	default:
		if os.Getenv("WAYLAND_DISPLAY") != "" {
			if err := runStdin(text, "wl-copy"); err == nil {
				return nil
			}
		}
		if os.Getenv("DISPLAY") != "" {
			if err := runStdin(text, "xclip", "-selection", "clipboard"); err == nil {
				return nil
			}
			if err := runStdin(text, "xsel", "--clipboard", "--input"); err == nil {
				return nil
			}
		}
		return fmt.Errorf("no clipboard tool found")
	}
}

func run(name string, args ...string) error {
	if _, err := exec.LookPath(name); err != nil {
		return err
	}
	return exec.Command(name, args...).Run()
}

// runStdin feeds input to a clipboard tool. wl-copy/xclip stay alive in the
// background to serve the clipboard, so we only wait briefly for an
// immediate failure instead of blocking on them.
func runStdin(input, name string, args ...string) error {
	if _, err := exec.LookPath(name); err != nil {
		return err
	}
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(input)
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err
	case <-time.After(400 * time.Millisecond):
		return nil // still running = serving the clipboard, that's success
	}
}

func openFolder(dir string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("explorer", dir).Start()
	case "darwin":
		exec.Command("open", dir).Start()
	default:
		exec.Command("xdg-open", dir).Start()
	}
}
