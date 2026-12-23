package discovery

import (
	"bytes"
	"context"
	"encoding/binary"
	"net"
	"syscall"
	"time"
)

// Neighbour states from linux/neighbour.h.
const (
	nudReachable = 0x02
	nudStale     = 0x04
	nudDelay     = 0x08
	nudProbe     = 0x10
)

const (
	ndMsgLen = 12 // sizeof(struct ndmsg)
	ndaDst   = 1  // NDA_DST attribute
)

// neighborWait covers the time the kernel takes to verify an old entry:
// 5 seconds of delay and 3 probes, one per second.
const neighborWait = 9 * time.Second

// osNeighborReachable reports whether the kernel has confirmed the link-layer
// address of a host on the local network. Old entries are not trusted, because
// they can belong to a host that is gone: the kernel verifies them after the
// traffic that Probe just sent, and this function waits for the outcome.
func osNeighborReachable(ctx context.Context, ip string) bool {
	dst := net.ParseIP(ip).To4()
	if dst == nil {
		return false
	}
	return waitNeighbor(ctx, func() uint16 {
		rib, err := syscall.NetlinkRIB(syscall.RTM_GETNEIGH, syscall.AF_INET)
		if err != nil {
			return 0
		}
		return neighborState(rib, dst)
	}, neighborWait, 250*time.Millisecond)
}

func waitNeighbor(ctx context.Context, state func() uint16, limit, interval time.Duration) bool {
	deadline := time.Now().Add(limit)
	for {
		s := state()
		if s&nudReachable != 0 {
			return true
		}
		if s&(nudStale|nudDelay|nudProbe) == 0 || time.Now().After(deadline) {
			return false
		}
		select {
		case <-ctx.Done():
			return false
		case <-time.After(interval):
		}
	}
}

// neighborState returns the state of dst in a netlink neighbour dump, or 0.
func neighborState(rib []byte, dst net.IP) uint16 {
	msgs, err := syscall.ParseNetlinkMessage(rib)
	if err != nil {
		return 0
	}
	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWNEIGH || len(m.Data) < ndMsgLen {
			continue
		}
		state := binary.NativeEndian.Uint16(m.Data[8:])
		for attrs := m.Data[ndMsgLen:]; len(attrs) >= syscall.SizeofRtAttr; {
			size := int(binary.NativeEndian.Uint16(attrs))
			if size < syscall.SizeofRtAttr || size > len(attrs) {
				break
			}
			if binary.NativeEndian.Uint16(attrs[2:]) == ndaDst &&
				bytes.Equal(attrs[syscall.SizeofRtAttr:size], dst) {
				return state
			}
			attrs = attrs[min((size+3)&^3, len(attrs)):]
		}
	}
	return 0
}
