package main

import (
	"context"
	"errors"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/crisbraatz/chronova/internal/terminal"
	"github.com/crisbraatz/chronova/internal/update"
)

// Set from the release tag by scripts/package.sh. Source builds do not self-update.
var version = "dev"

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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	program := tea.NewProgram(terminal.New())
	go func() {
		if ready, _ := update.Check(ctx, version); ready {
			program.Send(terminal.UpdateReady{})
		}
	}()

	if _, err := program.Run(); err != nil {
		return fmt.Errorf("run terminal interface: %w", err)
	}
	return nil
}
