package discovery

import (
	"net"
	"syscall"
	"unsafe"
)

var (
	getBestInterface = iphlpapi.NewProc("GetBestInterface")
	getIPNetEntry2   = iphlpapi.NewProc("GetIpNetEntry2")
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

// osNeighborStatus reads the neighbour cache. Unlike SendARP, it does not block.
func osNeighborStatus(ip string) neighborStatus {
	dst := net.ParseIP(ip).To4()
	if dst == nil {
		return neighborUnknown
	}
	row := ipNetRow2{family: syscall.AF_INET}
	copy(row.addr[:], dst)

	// The address is passed as it is stored in memory, in network byte order.
	ret, _, _ := getBestInterface.Call(
		uintptr(*(*uint32)(unsafe.Pointer(&row.addr[0]))),
		uintptr(unsafe.Pointer(&row.interfaceIndex)),
	)
	if ret != 0 {
		return neighborUnknown
	}
	if ret, _, _ := getIPNetEntry2.Call(uintptr(unsafe.Pointer(&row))); ret != 0 {
		return neighborUnknown
	}
	switch row.state {
	case nlnsReachable:
		return neighborReachable
	case nlnsStale, nlnsDelay, nlnsProbe:
		return neighborUnverified
	default:
		return neighborUnknown
	}
}
