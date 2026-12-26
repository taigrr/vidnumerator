//go:build !linux

package vidnumerator

import (
	"errors"
	"testing"
)

func TestIsVideoCaptureUnsupported(t *testing.T) {
	got, err := IsVideoCapture("/dev/video0")
	if got {
		t.Fatal("expected false on unsupported platform")
	}
	if !errors.Is(err, ErrUnsupportedPlatform) {
		t.Fatalf("expected ErrUnsupportedPlatform, got %v", err)
	}
}

func TestEnumeratedVideoDevicesUnsupported(t *testing.T) {
	devices, err := EnumeratedVideoDevices()
	if len(devices) != 0 {
		t.Fatalf("expected no devices on unsupported platform, got %v", devices)
	}
	if !errors.Is(err, ErrUnsupportedPlatform) {
		t.Fatalf("expected ErrUnsupportedPlatform, got %v", err)
	}
}
