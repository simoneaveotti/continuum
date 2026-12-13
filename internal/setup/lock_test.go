package setup

import (
	"bufio"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestAcquireStorageLockRejectsConcurrentHolder(t *testing.T) {
	withTempContinuum(t)
	t.Setenv(storageLockTimeoutEnv, "0")
	release, err := AcquireStorageLock()
	if err != nil {
		t.Fatalf("AcquireStorageLock() error: %v", err)
	}
	defer release()

	if _, err := AcquireStorageLock(); err == nil {
		t.Fatal("second AcquireStorageLock() unexpectedly succeeded")
	}
}

// A second operation waits for the first to finish instead of failing, and
// never runs while the first still holds the lock.
func TestAcquireStorageLockWaitsForHolderToRelease(t *testing.T) {
	withTempContinuum(t)
	release, err := acquireStorageLock(time.Second, nil)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}

	released := make(chan time.Time, 1)
	go func() {
		time.Sleep(150 * time.Millisecond)
		released <- time.Now()
		release()
	}()

	waited := false
	release2, err := acquireStorageLock(2*time.Second, func() { waited = true })
	acquiredAt := time.Now()
	if err != nil {
		t.Fatalf("second acquire should wait and succeed: %v", err)
	}
	defer release2()

	if !waited {
		t.Error("expected the wait callback to fire while the lock was held")
	}
	if releasedAt := <-released; acquiredAt.Before(releasedAt) {
		t.Fatalf("second holder acquired at %v, before first released at %v", acquiredAt, releasedAt)
	}
}

func TestAcquireStorageLockTimesOutWithClearError(t *testing.T) {
	withTempContinuum(t)
	release, err := acquireStorageLock(time.Second, nil)
	if err != nil {
		t.Fatalf("first acquire: %v", err)
	}
	defer release()

	start := time.Now()
	_, err = acquireStorageLock(200*time.Millisecond, nil)
	elapsed := time.Since(start)
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if elapsed < 200*time.Millisecond {
		t.Errorf("gave up after %v, before the 200ms timeout", elapsed)
	}
	for _, want := range []string{"another Continuum operation", "200ms", storageLockTimeoutEnv} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not mention %q", err, want)
		}
	}
}

func TestAcquireStorageLockNoWaitWhenFree(t *testing.T) {
	withTempContinuum(t)
	waited := false
	release, err := acquireStorageLock(time.Second, func() { waited = true })
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	release()
	if waited {
		t.Error("wait callback fired although the lock was free")
	}
}

func TestStorageLockTimeoutFromEnv(t *testing.T) {
	tests := []struct {
		value   string
		want    time.Duration
		wantErr bool
	}{
		{"", defaultStorageLockTimeout, false},
		{"0", 0, false},
		{"2s", 2 * time.Second, false},
		{"500ms", 500 * time.Millisecond, false},
		{"soon", 0, true},
		{"-1s", 0, true},
	}
	for _, tt := range tests {
		t.Setenv(storageLockTimeoutEnv, tt.value)
		got, err := storageLockTimeout()
		if tt.wantErr {
			if err == nil {
				t.Errorf("%q: expected error", tt.value)
			}
			continue
		}
		if err != nil || got != tt.want {
			t.Errorf("%q: got (%v, %v), want %v", tt.value, got, err, tt.want)
		}
	}
}

// The lock must not outlive a process that dies abnormally while holding it.
func TestStorageLockReleasedWhenHolderIsKilled(t *testing.T) {
	base := withTempContinuum(t)

	cmd := exec.Command(os.Args[0], "-test.run=^TestStorageLockHelperProcess$")
	cmd.Env = append(os.Environ(), "CONTINUUM_LOCK_HELPER=1", "CONTINUUM_PATH="+base)
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe: %v", err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })

	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || strings.TrimSpace(line) != "locked" {
		t.Fatalf("helper did not report holding the lock: %q, %v", line, err)
	}

	if _, err := acquireStorageLock(0, nil); err == nil {
		t.Fatal("lock should be held by the helper process")
	}

	if err := cmd.Process.Kill(); err != nil {
		t.Fatalf("kill helper: %v", err)
	}
	_ = cmd.Wait()

	release, err := acquireStorageLock(2*time.Second, nil)
	if err != nil {
		t.Fatalf("lock not recovered after holder was killed: %v", err)
	}
	release()
}

func TestStorageLockHelperProcess(t *testing.T) {
	if os.Getenv("CONTINUUM_LOCK_HELPER") != "1" {
		t.Skip("helper process for TestStorageLockReleasedWhenHolderIsKilled")
	}
	if _, err := acquireStorageLock(0, nil); err != nil {
		t.Fatalf("helper acquire: %v", err)
	}
	os.Stdout.WriteString("locked\n")
	time.Sleep(time.Minute)
}
