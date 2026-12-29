package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

type MediaKind string

const (
	KindVideo MediaKind = "video"
	KindAudio MediaKind = "audio"
	KindImage MediaKind = "image"
)

type Media struct {
	Path       string
	Kind       MediaKind
	Duration   float64 // seconds, 0 for images
	VideoCodec string
	AudioCodec string
	Width      int
	Height     int
	BitRate    int64
	HasCover   bool // attached picture (album art)
	CoverIndex int  // stream index of cover art, -1 if none
}

func (m *Media) Ext() string {
	return strings.ToLower(strings.TrimPrefix(filepath.Ext(m.Path), "."))
}

func (m *Media) Summary() string {
	parts := []string{filepath.Base(m.Path), string(m.Kind)}
	if m.Duration > 0 {
		parts = append(parts, formatDuration(m.Duration))
	}
	if m.Width > 0 && m.Kind != KindAudio {
		parts = append(parts, fmt.Sprintf("%dx%d", m.Width, m.Height))
	}
	codec := m.VideoCodec
	if m.Kind == KindAudio {
		codec = m.AudioCodec
	}
	if codec != "" {
		parts = append(parts, codec)
	}
	if m.BitRate > 0 {
		parts = append(parts, fmt.Sprintf("%dk", m.BitRate/1000))
	}
	return strings.Join(parts, " · ")
}

func formatDuration(sec float64) string {
	total := int(sec + 0.5)
	h, m, s := total/3600, (total%3600)/60, total%60
	if h > 0 {
		return fmt.Sprintf("%d:%02d:%02d", h, m, s)
	}
	return fmt.Sprintf("%d:%02d", m, s)
}

type probeStream struct {
	Index       int    `json:"index"`
	CodecName   string `json:"codec_name"`
	CodecType   string `json:"codec_type"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
	NbFrames    string `json:"nb_frames"`
	Disposition struct {
		AttachedPic int `json:"attached_pic"`
	} `json:"disposition"`
}

type probeResult struct {
	Streams []probeStream `json:"streams"`
	Format  struct {
		Duration string `json:"duration"`
		BitRate  string `json:"bit_rate"`
	} `json:"format"`
}

func checkFFmpeg() error {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		return fmt.Errorf("ffmpeg not found — install it first (Windows: winget install Gyan.FFmpeg · macOS: brew install ffmpeg · Linux: sudo apt install ffmpeg)")
	}
	if _, err := exec.LookPath("ffprobe"); err != nil {
		return fmt.Errorf("ffprobe not found — it ships with ffmpeg, please reinstall ffmpeg")
	}
	return nil
}

func probe(path string) (*Media, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("file not found: %s", path)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a folder, not a file", path)
	}
	out, err := exec.Command("ffprobe", "-v", "quiet", "-print_format", "json",
		"-show_format", "-show_streams", path).Output()
	if err != nil {
		return nil, fmt.Errorf("could not read %s — unsupported or damaged file", filepath.Base(path))
	}
	var pr probeResult
	if err := json.Unmarshal(out, &pr); err != nil || len(pr.Streams) == 0 {
		return nil, fmt.Errorf("could not read %s — unsupported or damaged file", filepath.Base(path))
	}

	m := &Media{Path: path, CoverIndex: -1}
	m.Duration, _ = strconv.ParseFloat(pr.Format.Duration, 64)
	m.BitRate, _ = strconv.ParseInt(pr.Format.BitRate, 10, 64)

	var video *probeStream
	for i := range pr.Streams {
		st := &pr.Streams[i]
		switch st.CodecType {
		case "video":
			if st.Disposition.AttachedPic == 1 {
				m.HasCover = true
				m.CoverIndex = st.Index
			} else if video == nil {
				video = st
			}
		case "audio":
			if m.AudioCodec == "" {
				m.AudioCodec = st.CodecName
			}
		}
	}

	switch {
	case video != nil:
		m.VideoCodec = video.CodecName
		m.Width, m.Height = video.Width, video.Height
		frames, _ := strconv.Atoi(video.NbFrames)
		// Single-frame "video" stream with no duration = image.
		if m.Duration <= 0.1 || frames == 1 {
			m.Kind = KindImage
			m.Duration = 0
		} else {
			m.Kind = KindVideo
		}
	case m.AudioCodec != "":
		m.Kind = KindAudio
		// Cover art dimensions for audio->mp4.
		if m.HasCover {
			for i := range pr.Streams {
				if pr.Streams[i].Index == m.CoverIndex {
					m.Width, m.Height = pr.Streams[i].Width, pr.Streams[i].Height
				}
			}
		}
	default:
		return nil, fmt.Errorf("%s has no audio, video or image stream Converter can use", filepath.Base(path))
	}
	return m, nil
}
