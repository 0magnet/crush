//go:build js

package event

import "errors"

// machineProtectedID has no machine to read under js/wasm, so the caller
// falls back to its other identifiers.
func machineProtectedID(string) (string, error) {
	return "", errors.New("no machine id in a browser")
}
