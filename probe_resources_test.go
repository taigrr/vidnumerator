//go:build linux

package vidnumerator

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"
)

func TestQueryFdPreservesCallerDescriptor(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "probe-*")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = file.Close() })

	var capability cap
	if err := capability.QueryFd(int(file.Fd())); !errors.Is(err, unix.ENOTTY) {
		t.Fatalf("QueryFd(regular file) = %v, want ENOTTY", err)
	}
	// QueryFd borrows its descriptor; only IsVideoCapture owns and closes one.
	if _, err := file.WriteString("still open"); err != nil {
		t.Fatalf("QueryFd closed caller-owned descriptor: %v", err)
	}
}

func TestIsVideoCaptureClosesDescriptorAfterIoctlError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "video0")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	// Inspect only descriptors referring to this test's unique file, avoiding
	// interference from unrelated descriptors opened by the runtime or tests.
	if _, err := os.ReadDir("/proc/self/fd"); err != nil {
		t.Skipf("descriptor inspection unavailable: %v", err)
	}
	for attempt := 0; attempt < 32; attempt++ {
		capture, err := IsVideoCapture(path)
		if capture || !errors.Is(err, unix.ENOTTY) {
			t.Fatalf("attempt %d: IsVideoCapture() = (%v, %v), want (false, ENOTTY)", attempt, capture, err)
		}
	}
	entries, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		target, err := os.Readlink(filepath.Join("/proc/self/fd", entry.Name()))
		if errors.Is(err, os.ErrNotExist) {
			continue // The descriptor used by ReadDir itself has already closed.
		}
		if err != nil {
			t.Fatal(err)
		}
		if target == path {
			t.Errorf("IsVideoCapture leaked descriptor %s after ioctl failure", entry.Name())
		}
	}
}
