//go:build js

package shell

import (
	"context"
	"fmt"
	"time"

	"mvdan.cc/sh/v3/interp"
)

// processGroupExecHandler answers every external command with exit 127
// under js/wasm, where a page cannot start a process. Builtins and the
// Go coreutils still run, since they never reach this handler.
func processGroupExecHandler(_ time.Duration) interp.ExecHandlerFunc {
	return func(ctx context.Context, args []string) error {
		hc := interp.HandlerCtx(ctx)
		fmt.Fprintf(hc.Stderr, "%s: external commands cannot run in the browser\n", args[0])
		return interp.ExitStatus(127)
	}
}
