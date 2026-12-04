//go:build js

package lsp

// openNonblock is 0 under js/wasm, whose file system has no FIFOs.
const openNonblock = 0
