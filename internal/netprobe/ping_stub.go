//go:build !linux && !darwin

package netprobe

import (
	"fmt"
	"time"
)

// PingIPv4 is only implemented on Linux and macOS.
func PingIPv4(addr string, timeout time.Duration) (time.Duration, error) {
	return 0, fmt.Errorf("icmp ping not supported on this platform")
}
