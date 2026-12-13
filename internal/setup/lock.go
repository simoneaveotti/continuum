package setup

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
)

const (
	// storageLockTimeoutEnv overrides how long a command waits for another
	// Continuum operation on the same storage (Go duration, e.g. "30s";
	// "0" restores the fail-fast behaviour).
	storageLockTimeoutEnv     = "CONTINUUM_LOCK_TIMEOUT"
	defaultStorageLockTimeout = 10 * time.Second
	storageLockRetryDelay     = 50 * time.Millisecond
)

// AcquireStorageLock serializes short-lived CLI operations sharing one storage.
// When another operation holds the lock it waits, up to CONTINUUM_LOCK_TIMEOUT
// (default 10s), instead of failing at once. The lock stays exclusive: every
// command may write (even `ctx context` pulls from the remote and lets git
// refresh its index), so shared read locks would not be safe.
// The advisory lock is released automatically by the OS if the process exits.
func AcquireStorageLock() (func(), error) {
	timeout, err := storageLockTimeout()
	if err != nil {
		return nil, err
	}
	return acquireStorageLock(timeout, func() {
		fmt.Fprintln(os.Stderr, "Waiting for another Continuum operation on this storage to finish...")
	})
}

func storageLockTimeout() (time.Duration, error) {
	raw := os.Getenv(storageLockTimeoutEnv)
	if raw == "" {
		return defaultStorageLockTimeout, nil
	}
	if raw == "0" {
		return 0, nil
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("invalid %s %q: expected a non-negative duration such as 30s", storageLockTimeoutEnv, raw)
	}
	return d, nil
}

// acquireStorageLock takes the exclusive storage lock, waiting up to timeout.
// onWait, if not nil, is called once when the lock is busy and waiting starts.
func acquireStorageLock(timeout time.Duration, onWait func()) (func(), error) {
	lockDir := filepath.Join(ContinuumPath(), "local")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		return nil, fmt.Errorf("cannot prepare storage lock: %w", err)
	}
	lock := flock.New(filepath.Join(lockDir, "ctx.lock"))
	release := func() { _ = lock.Unlock() }

	locked, err := lock.TryLock()
	if err != nil {
		return nil, fmt.Errorf("cannot acquire storage lock: %w", err)
	}
	if locked {
		return release, nil
	}
	if timeout <= 0 {
		return nil, fmt.Errorf("another Continuum operation is already using this storage; try again shortly")
	}

	if onWait != nil {
		onWait()
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	locked, err = lock.TryLockContext(ctx, storageLockRetryDelay)
	if locked {
		return release, nil
	}
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return nil, fmt.Errorf("cannot acquire storage lock: %w", err)
	}
	return nil, fmt.Errorf("another Continuum operation is still using this storage after %s; try again shortly or raise %s", timeout, storageLockTimeoutEnv)
}
