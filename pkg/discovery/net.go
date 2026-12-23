package discovery

import (
	"context"
	"net"
	"strings"
	"time"

	"github.com/catnet-io/engine/internal/netutil"
)

// reverseDNSTimeout keeps a slow DNS server from stalling a scan.
const reverseDNSTimeout = 2 * time.Second

// Ping performs an ICMP ping on the machine with a timeout in milliseconds.
// Many hosts, such as Windows by default, ignore ICMP: use Probe to find out
// whether a host is up.
func Ping(ctx context.Context, ip string, timeoutMs int) bool {
	if err := netutil.ValidateIPv4(ip); err != nil {
		return false
	}
	return osPing(ctx, ip, timeoutMs)
}

// ReverseDNS resolves the hostname of the given IP address.
func ReverseDNS(ctx context.Context, ip string) string {
	if err := netutil.ValidateIPv4(ip); err != nil {
		return ""
	}
	ctx, cancel := context.WithTimeout(ctx, reverseDNSTimeout)
	defer cancel()
	names, err := net.DefaultResolver.LookupAddr(ctx, ip)
	if err == nil && len(names) > 0 {
		return strings.TrimSuffix(names[0], ".")
	}
	return ""
}

// GetMAC attempts to obtain the MAC address of the target machine.
func GetMAC(ctx context.Context, ip string) string {
	if err := netutil.ValidateIPv4(ip); err != nil {
		return ""
	}
	return osGetMAC(ctx, ip)
}
