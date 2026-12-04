//go:build js

package cmd

import "syscall"

// signalHangup stands in for SIGHUP, which js/wasm does not define and
// never delivers.
const signalHangup = syscall.Signal(1)
