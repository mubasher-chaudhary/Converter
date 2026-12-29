package main

import (
	"context"
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const version = "1.0.1"

var (
	colCyan  = lipgloss.Color("#22d3ee")
	colGray  = lipgloss.Color("#6b7280")
	colDim   = lipgloss.Color("#9ca3af")
	colWhite = lipgloss.Color("#f3f4f6")

	styleTitle  = lipgloss.NewStyle().Bold(true).Foreground(colCyan)
	styleDim    = lipgloss.NewStyle().Foreground(colDim)
	styleAccent = lipgloss.NewStyle().Bold(true).Foreground(colCyan)
	styleOK     = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#4ade80"))
	styleErr    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#f87171"))
	styleSel    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#111827")).Background(colCyan)
	styleHead   = lipgloss.NewStyle().Bold(true).Foreground(colDim)
	styleText   = lipgloss.NewStyle().Foreground(colWhite)
)

type screen int

const (
	screenInput screen = iota
	screenMenu
	screenConverting
	screenDone
	screenError
)

type progressMsg Progress
type convertDoneMsg struct {
	output string
	clip   string
	err    error
}

type model struct {
	inline     bool // true: no alt-screen, exit after done (cnv <file>)
	outDir     string
	noClip     bool
	screen     screen
	input      textinput.Model
	media      *Media
	groups     []FormatGroup
	formats    []Format // flattened groups, numbering order
	cursor     int
	typed      string // digits typed for menu selection, Enter confirms
	target     Format
	output     string
	progress   Progress
	progCh     chan Progress
	cancel     context.CancelFunc
	clipResult string
	errMsg     string
	width      int
	height     int
}

func newModel(inline bool, outDir string, noClip bool) model {
	ti := textinput.New()
	ti.Prompt = "> "
	ti.Placeholder = "paste or drag & drop a file…"
	ti.SetWidth(48)
	ti.Focus()
	return model{
		inline: inline, outDir: outDir, noClip: noClip,
		screen: screenInput, input: ti,
		progress: Progress{Percent: -1},
		width:    100, height: 30,
	}
}

func (m model) withFile(media *Media) model {
	m.media = media
	m.groups = menuGroups(media)
	m.formats = menuFormats(media)
	m.cursor = 0
	m.typed = ""
	m.screen = screenMenu
	return m
}

func (m model) Init() tea.Cmd {
	if m.screen == screenInput {
		return textinput.Blink
	}
	return nil
}

func (m model) startConvert(f Format) (model, tea.Cmd) {
	m.target = f
	m.typed = ""
	m.output = outputPath(m.outDir, m.media.Path, f.Ext)
	m.screen = screenConverting
	m.progress = Progress{Percent: -1}
	m.progCh = make(chan Progress, 32)
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	media, out, ch, noClip := m.media, m.output, m.progCh, m.noClip
	run := func() tea.Msg {
		err := convert(ctx, media, f, out, func(p Progress) {
			select {
			case ch <- p:
			default:
			}
		})
		close(ch)
		msg := convertDoneMsg{output: out, err: err}
		if err == nil && !noClip {
			if note, cerr := copyToClipboard(out); cerr == nil {
				msg.clip = note
			} else {
				msg.clip = "Clipboard copy failed on this system — file is saved at the path above."
			}
		}
		return msg
	}
	wait := func() tea.Msg {
		p, ok := <-ch
		if !ok {
			return nil
		}
		return progressMsg(p)
	}
	return m, tea.Batch(run, wait)
}

func (m model) loadPath(raw string) (model, tea.Cmd) {
	path := cleanPath(raw)
	media, err := probe(path)
	if err != nil {
		m.errMsg = err.Error()
		m.screen = screenError
		return m, nil
	}
	return m.withFile(media), nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 {
			m.width = msg.Width
		}
		if msg.Height > 0 {
			m.height = msg.Height
		}
		m.input.SetWidth(max(10, m.mainWidth()-10))
		return m, nil
	case progressMsg:
		m.progress = Progress(msg)
		ch := m.progCh
		return m, func() tea.Msg {
			p, ok := <-ch
			if !ok {
				return nil
			}
			return progressMsg(p)
		}
	case convertDoneMsg:
		m.cancel = nil
		if msg.err != nil {
			if msg.err.Error() == "cancelled" {
				if m.inline {
					m.errMsg = "Cancelled."
					m.screen = screenError
					return m, tea.Quit
				}
				m.screen = screenMenu
				return m, nil
			}
			m.errMsg = msg.err.Error()
			m.screen = screenError
			if m.inline {
				return m, tea.Quit
			}
			return m, nil
		}
		m.output = msg.output
		m.clipResult = msg.clip
		m.progress = Progress{Percent: 1}
		m.screen = screenDone
		if m.inline {
			return m, tea.Quit
		}
		return m, nil
	case tea.PasteMsg:
		if m.screen == screenInput {
			path := cleanPath(msg.Content)
			if _, err := os.Stat(path); err == nil {
				return m.loadPath(path)
			}
			m.input.SetValue(strings.TrimSpace(msg.Content))
			m.input.CursorEnd()
		}
		return m, nil
	case tea.KeyPressMsg:
		return m.handleKey(msg)
	}
	if m.screen == screenInput {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m model) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if key == "ctrl+c" {
		if m.screen == screenConverting && m.cancel != nil {
			m.cancel()
			return m, nil
		}
		return m, tea.Quit
	}
	switch m.screen {
	case screenInput:
		switch key {
		case "enter":
			if strings.TrimSpace(m.input.Value()) != "" {
				return m.loadPath(m.input.Value())
			}
		case "esc":
			return m, tea.Quit
		default:
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
	case screenMenu:
		switch {
		case key == "q" && m.typed == "":
			return m, tea.Quit
		case key == "esc":
			if m.typed != "" {
				m.typed = ""
				return m, nil
			}
			if m.inline {
				return m, tea.Quit
			}
			m.screen = screenInput
			m.input.Reset()
			m.input.Focus()
			return m, textinput.Blink
		case key == "up" || key == "k":
			m.typed = ""
			if m.cursor > 0 {
				m.cursor--
			}
		case key == "down" || key == "j":
			m.typed = ""
			if m.cursor < len(m.formats)-1 {
				m.cursor++
			}
		case key == "backspace":
			if len(m.typed) > 0 {
				m.typed = m.typed[:len(m.typed)-1]
				m.syncCursorToTyped()
			}
		case key == "enter":
			if m.typed != "" {
				n, err := strconv.Atoi(m.typed)
				if err == nil && n >= 1 && n <= len(m.formats) {
					return m.startConvert(m.formats[n-1])
				}
				m.typed = ""
				return m, nil
			}
			if len(m.formats) > 0 {
				return m.startConvert(m.formats[m.cursor])
			}
		case len(key) == 1 && key[0] >= '0' && key[0] <= '9':
			if len(m.typed) < 2 {
				m.typed += key
				m.syncCursorToTyped()
			}
		}
	case screenConverting:
		if key == "esc" && m.cancel != nil {
			m.cancel()
		}
	case screenDone:
		switch key {
		case "q", "esc":
			return m, tea.Quit
		case "enter":
			m.screen = screenInput
			m.input.Reset()
			m.input.Focus()
			m.clipResult = ""
			m.progress = Progress{Percent: -1}
			return m, textinput.Blink
		case "o":
			openFolder(filepath.Dir(m.output))
		}
	case screenError:
		switch key {
		case "q", "esc":
			return m, tea.Quit
		case "enter":
			if m.inline {
				return m, tea.Quit
			}
			m.screen = screenInput
			m.input.Focus()
			return m, textinput.Blink
		}
	}
	return m, nil
}

func (m *model) syncCursorToTyped() {
	if n, err := strconv.Atoi(m.typed); err == nil && n >= 1 && n <= len(m.formats) {
		m.cursor = n - 1
	}
}

// ---------- layout ----------

func (m model) termWidth() int {
	if m.width <= 0 {
		return 100
	}
	return m.width
}

func (m model) mainWidth() int {
	w := m.termWidth()
	mw := w * 62 / 100
	if mw < 42 {
		mw = min(w-2, 42)
	}
	if mw > 104 {
		mw = 104
	}
	if mw > w {
		mw = w
	}
	return max(mw, 20)
}

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	r := []rune(s)
	for len(r) > 0 && lipgloss.Width(string(r))+1 > width {
		r = r[:len(r)-1]
	}
	return string(r) + "…"
}

func center(s string, width int) string {
	s = truncate(s, width)
	pad := width - lipgloss.Width(s)
	if pad <= 0 {
		return s
	}
	left := pad / 2
	return strings.Repeat(" ", left) + s + strings.Repeat(" ", pad-left)
}

// box renders a thin gray bordered box of exact total width, one text line.
func box(text string, width int, style lipgloss.Style) string {
	inner := max(1, width-4) // borders + 1 padding each side
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).BorderForeground(colGray).
		Width(width).Padding(0, 1).
		Render(center(style.Render(truncate(text, inner)), inner))
}

func (m model) header() string {
	w := m.termWidth()
	leftW := max(15, w*15/100)
	rightW := max(11, w*15/100)
	gap := max(2, w*8/100)
	centerW := w - leftW - rightW - 2*gap
	if centerW < 12 { // tiny terminal: shrink sides/gaps
		gap = 1
		leftW, rightW = 13, 9
		centerW = w - leftW - rightW - 2*gap
	}
	if centerW < 6 {
		centerW = 6
	}
	name := "Drop a file"
	if m.media != nil {
		name = filepath.Base(m.media.Path)
	}
	sp := strings.Repeat(" ", gap)
	return lipgloss.JoinHorizontal(lipgloss.Top,
		box("Converter", leftW, styleTitle), sp,
		box(name, centerW, styleText), sp,
		box("v"+version, rightW, styleText))
}

func (m model) progressFraction() float64 {
	switch m.screen {
	case screenDone:
		return 1
	case screenConverting:
		if m.progress.Percent < 0 {
			return 0
		}
		return min(1, m.progress.Percent)
	}
	return 0
}

func (m model) progressBox() string {
	w := m.termWidth()
	frac := m.progressFraction()
	suffix := fmt.Sprintf(" %d%%", int(frac*100+0.5))
	if m.screen == screenConverting {
		if m.progress.Percent < 0 {
			suffix = " working…"
		} else if m.progress.ETA > time.Second && frac < 1 {
			suffix += fmt.Sprintf(" · ~%s left", m.progress.ETA.Round(time.Second))
		}
	}
	inner := max(8, w-4)
	barW := max(4, inner-lipgloss.Width(suffix))
	filled := int(frac * float64(barW))
	bar := styleAccent.Render(strings.Repeat("█", filled)) +
		styleDim.Render(strings.Repeat("░", barW-filled)) + styleText.Render(suffix)
	return lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).BorderForeground(colGray).
		Width(w).Padding(0, 1).Render(bar)
}

// progressBar is the plain bar used by headless mode.
func progressBar(p float64, width int) string {
	if p < 0 {
		return strings.Repeat("░", width) + "  working…"
	}
	filled := int(p * float64(width))
	if filled > width {
		filled = width
	}
	return strings.Repeat("█", filled) + strings.Repeat("░", width-filled) +
		fmt.Sprintf("  %d%%", int(p*100))
}

func (m model) helpers() string {
	var h string
	switch m.screen {
	case screenInput:
		h = "ctrl+v paste · drag & drop · enter confirm · esc quit"
	case screenMenu:
		if m.typed != "" {
			h = fmt.Sprintf("number: %s_ · enter convert · backspace edit · esc clear", m.typed)
		} else {
			h = "↑↓/j k move · type number + enter · enter select · esc back · q quit"
		}
	case screenConverting:
		h = "esc cancel"
	case screenDone:
		if m.inline {
			h = "copied to clipboard — paste it anywhere"
		} else {
			h = "enter convert another · o open folder · q quit"
		}
	case screenError:
		if m.inline {
			h = ""
		} else {
			h = "enter back · q quit"
		}
	}
	return styleDim.Render(center(h, m.termWidth()))
}

func (m model) menuContent(inner int) string {
	var b strings.Builder
	b.WriteString(center(styleDim.Render(truncate(m.media.Summary(), inner)), inner) + "\n\n")
	// Group columns side by side.
	cols := make([]string, 0, len(m.groups))
	colW := inner
	if len(m.groups) > 1 {
		colW = (inner - 4) / len(m.groups)
	}
	idx := 0
	for _, g := range m.groups {
		var c strings.Builder
		c.WriteString(styleHead.Render(truncate(strings.ToUpper(g.Title), colW)) + "\n")
		for _, f := range g.Formats {
			line := fmt.Sprintf("  %2d  %s", idx+1, f.Label)
			if f.Note != "" {
				line += " · " + f.Note
			}
			line = truncate(line, colW)
			if idx == m.cursor {
				line = styleSel.Render("▸" + line[1:])
			} else {
				line = styleText.Render(line)
			}
			c.WriteString(line + "\n")
			idx++
		}
		cols = append(cols, lipgloss.NewStyle().Width(colW).Render(strings.TrimRight(c.String(), "\n")))
	}
	if len(cols) == 1 {
		// Center the single column block.
		block := cols[0]
		bw := lipgloss.Width(block)
		pad := max(0, (inner-bw)/2)
		for _, line := range strings.Split(block, "\n") {
			b.WriteString(strings.Repeat(" ", pad) + line + "\n")
		}
		return strings.TrimRight(b.String(), "\n")
	}
	joined := lipgloss.JoinHorizontal(lipgloss.Top, cols[0], "    ", cols[1])
	if len(cols) > 2 {
		parts := []string{}
		for i, c := range cols {
			if i > 0 {
				parts = append(parts, "    ")
			}
			parts = append(parts, c)
		}
		joined = lipgloss.JoinHorizontal(lipgloss.Top, parts...)
	}
	b.WriteString(joined)
	return b.String()
}

func (m model) mainContent(inner int) string {
	switch m.screen {
	case screenInput:
		return center(styleText.Render("Paste a file path or drag & drop a file here"), inner) +
			"\n\n" + center(m.input.View(), inner)
	case screenMenu:
		return m.menuContent(inner)
	case screenConverting:
		return center(styleAccent.Render("Converting"), inner) + "\n\n" +
			center(styleText.Render(truncate(filepath.Base(m.media.Path)+"  →  "+filepath.Base(m.output), inner)), inner)
	case screenDone:
		s := center(styleOK.Render("✓ Done"), inner) + "\n\n" +
			center(styleText.Render(truncate(m.output, inner)), inner)
		if m.clipResult != "" {
			s += "\n\n" + lipgloss.NewStyle().Width(inner).Align(lipgloss.Center).
				Render(styleDim.Render(m.clipResult))
		}
		return s
	case screenError:
		return center(styleErr.Render("✗ Error"), inner) + "\n\n" +
			lipgloss.NewStyle().Width(inner).Align(lipgloss.Center).
				Render(styleText.Render(m.errMsg))
	}
	return ""
}

const tagline = "video · audio · image — anything to anything"

// mainBox renders the main container (normal border, tagline pinned as
// the last line inside). height<=0 = fit content.
func (m model) mainBox(height int) string {
	mw := m.mainWidth()
	inner := max(10, mw-6) // borders + 2 padding each side
	st := lipgloss.NewStyle().
		Border(lipgloss.NormalBorder()).BorderForeground(colGray).
		Width(mw).Padding(1, 2)
	if height > 0 {
		st = st.Height(height)
	}
	tag := tagline
	if lipgloss.Width(tag) > inner { // narrow terminal: short form, no truncation
		tag = "anything to anything"
	}
	content := m.mainContent(inner) + "\n\n" +
		center(styleDim.Render(tag), inner)
	return st.Render(content)
}

func indentBlock(block string, width int) string {
	lines := strings.Split(block, "\n")
	bw := lipgloss.Width(block)
	pad := max(0, (width-bw)/2)
	prefix := strings.Repeat(" ", pad)
	for i := range lines {
		lines[i] = prefix + lines[i]
	}
	return strings.Join(lines, "\n")
}

// ---------- inline mode (minimal, no framing) ----------

func (m model) inlineMenu() string {
	var b strings.Builder
	b.WriteString(styleText.Render(truncate(m.media.Summary(), m.termWidth())) + "\n")
	// Grouped columns, joined manually so shorter groups keep alignment.
	type column struct {
		lines []string
		width int
	}
	cols := make([]column, 0, len(m.groups))
	idx, rows := 0, 0
	for _, g := range m.groups {
		col := column{}
		for _, f := range g.Formats {
			line := fmt.Sprintf("  %2d %s", idx+1, f.Label)
			if f.Note != "" {
				line += " · " + f.Note
			}
			if idx == m.cursor {
				line = styleSel.Render("▸" + line[1:])
			} else {
				line = styleText.Render(line)
			}
			col.lines = append(col.lines, line)
			col.width = max(col.width, lipgloss.Width(line))
			idx++
		}
		rows = max(rows, len(col.lines))
		cols = append(cols, col)
	}
	for r := 0; r < rows; r++ {
		var row strings.Builder
		for ci, col := range cols {
			if ci > 0 {
				row.WriteString("    ")
			}
			if r < len(col.lines) {
				row.WriteString(col.lines[r])
				row.WriteString(strings.Repeat(" ", col.width-lipgloss.Width(col.lines[r])))
			} else if ci < len(cols)-1 {
				row.WriteString(strings.Repeat(" ", col.width))
			}
		}
		b.WriteString(strings.TrimRight(row.String(), " ") + "\n")
	}
	if m.typed != "" {
		b.WriteString(styleDim.Render(fmt.Sprintf(
			"number: %s_ · enter convert · esc clear", m.typed)))
	} else {
		b.WriteString(styleDim.Render("type number + enter · ↑↓ select · q quit"))
	}
	return b.String()
}

func (m model) inlineView() string {
	switch m.screen {
	case screenMenu:
		return m.inlineMenu()
	case screenConverting:
		frac := m.progressFraction()
		if m.progress.Percent < 0 {
			frac = -1 // show "working…" until first progress report
		}
		line := styleText.Render(filepath.Base(m.media.Path)+" → "+
			filepath.Base(m.output)) + "  " +
			styleAccent.Render(progressBar(frac, 24))
		return line + "\n" + styleDim.Render("esc cancel")
	case screenDone:
		line := styleOK.Render("✓ Done") + "  " + styleText.Render(m.output)
		if m.clipResult != "" {
			line += "  " + styleDim.Render(m.clipResult)
		}
		return line
	case screenError:
		return styleErr.Render("✗ ") + styleText.Render(m.errMsg)
	default: // input (not normally reached inline)
		return styleText.Render("Paste a file path or drag & drop a file here") +
			"\n" + m.input.View()
	}
}

func (m model) View() tea.View {
	w := m.termWidth()
	var content string
	if m.inline {
		// Minimal: no framing, flows in scrollback, no alt-screen.
		content = m.inlineView()
	} else {
		h := max(m.height, 12)
		// header 3 + helpers 1 + progress 3; main takes the middle.
		avail := h - 7
		mainH := max(7, h*45/100)
		if mainH > avail-2 {
			mainH = max(5, avail-2)
		}
		main := indentBlock(m.mainBox(mainH), w)
		mid := main + "\n" + m.helpers()
		midH := lipgloss.Height(mid)
		remaining := avail - midH
		topGap := 0
		if remaining > 2 {
			topGap = remaining / 2
		}
		bottomGap := max(0, remaining-topGap)
		content = m.header() + "\n" +
			strings.Repeat("\n", topGap) + mid + "\n" +
			strings.Repeat("\n", bottomGap) + m.progressBox()
	}
	v := tea.NewView(content)
	if !m.inline {
		v.AltScreen = true
		v.BackgroundColor = color.RGBA{R: 0x11, G: 0x11, B: 0x11, A: 0xff}
		v.WindowTitle = "Converter"
	}
	return v
}
