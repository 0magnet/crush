//go:build js

package cmd

// detachStderr is a no-op: a page starts no child processes to print.
func detachStderr() (restore func(), err error) {
	return func() {}, nil
}
