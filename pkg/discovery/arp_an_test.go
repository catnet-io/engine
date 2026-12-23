//go:build !windows

package discovery

import "testing"

const macOSArpOutput = `? (192.168.1.1) at 0:1c:42:0:0:8 on en0 ifscope [ethernet]
? (192.168.1.10) at aa:bb:cc:dd:ee:ff on en0 ifscope [ethernet]
? (192.168.1.20) at (incomplete) on en0 ifscope [ethernet]
? (224.0.0.251) at 1:0:5e:0:0:fb on en0 ifscope permanent [ethernet]
`

func TestParseArpAn(t *testing.T) {
	for ip, want := range map[string]string{
		"192.168.1.1":  "00-1C-42-00-00-08",
		"192.168.1.10": "AA-BB-CC-DD-EE-FF",
		"192.168.1.20": "",
		"192.168.1.2":  "",
		"224.0.0.251":  "01-00-5E-00-00-FB",
	} {
		if got := parseArpAn(macOSArpOutput, ip); got != want {
			t.Errorf("parseArpAn(%s) = %q, want %q", ip, got, want)
		}
	}
}

func FuzzParseArpAn(f *testing.F) {
	f.Add(macOSArpOutput, "192.168.1.1")
	f.Fuzz(func(t *testing.T, out, ip string) {
		if mac := parseArpAn(out, ip); mac != "" && len(mac) != 17 {
			t.Errorf("malformed MAC %q", mac)
		}
	})
}
