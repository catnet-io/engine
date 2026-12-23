package discovery

import (
	"encoding/binary"
	"net/netip"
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
	ndMsgLen  = 12 // sizeof(struct ndmsg)
	ndaDst    = 1  // NDA_DST attribute
	ndaLLAddr = 2  // NDA_LLADDR attribute
)

// osNeighbors reads the kernel neighbour table through netlink.
func osNeighbors() []neighborEntry {
	rib, err := syscall.NetlinkRIB(syscall.RTM_GETNEIGH, syscall.AF_INET)
	if err != nil {
		return nil
	}
	return parseNeighbors(rib)
}

// parseNeighbors reads a netlink neighbour dump.
func parseNeighbors(rib []byte) []neighborEntry {
	msgs, err := syscall.ParseNetlinkMessage(rib)
	if err != nil {
		return nil
	}
	var entries []neighborEntry
	for _, m := range msgs {
		if m.Header.Type != syscall.RTM_NEWNEIGH || len(m.Data) < ndMsgLen {
			continue
		}
		entry := neighborEntry{
			iface:  binary.NativeEndian.Uint32(m.Data[4:]),
			status: statusOfState(binary.NativeEndian.Uint16(m.Data[8:])),
		}
		for attrs := m.Data[ndMsgLen:]; len(attrs) >= syscall.SizeofRtAttr; {
			size := int(binary.NativeEndian.Uint16(attrs))
			if size < syscall.SizeofRtAttr || size > len(attrs) {
				break
			}
			value := attrs[syscall.SizeofRtAttr:size]
			switch binary.NativeEndian.Uint16(attrs[2:]) {
			case ndaDst:
				entry.ip, _ = netip.AddrFromSlice(value)
			case ndaLLAddr:
				entry.mac = string(value)
			}
			attrs = attrs[min((size+3)&^3, len(attrs)):]
		}
		if entry.ip.Is4() {
			entries = append(entries, entry)
		}
	}
	return entries
}

func statusOfState(state uint16) neighborStatus {
	switch {
	case state&nudReachable != 0:
		return neighborReachable
	case state&(nudStale|nudDelay|nudProbe) != 0:
		return neighborUnverified
	default:
		return neighborUnknown
	}
}
