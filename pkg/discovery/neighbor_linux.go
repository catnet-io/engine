package discovery

import (
	"bytes"
	"encoding/binary"
	"net"
	"syscall"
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

// osNeighborStatus reads the kernel neighbour table through netlink.
func osNeighborStatus(ip string) neighborStatus {
	dst := net.ParseIP(ip).To4()
	if dst == nil {
		return neighborUnknown
	}
	rib, err := syscall.NetlinkRIB(syscall.RTM_GETNEIGH, syscall.AF_INET)
	if err != nil {
		return neighborUnknown
	}
	switch state := neighborState(rib, dst); {
	case state&nudReachable != 0:
		return neighborReachable
	case state&(nudStale|nudDelay|nudProbe) != 0:
		return neighborUnverified
	default:
		return neighborUnknown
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
