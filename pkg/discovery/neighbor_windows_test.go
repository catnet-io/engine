package discovery

import (
	"os/exec"
	"strings"
	"testing"
	"unsafe"
)

func TestIPNetRow2Layout(t *testing.T) {
	var row ipNetRow2
	for name, got := range map[string][2]uintptr{
		"interfaceIndex": {unsafe.Offsetof(row.interfaceIndex), 28},
		"interfaceLUID":  {unsafe.Offsetof(row.interfaceLUID), 32},
		"state":          {unsafe.Offsetof(row.state), 76},
		"size":           {unsafe.Sizeof(row), 88},
	} {
		if got[0] != got[1] {
			t.Errorf("%s = %d, want %d", name, got[0], got[1])
		}
	}
}

// The neighbours that Windows lists must be found through the API too.
func TestOSNeighborStatusMatchesSystem(t *testing.T) {
	out, err := exec.Command("powershell", "-NoProfile", "-Command",
		"Get-NetRoute -DestinationPrefix 0.0.0.0/0 | ForEach-Object { "+
			"Get-NetNeighbor -IPAddress $_.NextHop -InterfaceIndex $_.InterfaceIndex -State Reachable,Stale,Delay,Probe } | "+
			"ForEach-Object { $_.IPAddress }").Output()
	gateways := strings.Fields(string(out))
	if err != nil || len(gateways) == 0 {
		t.Skipf("no resolved gateway on this machine (%v)", err)
	}
	if osNeighborStatus(gateways[0]) == neighborUnknown {
		t.Errorf("gateway %s is in the neighbour cache but was not found", gateways[0])
	}
}
