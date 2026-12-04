//go:build !js

package lsp

import "syscall"

// openNonblock opens without blocking, in case a FIFO took a file's place.
const openNonblock = syscall.O_NONBLOCK
