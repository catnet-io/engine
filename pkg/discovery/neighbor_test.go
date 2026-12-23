//go:build linux || windows

package discovery

import (
	"context"
	"net/netip"
	"testing"
	"time"
)

func TestWaitNeighborDoesNotTrustOldEntries(t *testing.T) {
	tests := []struct {
		name   string
		states []neighborStatus
		want   bool
	}{
		{"confirmed", []neighborStatus{neighborReachable}, true},
		{"old entry confirmed later", []neighborStatus{neighborUnverified, neighborUnverified, neighborReachable}, true},
		{"old entry of a host that is gone", []neighborStatus{neighborUnverified, neighborUnverified, neighborUnknown}, false},
		{"unknown host", []neighborStatus{neighborUnknown}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := 0
			state := func() neighborStatus {
				s := tt.states[min(i, len(tt.states)-1)]
				i++
				return s
			}
			if got := waitNeighbor(context.Background(), state, time.Second, time.Millisecond); got != tt.want {
				t.Errorf("waitNeighbor() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStatusOf(t *testing.T) {
	ip := netip.MustParseAddr("10.0.0.5")
	other := netip.MustParseAddr("10.0.0.1")
	tests := []struct {
		name    string
		entries []neighborEntry
		want    neighborStatus
	}{
		{"not in the table", []neighborEntry{{other, 1, "a", neighborReachable}}, neighborUnknown},
		{"own address", []neighborEntry{{other, 1, "a", neighborReachable}, {ip, 1, "b", neighborReachable}}, neighborReachable},
		{"proxy ARP", []neighborEntry{{other, 1, "a", neighborReachable}, {ip, 1, "a", neighborReachable}}, neighborUnknown},
		{"host that changed its IP", []neighborEntry{{other, 1, "a", neighborUnverified}, {ip, 1, "a", neighborReachable}}, neighborReachable},
		{"same address on another interface", []neighborEntry{{other, 2, "a", neighborReachable}, {ip, 1, "a", neighborReachable}}, neighborReachable},
		{"old entry", []neighborEntry{{ip, 1, "a", neighborUnverified}}, neighborUnverified},
		{"links without addresses", []neighborEntry{{other, 1, "", neighborReachable}, {ip, 1, "", neighborReachable}}, neighborReachable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := statusOf(ip, tt.entries); got != tt.want {
				t.Errorf("statusOf() = %v, want %v", got, tt.want)
			}
		})
	}
}
