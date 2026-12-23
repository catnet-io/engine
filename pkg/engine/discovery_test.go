package engine

import (
	"context"
	"net"
	"slices"
	"strings"
	"testing"
)

func localPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln.Addr().(*net.TCPAddr).Port
}

// The scan must not depend on an external ping program.
func TestScanWorksWithoutPingProgram(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	port := localPort(t)
	cfg := DefaultConfig()
	cfg.DefaultPorts = []int{port}
	cfg.PingTimeoutMs = 4000

	report, err := StartScan(context.Background(), []string{"127.0.0.1"}, cfg, nil)
	if err != nil {
		t.Fatalf("StartScan: %v", err)
	}
	if report.Alive != 1 || !slices.Equal(report.Devices[0].OpenPorts, []int{port}) {
		t.Errorf("got %+v, want an alive host with port %d open", report.Devices[0], port)
	}
}

func TestSkipDiscoveryUsesOpenPorts(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SkipDiscovery = true
	cfg.DefaultPorts = []int{localPort(t)}
	report, err := StartScan(context.Background(), []string{"127.0.0.1"}, cfg, nil)
	if err != nil {
		t.Fatalf("StartScan: %v", err)
	}
	if report.Alive != 1 {
		t.Errorf("Alive = %d, want 1 when a port is open", report.Alive)
	}

	cfg.DefaultPorts = nil
	report, err = StartScan(context.Background(), []string{"127.0.0.1"}, cfg, nil)
	if err != nil {
		t.Fatalf("StartScan: %v", err)
	}
	if report.Alive != 0 {
		t.Errorf("Alive = %d, want 0 when no port was found open", report.Alive)
	}
}

func TestAdjustedValuesAreReported(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxThreads = 257
	var warnings []string
	if _, err := StartScan(context.Background(), nil, cfg, func(ev ScanEvent) {
		if ev.Type == EventWarning {
			warnings = append(warnings, ev.Message)
		}
	}); err != nil {
		t.Fatalf("StartScan: %v", err)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "using 256") {
		t.Errorf("warnings = %q, want one about MaxThreads", warnings)
	}
}

func TestUnsetValuesAreNotReported(t *testing.T) {
	var cfg ScanConfig
	sanitized := cfg
	sanitized.Sanitize()
	if got := cfg.adjustments(sanitized); len(got) != 0 {
		t.Errorf("adjustments() = %q, want none for unset values", got)
	}
}
