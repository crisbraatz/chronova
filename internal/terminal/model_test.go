package terminal

import (
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/crisbraatz/chronova/internal/collection"
)

func press(m *model, code rune) tea.Cmd {
	_, command := m.Update(tea.KeyPressMsg{Code: code})
	return command
}

func TestPasteThenAnalyze(t *testing.T) {
	folder := t.TempDir()
	file, err := os.Create(filepath.Join(folder, "photo"))
	if err != nil {
		t.Fatal(err)
	}
	writeErr := png.Encode(file, image.NewGray(image.Rect(0, 0, 1, 1)))
	closeErr := file.Close()
	if writeErr != nil || closeErr != nil {
		t.Fatalf("write photo: %v; close: %v", writeErr, closeErr)
	}

	m := &model{screen: selectFolder, selected: folder, width: 80, height: 24, noColor: true}
	home := m.View().Content
	if !strings.Contains(home, "Organize your photos and videos by capture time.") || strings.Contains(home, "Enter or paste a path") {
		t.Fatalf("unexpected main menu: %s", home)
	}
	m.Update(press(m, tea.KeyEnter)())
	chooser := m.View().Content
	if !strings.Contains(chooser, "Choose folder") || !strings.Contains(chooser, "Current folder") ||
		strings.Index(chooser, "Enter or paste a path") < 0 ||
		strings.Index(chooser, "Enter or paste a path") >= strings.Index(chooser, "Choose this folder") {
		t.Fatalf("paste belongs at the top of the chooser: %s", chooser)
	}
	press(m, tea.KeyEnter)
	press(m, tea.KeyEscape)
	if m.screen != browseFolder {
		t.Fatal("leaving the path editor should return to the chooser")
	}
	press(m, tea.KeyEnter)
	m.Update(tea.PasteMsg{Content: folder})
	check := press(m, tea.KeyEnter)
	if check == nil {
		t.Fatal("confirming pasted path returned no validation command")
	}
	_, next := m.Update(check())
	if m.selected != folder || m.screen != selectFolder || next != nil {
		t.Fatalf("select without scan: screen %v, folder %q, command %v", m.screen, m.selected, next != nil)
	}
	if !strings.Contains(m.View().Content, "› Analyze selected folder") {
		t.Fatal("the distinct Analyze action is missing or not focused")
	}

	scan := press(m, tea.KeyEnter)
	if scan == nil || m.screen != scanning {
		t.Fatal("Analyze did not start an asynchronous scan")
	}
	m.Update(scan())
	summary := m.View().Content
	if m.screen != results || m.report.Photos.Total != 1 ||
		!strings.Contains(summary, "Analysis results") || !strings.Contains(summary, "Folder: ") ||
		!strings.Contains(summary, filepath.Base(folder)) ||
		!strings.Contains(summary, "Category") || !strings.Contains(summary, "Duplicates") ||
		strings.Index(summary, "Read-only analysis.") <= strings.Index(summary, "Subfolders") {
		t.Fatalf("unexpected report: %s", summary)
	}
	press(m, tea.KeyTab)
	if formats := m.View().Content; m.tab != formatsTab || !strings.Contains(formats, "PNG") ||
		!strings.Contains(formats, "Type") || !strings.Contains(formats, "Files") {
		t.Fatal("Formats tab does not show the detected PNG")
	}
	press(m, tea.KeyTab)
	if folders := m.View().Content; m.tab != foldersTab || !strings.Contains(folders, "No subfolders with media.") ||
		!strings.Contains(folders, "Levels below") || !strings.Contains(folders, "Subfolder") {
		t.Fatal("Folders tab does not explain the empty state")
	}
}

func TestBrowseSelectAndCancel(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "Photos")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	m := &model{selected: root, width: 80, height: 24}
	m.Update(press(m, tea.KeyEnter)())
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	press(m, tea.KeyDown)
	m.Update(press(m, tea.KeyEnter)())
	press(m, tea.KeyDown)
	if command := press(m, tea.KeyEnter); m.screen != selectFolder || m.selected != child || command != nil {
		t.Fatalf("unexpected selection: %s", m.selected)
	}

	scan := press(m, tea.KeyEnter)
	press(m, tea.KeyEscape)
	event := scan().(scanFinished)
	if event.err != context.Canceled {
		t.Fatalf("cancelled scan returned %v", event.err)
	}
	m.Update(event)
	if m.screen != selectFolder || m.notice != "Analysis canceled." || m.selected != child {
		t.Fatalf("cancellation lost the selection: %s", m.View().Content)
	}
}

func TestEmptySummaryKeepsOnlyTheHeaderAndEmptyState(t *testing.T) {
	m := &model{screen: results, width: 80, height: 24, noColor: true}
	content := m.View().Content
	if !strings.Contains(content, "Category") || !strings.Contains(content, "No supported media found.") ||
		strings.Contains(content, "Photos") || strings.Contains(content, "Organize media") {
		t.Fatalf("unexpected empty summary: %s", content)
	}
}

func TestReportFitsAndKeepsPartialResultsVisible(t *testing.T) {
	m := &model{
		screen: results, width: 36, height: 12, tab: foldersTab, noColor: true,
		report: collection.Report{
			Root:       "/some/file/path\x1b[31m",
			IssueCount: 1,
			Folders: []collection.Folder{
				{Path: "A/with a rather long folder name/Photography", Depth: 1},
				{Path: "A/Another photo session"},
				{Path: "B"},
				{Path: "C"},
				{Path: "D"},
				{Path: "E"},
			},
		},
	}
	m.resizeFolderRows()
	joined := strings.ReplaceAll(strings.Join(m.folderLines, ""), " ", "")
	if !strings.Contains(joined, "A/witharatherlongfoldername/Photography") {
		t.Fatal("the full long path should remain visible across wrapped rows")
	}
	press(m, tea.KeyEnd)
	content := m.View().Content
	if !strings.Contains(content, "Incomplete analysis") || !strings.Contains(content, "0             E") {
		t.Fatalf("bad report layout: %s", content)
	}
	if strings.Contains(content, "\x1b") {
		t.Fatal("folder path rendered an ANSI control character")
	}
	lines := strings.Split(content, "\n")
	if len(lines) > m.height {
		t.Fatalf("rendered %d lines in %d rows", len(lines), m.height)
	}
	for _, line := range lines {
		if ansi.StringWidth(line) > m.width {
			t.Fatalf("line overflow: %q", line)
		}
	}
}

func TestUpdateNoticeAppearsDirectlyBelowLogo(t *testing.T) {
	m := &model{screen: selectFolder, width: 80, height: 24, noColor: true}
	m.Update(UpdateReady{})
	lines := strings.Split(m.View().Content, "\n")
	if len(lines) < 3 || !strings.Contains(lines[0], "Chronova") || lines[1] != "Update ready. Close and reopen Chronova." {
		t.Fatalf("update notice must appear directly below the logo: %q", lines)
	}
}
