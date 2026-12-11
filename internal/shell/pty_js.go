//go:build js

package shell

import (
	"context"
	"errors"
	"os"
	"os/exec"
)

// errNoInteractivePty is returned under js/wasm, where no PTY can be
// allocated: commands run through the page's proc layer instead.
var errNoInteractivePty = errors.New("no pty under js/wasm")

func newInteractivePty(int, int) (interactivePty, error) {
	return nil, errNoInteractivePty
}

func waitInteractiveProcess(_ context.Context, cmd *exec.Cmd) error {
	return cmd.Wait() //nolint:wrapcheck
}

func configureInteractiveProcess(*exec.Cmd, interactivePty) error { return nil }

func killInteractiveProcess(cmd *exec.Cmd) error {
	if cmd == nil || cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill() //nolint:wrapcheck
}

func signaledExitCode(error) (int, bool) { return 0, false }

func platformInteractiveShell(command string) (string, []string) {
	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		shellPath = "sh"
	}
	if command == "" {
		return shellPath, []string{"-i"}
	}
	return shellPath, []string{"-c", command}
}
