package terminal

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
)

const (
	pastePathAction = iota
	chooseCurrentAction
	parentFolderAction
	firstDirectory
)

type foldersLoaded struct {
	id          uint64
	path        string
	directories []string
	err         error
}

type pathChecked struct {
	id   uint64
	path string
	err  error
}

func (m *model) loadFolders(path string) tea.Cmd {
	m.requestID++
	m.folderBusy = true
	id := m.requestID
	return func() tea.Msg {
		absolute, err := filepath.Abs(path)
		if err != nil {
			return foldersLoaded{id: id, err: err}
		}
		entries, err := os.ReadDir(absolute)
		if err != nil {
			return foldersLoaded{id: id, err: err}
		}

		var directories []string
		for _, entry := range entries {
			if entry.IsDir() && entry.Type()&os.ModeSymlink == 0 {
				directories = append(directories, entry.Name())
			}
		}
		return foldersLoaded{id: id, path: absolute, directories: directories}
	}
}

func (m *model) receiveFolders(event foldersLoaded) {
	if m.screen != browseFolder || event.id != m.requestID {
		return
	}
	m.folderBusy = false
	if event.err != nil {
		m.notice = "Could not open this directory."
		return
	}
	m.browsePath, m.directories, m.cursor, m.notice = event.path, event.directories, pastePathAction, ""
}

func (m *model) browseKey(key string) tea.Cmd {
	if key == "esc" {
		m.screen, m.cursor, m.notice, m.folderBusy = selectFolder, chooseFolderAction, "", false
		return nil
	}
	if m.folderBusy {
		return nil
	}
	switch key {
	case "up", "shift+tab":
		m.cursor = max(0, m.cursor-1)
	case "down", "tab":
		m.cursor = min(len(m.directories)+firstDirectory-1, m.cursor+1)
	case "pgup":
		m.cursor = max(0, m.cursor-m.browseHeight())
	case "pgdown":
		m.cursor = min(len(m.directories)+firstDirectory-1, m.cursor+m.browseHeight())
	case "enter":
		switch m.cursor {
		case pastePathAction:
			m.screen, m.notice = inputPath, ""
			m.pathInput, m.pathPosition = nil, 0
		case chooseCurrentAction:
			m.selectPath(m.browsePath)
		case parentFolderAction:
			if parent := filepath.Dir(m.browsePath); parent != m.browsePath {
				return m.loadFolders(parent)
			}
			m.notice = "Already at the top of this volume."
		default:
			return m.loadFolders(filepath.Join(m.browsePath, m.directories[m.cursor-firstDirectory]))
		}
	}
	return nil
}

func (m *model) selectPath(path string) {
	m.selected, m.screen, m.notice = path, selectFolder, ""
	m.cursor = analyzeFolderAction
}

func (m *model) pathKey(key tea.KeyPressMsg) tea.Cmd {
	if key.String() == "esc" {
		m.screen, m.cursor, m.notice, m.folderBusy = browseFolder, pastePathAction, "", false
		return nil
	}
	if m.folderBusy {
		return nil
	}
	switch key.String() {
	case "left":
		m.pathPosition = max(0, m.pathPosition-1)
	case "right":
		m.pathPosition = min(len(m.pathInput), m.pathPosition+1)
	case "home", "ctrl+a":
		m.pathPosition = 0
	case "end", "ctrl+e":
		m.pathPosition = len(m.pathInput)
	case "backspace":
		if m.pathPosition > 0 {
			m.pathPosition--
			m.pathInput = slices.Delete(m.pathInput, m.pathPosition, m.pathPosition+1)
		}
	case "delete":
		if m.pathPosition < len(m.pathInput) {
			m.pathInput = slices.Delete(m.pathInput, m.pathPosition, m.pathPosition+1)
		}
	case "ctrl+u":
		m.pathInput, m.pathPosition = nil, 0
	case "enter":
		return m.checkPath()
	default:
		m.insertPath(key.Key().Text)
	}
	return nil
}

func (m *model) insertPath(text string) {
	if text == "" {
		return
	}
	if strings.ContainsFunc(text, unicode.IsControl) {
		m.notice = "Enter a single folder path."
		return
	}
	path := []rune(text)
	m.pathInput = slices.Insert(m.pathInput, m.pathPosition, path...)
	m.pathPosition += len(path)
	m.notice = ""
}

func (m *model) checkPath() tea.Cmd {
	if len(m.pathInput) == 0 {
		m.notice = "Enter a folder path."
		return nil
	}
	m.requestID++
	m.folderBusy = true
	id, path := m.requestID, string(m.pathInput)
	return func() tea.Msg {
		absolute, err := absolutePath(path)
		return pathChecked{id: id, path: absolute, err: err}
	}
}

func absolutePath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") || (os.PathSeparator == '\\' && strings.HasPrefix(path, "~\\")) {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			path = home
		} else {
			path = filepath.Join(home, path[2:])
		}
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(absolute)
	if err != nil {
		return "", err
	}
	if !info.IsDir() {
		return "", &os.PathError{Op: "select folder", Path: absolute, Err: os.ErrInvalid}
	}
	return absolute, nil
}

func (m *model) receivePath(event pathChecked) {
	if m.screen != inputPath || event.id != m.requestID {
		return
	}
	m.folderBusy = false
	if event.err != nil {
		m.notice = "This folder is unavailable. Check the path and try again."
		return
	}
	m.selectPath(event.path)
}
