package engine

import (
	"context"
	"fmt"
)

// MaxAllowedThreads is the highest concurrency level that a scan can use.
const MaxAllowedThreads = 256

// ScanConfig defines the parameters of a scan.
type ScanConfig struct {
	// DefaultPorts is the list of TCP ports scanned on each alive host.
	// Default: [22 (SSH), 80 (HTTP), 443 (HTTPS), 139 (NetBIOS), 445 (SMB), 3389 (RDP)].
	DefaultPorts []int `json:"defaultPorts"`

	// PortTimeoutMs is the timeout in milliseconds for each TCP connection attempt.
	// Default: 500ms. Range: 1–10000ms (Sanitize clamps values out of range).
	PortTimeoutMs int `json:"portTimeoutMs"`

	// PingTimeoutMs is the timeout in milliseconds for the liveness ICMP ping.
	// Default: 1000ms. Range: 1–10000ms.
	PingTimeoutMs int `json:"pingTimeoutMs"`

	// MaxThreads defines the scan concurrency level (simultaneous goroutines).
	// Default: 64. Absolute maximum limit: 256 (enforced by engine in StartScan).
	// Values above 256 are clamped to 256, and values below 1 become 16.
	MaxThreads int `json:"maxThreads"`

	// SkipDiscovery tests the ports of every target without checking first
	// whether the host is up. A host then counts as alive if a port is open.
	SkipDiscovery bool `json:"skipDiscovery,omitempty"`

	// FingerprintProvider allows injecting custom fingerprinting logic.
	// If nil, the engine uses pkg/fingerprint with default TTL, banner, and OUI heuristics.
	// Useful for testing (mocking) or extending detection capabilities.
	FingerprintProvider FingerprintProvider `json:"-"`
}

// FingerprintData contains the detection results.
type FingerprintData struct {
	OS         string
	OSFamily   string
	DeviceType string
	Vendor     string
}

// FingerprintProvider defines the contract for OS and device detection heuristics.
type FingerprintProvider interface {
	Fingerprint(ctx context.Context, ip, mac string, ttl int, ports []int, timeoutMs int) FingerprintData
}

// DefaultConfig returns a ScanConfig with conservative default values.
func DefaultConfig() ScanConfig {
	return ScanConfig{
		DefaultPorts:        []int{22, 80, 443, 139, 445, 3389},
		PortTimeoutMs:       500,
		PingTimeoutMs:       1000,
		MaxThreads:          64,
		FingerprintProvider: nil, // Will use default in StartScan if nil
	}
}

// Sanitize corrects values outside safe limits.
// The engine itself executes this sanitization defensively during StartScan,
// but it can be invoked manually to reflect limits in client interfaces.
func (c *ScanConfig) Sanitize() {
	if c.MaxThreads <= 0 {
		c.MaxThreads = 16
	} else if c.MaxThreads > MaxAllowedThreads {
		c.MaxThreads = MaxAllowedThreads
	}
	if c.PortTimeoutMs <= 0 || c.PortTimeoutMs > 10000 {
		c.PortTimeoutMs = 500
	}
	if c.PingTimeoutMs <= 0 || c.PingTimeoutMs > 10000 {
		c.PingTimeoutMs = 1000
	}
}

// adjustments describes the values that Sanitize changed. Unset values are not
// reported, because replacing them with a default is expected.
func (c ScanConfig) adjustments(sanitized ScanConfig) []string {
	var out []string
	for _, v := range []struct {
		name      string
		got, used int
	}{
		{"MaxThreads", c.MaxThreads, sanitized.MaxThreads},
		{"PortTimeoutMs", c.PortTimeoutMs, sanitized.PortTimeoutMs},
		{"PingTimeoutMs", c.PingTimeoutMs, sanitized.PingTimeoutMs},
	} {
		if v.got != 0 && v.got != v.used {
			out = append(out, fmt.Sprintf("%s %d is out of range, using %d", v.name, v.got, v.used))
		}
	}
	return out
}
