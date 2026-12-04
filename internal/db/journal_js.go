//go:build js

package db

// journalMode is DELETE under js/wasm: WAL needs shared memory and file
// locks that a page does not have.
const journalMode = "DELETE"
