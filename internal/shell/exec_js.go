//go:build js

package shell

import (
	"context"
	"fmt"
	"os/exec"
	"syscall/js"
	"time"

	"github.com/0magnet/bottle/proc"
	"mvdan.cc/sh/v3/interp"
)

// processGroupExecHandler runs an external command as a child wasm process
// through bottle's proc layer (github.com/0magnet/bottle), which is how a
// page starts a program: the child shares the page's filesystem and
// loopback, as a process shares a host's. A page without proc can start
// nothing, and every external command exits 127 there. Builtins and the
// Go coreutils never reach this handler.
func processGroupExecHandler(killTimeout time.Duration) interp.ExecHandlerFunc {
	return func(ctx context.Context, args []string) error {
		hc := interp.HandlerCtx(ctx)
		if !js.Global().Get("proc").Truthy() {
			fmt.Fprintf(hc.Stderr, "%s: external commands cannot run in this browser page\n", args[0])
			return interp.ExitStatus(127)
		}
		path, err := interp.LookPathDir(hc.Dir, hc.Env, args[0])
		if err != nil {
			fmt.Fprintln(hc.Stderr, err)
			return interp.ExitStatus(127)
		}
		c := &proc.Cmd{
			Path:   path,
			Args:   args,
			Env:    execEnvList(hc.Env),
			Dir:    hc.Dir,
			Stdin:  hc.Stdin,
			Stdout: hc.Stdout,
			Stderr: hc.Stderr,
		}
		p, err := c.Start()
		if err != nil {
			fmt.Fprintf(hc.Stderr, "%s: %v\n", args[0], err)
			return interp.ExitStatus(126)
		}
		// On cancel, ask the child to stop as Ctrl+C would, then stop it
		// outright once killTimeout has passed.
		stop := context.AfterFunc(ctx, func() {
			if killTimeout <= 0 || !p.Kill(false) {
				p.Kill(true)
				return
			}
			time.AfterFunc(killTimeout, func() { p.Kill(true) })
		})
		code, err := p.Wait()
		stop()
		if err != nil {
			fmt.Fprintf(hc.Stderr, "%s: %v\n", args[0], err)
			return interp.ExitStatus(126)
		}
		if code != 0 {
			return interp.ExitStatus(uint8(code)) //nolint:gosec // an exit status is 0-255
		}
		return nil
	}
}

// runProcessGroup runs cmd through os/exec, which starts nothing under
// js/wasm, so its callers see the error they get when git is missing.
func runProcessGroup(_ context.Context, cmd *exec.Cmd, _ time.Duration) error {
	return cmd.Run() //nolint:wrapcheck
}
