package discovery

import (
	"context"
	"encoding/binary"
	"net"
	"syscall"
	"testing"
	"time"
)

func neighborMessage(ip string, state uint16) []byte {
	const attrLen = syscall.SizeofRtAttr + net.IPv4len
	const msgLen = syscall.SizeofNlMsghdr + ndMsgLen + attrLen
	msg := make([]byte, msgLen)
	binary.NativeEndian.PutUint32(msg, msgLen)
	binary.NativeEndian.PutUint16(msg[4:], syscall.RTM_NEWNEIGH)
	body := msg[syscall.SizeofNlMsghdr:]
	binary.NativeEndian.PutUint16(body[8:], state)
	attr := body[ndMsgLen:]
	binary.NativeEndian.PutUint16(attr, attrLen)
	binary.NativeEndian.PutUint16(attr[2:], ndaDst)
	copy(attr[syscall.SizeofRtAttr:], net.ParseIP(ip).To4())
	return msg
}

func TestNeighborState(t *testing.T) {
	rib := append(neighborMessage("10.0.0.1", nudStale), neighborMessage("10.0.0.2", nudReachable)...)
	for ip, want := range map[string]uint16{"10.0.0.1": nudStale, "10.0.0.2": nudReachable, "10.0.0.3": 0} {
		if got := neighborState(rib, net.ParseIP(ip).To4()); got != want {
			t.Errorf("neighborState(%s) = %#x, want %#x", ip, got, want)
		}
	}
}

func TestWaitNeighborDoesNotTrustOldEntries(t *testing.T) {
	const failed = 0x20
	tests := []struct {
		name   string
		states []uint16
		want   bool
	}{
		{"confirmed", []uint16{nudReachable}, true},
		{"old entry confirmed later", []uint16{nudStale, nudDelay, nudReachable}, true},
		{"old entry of a host that is gone", []uint16{nudDelay, nudProbe, failed}, false},
		{"unknown host", []uint16{0}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := 0
			state := func() uint16 {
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

func FuzzNeighborState(f *testing.F) {
	f.Add(neighborMessage("10.0.0.1", nudReachable))
	f.Fuzz(func(t *testing.T, rib []byte) {
		neighborState(rib, net.IPv4(10, 0, 0, 1).To4())
	})
}
