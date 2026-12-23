package discovery

import (
	"context"
	"time"
)

// osNeighborReachable asks Windows to resolve the link-layer address with ARP.
// The wait is short because the earlier probes already triggered a resolution.
func osNeighborReachable(ctx context.Context, ip string) bool {
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	return osGetMAC(ctx, ip) != ""
}
