package scan

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/catnet-io/engine/pkg/events"
	"github.com/catnet-io/engine/pkg/profile"
)

func TestEngineScansAllIPs(t *testing.T) {
	ips := []string{"192.0.2.1", "192.0.2.2", "192.0.2.3"}
	cfg := profile.DefaultProfile()
	cfg.TimeoutMs = 10
	cfg.Concurrency = 2

	engine := NewEngine()
	ch := make(chan events.Event, 64)

	var wg sync.WaitGroup
	wg.Add(1)

	var discovered int
	go func() {
		defer wg.Done()
		for ev := range ch {
			if ev.Type == events.HostDiscovered {
				discovered++
			}
		}
	}()

	err := engine.ScanStream(context.Background(), ips, cfg, ch)
	close(ch)
	wg.Wait()

	if err != nil {
		t.Fatalf("ScanStream failed: %v", err)
	}
	if discovered != len(ips) {
		t.Errorf("expected %d HostDiscovered events, got %d", len(ips), discovered)
	}
}

func TestEngineStop(t *testing.T) {
	ips := make([]string, 50)
	for i := range ips {
		ips[i] = "192.0.2.1"
	}
	cfg := profile.DefaultProfile()
	cfg.TimeoutMs = 500
	cfg.Concurrency = 2

	engine := NewEngine()
	ch := make(chan events.Event, 256)

	go func() {
		for range ch {
		}
	}()

	done := make(chan error, 1)
	go func() {
		done <- engine.ScanStream(context.Background(), ips, cfg, ch)
	}()

	time.Sleep(20 * time.Millisecond)
	engine.Stop()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("ScanStream did not return after Stop within timeout")
	}
	close(ch)
}

func TestEngineRejectsParallelScan(t *testing.T) {
	cfg := profile.DefaultProfile()
	cfg.DefaultPorts = nil
	engine := NewEngine()

	// The first scan cannot finish while nobody reads its unbuffered channel.
	ch1 := make(chan events.Event)
	firstErr := make(chan error, 1)
	go func() {
		firstErr <- engine.ScanStream(context.Background(), []string{"127.0.0.1"}, cfg, ch1)
		close(ch1)
	}()
	<-ch1

	ch2 := make(chan events.Event, 64)
	if err := engine.ScanStream(context.Background(), []string{"127.0.0.1"}, cfg, ch2); err == nil {
		t.Error("expected error on parallel ScanStream call, got nil")
	}

	for range ch1 {
	}
	if err := <-firstErr; err != nil {
		t.Errorf("first ScanStream failed unexpectedly: %v", err)
	}
}

func TestWarningsReachTheChannel(t *testing.T) {
	cfg := profile.DefaultProfile()
	cfg.Concurrency = 1000
	ch := make(chan events.Event, 64)
	if err := NewEngine().ScanStream(context.Background(), nil, cfg, ch); err != nil {
		t.Fatalf("ScanStream failed: %v", err)
	}
	close(ch)
	found := false
	for ev := range ch {
		if data, ok := ev.Data.(events.WarningData); ok && ev.Type == events.ScanWarning && data.Message != "" {
			found = true
		}
	}
	if !found {
		t.Error("expected a ScanWarning event for the adjusted concurrency")
	}
}

// A host that was scanned before the cancellation must reach a consumer that
// has room for it. Each host sends a result and a progress event, so a
// different number of them means that events were lost.
func TestScanStreamDeliversEventsOnCancel(t *testing.T) {
	const runs = 50

	ips := make([]string, 40)
	for i := range ips {
		ips[i] = "127.0.0.1"
	}
	cfg := profile.DefaultProfile()
	cfg.TimeoutMs = 200
	cfg.Concurrency = len(ips)
	cfg.DefaultPorts = []int{1}

	for run := 0; run < runs; run++ {
		ctx, cancel := context.WithCancel(context.Background())
		ch := make(chan events.Event, 4*len(ips))
		timer := time.AfterFunc(time.Duration(run%20)*time.Millisecond/4, cancel)

		// The error only says whether the scan ended before the cancellation.
		_ = NewEngine().ScanStream(ctx, ips, cfg, ch)
		timer.Stop()
		cancel()
		close(ch)

		var hosts, progress int
		for ev := range ch {
			switch ev.Type {
			case events.HostDiscovered:
				hosts++
			case events.ScanProgress:
				progress++
			}
		}
		if hosts != progress {
			t.Fatalf("run %d: events lost on cancellation: %d results, %d progress events", run, hosts, progress)
		}
	}
}
