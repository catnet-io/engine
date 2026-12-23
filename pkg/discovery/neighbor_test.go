//go:build linux || windows

package discovery

import (
	"context"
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
