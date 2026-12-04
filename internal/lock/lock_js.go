//go:build js

package lock

import (
	"context"
	"os"
	"time"
)

// retrySleep is the interval between non-blocking lock retries in the
// blocking File path.
const retrySleep = 100 * time.Millisecond

// lockFile is a no-op under js/wasm: one page is one process, with no
// other process to exclude.
func lockFile(_ context.Context, _ *os.File) (func(), error) {
	return func() {}, nil
}

// tryLockFile is a no-op under js/wasm, see lockFile.
func tryLockFile(_ *os.File) (func(), error) {
	return func() {}, nil
}
