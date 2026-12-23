//go:build !linux && !windows

package discovery

import "context"

// osNeighborReachable is not available here: `arp` does not say whether an
// entry is recent, so a host that is gone would be reported as up.
func osNeighborReachable(context.Context, string) bool {
	return false
}
