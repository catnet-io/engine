package discovery

import "testing"

func TestEchoRequestChecksum(t *testing.T) {
	for _, payload := range []string{"", "odd", "even"} {
		if sum := icmpChecksum(buildEchoRequest(7, 1, []byte(payload))); sum != 0 {
			t.Errorf("payload %q: checksum over the whole message = %#x, want 0", payload, sum)
		}
	}
}

func TestIsEchoReply(t *testing.T) {
	payload := []byte("token")
	reply := buildEchoRequest(1, 1, payload)
	reply[0] = icmpEchoReply
	header := make([]byte, 20)
	header[0] = 0x45

	tests := []struct {
		name   string
		packet []byte
		want   bool
	}{
		{"reply", reply, true},
		{"reply with IPv4 header", append(header, reply...), true},
		{"request", buildEchoRequest(1, 1, payload), false},
		{"other payload", append(reply[:len(reply):len(reply)], 'x'), false},
		{"truncated header", header[:10], false},
		{"empty", nil, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isEchoReply(tt.packet, payload); got != tt.want {
				t.Errorf("isEchoReply() = %v, want %v", got, tt.want)
			}
		})
	}
}

func FuzzIsEchoReply(f *testing.F) {
	f.Add([]byte{0x45, 0, 0}, []byte("token"))
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0}, []byte{})
	f.Fuzz(func(t *testing.T, packet, payload []byte) {
		isEchoReply(packet, payload)
	})
}
