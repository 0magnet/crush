//go:build js

package cmd

import (
	tea "charm.land/bubbletea/v2"
	"github.com/0magnet/bottle/proc"
	"github.com/charmbracelet/colorprofile"
)

// tuiProcTerminal is the terminal bottle's proc gave this process, read
// while main's goroutine still runs package initialization, as proc.Term
// asks.
var tuiProcTerminal, tuiProcTerminalFound = proc.Term()

// tuiTerminal is the terminal the TUI draws on: under js/wasm, the one
// bottle's proc layer gives a program it spawned with a TTY, as websh does
// for a program run from its prompt.
type tuiTerminal struct {
	t *proc.Terminal
}

// tuiTerminalOpen reports whether there is a terminal for the TUI, and puts
// it in raw mode so every key reaches Bubble Tea as typed.
func tuiTerminalOpen() (*tuiTerminal, bool) {
	if !tuiProcTerminalFound {
		return nil, false
	}
	tuiProcTerminal.SetRaw(true)
	return &tuiTerminal{t: tuiProcTerminal}, true
}

// programOptions reads keys from and draws on the proc terminal at its
// size. xterm draws true colour, which Bubble Tea cannot detect here.
func (tt *tuiTerminal) programOptions() []tea.ProgramOption {
	cols, rows := tt.t.Size()
	return []tea.ProgramOption{
		tea.WithInput(tt.t),
		tea.WithOutput(tt.t),
		tea.WithWindowSize(cols, rows),
		tea.WithColorProfile(colorprofile.TrueColor),
	}
}

// programAttach sends p the terminal's new size each time it changes, as
// SIGWINCH does on Unix.
func (tt *tuiTerminal) programAttach(p *tea.Program) {
	tt.t.OnResize(func(cols, rows int) {
		p.Send(tea.WindowSizeMsg{Width: cols, Height: rows})
	})
}

// close gives the terminal back in cooked mode.
func (tt *tuiTerminal) close() {
	tt.t.SetRaw(false)
}
