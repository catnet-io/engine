//go:build linux || windows

package discovery

import (
	"context"
	"time"
)

// neighborStatus says how much the system trusts a link-layer address.
type neighborStatus int

const (
	neighborUnknown    neighborStatus = iota // no entry, or resolution failed
	neighborUnverified                       // old entry, being verified
	neighborReachable                        // confirmed a moment ago
)

const (
	// neighborWait covers the time a system takes to verify an old entry:
	// about 5 seconds of delay and 3 probes, one per second.
	neighborWait     = 9 * time.Second
	neighborInterval = 250 * time.Millisecond
)

// osNeighborReachable reports whether the system has confirmed the link-layer
// address of a host on the local network. Old entries are not trusted, because
// they can belong to a host that is gone: the system verifies them after the
// traffic that Probe just sent, and this function waits for the outcome.
func osNeighborReachable(ctx context.Context, ip string) bool {
	return waitNeighbor(ctx, func() neighborStatus { return osNeighborStatus(ip) }, neighborWait, neighborInterval)
}

func waitNeighbor(ctx context.Context, status func() neighborStatus, limit, interval time.Duration) bool {
	deadline := time.Now().Add(limit)
	for {
		switch status() {
		case neighborReachable:
			return true
		case neighborUnknown:
			return false
		}
		if time.Now().After(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(interval):
		}
	}
}
