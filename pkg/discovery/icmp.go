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

func icmpChecksum(b []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(b); i += 2 {
		sum += uint32(b[i])<<8 | uint32(b[i+1])
	}
	if len(b)%2 == 1 {
		sum += uint32(b[len(b)-1]) << 8
	}
	for sum>>16 != 0 {
		sum = sum&0xffff + sum>>16
	}
	return ^uint16(sum)
}
