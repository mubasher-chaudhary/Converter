<div align="center">

  <img src="logo.png?v=2" alt="Converter Logo" width="220" />

  <p><strong>Convert anything to anything — right from your terminal.</strong></p>

  [![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
  ![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
  ![Bubble Tea](https://img.shields.io/badge/Bubble%20Tea-v2-FF6B6B)
  ![FFmpeg](https://img.shields.io/badge/FFmpeg-powered-007808?logo=ffmpeg&logoColor=white)
  ![Version](https://img.shields.io/badge/version-v1.0.1-blue)

  [Screenshot](#screenshot) · [Features](#features) · [Install](#install) · [Usage](#usage) · [Formats](#formats) · [Controls](#keyboard-controls) · [Roadmap](#roadmap)

</div>

---

**Converter** (`cnv`) is a minimal, keyboard-first terminal converter.
Paste or drag & drop a file, press a number, and FFmpeg converts it —
the result is saved to `~/Downloads/Converter` and copied to your
clipboard **as a file**, ready to paste into Explorer, Finder, or a chat app.

No uploads, no websites, no accounts. Everything happens locally.

## 📸 Screenshot

<p align="center">
  <img src="preview.png?v=2" alt="Converter TUI" width="100%"/>
</p>

---

## ✨ Features

- 🖥️ **Full TUI** — `cnv` opens a clean Bubble Tea interface: paste
  (Ctrl+V) or drag & drop a file, pick a format, watch the progress bar.
- ⚡ **Inline mode** — `cnv file.mp4` shows a minimal numbered list right
  below your command. Type a number, press Enter, done.
- 🤖 **Headless mode** — `cnv file.mp4 --to mp3` for scripts and one-liners.
- 🔀 **Anything to anything** — video ⇄ audio, audio → video with a visual
  (cover art or waveform), and full image format conversion.
- 📋 **Clipboard output** — the converted file itself lands on your
  clipboard, not just its path.
- 🚀 **Smart encoding** — stream-copy when the codecs already fit the
  target container (instant, lossless), sensible quality defaults otherwise.
- 🛡️ **Never overwrites** — `song.mp3`, `song (1).mp3`, `song (2).mp3`, …

## 📦 Install

Converter needs **FFmpeg + ffprobe** on your PATH:

| OS | FFmpeg |
|---|---|
| Windows | `winget install Gyan.FFmpeg` |
| macOS | `brew install ffmpeg` |
| Linux | `sudo apt install ffmpeg` (+ `wl-clipboard` on Wayland or `xclip` on X11 for clipboard file copy) |

### Option A — Download a release (recommended)

Grab the binary for your OS from
[Releases](https://github.com/mubasher-chaudhary/converter/releases):

- **Windows:** download `cnv-windows-amd64.exe`, rename it to `cnv.exe`,
  put it in a folder on your PATH (e.g. `C:\Tools`), open a new terminal.
- **Linux:** download `cnv-linux-amd64`, then
  `chmod +x cnv-linux-amd64 && mv cnv-linux-amd64 ~/.local/bin/cnv`
- **macOS:** download `cnv-darwin-arm64` (Apple Silicon) or
  `cnv-darwin-amd64` (Intel), then
  `chmod +x cnv-darwin-* && sudo mv cnv-darwin-* /usr/local/bin/cnv`

Verify with `cnv --help`.

### Option B — Build from source

Requires Go 1.27+.

```bash
git clone https://github.com/mubasher-chaudhary/converter.git
cd converter
go build -o cnv .                                  # current OS
GOOS=windows GOARCH=amd64 go build -o cnv.exe .    # Windows
go test ./...
```

## 🚀 Usage

```text
cnv                     open the TUI — paste (Ctrl+V) or drag & drop a file
cnv <file>              grouped format list appears inline, type a number + enter
cnv <file> --to mp3     convert directly, no menu
```

For a video file, the inline menu looks like this:

```text
clip.mp4 · video · 1:05 · 1920x1080 · h264
▸  1 MKV       5 MP3
   2 MOV       6 M4A
   3 WEBM      7 AAC
   4 GIF       8 OGG
               9 OPUS
              10 WAV
              11 FLAC
type number + enter · ↑↓ select · q quit
```

| Flag | Meaning |
|---|---|
| `--to <format>` | headless convert to this format |
| `--out <dir>` | output folder (default `~/Downloads/Converter`) |
| `--no-clipboard` | don't copy the result to the clipboard |
| `-h`, `--help` | help |

## 🔀 Formats

| Input | Targets |
|---|---|
| **Video** (mp4, mkv, mov, webm, avi, …) | MP4, MKV, MOV, WEBM, GIF + audio extract: MP3, M4A, AAC, OGG, OPUS, WAV, FLAC |
| **Audio** (mp3, m4a, ogg, opus, wav, flac, …) | MP3, M4A, AAC, OGG, OPUS, WAV, FLAC + MP4/MKV with cover-art or waveform visual |
| **Image** (jpg, png, webp, avif, bmp, tiff) | JPG, PNG, WEBP, AVIF, BMP, TIFF, GIF |

Encoding defaults: H.264/AAC for MP4/MOV (stream-copy when already
H.264/AAC), VP9/Opus for WebM, MP3/M4A at 192k, Opus at 128k, GIF with
an optimized palette. The same-format option is hidden (no MP4 → MP4).

## ⌨️ Keyboard controls

| Key | Action |
|---|---|
| `↑` / `↓` or `j` / `k` | move selection |
| `Enter` | convert selected format |
| `1`–`11` + `Enter` | convert by number (two digits fine) |
| `Esc` | clear typed number / go back / cancel conversion |
| `Ctrl+C` | cancel conversion (partial file is deleted) |
| `q` | quit |
| `o` | open output folder (done screen) |

## 📋 Output & clipboard

Converted files are saved to `~/Downloads/Converter` (change with
`--out`) and copied to the clipboard as a file — Windows via
`Set-Clipboard -LiteralPath`, macOS via `osascript`, Linux via
`wl-copy`/`xclip` with `text/uri-list`. If file copy isn't possible on
your system, Converter copies the file path as text instead and tells
you which one happened.

Drag & drop works in terminals that insert the dropped file's path;
quoted paths, `file://` URLs, and escaped spaces are cleaned up
automatically.

## 🗺️ Roadmap

- [ ] Batch conversion (multiple files at once)
- [ ] Quality presets (`--quality low|medium|high`)
- [ ] Trim / resize options
- [ ] Subtitle extraction

## 📄 License

[MIT](LICENSE) © Mubashir Chaudhary
