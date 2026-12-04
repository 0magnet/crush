//go:build js

package cmd

import (
	"errors"
	"os/exec"
)

// startDetached refuses under js/wasm, where a page cannot start a
// process. Crush runs its app in-process there, as local mode does.
func startDetached(func() *exec.Cmd) (*exec.Cmd, error) {
	return nil, errors.New("a server process cannot be started in the browser")
}
