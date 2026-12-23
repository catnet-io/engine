package discovery

import (
	"encoding/binary"
	"net/netip"
	"slices"
	"syscall"
	"testing"
)

func neighborMessage(ip, mac string, iface uint32, state uint16) []byte {
	const (
		ipAttr  = syscall.SizeofNlMsghdr + ndMsgLen
		ipLen   = syscall.SizeofRtAttr + 4
		macAttr = ipAttr + ipLen
		macLen  = syscall.SizeofRtAttr + 6
		msgLen  = macAttr + macLen + 2 // aligned to 4 bytes
	)
	msg := make([]byte, msgLen)
	binary.NativeEndian.PutUint32(msg, msgLen)
	binary.NativeEndian.PutUint16(msg[4:], syscall.RTM_NEWNEIGH)
	binary.NativeEndian.PutUint32(msg[syscall.SizeofNlMsghdr+4:], iface)
	binary.NativeEndian.PutUint16(msg[syscall.SizeofNlMsghdr+8:], state)
	binary.NativeEndian.PutUint16(msg[ipAttr:], ipLen)
	binary.NativeEndian.PutUint16(msg[ipAttr+2:], ndaDst)
	copy(msg[ipAttr+syscall.SizeofRtAttr:], netip.MustParseAddr(ip).AsSlice())
	binary.NativeEndian.PutUint16(msg[macAttr:], macLen)
	binary.NativeEndian.PutUint16(msg[macAttr+2:], ndaLLAddr)
	copy(msg[macAttr+syscall.SizeofRtAttr:macAttr+macLen], mac)
	return msg
}

func TestParseNeighbors(t *testing.T) {
	rib := slices.Concat(
		neighborMessage("10.0.0.1", "mac--1", 2, nudStale),
		neighborMessage("10.0.0.2", "mac--2", 3, nudReachable),
		neighborMessage("10.0.0.3", "mac--3", 3, 0),
	)
	want := []neighborEntry{
		{netip.MustParseAddr("10.0.0.1"), 2, "mac--1", neighborUnverified},
		{netip.MustParseAddr("10.0.0.2"), 3, "mac--2", neighborReachable},
		{netip.MustParseAddr("10.0.0.3"), 3, "mac--3", neighborUnknown},
	}
	if got := parseNeighbors(rib); !slices.Equal(got, want) {
		t.Errorf("parseNeighbors() = %+v, want %+v", got, want)
	}
}

func FuzzParseNeighbors(f *testing.F) {
	f.Add(neighborMessage("10.0.0.1", "mac--1", 1, nudReachable))
	f.Fuzz(func(t *testing.T, rib []byte) {
		parseNeighbors(rib)
	})
}
