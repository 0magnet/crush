//go:build !js

package cmd

import "syscall"

// signalHangup is SIGHUP: a closed terminal, or a config reload for the
// server.
const signalHangup = syscall.SIGHUP
