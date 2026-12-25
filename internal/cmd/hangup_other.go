//go:build !js

package cmd

import "syscall"

// signalHangup is SIGHUP: a closed terminal, or a config reload for the
// server.
const signalHangup = syscall.SIGHUP

// signalPipe is SIGPIPE: a write to a pipe nobody reads.
const signalPipe = syscall.SIGPIPE
