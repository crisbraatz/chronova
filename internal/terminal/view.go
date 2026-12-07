package terminal

import (
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

func (m *model) View() tea.View {
	lines := []string{m.banner(" ▂▅▇  Chronova "), ""}
	if m.updateReady {
		lines[1] = "Update ready. Close and reopen Chronova."
	}
	switch m.screen {
	case selectFolder:
		lines = append(lines, m.selectLines()...)
	case browseFolder:
		lines = append(lines, m.browseLines()...)
	case inputPath:
		lines = append(lines, m.pathLines()...)
	case scanning:
		page := append(m.pageTitle("Analyzing folder"), m.folderLine(m.selected), "", "Checking media and duplicates…", "", "[Esc] Cancel")
		lines = append(lines, page...)
	case results:
		lines = append(lines, m.resultLines()...)
	case organizationOptions:
		lines = append(lines, m.organizationOptionLines()...)
	case confirmDuplicateRemoval:
		lines = append(lines, m.confirmationLines()...)
	case organizing:
		lines = append(lines, append(m.pageTitle("Organizing media"), m.progressLine())...)
	case organizationSummary:
		lines = append(lines, m.operationSummaryLines()...)
	case recoveryDetails:
		lines = append(lines, m.recoveryLines()...)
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
	path := "None"
	choose := "Choose folder"
	if m.selected != "" {
		path = m.selected
		choose = "Change folder"
	}
	description := "Organize your photos and videos by capture time."
	lines := strings.Split(ansi.Wordwrap(description, max(1, m.width), ""), "\n")
	for index, line := range lines {
		lines[index] = m.heading(line)
	}
	lines = m.addGap(lines)
	lines = append(lines, m.labeledPath("Selected folder", path), "")
	for index, action := range [...]string{choose, "Analyze selected folder", "Quit"} {
		lines = append(lines, m.option(action, index == m.cursor))
	}
	return m.withControls(lines, "[↑/↓] Move", "[Enter] Select", "[Q] Quit")
}

func (m *model) addGap(lines []string) []string {
	if m.height >= 16 {
		lines = append(lines, "")
	}
	return lines
}

func (m *model) withControls(lines []string, controls ...string) []string {
	if m.notice != "" {
		lines = append(lines, "", m.notice)
	}
	return append(lines, m.controlFooter(controls...)...)
}

func (m *model) controlFooter(controls ...string) []string {
	return append([]string{""}, m.controlLines(controls...)...)
}

func (m *model) controlLines(controls ...string) []string {
	const gap = "   "
	var lines []string
	var line string
	for _, control := range controls {
		if line == "" {
			line = control
		} else if ansi.StringWidth(line+gap+control) <= m.width {
			line += gap + control
		} else {
			lines = append(lines, line)
			line = control
		}
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines
}

var browseControls = [...]string{"[↑/↓] Move", "[Enter] Select", "[Esc] Back"}

func (m *model) browseHeader() []string {
	lines := m.pageTitle("Choose folder")
	return append(lines, m.labeledPath("Current folder", m.browsePath), "")
}

func (m *model) browseHeight() int {
	footer := m.withControls(nil, browseControls[:]...)
	return max(1, m.height-2-len(m.browseHeader())-len(footer))
}

func (m *model) browseLines() []string {
	lines := m.browseHeader()
	if m.folderBusy {
		return append(lines, "Opening folder…", "", "[Esc] Back")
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
	return m.withControls(lines, browseControls[:]...)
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
	lines := m.pageTitle("Enter folder path")
	lines = append(lines, text, "> "+before+"│"+after)
	return m.withControls(lines, "[Enter] Choose", "[Esc] Back")
}

func (m *model) folderLine(path string) string {
	return m.labeledPath("Folder", path)
}

func (m *model) labeledPath(label, path string) string {
	prefix := label + ": "
	return prefix + displayPath(path, m.width-ansi.StringWidth(prefix))
}

func (m *model) heading(text string) string {
	return m.color(text, "\x1b[1m")
}

func (m *model) pageTitle(title string) []string {
	return []string{m.heading(title), ""}
}

func (m *model) tableHeader(columns string) []string {
	return []string{columns, strings.Repeat("─", ansi.StringWidth(columns))}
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
	return m.color(text, "\x1b[38;2;130;223;190;48;2;20;39;45m")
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
