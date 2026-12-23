package discovery

import (
	"encoding/binary"
	"net/netip"
	"slices"
	"syscall"
	"testing"
)

func neighborAttr(kind uint16, value []byte) []byte {
	attr := make([]byte, (syscall.SizeofRtAttr+len(value)+3)&^3)
	binary.NativeEndian.PutUint16(attr, uint16(syscall.SizeofRtAttr+len(value)))
	binary.NativeEndian.PutUint16(attr[2:], kind)
	copy(attr[syscall.SizeofRtAttr:], value)
	return attr
}

func neighborMessage(ip, mac string, iface uint32, state uint16) []byte {
	msg := make([]byte, syscall.SizeofNlMsghdr+ndMsgLen)
	binary.NativeEndian.PutUint16(msg[4:], syscall.RTM_NEWNEIGH)
	binary.NativeEndian.PutUint32(msg[syscall.SizeofNlMsghdr+4:], iface)
	binary.NativeEndian.PutUint16(msg[syscall.SizeofNlMsghdr+8:], state)
	msg = append(msg, neighborAttr(ndaDst, netip.MustParseAddr(ip).AsSlice())...)
	msg = append(msg, neighborAttr(ndaLLAddr, []byte(mac))...)
	binary.NativeEndian.PutUint32(msg, uint32(len(msg)))
	return msg
}

func TestParseNeighbors(t *testing.T) {
	rib := slices.Concat(
		neighborMessage("10.0.0.1", "gateway-1", 2, nudStale),
		neighborMessage("10.0.0.2", "host-2", 3, nudReachable),
		neighborMessage("10.0.0.3", "", 3, 0),
	)
	want := []neighborEntry{
		{netip.MustParseAddr("10.0.0.1"), 2, "gateway-1", neighborUnverified},
		{netip.MustParseAddr("10.0.0.2"), 3, "host-2", neighborReachable},
		{netip.MustParseAddr("10.0.0.3"), 3, "", neighborUnknown},
	}
	if got := parseNeighbors(rib); !slices.Equal(got, want) {
		t.Errorf("parseNeighbors() = %+v, want %+v", got, want)
	}
}

func FuzzParseNeighbors(f *testing.F) {
	f.Add(neighborMessage("10.0.0.1", "mac", 1, nudReachable))
	f.Fuzz(func(t *testing.T, rib []byte) {
		parseNeighbors(rib)
	})
}
