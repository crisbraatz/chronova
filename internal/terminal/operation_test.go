package terminal

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/crisbraatz/chronova/internal/collection"
	"github.com/crisbraatz/chronova/internal/organize"
)

func TestOrganizationOptionsAndDuplicateConfirmation(t *testing.T) {
	m := &model{screen: results, report: collection.Report{Root: t.TempDir(), Photos: collection.Counts{Total: 2}}, width: 80, height: 24, noColor: true}
	report := m.View().Content
	if strings.Index(report, "[Enter] Organize media") <= strings.Index(report, "Duplicates are extra identical copies.") {
		t.Fatal("analysis must expose the organization action in the footer")
	}
	press(m, tea.KeyEnter)
	if content := m.View().Content; !strings.Contains(content, "[ ] Remove exact duplicates") ||
		!strings.Contains(content, "[ ] Move media to the selected folder") {
		t.Fatalf("options must start unchecked: %s", content)
	}
	press(m, tea.KeyEnter)
	press(m, tea.KeyDown)
	press(m, tea.KeyEnter)
	press(m, tea.KeyDown)
	if command := press(m, tea.KeyEnter); command != nil || m.screen != confirmDuplicateRemoval {
		t.Fatal("opting into removal must stop at the confirmation")
	}
	if !strings.Contains(m.View().Content, "This deletion is permanent.") {
		t.Fatal("the deletion warning is missing")
	}
	if !strings.Contains(m.View().Content, "› No") {
		t.Fatal("No must be selected by default")
	}
	press(m, tea.KeyLeft)
	if !strings.Contains(m.View().Content, "› Yes") {
		t.Fatal("left arrow must select Yes")
	}
	press(m, tea.KeyRight)
	if command := press(m, tea.KeyEnter); command != nil || m.screen != organizationOptions {
		t.Fatal("confirming No must return to options without applying")
	}
	if m.screen != organizationOptions || !m.operation.options.RemoveDuplicates || !m.operation.options.Consolidate {
		t.Fatal("leaving confirmation lost the selected options")
	}
}

func TestProgressViewAndPerItemDetails(t *testing.T) {
	m := &model{screen: organizing, report: collection.Report{Root: t.TempDir()}, width: 40, height: 20, noColor: true}
	m.receiveOperation(operationUpdate{done: 7, total: 10})
	progress := m.View().Content
	if !strings.Contains(progress, "Chronova") || !strings.Contains(progress, "Organizing media\n\n[") ||
		!strings.Contains(progress, "70%") || !strings.HasSuffix(progress, "7/10") ||
		strings.Contains(progress, m.report.Root) {
		t.Fatalf("progress should contain the brand, spaced title, bar, percent, and count: %q", progress)
	}
	result := organize.Result{Renamed: 7, Moved: 3, Failures: []organize.Failure{{
		OriginalPath: "album/pier.png", CurrentPath: "album/pier.png", Reason: "destination is occupied.",
	}}}
	m.receiveOperation(operationUpdate{result: result, finished: true})
	summary := m.View().Content
	for _, label := range []string{"Organization summary", "Operation", "Count", "Files renamed", "Files moved", "Items to review (1)", "[Enter] Details"} {
		if !strings.Contains(summary, label) {
			t.Fatalf("missing %q in result: %s", label, summary)
		}
	}
	press(m, tea.KeyEnter)
	details := m.View().Content
	for _, label := range []string{"Field", "Value", "Original path", "Current path", "Destination is occupied", "\n\n[↑/↓] Scroll", "[Esc] Back"} {
		if !strings.Contains(details, label) {
			t.Fatalf("missing %q in details: %s", label, details)
		}
	}
	if strings.Contains(details, "Restore file") || strings.Contains(details, "Destination is occupied.") {
		t.Fatal("an unmoved item must not offer restoration, and its reason must omit a final period")
	}
	m.operation.restoring = true
	m.receiveRestore(restoreFinished{index: 0, path: "album/pier.png", err: errors.New("Permission denied.")})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 20})
	if !strings.Contains(m.View().Content, "Restore result: Permission denied.") {
		t.Fatal("the restore error must be identified as a restore result")
	}

	m.operation.restoring = true
	m.receiveRestore(restoreFinished{index: 0, path: "album/pier-restored.png"})
	details = m.View().Content
	for _, label := range []string{"album/pier-restored.png", renamedRestoreNotice} {
		if !strings.Contains(details, label) {
			t.Fatalf("missing %q after restoration: %s", label, details)
		}
	}
	if strings.Contains(details, "Restore result:") || strings.Contains(details, "Restore file") {
		t.Fatalf("showed the restore notice or action after success: %s", details)
	}
	press(m, tea.KeyEscape)
	if !strings.Contains(m.View().Content, "(restored)") {
		t.Fatal("the summary must mark restored items")
	}
}
