//go:build !js

package cmd

import (
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
)

// tuiTerminal is the terminal the TUI draws on. Here it is the process's own
// stdin and stdout, which Bubble Tea opens itself, so there is nothing to
// add.
type tuiTerminal struct{}

// tuiTerminalOpen reports whether there is a terminal for the TUI.
func tuiTerminalOpen() (*tuiTerminal, bool) {
	return &tuiTerminal{}, hasTerminal(term.IsTerminal, os.Stdin.Fd(), os.Stdout.Fd())
}

func (*tuiTerminal) programOptions() []tea.ProgramOption { return nil }

func (*tuiTerminal) programAttach(*tea.Program) {}

func (*tuiTerminal) close() {}
