package terminal

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/charmbracelet/x/ansi"
)

func (m *model) organizationOptionLines() []string {
	lines := m.addGap(append(m.pageTitle("Organize media"), m.folderLine(m.report.Root)))
	option := func(label string, enabled bool) string {
		if enabled {
			return "[x] " + label
		}
		return "[ ] " + label
	}
	labels := [...]string{
		option("Remove exact duplicates", m.operation.options.RemoveDuplicates),
		option("Move media to the selected folder", m.operation.options.Consolidate),
		"Apply changes",
	}
	for index, label := range labels {
		lines = append(lines, m.option(label, index == m.operation.cursor))
	}
	lines = m.addGap(lines)
	lines = append(lines, "Notes", "Files are numbered in capture order.")
	return append(lines, m.controlFooter("[↑/↓] Move", "[Enter] Select", "[Esc] Back")...)
}

func (m *model) confirmationLines() []string {
	lines := m.addGap(append(m.pageTitle("Confirm duplicate removal"), m.folderLine(m.report.Root)))
	lines = append(lines, "Warning", "Extra exact copies will be deleted.", "This deletion is permanent.", "")
	lines = append(lines, m.option("Yes", m.operation.confirmRemoval)+"    "+m.option("No", !m.operation.confirmRemoval))
	return append(lines, m.controlFooter("[←/→] Choose", "[Enter] Confirm", "[Esc] Back")...)
}

func (m *model) progressLine() string {
	done, total := m.operation.done, m.operation.total
	percent := 0
	if total > 0 {
		done = min(done, total)
		percent = 100 * done / total
	}
	label := fmt.Sprintf(" %3d%%   %d/%d", percent, done, total)
	width := max(1, min(30, m.width-2-len(label)))
	filled := width * percent / 100
	return "[" + strings.Repeat("█", filled) + strings.Repeat("░", width-filled) + "]" + label
}

func (m *model) operationSummaryLines() []string {
	const row = "%-22s  %5s"
	result := m.operation.result
	lines := m.addGap(append(m.pageTitle("Organization summary"), m.folderLine(m.report.Root)))
	lines = append(lines, m.tableHeader(fmt.Sprintf(row, "Operation", "Count"))...)
	lines = append(lines,
		fmt.Sprintf(row, "Files renamed", fmt.Sprint(result.Renamed)),
		fmt.Sprintf(row, "Files moved", fmt.Sprint(result.Moved)),
		fmt.Sprintf(row, "Duplicates removed", fmt.Sprint(result.DuplicatesRemoved)),
		fmt.Sprintf(row, "Empty folders removed", fmt.Sprint(result.FoldersRemoved)),
	)
	if m.operation.notice != "" {
		lines = append(m.addGap(lines), literal(m.operation.notice))
	}
	if len(result.Failures) == 0 {
		return append(lines, m.controlFooter("[Esc] Back")...)
	}
	lines = append(m.addGap(lines), fmt.Sprintf("Items to review (%d)", len(result.Failures)))
	footer := m.controlFooter("[↑/↓] Move", "[Enter] Details", "[Esc] Back")
	window := max(1, m.height-2-len(lines)-len(footer))
	end := min(len(result.Failures), max(window, m.operation.failureCursor+1))
	for index := max(0, end-window); index < end; index++ {
		item := result.Failures[index]
		label := displayPath(item.OriginalPath, m.width-14)
		if item.Restored {
			label += " (restored)"
		}
		lines = append(lines, m.option(label, index == m.operation.failureCursor))
	}
	return append(lines, footer...)
}

const recoveryColumns = "%-13s  %s"

func (m *model) recoveryHeader() []string {
	lines := m.addGap(append(m.pageTitle("Item details"), m.folderLine(m.report.Root)))
	return append(lines, m.tableHeader(fmt.Sprintf(recoveryColumns, "Field", "Value"))...)
}

func (m *model) recoveryBody() []string {
	item := m.operation.result.Failures[m.operation.failureCursor]
	var lines []string
	for _, row := range [...]struct{ label, value string }{
		{"Original path", item.OriginalPath},
		{"Current path", item.CurrentPath},
		{"Reason", formatReason(item.Reason)},
	} {
		prefix := fmt.Sprintf(recoveryColumns, row.label, "")
		width := ansi.StringWidth(prefix)
		wrapped := strings.Split(ansi.Hardwrap(literal(row.value), max(1, m.width-width), true), "\n")
		lines = append(lines, prefix+wrapped[0])
		for _, continuation := range wrapped[1:] {
			lines = append(lines, strings.Repeat(" ", width)+continuation)
		}
	}
	if m.operation.notice != "" {
		message := m.operation.notice
		if !m.operation.restoring {
			message = "Restore result: " + message
		}
		notice := ansi.Hardwrap(literal(message), max(1, m.width), true)
		lines = append(m.addGap(lines), strings.Split(notice, "\n")...)
	}
	return lines
}

func (m *model) recoveryLines() []string {
	body := m.recoveryBody()
	height := m.recoveryHeight()
	offset := min(m.operation.detailOffset, max(0, len(body)-height))
	lines := append(m.recoveryHeader(), body[offset:min(len(body), offset+height)]...)
	return append(lines, m.recoveryFooter()...)
}

func (m *model) recoveryFooter() []string {
	controls := []string{"[↑/↓] Scroll", "[Esc] Back"}
	if m.operation.result.Failures[m.operation.failureCursor].CanRestore() {
		controls = append([]string{"[Enter] Restore file"}, controls...)
	}
	return m.controlFooter(controls...)
}

func (m *model) recoveryHeight() int {
	return max(1, m.height-2-len(m.recoveryHeader())-len(m.recoveryFooter()))
}

func formatReason(text string) string {
	text = strings.TrimRight(strings.TrimSpace(text), ".")
	if text == "" {
		return ""
	}
	first, width := utf8.DecodeRuneInString(text)
	return string(unicode.ToUpper(first)) + text[width:]
}
