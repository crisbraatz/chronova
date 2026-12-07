package terminal

import (
	"context"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/crisbraatz/chronova/internal/collection"
)

type screen uint8

const (
	selectFolder screen = iota
	browseFolder
	inputPath
	scanning
	results
	organizationOptions
	confirmDuplicateRemoval
	organizing
	organizationSummary
	recoveryDetails
)

type resultTab uint8

const (
	summaryTab resultTab = iota
	formatsTab
	foldersTab
)

var tabLabels = [...]string{"Summary", "Formats", "Folders"}

const (
	chooseFolderAction = iota
	analyzeFolderAction
	quitAction
	mainActionCount
)

// UpdateReady tells the interface that the next launch will run the staged release.
type UpdateReady struct{}

type model struct {
	screen       screen
	selected     string
	cursor       int
	notice       string
	width        int
	height       int
	noColor      bool
	browsePath   string
	directories  []string
	folderBusy   bool
	pathInput    []rune
	pathPosition int
	requestID    uint64
	cancel       context.CancelFunc
	report       collection.Report
	folderLines  []string
	tab          resultTab
	scroll       int
	operation    operationState
	updateReady  bool
}

// New creates an interactive collection analysis session.
func New() tea.Model {
	folder, err := os.Getwd()
	if err != nil {
		folder, _ = os.UserHomeDir()
	}
	_, noColor := os.LookupEnv("NO_COLOR")
	return &model{selected: folder, width: 80, height: 24, noColor: noColor}
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	var command tea.Cmd
	switch event := message.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = event.Width, event.Height
		if m.screen == results {
			m.resizeFolderRows()
		}
		m.setScroll(m.scroll)
	case tea.KeyPressMsg:
		command = m.handleKey(event)
	case tea.PasteMsg:
		if m.screen == inputPath && !m.folderBusy {
			m.insertPath(event.Content)
		}
	case foldersLoaded:
		m.receiveFolders(event)
	case pathChecked:
		m.receivePath(event)
	case scanFinished:
		m.receiveScan(event)
	case operationUpdate:
		command = m.receiveOperation(event)
	case UpdateReady:
		m.updateReady = true
	case restoreFinished:
		m.receiveRestore(event)
	}
	return m, command
}

func (m *model) handleKey(key tea.KeyPressMsg) tea.Cmd {
	if m.screen == organizing || m.operation.restoring {
		return nil
	}
	editing := m.screen == inputPath
	if key.String() == "ctrl+c" || (!editing && key.String() == "q") {
		m.cancelAnalysis()
		return tea.Quit
	}

	switch m.screen {
	case selectFolder:
		return m.selectKey(key.String())
	case browseFolder:
		return m.browseKey(key.String())
	case inputPath:
		return m.pathKey(key)
	case scanning:
		if key.String() == "esc" {
			m.cancelAnalysis()
			m.screen, m.notice = selectFolder, "Analysis canceled."
		}
	case results:
		m.reportKey(key.String())
	case organizationOptions:
		return m.optionsKey(key.String())
	case confirmDuplicateRemoval:
		return m.confirmationKey(key.String())
	case organizationSummary:
		m.operationSummaryKey(key.String())
	case recoveryDetails:
		return m.recoveryKey(key.String())
	}
	return nil
}

func (m *model) selectKey(key string) tea.Cmd {
	switch key {
	case "up", "shift+tab":
		m.cursor = (m.cursor + mainActionCount - 1) % mainActionCount
	case "down", "tab":
		m.cursor = (m.cursor + 1) % mainActionCount
	case "enter":
		m.notice = ""
		switch m.cursor {
		case chooseFolderAction:
			path := m.selected
			if path == "" {
				path = "."
			}
			m.screen, m.cursor, m.browsePath = browseFolder, pastePathAction, path
			m.directories = nil
			return m.loadFolders(path)
		case analyzeFolderAction:
			if m.selected == "" {
				m.notice = "Choose a folder before starting the analysis."
				return nil
			}
			return m.startAnalysis()
		case quitAction:
			return tea.Quit
		}
	}
	return nil
}

type scanFinished struct {
	id     uint64
	report collection.Report
	err    error
}

func (m *model) startAnalysis() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.requestID++
	id, path := m.requestID, m.selected
	m.screen = scanning
	return func() tea.Msg {
		report, err := collection.Scan(ctx, path)
		return scanFinished{id: id, report: report, err: err}
	}
}

func (m *model) receiveScan(event scanFinished) {
	if m.screen != scanning || event.id != m.requestID {
		return
	}
	m.cancelAnalysis()
	if event.err != nil {
		m.screen, m.notice = selectFolder, "Could not analyze the folder. Check that it is available and readable."
		return
	}
	m.report = event.report
	m.resizeFolderRows()
	m.screen, m.tab, m.scroll = results, summaryTab, 0
}

func (m *model) cancelAnalysis() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

func (m *model) reportKey(key string) {
	switch key {
	case "enter", "o":
		if m.hasMedia() {
			m.operation = operationState{}
			m.screen = organizationOptions
		}
	case "left", "shift+tab":
		m.tab = resultTab((int(m.tab) + len(tabLabels) - 1) % len(tabLabels))
		m.scroll = 0
	case "right", "tab":
		m.tab = resultTab((int(m.tab) + 1) % len(tabLabels))
		m.scroll = 0
	case "up":
		m.setScroll(m.scroll - 1)
	case "down":
		m.setScroll(m.scroll + 1)
	case "pgup":
		m.setScroll(m.scroll - m.reportHeight())
	case "pgdown":
		m.setScroll(m.scroll + m.reportHeight())
	case "home":
		m.scroll = 0
	case "end":
		m.setScroll(m.reportLength())
	case "esc":
		m.screen, m.cursor, m.notice = selectFolder, analyzeFolderAction, ""
	}
}
