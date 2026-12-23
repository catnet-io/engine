package discovery

import (
	"context"
	"net"
	"testing"
	"time"
)

func noPing(context.Context, string, int) bool  { return false }
func noNeighbor(context.Context, string) bool   { return false }
func yesNeighbor(context.Context, string) bool  { return true }
func yesPing(context.Context, string, int) bool { return true }

func openPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	return ln.Addr().(*net.TCPAddr).Port
}

func closedPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port
}

func TestProbeSignals(t *testing.T) {
	// Windows retries refused connections for about 2 seconds before failing.
	const timeoutMs = 4000
	tests := []struct {
		name     string
		ports    []int
		ping     func(context.Context, string, int) bool
		neighbor func(context.Context, string) bool
		want     bool
	}{
		{"ping answers", nil, yesPing, noNeighbor, true},
		{"ping blocked, port open", []int{openPort(t)}, noPing, noNeighbor, true},
		{"ping blocked, port closed", []int{closedPort(t)}, noPing, noNeighbor, true},
		{"only the neighbour table answers", nil, noPing, yesNeighbor, true},
		{"nothing answers", nil, noPing, noNeighbor, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := probe(context.Background(), "127.0.0.1", timeoutMs, tt.ports, tt.ping, tt.neighbor)
			if got != tt.want {
				t.Errorf("probe() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestProbeRejectsInvalidInput(t *testing.T) {
	for _, ip := range []string{"", "not-an-ip", "::1"} {
		if probe(context.Background(), ip, 100, nil, yesPing, yesNeighbor) {
			t.Errorf("probe(%q) = true, want false", ip)
		}
	}
}

func TestProbeStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	blockingPing := func(ctx context.Context, _ string, _ int) bool {
		cancel()
		<-ctx.Done()
		return false
	}
	start := time.Now()
	if probe(ctx, "127.0.0.1", 10000, nil, blockingPing, yesNeighbor) {
		t.Error("a cancelled probe must not report the host as up")
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("cancelled probe took %v", elapsed)
	}
}

func TestProbeLocalhost(t *testing.T) {
	if !Probe(context.Background(), "127.0.0.1", 4000) {
		t.Error("Probe(127.0.0.1) = false, want true")
	}
}
