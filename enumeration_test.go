//go:build linux

package vidnumerator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"golang.org/x/sys/unix"
)

func TestEnumerationContinuesAfterWrappedDeviceErrors(t *testing.T) {
	for _, deviceError := range []error{unix.ENOTTY, unix.EINVAL, unix.ENODEV, unix.ENOENT} {
		t.Run(deviceError.Error(), func(t *testing.T) {
			directory := t.TempDir()
			entries := []os.DirEntry{
				fakeDirEntry{name: "video0"},
				fakeDirEntry{name: "video1"},
				fakeDirEntry{name: "video2"},
			}
			var probed []string
			devices, err := enumeratedVideoDevicesFromEntries(directory, entries, func(path string) (bool, error) {
				probed = append(probed, path)
				if filepath.Base(path) == "video1" {
					// A disappearing/non-video candidate must not hide later cameras,
					// even when the probe adds context around the kernel error.
					return false, fmt.Errorf("probe: %w", &os.PathError{Op: "ioctl", Path: path, Err: deviceError})
				}
				return true, nil
			})
			if err != nil {
				t.Fatalf("enumeration error = %v", err)
			}
			want := []string{filepath.Join(directory, "video0"), filepath.Join(directory, "video2")}
			if !reflect.DeepEqual(devices, want) {
				t.Fatalf("devices = %v, want %v", devices, want)
			}
			if len(probed) != len(entries) {
				t.Fatalf("probed %v, want all three candidates", probed)
			}
		})
	}
}

func TestEnumerationDiscardsPartialResultsOnFatalError(t *testing.T) {
	for _, probeError := range []error{unix.EACCES, unix.EIO} {
		t.Run(probeError.Error(), func(t *testing.T) {
			expectedError := &os.PathError{Op: "open", Path: "/dev/video1", Err: probeError}
			entries := []os.DirEntry{fakeDirEntry{name: "video0"}, fakeDirEntry{name: "video1"}, fakeDirEntry{name: "video2"}}
			var probed []string
			devices, err := enumeratedVideoDevicesFromEntries("/dev", entries, func(path string) (bool, error) {
				probed = append(probed, path)
				if path == "/dev/video1" {
					return false, expectedError
				}
				return true, nil
			})
			if !errors.Is(err, expectedError) {
				t.Fatalf("error = %v, want %v", err, expectedError)
			}
			if len(devices) != 0 {
				t.Fatalf("returned partial devices on failure: %v", devices)
			}
			wantProbed := []string{"/dev/video0", "/dev/video1"}
			if !reflect.DeepEqual(probed, wantProbed) {
				t.Fatalf("probed = %v, want %v", probed, wantProbed)
			}
		})
	}
}

func TestEnumerationDoesNotProbeUnrelatedEntries(t *testing.T) {
	entries := []os.DirEntry{fakeDirEntry{name: "audio0"}, fakeDirEntry{name: "myvideo0"}, fakeDirEntry{name: "video-dir", dir: true}}
	for _, candidates := range [][]os.DirEntry{nil, {}, entries} {
		devices, err := enumeratedVideoDevicesFromEntries("/dev", candidates, func(path string) (bool, error) {
			t.Fatalf("unexpected probe of %q", path)
			return false, nil
		})
		if err != nil || len(devices) != 0 {
			t.Fatalf("enumeration = %v, %v; want empty result without error", devices, err)
		}
	}
}
