package terminal

import (
	"context"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/crisbraatz/chronova/internal/organize"
)

type operationState struct {
	options        organize.Options
	cursor         int
	confirmRemoval bool
	done           int
	total          int
	result         organize.Result
	failureCursor  int
	detailOffset   int
	notice         string
	restoring      bool
}

type operationUpdate struct {
	done, total int
	updates     <-chan operationUpdate
	result      organize.Result
	err         error
	finished    bool
}

type restoreFinished struct {
	index int
	path  string
	err   error
}

const (
	dedupOption = iota
	consolidationOption
	applyOption
	organizationOptionCount
)

const restoredNotice = "Restored to the original path"
const renamedRestoreNotice = "Restored with a new name because the original name was occupied"

func (m *model) optionsKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.screen = results
	case "up", "shift+tab":
		m.operation.cursor = (m.operation.cursor + organizationOptionCount - 1) % organizationOptionCount
	case "down", "tab":
		m.operation.cursor = (m.operation.cursor + 1) % organizationOptionCount
	case "enter", "space":
		switch m.operation.cursor {
		case dedupOption:
			m.operation.options.RemoveDuplicates = !m.operation.options.RemoveDuplicates
		case consolidationOption:
			m.operation.options.Consolidate = !m.operation.options.Consolidate
		case applyOption:
			if key == "space" {
				return nil
			}
			if m.operation.options.RemoveDuplicates {
				m.screen = confirmDuplicateRemoval
				m.operation.confirmRemoval = false
				return nil
			}
			return m.startOrganization()
		}
	}
	return nil
}

func (m *model) confirmationKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.screen = organizationOptions
	case "left":
		m.operation.confirmRemoval = true
	case "right":
		m.operation.confirmRemoval = false
	case "enter":
		if m.operation.confirmRemoval {
			return m.startOrganization()
		}
		m.screen = organizationOptions
	}
	return nil
}

func (m *model) startOrganization() tea.Cmd {
	directory, options := m.report.Root, m.operation.options
	options.ExpectedRoot = m.report.RootInfo
	m.operation.done, m.operation.total = 0, m.report.Photos.Total+m.report.Videos.Total
	m.operation.notice = ""
	m.screen = organizing

	updates := make(chan operationUpdate, 1)
	go func() {
		result, err := organize.Run(context.Background(), directory, options, func(done, total int) {
			select {
			case updates <- operationUpdate{done: done, total: total, updates: updates}:
			default:
				// A fast worker need not queue every intermediate frame.
			}
		})
		updates <- operationUpdate{result: result, err: err, finished: true}
		close(updates)
	}()
	return awaitOperation(updates)
}

func awaitOperation(updates <-chan operationUpdate) tea.Cmd {
	return func() tea.Msg {
		update, available := <-updates
		if !available {
			return nil
		}
		return update
	}
}

func (m *model) receiveOperation(update operationUpdate) tea.Cmd {
	if m.screen != organizing {
		return nil
	}
	if !update.finished {
		m.operation.done, m.operation.total = update.done, update.total
		return awaitOperation(update.updates)
	}
	m.operation.result = update.result
	if update.err != nil {
		m.operation.notice = strings.TrimSpace(update.err.Error())
	}
	m.screen = organizationSummary
	return nil
}

func (m *model) operationSummaryKey(key string) {
	count := len(m.operation.result.Failures)
	switch key {
	case "esc":
		m.screen, m.cursor = selectFolder, analyzeFolderAction
	case "up":
		m.operation.failureCursor = max(0, m.operation.failureCursor-1)
	case "down":
		m.operation.failureCursor = min(max(0, count-1), m.operation.failureCursor+1)
	case "enter":
		if count > 0 {
			m.operation.notice = ""
			m.operation.detailOffset = 0
			m.screen = recoveryDetails
		}
	}
}

func (m *model) recoveryKey(key string) tea.Cmd {
	switch key {
	case "esc":
		m.operation.notice = ""
		m.screen = organizationSummary
	case "enter":
		index := m.operation.failureCursor
		item := m.operation.result.Failures[index]
		if item.CanRestore() {
			m.operation.notice = "Restoring…"
			m.operation.restoring = true
			directory := m.report.Root
			return func() tea.Msg {
				path, err := organize.Restore(directory, item)
				return restoreFinished{index: index, path: path, err: err}
			}
		}
	case "up":
		m.operation.detailOffset = max(0, m.operation.detailOffset-1)
	case "down":
		last := max(0, len(m.recoveryBody())-m.recoveryHeight())
		m.operation.detailOffset = min(last, m.operation.detailOffset+1)
	}
	return nil
}

func (m *model) receiveRestore(event restoreFinished) {
	if m.screen != recoveryDetails || !m.operation.restoring || event.index != m.operation.failureCursor {
		return
	}
	m.operation.restoring = false
	item := &m.operation.result.Failures[event.index]
	item.CurrentPath = event.path
	if event.err != nil {
		m.operation.notice = event.err.Error()
		return
	}
	item.Restored = true
	item.Reason = restoredNotice
	if item.CurrentPath != item.OriginalPath {
		item.Reason = renamedRestoreNotice
	}
	m.operation.notice = ""
}
