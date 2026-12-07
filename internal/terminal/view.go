package terminal

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *model) View() tea.View {
	lines := []string{m.banner(" ▂▅▇  Chronova "), ""}
	switch m.screen {
	case selectFolder:
		lines = append(lines, m.selectLines()...)
	case browseFolder:
		lines = append(lines, m.browseLines()...)
	case inputPath:
		lines = append(lines, m.pathLines()...)
	case scanning:
		lines = append(lines, m.heading("Analyzing folder"), m.folderLine(m.selected), "", "Checking media and duplicates…", "", "Esc Cancel")
	case results:
		lines = append(lines, m.resultLines()...)
	}

	if m.width > 0 {
		for index := range lines {
			lines[index] = ansi.Truncate(lines[index], m.width, "…")
		}
	}
	if m.height > 0 && len(lines) > m.height {
		lines = lines[:m.height]
	}

	view := tea.NewView(strings.Join(lines, "\n"))
	view.AltScreen = true
	view.WindowTitle = "Chronova"
	return view
}

func (m *model) selectLines() []string {
	path := "No folder selected"
	choose := "Choose folder"
	if m.selected != "" {
		path = displayPath(m.selected, m.width)
		choose = "Change folder"
	}
	description := "Organize your photos and videos by capture time."
	lines := strings.Split(ansi.Wordwrap(description, max(1, m.width), ""), "\n")
	lines = m.addGap(lines)
	lines = append(lines, m.heading("Selected folder"), path, "")
	for index, action := range [...]string{choose, "Analyze selected folder", "Quit"} {
		lines = append(lines, m.option(action, index == m.cursor))
	}
	lines = m.addGap(lines)
	return m.withControls(lines, "↑/↓ Move    Enter Select    Q Quit")
}

func (m *model) addGap(lines []string) []string {
	if m.height >= 16 {
		lines = append(lines, "")
	}
	return lines
}

func (m *model) withControls(lines []string, controls string) []string {
	if m.notice != "" {
		lines = append(lines, m.notice)
	}
	return append(lines, controls)
}

func (m *model) browseHeader() []string {
	lines := m.addGap([]string{m.heading("Choose folder")})
	return append(lines, m.heading("Current folder"), displayPath(m.browsePath, m.width), "")
}

func (m *model) browseHeight() int {
	footer := m.withControls(m.addGap(nil), "")
	return max(1, m.height-2-len(m.browseHeader())-len(footer))
}

func (m *model) browseLines() []string {
	lines := m.browseHeader()
	if m.folderBusy {
		return append(lines, "Opening folder…", "", "Esc Back")
	}

	start := max(0, m.cursor-m.browseHeight()+1)
	end := min(len(m.directories)+firstDirectory, start+m.browseHeight())
	for index := start; index < end; index++ {
		var label string
		switch index {
		case pastePathAction:
			label = "Enter or paste a path"
		case chooseCurrentAction:
			label = "Choose this folder"
		case parentFolderAction:
			label = "Parent folder"
		default:
			label = displayPath(m.directories[index-firstDirectory], m.width-3) + "/"
		}
		lines = append(lines, m.option(label, index == m.cursor))
	}
	return m.withControls(m.addGap(lines), "↑/↓ Move    Enter Select    Esc Back")
}

func (m *model) pathLines() []string {
	text := "Type or paste the folder path."
	if m.folderBusy {
		text = "Checking folder…"
	}
	before := literal(string(m.pathInput[:m.pathPosition]))
	after := literal(string(m.pathInput[m.pathPosition:]))
	available := max(2, m.width-2)
	if width := ansi.StringWidth(before); width >= available {
		before = ansi.TruncateLeft(before, width-available+2, "…")
	}
	lines := m.addGap([]string{m.heading("Enter folder path")})
	lines = append(lines, text, "> "+before+"│"+after)
	return m.withControls(m.addGap(lines), "Enter Choose    Esc Back")
}

func (m *model) folderLine(path string) string {
	const label = "Folder: "
	return label + displayPath(path, m.width-len(label))
}

func (m *model) heading(text string) string {
	return m.color(text, "\x1b[1m")
}

func (m *model) option(label string, active bool) string {
	if active {
		return m.highlight("› " + label)
	}
	return "  " + label
}

func (m *model) highlight(text string) string {
	return m.color(text, "\x1b[38;2;20;39;45;48;2;130;223;190m")
}

func (m *model) banner(text string) string {
	return m.color(text, "\x1b[1;38;2;130;223;190;48;2;20;39;45m")
}

func (m *model) color(text, style string) string {
	if m.noColor {
		return text
	}
	return style + text + "\x1b[0m"
}

func displayPath(path string, width int) string {
	text := literal(path)
	if width < 1 {
		return ""
	}
	if size := ansi.StringWidth(text); size > width {
		return ansi.TruncateLeft(text, size-width+1, "…")
	}
	return text
}

func literal(value string) string {
	return strings.Map(func(character rune) rune {
		if unicode.IsControl(character) || unicode.Is(unicode.Cf, character) {
			return '�'
		}
		return character
	}, value)
}
