//go:build !js

package db

// journalMode lets readers work alongside a writer.
const journalMode = "WAL"
