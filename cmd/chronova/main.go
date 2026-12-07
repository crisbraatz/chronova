package main

import (
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/crisbraatz/chronova/internal/terminal"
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

	if _, err := tea.NewProgram(terminal.New()).Run(); err != nil {
		return fmt.Errorf("run terminal interface: %w", err)
	}
	return nil
}
