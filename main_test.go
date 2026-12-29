package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func TestCleanPath(t *testing.T) {
	home, _ := os.UserHomeDir()
	cases := map[string]string{
		`  "/home/user/my song.ogg"  `:    "/home/user/my song.ogg",
		`'/home/user/a b.mp4'`:            "/home/user/a b.mp4",
		`file:///home/user/my%20song.ogg`: "/home/user/my song.ogg",
		`/home/user/my\ song.ogg`:         "/home/user/my song.ogg",
		"~/song.ogg":                      filepath.Join(home, "song.ogg"),
		"/home/user/plain.mp4":            "/home/user/plain.mp4",
	}
	for in, want := range cases {
		if got := cleanPath(in); got != want {
			t.Errorf("cleanPath(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOutputPathNoOverwrite(t *testing.T) {
	dir := t.TempDir()
	first := outputPath(dir, "/x/song.ogg", "mp3")
	if filepath.Base(first) != "song.mp3" {
		t.Fatalf("first = %s", first)
	}
	os.WriteFile(first, []byte("x"), 0o644)
	second := outputPath(dir, "/x/song.ogg", "mp3")
	if filepath.Base(second) != "song (1).mp3" {
		t.Fatalf("second = %s", second)
	}
	os.WriteFile(second, []byte("x"), 0o644)
	third := outputPath(dir, "/x/song.ogg", "mp3")
	if filepath.Base(third) != "song (2).mp3" {
		t.Fatalf("third = %s", third)
	}
}

func TestMenuFormats(t *testing.T) {
	video := &Media{Path: "/x/clip.mp4", Kind: KindVideo, AudioCodec: "aac", VideoCodec: "h264"}
	groups := menuGroups(video)
	if len(groups) != 2 || groups[0].Title != "Video" || groups[1].Title != "Audio extract" {
		t.Fatalf("video groups wrong: %+v", groups)
	}
	menu := menuFormats(video)
	// anything to anything: all video + all audio-extract targets reachable
	if len(menu) != 11 { // 4 video (mp4 hidden) + 7 audio
		t.Fatalf("video menu has %d items, want 11: %+v", len(menu), menu)
	}
	ids := map[string]bool{}
	for _, f := range menu {
		ids[f.ID] = true
		if f.Ext == "mp4" {
			t.Fatal("same-format MP4 should be hidden for mp4 input")
		}
	}
	for _, want := range []string{"mkv", "mov", "webm", "gif", "mp3", "m4a", "aac", "ogg", "opus", "wav", "flac"} {
		if !ids[want] {
			t.Fatalf("video menu missing %s", want)
		}
	}
	// audio gets Audio + Video groups; image gets GIF too
	aud := &Media{Path: "/x/song.mp3", Kind: KindAudio, AudioCodec: "mp3"}
	ag := menuGroups(aud)
	if len(ag) != 2 || ag[1].Title != "Video" || len(ag[1].Formats) != 2 {
		t.Fatalf("audio groups wrong: %+v", ag)
	}
	img := &Media{Path: "/x/pic.png", Kind: KindImage}
	foundGIF := false
	for _, f := range menuFormats(img) {
		if f.ID == "gif" {
			foundGIF = true
		}
		if f.ID == "png" {
			t.Fatal("same-format PNG should be hidden")
		}
	}
	if !foundGIF {
		t.Fatal("image menu should offer GIF")
	}
	audio := &Media{Path: "/x/song.ogg", Kind: KindAudio, AudioCodec: "vorbis"}
	menu = menuFormats(audio)
	if len(menu) == 0 || menu[0].ID != "mp3" {
		t.Fatalf("audio menu should start with mp3, got %+v", menu)
	}
	for _, f := range menu {
		if f.Ext == "ogg" {
			t.Fatal("same-format OGG should be hidden for ogg input")
		}
	}
	silent := &Media{Path: "/x/clip.mp4", Kind: KindVideo, VideoCodec: "h264"}
	for _, f := range menuFormats(silent) {
		if isAudioFormat(f) {
			t.Fatal("silent video should not offer audio extraction")
		}
	}
}

func TestFFmpegArgs(t *testing.T) {
	ogg := &Media{Path: "/x/song.ogg", Kind: KindAudio, AudioCodec: "vorbis", Duration: 10}
	args := strings.Join(ffmpegArgs(ogg, fmtM4A, "/out/song.m4a"), " ")
	if !strings.Contains(args, "aac") || !strings.Contains(args, "-progress pipe:1") {
		t.Fatalf("ogg->m4a args wrong: %s", args)
	}
	// audio -> mp4 without cover uses waveform visual
	args = strings.Join(ffmpegArgs(ogg, fmtMP4, "/out/song.mp4"), " ")
	if !strings.Contains(args, "showwaves") {
		t.Fatalf("audio->mp4 should use waveform: %s", args)
	}
	// with cover uses cover art
	withCover := &Media{Path: "/x/song.mp3", Kind: KindAudio, AudioCodec: "mp3", HasCover: true, CoverIndex: 1}
	args = strings.Join(ffmpegArgs(withCover, fmtMP4, "/out/song.mp4"), " ")
	if !strings.Contains(args, "loop=loop=-1") {
		t.Fatalf("audio+cover->mp4 should loop cover: %s", args)
	}
	// h264/aac mkv -> mp4 stream copy
	mkv := &Media{Path: "/x/clip.mkv", Kind: KindVideo, VideoCodec: "h264", AudioCodec: "aac"}
	args = strings.Join(ffmpegArgs(mkv, fmtMP4, "/out/clip.mp4"), " ")
	if !strings.Contains(args, "-c copy") {
		t.Fatalf("mkv(h264/aac)->mp4 should stream-copy: %s", args)
	}
}

func keyMsg(s string) tea.KeyPressMsg {
	if len(s) == 1 {
		return tea.KeyPressMsg{Code: rune(s[0]), Text: s}
	}
	switch s {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "backspace":
		return tea.KeyPressMsg{Code: tea.KeyBackspace}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	}
	return tea.KeyPressMsg{Text: s}
}

func TestModelNumberKeyStartsConvert(t *testing.T) {
	media := &Media{Path: "/x/song.ogg", Kind: KindAudio, AudioCodec: "vorbis", Duration: 5}
	m := newModel(true, t.TempDir(), true).withFile(media)
	// menu for ogg: 1=MP3 2=M4A ... type number, Enter confirms
	next, _ := m.Update(keyMsg("2"))
	nm := next.(model)
	if nm.screen != screenMenu || nm.typed != "2" || nm.cursor != 1 {
		t.Fatalf("typing 2 should arm selection, screen=%v typed=%q cursor=%d", nm.screen, nm.typed, nm.cursor)
	}
	next, cmd := nm.Update(keyMsg("enter"))
	nm = next.(model)
	if nm.screen != screenConverting {
		t.Fatalf("2+enter should start converting, screen=%v", nm.screen)
	}
	if nm.target.ID != "m4a" {
		t.Fatalf("2+enter should pick m4a, got %s", nm.target.ID)
	}
	if cmd == nil {
		t.Fatal("expected a conversion command")
	}
	if nm.cancel != nil {
		nm.cancel()
	}
	// two-digit entry: video menu item 11 = FLAC extract
	video := &Media{Path: "/x/clip.mp4", Kind: KindVideo, AudioCodec: "aac", VideoCodec: "h264", Duration: 5}
	vm := newModel(true, t.TempDir(), true).withFile(video)
	next, _ = vm.Update(keyMsg("1"))
	next, _ = next.(model).Update(keyMsg("1"))
	vm = next.(model)
	if vm.typed != "11" || vm.cursor != 10 {
		t.Fatalf("typing 11: typed=%q cursor=%d", vm.typed, vm.cursor)
	}
	next, _ = vm.Update(keyMsg("enter"))
	vm = next.(model)
	if vm.screen != screenConverting || vm.target.ID != "flac" {
		t.Fatalf("11+enter should convert to flac, screen=%v target=%s", vm.screen, vm.target.ID)
	}
	if vm.cancel != nil {
		vm.cancel()
	}
	// backspace edits, esc clears typed before quitting
	vm2 := newModel(true, t.TempDir(), true).withFile(video)
	next, _ = vm2.Update(keyMsg("1"))
	next, _ = next.(model).Update(keyMsg("backspace"))
	if next.(model).typed != "" {
		t.Fatalf("backspace should clear typed, got %q", next.(model).typed)
	}
	// arrows + enter still work
	next, _ = vm2.Update(keyMsg("down"))
	next, _ = next.(model).Update(keyMsg("enter"))
	if next.(model).screen != screenConverting {
		t.Fatal("down+enter should start converting")
	}
	if c := next.(model).cancel; c != nil {
		c()
	}
	// inline view must NOT use alt-screen
	if nm.View().AltScreen {
		t.Fatal("inline mode must not use alt-screen")
	}
	// full TUI view uses alt-screen
	full := newModel(false, t.TempDir(), true)
	if !full.View().AltScreen {
		t.Fatal("full TUI should use alt-screen")
	}
}

func TestParseArgs(t *testing.T) {
	opts, err := parseArgs([]string{"song.ogg", "--to", "mp3", "--no-clipboard"})
	if err != nil || opts.to != "mp3" || !opts.noClip || !strings.HasSuffix(opts.file, "song.ogg") {
		t.Fatalf("parseArgs = %+v, %v", opts, err)
	}
	opts, err = parseArgs([]string{"--out=/tmp/x", "clip.mp4"})
	if err != nil || opts.outDir != "/tmp/x" {
		t.Fatalf("parseArgs out = %+v, %v", opts, err)
	}
	if _, err := parseArgs([]string{"--bogus"}); err == nil {
		t.Fatal("unknown flag should error")
	}
}

func TestLayoutRendering(t *testing.T) {
	video := &Media{Path: "/x/clip.mp4", Kind: KindVideo, AudioCodec: "aac", VideoCodec: "h264", Duration: 65, Width: 1920, Height: 1080}
	for _, size := range [][2]int{{160, 45}, {100, 30}, {70, 24}} {
		m := newModel(false, t.TempDir(), true).withFile(video)
		next, _ := m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		frame := next.(model).View().Content
		for _, want := range []string{"Converter", "clip.mp4", "v1.0.1", "│", "VIDEO", "AUDIO EXTRACT", "FLAC", "anything to anything", "0%"} {
			if !strings.Contains(frame, want) {
				t.Fatalf("%dx%d frame missing %q:\n%s", size[0], size[1], want, frame)
			}
		}
		lines := strings.Split(frame, "\n")
		if len(lines) > size[1] {
			t.Fatalf("%dx%d frame has %d lines", size[0], size[1], len(lines))
		}
		for i, line := range lines {
			if w := lipgloss.Width(line); w > size[0] {
				t.Fatalf("%dx%d line %d width %d overflows: %q", size[0], size[1], i, w, line)
			}
		}
		// progress box is the last block (bottom), header the first
		if !strings.Contains(lines[1], "Converter") {
			t.Fatalf("%dx%d header not at top: %q", size[0], size[1], lines[1])
		}
		if !strings.Contains(lines[len(lines)-2], "0%") {
			t.Fatalf("%dx%d progress not at bottom: %q", size[0], size[1], lines[len(lines)-2])
		}
	}
	// dashed border is gone; tagline sits inside the container (above progress)
	full := newModel(false, t.TempDir(), true).withFile(video)
	fnext, _ := full.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	frame := fnext.(model).View().Content
	if strings.Contains(frame, "- - -") || strings.Contains(frame, "┆") {
		t.Fatalf("frame still has dashed border:\n%s", frame)
	}
	if strings.Index(frame, "anything to anything") > strings.LastIndex(frame, "0%") {
		t.Fatalf("tagline not inside container above progress:\n%s", frame)
	}
	// inline mode is minimal: no header boxes, container, or progress box
	m := newModel(true, t.TempDir(), true).withFile(video)
	next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	frame = next.(model).View().Content
	for _, want := range []string{"clip.mp4", "MKV", "FLAC", "type number + enter"} {
		if !strings.Contains(frame, want) {
			t.Fatalf("inline frame missing %q:\n%s", want, frame)
		}
	}
	for _, banned := range []string{"v1.0.1", "┌", "│", "- - -", "anything to anything"} {
		if strings.Contains(frame, banned) {
			t.Fatalf("inline frame should be minimal, found %q:\n%s", banned, frame)
		}
	}
	if next.(model).View().AltScreen {
		t.Fatal("inline must not use alt-screen")
	}
}
