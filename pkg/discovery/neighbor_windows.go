package discovery

import (
	"net/netip"
	"syscall"
	"unsafe"
)

var (
	getIPNetTable2 = iphlpapi.NewProc("GetIpNetTable2")
	freeMibTable   = iphlpapi.NewProc("FreeMibTable")
)

// Values of NL_NEIGHBOR_STATE.
const (
	nlnsProbe     = 2
	nlnsDelay     = 3
	nlnsStale     = 4
	nlnsReachable = 5
)

// ipNetRow2 mirrors MIB_IPNET_ROW2 with an IPv4 address.
type ipNetRow2 struct {
	family           uint16
	port             uint16
	addr             [4]byte
	_                [20]byte // rest of SOCKADDR_INET
	interfaceIndex   uint32
	interfaceLUID    uint64
	physicalAddr     [32]byte
	physicalAddrLen  uint32
	state            uint32
	flags            uint32
	reachabilityTime uint32
}

// ipNetTable2 mirrors MIB_IPNET_TABLE2. The real array has numEntries rows.
type ipNetTable2 struct {
	numEntries uint32
	_          uint32 // the rows are aligned to 8 bytes, on 32-bit systems too
	rows       [1]ipNetRow2
}

// osNeighbors reads the neighbour cache. Unlike SendARP, it does not block.
func osNeighbors() []neighborEntry {
	// Security: Windows allocates the table and stores its address in table. The
	// layouts match the structures of Windows (checked by TestIPNetTable2Layout),
	// only numEntries rows are read, and the rows are copied before the release.
	var table *ipNetTable2
	ret, _, _ := getIPNetTable2.Call(syscall.AF_INET, uintptr(unsafe.Pointer(&table)))
	if ret != 0 || table == nil {
		return nil
	}
	defer freeMibTable.Call(uintptr(unsafe.Pointer(table)))

	rows := unsafe.Slice(&table.rows[0], table.numEntries)
	entries := make([]neighborEntry, 0, len(rows))
	for i := range rows {
		row := &rows[i]
		macLen := min(row.physicalAddrLen, uint32(len(row.physicalAddr)))
		entries = append(entries, neighborEntry{
			ip:     netip.AddrFrom4(row.addr),
			iface:  row.interfaceIndex,
			mac:    string(row.physicalAddr[:macLen]),
			status: statusOfState(row.state),
		})
	}
	return entries
}

func statusOfState(state uint32) neighborStatus {
	switch state {
	case nlnsReachable:
		return neighborReachable
	case nlnsStale, nlnsDelay, nlnsProbe:
		return neighborUnverified
	default:
		return neighborUnknown
	}
}
