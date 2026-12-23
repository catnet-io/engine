package discovery

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

func TestIPNetRow2Layout(t *testing.T) {
	row := reflect.TypeOf(ipNetRow2{})
	if row.Size() != 88 {
		t.Errorf("size = %d, want 88", row.Size())
	}
	for name, want := range map[string]uintptr{"interfaceIndex": 28, "interfaceLUID": 32, "state": 76} {
		if field, _ := row.FieldByName(name); field.Offset != want {
			t.Errorf("offset of %s = %d, want %d", name, field.Offset, want)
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
