package discovery

import (
	"bytes"
	"encoding/binary"
)

const (
	icmpEchoReply   = 0
	icmpEchoRequest = 8
	icmpHeaderLen   = 8
)

// buildEchoRequest encodes an ICMP echo request that carries the given payload.
func buildEchoRequest(id, seq uint16, payload []byte) []byte {
	msg := make([]byte, icmpHeaderLen+len(payload))
	msg[0] = icmpEchoRequest
	binary.BigEndian.PutUint16(msg[4:], id)
	binary.BigEndian.PutUint16(msg[6:], seq)
	copy(msg[icmpHeaderLen:], payload)
	binary.BigEndian.PutUint16(msg[2:], icmpChecksum(msg))
	return msg
}

// isEchoReply reports whether packet is an echo reply that carries payload.
// Some systems, such as macOS, deliver the IPv4 header before the message.
// The identifier is not checked because Linux rewrites it.
func isEchoReply(packet, payload []byte) bool {
	if len(packet) > 0 && packet[0]>>4 == 4 {
		headerLen := int(packet[0]&0x0f) * 4
		if headerLen < 20 || len(packet) < headerLen {
			return false
		}
		packet = packet[headerLen:]
	}
	return len(packet) >= icmpHeaderLen &&
		packet[0] == icmpEchoReply && packet[1] == 0 &&
		bytes.Equal(packet[icmpHeaderLen:], payload)
}

// icmpChecksum is the ones' complement sum defined in RFC 1071.
func icmpChecksum(b []byte) uint16 {
	var sum uint16
	add := func(word uint16) {
		sum += word
		if sum < word {
			sum++ // the carry wraps around
		}
	}
	for ; len(b) >= 2; b = b[2:] {
		add(binary.BigEndian.Uint16(b))
	}
	if len(b) == 1 {
		add(uint16(b[0]) << 8)
	}
	return ^sum
}
