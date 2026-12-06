package main

import (
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "chronova: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	if !term.IsTerminal(os.Stdin.Fd()) || !term.IsTerminal(os.Stdout.Fd()) {
		return errors.New("open Chronova in an interactive terminal")
	}

	if _, err := tea.NewProgram(startupModel{}).Run(); err != nil {
		return fmt.Errorf("run terminal interface: %w", err)
	}
	return nil
}

type startupModel struct{}

func (model startupModel) Init() tea.Cmd {
	return nil
}

func (model startupModel) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if key, ok := message.(tea.KeyPressMsg); ok {
		switch key.String() {
		case "q", "ctrl+c":
			return model, tea.Quit
		}
	}

	return model, nil
}

func (model startupModel) View() tea.View {
	return tea.NewView("Chronova\nPress q to quit.\n")
}
