//go:build !js

package shell

import (
	"context"
	"os/exec"

	"github.com/charmbracelet/x/xpty"
)

// newInteractivePty allocates a PTY of the given size for an
// [InteractiveSession].
func newInteractivePty(cols, rows int) (interactivePty, error) {
	return xpty.NewPty(cols, rows) //nolint:wrapcheck
}

// waitInteractiveProcess reaps a child started on a PTY.
func waitInteractiveProcess(ctx context.Context, cmd *exec.Cmd) error {
	return xpty.WaitProcess(ctx, cmd) //nolint:wrapcheck
}
