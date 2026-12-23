//go:build linux || windows

package discovery

import (
	"context"
	"net/netip"
	"time"
)

// neighborStatus says how much the system trusts a link-layer address.
type neighborStatus int

const (
	neighborUnknown    neighborStatus = iota // no entry, or resolution failed
	neighborUnverified                       // old entry, being verified
	neighborReachable                        // confirmed a moment ago
)

// neighborEntry is one IPv4 row of the system's neighbour table.
type neighborEntry struct {
	ip     netip.Addr
	iface  uint32
	mac    string // raw bytes, empty when unknown
	status neighborStatus
}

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
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	status := func() neighborStatus { return statusOf(addr, osNeighbors()) }
	return waitNeighbor(ctx, status, neighborWait, neighborInterval)
}

// statusOf returns the status of ip in the neighbour table.
//
// A confirmed address says nothing about the host when another confirmed IP on
// the same interface has the same one: that is a router or a virtual network
// answering ARP on behalf of others (proxy ARP), often for unused addresses too.
func statusOf(ip netip.Addr, entries []neighborEntry) neighborStatus {
	for _, e := range entries {
		if e.ip != ip {
			continue
		}
		if e.status == neighborReachable && sharesMAC(e, entries) {
			return neighborUnknown
		}
		return e.status
	}
	return neighborUnknown
}

func sharesMAC(e neighborEntry, entries []neighborEntry) bool {
	for _, other := range entries {
		if e.mac != "" && other.mac == e.mac && other.iface == e.iface &&
			other.ip != e.ip && other.status == neighborReachable {
			return true
		}
	}
	return false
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
