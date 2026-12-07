package terminal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/charmbracelet/x/ansi"
	"github.com/crisbraatz/chronova/internal/mediaformat"
)

const (
	summaryColumns = "%-12s  %5s  %10s"
	formatColumns  = "%-5s  %-9s  %5s  %10s"
	folderColumns  = "%-12s  %s"
)

func (m *model) resultLines() []string {
	lines := m.resultHeader()
	end := min(m.reportLength(), m.scroll+m.reportHeight())
	for index := m.scroll; index < end; index++ {
		lines = append(lines, m.reportRow(index))
	}

	var position string
	if end < m.reportLength() || m.scroll > 0 {
		position = fmt.Sprintf("Rows %d–%d of %d", m.scroll+1, end, m.reportLength())
	}
	return append(lines, m.resultFooter(position)...)
}

func (m *model) resultHeader() []string {
	tabs := make([]string, len(tabLabels))
	for index, label := range tabLabels {
		tabs[index] = label
		if resultTab(index) == m.tab {
			tabs[index] = m.highlight("[" + label + "]")
		}
	}
	lines := m.addGap([]string{m.heading("Analysis results"), m.folderLine(m.report.Root)})
	lines = append(lines, strings.Join(tabs, "  "))
	if m.report.IssueCount > 0 {
		lines = append(lines, fmt.Sprintf("Incomplete analysis (%d read issues)", m.report.IssueCount))
	}
	lines = m.addGap(lines)

	var columns string
	switch m.tab {
	case summaryTab:
		columns = fmt.Sprintf(summaryColumns, "Category", "Count", "Duplicates")
	case formatsTab:
		columns = fmt.Sprintf(formatColumns, "Type", "Format", "Files", "Duplicates")
	case foldersTab:
		columns = fmt.Sprintf(folderColumns, "Levels below", "Subfolder")
	}
	return append(lines, m.heading(columns), strings.Repeat("─", ansi.StringWidth(columns)))
}

func (m *model) resultFooter(position string) []string {
	const controls = "Tab Switch    ↑/↓ Scroll    Esc Back"
	if m.height < 18 {
		return []string{"Read-only · Dup. = extra copies", controls}
	}
	return []string{
		position,
		m.heading("Notes"),
		"Read-only analysis. Files stay in place.",
		"Duplicates are extra identical copies.",
		controls,
	}
}

func (m *model) reportHeight() int {
	return max(1, m.height-2-len(m.resultHeader())-len(m.resultFooter("")))
}

func (m *model) reportLength() int {
	switch m.tab {
	case formatsTab:
		return max(1, len(m.report.Formats))
	case foldersTab:
		return max(1, len(m.folderLines))
	default:
		return 3
	}
}

func (m *model) setScroll(offset int) {
	m.scroll = min(max(0, offset), max(0, m.reportLength()-m.reportHeight()))
}

func (m *model) reportRow(index int) string {
	switch m.tab {
	case formatsTab:
		if len(m.report.Formats) == 0 {
			return "No supported formats found."
		}
		format := m.report.Formats[index]
		kind := "Photo"
		if format.Format.Kind == mediaformat.Video {
			kind = "Video"
		}
		return fmt.Sprintf(formatColumns, kind, format.Format.Name, strconv.Itoa(format.Counts.Total), strconv.Itoa(format.Counts.Duplicates))
	case foldersTab:
		if len(m.folderLines) == 0 {
			return "No subfolders with media."
		}
		return m.folderLines[index]
	default:
		switch index {
		case 0:
			return fmt.Sprintf(summaryColumns, "Photos", strconv.Itoa(m.report.Photos.Total), strconv.Itoa(m.report.Photos.Duplicates))
		case 1:
			return fmt.Sprintf(summaryColumns, "Videos", strconv.Itoa(m.report.Videos.Total), strconv.Itoa(m.report.Videos.Duplicates))
		default:
			return fmt.Sprintf(summaryColumns, "Subfolders", strconv.Itoa(len(m.report.Folders)), "—")
		}
	}
}

func (m *model) resizeFolderRows() {
	m.folderLines = m.folderLines[:0]
	for _, folder := range m.report.Folders {
		prefix := fmt.Sprintf(folderColumns, strconv.Itoa(folder.Depth), "")
		width := ansi.StringWidth(prefix)
		pathLines := strings.Split(ansi.Hardwrap(literal(folder.Path), max(1, m.width-width), true), "\n")
		m.folderLines = append(m.folderLines, prefix+pathLines[0])
		for _, line := range pathLines[1:] {
			m.folderLines = append(m.folderLines, strings.Repeat(" ", width)+line)
		}
	}
}
