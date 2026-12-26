// Package vidnumerator determines which /dev/videoN devices are video
// capture devices (webcams) rather than metadata or control handles.
//
// The real implementation relies on the Linux V4L2 VIDIOC_QUERYCAP ioctl
// and is only available on Linux. On every other operating system the
// exported functions return ErrUnsupportedPlatform, so the package still
// builds and links everywhere.
package vidnumerator
