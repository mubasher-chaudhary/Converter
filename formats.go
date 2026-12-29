package main

import "strings"

type Format struct {
	ID    string // canonical id, also the --to value
	Label string
	Ext   string
	Note  string // shown in menu, e.g. "extract audio"
}

var (
	fmtMP4  = Format{"mp4", "MP4", "mp4", ""}
	fmtMKV  = Format{"mkv", "MKV", "mkv", ""}
	fmtMOV  = Format{"mov", "MOV", "mov", ""}
	fmtWEBM = Format{"webm", "WEBM", "webm", ""}
	fmtGIF  = Format{"gif", "GIF", "gif", ""}
	fmtMP3  = Format{"mp3", "MP3", "mp3", ""}
	fmtM4A  = Format{"m4a", "M4A", "m4a", ""}
	fmtAAC  = Format{"aac", "AAC", "aac", ""}
	fmtOGG  = Format{"ogg", "OGG", "ogg", ""}
	fmtOPUS = Format{"opus", "OPUS", "opus", ""}
	fmtWAV  = Format{"wav", "WAV", "wav", ""}
	fmtFLAC = Format{"flac", "FLAC", "flac", ""}
	fmtJPG  = Format{"jpg", "JPG", "jpg", ""}
	fmtPNG  = Format{"png", "PNG", "png", ""}
	fmtWEBP = Format{"webp", "WEBP", "webp", ""}
	fmtAVIF = Format{"avif", "AVIF", "avif", ""}
	fmtBMP  = Format{"bmp", "BMP", "bmp", ""}
	fmtTIFF = Format{"tiff", "TIFF", "tiff", ""}
)

var allFormats = []Format{
	fmtMP4, fmtMKV, fmtMOV, fmtWEBM, fmtGIF,
	fmtMP3, fmtM4A, fmtAAC, fmtOGG, fmtOPUS, fmtWAV, fmtFLAC,
	fmtJPG, fmtPNG, fmtWEBP, fmtAVIF, fmtBMP, fmtTIFF,
}

func formatByID(id string) (Format, bool) {
	id = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(id), "."))
	if id == "jpeg" {
		id = "jpg"
	}
	if id == "tif" {
		id = "tiff"
	}
	for _, f := range allFormats {
		if f.ID == id {
			return f, true
		}
	}
	return Format{}, false
}

func isAudioFormat(f Format) bool {
	switch f.ID {
	case "mp3", "m4a", "aac", "ogg", "opus", "wav", "flac":
		return true
	}
	return false
}

func isImageFormat(f Format) bool {
	switch f.ID {
	case "jpg", "png", "webp", "avif", "bmp", "tiff":
		return true
	}
	return false
}

// FormatGroup is a headed section of the menu, e.g. "Video" and
// "Audio extract" for a video file — anything to anything.
type FormatGroup struct {
	Title   string
	Formats []Format
}

// menuGroups returns every sensible target for a probed file, grouped.
// The same-format option is hidden. Numbering runs across groups.
func menuGroups(m *Media) []FormatGroup {
	var groups []FormatGroup
	switch m.Kind {
	case KindVideo:
		groups = []FormatGroup{
			{"Video", []Format{fmtMP4, fmtMKV, fmtMOV, fmtWEBM, fmtGIF}},
		}
		if m.AudioCodec != "" {
			groups = append(groups, FormatGroup{"Audio extract",
				[]Format{fmtMP3, fmtM4A, fmtAAC, fmtOGG, fmtOPUS, fmtWAV, fmtFLAC}})
		}
	case KindAudio:
		mp4, mkv := fmtMP4, fmtMKV
		mp4.Note, mkv.Note = "visual", "visual"
		groups = []FormatGroup{
			{"Audio", []Format{fmtMP3, fmtM4A, fmtAAC, fmtOGG, fmtOPUS, fmtWAV, fmtFLAC}},
			{"Video", []Format{mp4, mkv}},
		}
	case KindImage:
		groups = []FormatGroup{
			{"Image", []Format{fmtJPG, fmtPNG, fmtWEBP, fmtAVIF, fmtBMP, fmtTIFF, fmtGIF}},
		}
	}
	same, hasSame := formatByID(m.Ext())
	out := groups[:0]
	for _, g := range groups {
		kept := g.Formats[:0]
		for _, f := range g.Formats {
			if hasSame && f.ID == same.ID {
				continue
			}
			kept = append(kept, f)
		}
		if len(kept) > 0 {
			g.Formats = kept
			out = append(out, g)
		}
	}
	return out
}

// menuFormats flattens menuGroups in numbering order.
func menuFormats(m *Media) []Format {
	var out []Format
	for _, g := range menuGroups(m) {
		out = append(out, g.Formats...)
	}
	return out
}

// validTarget reports whether converting m to f makes sense at all
// (used by headless --to, which is not limited to the 9-item menu).
func validTarget(m *Media, f Format) bool {
	switch m.Kind {
	case KindVideo:
		if isImageFormat(f) {
			return false
		}
		if isAudioFormat(f) && m.AudioCodec == "" {
			return false
		}
		return true
	case KindAudio:
		return isAudioFormat(f) || f.ID == "mp4" || f.ID == "mkv"
	case KindImage:
		return isImageFormat(f) || f.ID == "gif"
	}
	return false
}

// ffmpegArgs builds the full ffmpeg argument list (without the binary name).
// Progress goes to stdout via -progress pipe:1.
func ffmpegArgs(m *Media, f Format, output string) []string {
	base := []string{"-nostdin", "-hide_banner", "-loglevel", "error",
		"-progress", "pipe:1", "-n"}
	in := m.Path

	// --- image targets ---
	if m.Kind == KindImage {
		args := append(base, "-i", in, "-frames:v", "1")
		switch f.ID {
		case "jpg":
			args = append(args, "-vf", "format=yuvj420p", "-q:v", "2")
		case "png":
			args = append(args, "-c:v", "png")
		case "webp":
			args = append(args, "-c:v", "libwebp", "-quality", "90")
		case "avif":
			args = append(args, "-c:v", "libaom-av1", "-crf", "30", "-still-picture", "1")
		case "bmp":
			args = append(args, "-vf", "format=rgb24", "-c:v", "bmp")
		case "tiff":
			args = append(args, "-c:v", "tiff")
		case "gif":
			args = append(args, "-vf", "format=rgb24", "-c:v", "gif")
		}
		return append(args, output)
	}

	// --- audio targets (from audio, or extracted from video) ---
	if isAudioFormat(f) {
		args := append(base, "-i", in, "-vn", "-map", "0:a:0")
		// Stream-copy when the codec already matches the container.
		copyOK := (f.ID == "mp3" && m.AudioCodec == "mp3") ||
			(f.ID == "m4a" && m.AudioCodec == "aac") ||
			(f.ID == "aac" && m.AudioCodec == "aac") ||
			(f.ID == "ogg" && m.AudioCodec == "vorbis") ||
			(f.ID == "opus" && m.AudioCodec == "opus") ||
			(f.ID == "flac" && m.AudioCodec == "flac")
		if copyOK {
			args = append(args, "-c:a", "copy")
		} else {
			switch f.ID {
			case "mp3":
				args = append(args, "-c:a", "libmp3lame", "-b:a", "192k")
			case "m4a", "aac":
				args = append(args, "-c:a", "aac", "-b:a", "192k")
			case "ogg":
				args = append(args, "-c:a", "libvorbis", "-q:a", "5")
			case "opus":
				args = append(args, "-c:a", "libopus", "-b:a", "128k")
			case "wav":
				args = append(args, "-c:a", "pcm_s16le")
			case "flac":
				args = append(args, "-c:a", "flac")
			}
		}
		if f.ID == "m4a" {
			args = append(args, "-movflags", "+faststart")
		}
		return append(args, output)
	}

	// --- audio -> video container with a visual ---
	if m.Kind == KindAudio {
		// visual: cover art -> waveform on dark background
		if m.HasCover {
			args := append(base,
				"-i", in,
				"-filter_complex", "[0:v]scale=1280:720:force_original_aspect_ratio=decrease,pad=1280:720:(ow-iw)/2:(oh-ih)/2:color=0x111111,loop=loop=-1:size=1:start=0,fps=1,format=yuv420p[v]",
				"-map", "[v]", "-map", "0:a:0",
				"-c:v", "libx264", "-preset", "veryfast", "-crf", "23",
				"-c:a", "aac", "-b:a", "192k", "-shortest")
			if f.ID == "mp4" {
				args = append(args, "-movflags", "+faststart")
			}
			return append(args, output)
		}
		args := append(base,
			"-f", "lavfi", "-i", "color=c=0x111111:s=1280x720:r=25",
			"-i", in,
			"-filter_complex", "[1:a]showwaves=s=1280x360:mode=line:colors=0x7dd3fc,format=yuv420p[wave];[0:v][wave]overlay=0:180[v]",
			"-map", "[v]", "-map", "1:a:0",
			"-c:v", "libx264", "-preset", "veryfast", "-crf", "23",
			"-c:a", "aac", "-b:a", "192k", "-shortest")
		if f.ID == "mp4" {
			args = append(args, "-movflags", "+faststart")
		}
		return append(args, output)
	}

	// --- video targets ---
	args := append(base, "-i", in)
	switch f.ID {
	case "gif":
		args = append(args, "-vf",
			"fps=12,scale='min(640,iw)':-2:flags=lanczos,split[s0][s1];[s0]palettegen[p];[s1][p]paletteuse",
			"-loop", "0", "-an")
	case "webm":
		if m.VideoCodec == "vp9" && (m.AudioCodec == "opus" || m.AudioCodec == "") {
			args = append(args, "-c", "copy")
		} else {
			args = append(args, "-c:v", "libvpx-vp9", "-crf", "32", "-b:v", "0",
				"-row-mt", "1", "-c:a", "libopus", "-b:a", "128k")
		}
	case "mkv":
		// MKV holds almost anything: stream-copy is instant and lossless.
		args = append(args, "-c", "copy")
	case "mp4", "mov":
		if m.VideoCodec == "h264" && (m.AudioCodec == "aac" || m.AudioCodec == "") {
			args = append(args, "-c", "copy")
		} else {
			args = append(args,
				"-vf", "scale=trunc(iw/2)*2:trunc(ih/2)*2",
				"-c:v", "libx264", "-preset", "medium", "-crf", "20",
				"-pix_fmt", "yuv420p", "-c:a", "aac", "-b:a", "192k")
		}
		args = append(args, "-movflags", "+faststart")
	}
	return append(args, output)
}
