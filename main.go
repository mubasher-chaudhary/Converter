package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const usage = `Converter v` + version + ` — paste/drop a file, pick a format, get it converted.

Usage:
  cnv                     open the Converter TUI (paste or drag & drop a file)
  cnv <file>              show grouped format list inline, type a number + enter
  cnv <file> --to mp3     convert directly, no menu

Flags:
  --to <format>     target format (mp4 mkv mov webm gif mp3 m4a aac ogg opus wav flac jpg png webp avif bmp tiff)
  --out <dir>       output folder (default: ~/Downloads/Converter)
  --no-clipboard    don't copy the converted file to the clipboard
  -h, --help        this help

Converted files are saved and copied to the clipboard as a file,
so you can paste them straight into Explorer/Finder or a chat app.
Requires ffmpeg + ffprobe on PATH.`

type options struct {
	file   string
	to     string
	outDir string
	noClip bool
}

func parseArgs(args []string) (options, error) {
	opts := options{outDir: defaultOutDir()}
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--to" || a == "-to":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--to needs a format, e.g. --to mp3")
			}
			i++
			opts.to = args[i]
		case strings.HasPrefix(a, "--to="):
			opts.to = strings.TrimPrefix(a, "--to=")
		case a == "--out" || a == "-out":
			if i+1 >= len(args) {
				return opts, fmt.Errorf("--out needs a folder")
			}
			i++
			opts.outDir = cleanPath(args[i])
		case strings.HasPrefix(a, "--out="):
			opts.outDir = cleanPath(strings.TrimPrefix(a, "--out="))
		case a == "--no-clipboard":
			opts.noClip = true
		case strings.HasPrefix(a, "-") && a != "-":
			return opts, fmt.Errorf("unknown flag %s (try cnv --help)", a)
		default:
			if opts.file != "" {
				return opts, fmt.Errorf("one file at a time for now")
			}
			opts.file = cleanPath(a)
		}
	}
	return opts, nil
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "✗ "+err.Error())
	os.Exit(1)
}

func main() {
	for _, a := range os.Args[1:] {
		if a == "-h" || a == "--help" || a == "help" {
			fmt.Println(usage)
			return
		}
	}
	opts, err := parseArgs(os.Args[1:])
	if err != nil {
		fail(err)
	}
	if err := checkFFmpeg(); err != nil {
		fail(err)
	}

	// Headless: cnv <file> --to mp3
	if opts.to != "" {
		if opts.file == "" {
			fail(fmt.Errorf("--to needs a file: cnv <file> --to %s", opts.to))
		}
		if err := runHeadless(opts); err != nil {
			fail(err)
		}
		return
	}

	// Inline: cnv <file> — numbered list in normal scrollback, no alt-screen.
	if opts.file != "" {
		media, err := probe(opts.file)
		if err != nil {
			fail(err)
		}
		m := newModel(true, opts.outDir, opts.noClip).withFile(media)
		final, err := tea.NewProgram(m).Run()
		if err != nil {
			fail(err)
		}
		if fm, ok := final.(model); ok && fm.screen == screenError && fm.errMsg != "" && fm.errMsg != "Cancelled." {
			os.Exit(1)
		}
		return
	}

	// Full TUI: cnv
	m := newModel(false, opts.outDir, opts.noClip)
	if _, err := tea.NewProgram(m).Run(); err != nil {
		fail(err)
	}
}

func runHeadless(opts options) error {
	media, err := probe(opts.file)
	if err != nil {
		return err
	}
	f, ok := formatByID(opts.to)
	if !ok {
		return fmt.Errorf("unknown format %q (try: mp4 mkv webm gif mp3 m4a ogg opus wav flac jpg png webp avif)", opts.to)
	}
	if !validTarget(media, f) {
		return fmt.Errorf("can't convert %s (%s) to %s", filepath.Base(opts.file), media.Kind, f.Label)
	}
	output := outputPath(opts.outDir, media.Path, f.Ext)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	fmt.Printf("Converting %s → %s\n", filepath.Base(media.Path), filepath.Base(output))
	lastPct := -1
	err = convert(ctx, media, f, output, func(p Progress) {
		if p.Percent >= 0 {
			pct := int(p.Percent * 100)
			if pct != lastPct {
				lastPct = pct
				fmt.Printf("\r%s", progressBar(p.Percent, 24))
			}
		}
	})
	if err != nil {
		fmt.Println()
		return err
	}
	fmt.Printf("\r%s\n", progressBar(1, 24))
	fmt.Println("✓ Done — " + output)
	if !opts.noClip {
		if note, cerr := copyToClipboard(output); cerr == nil {
			fmt.Println(note)
		} else {
			fmt.Println("Clipboard copy failed on this system — file is saved at the path above.")
		}
	}
	return nil
}
