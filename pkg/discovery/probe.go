package discovery

import (
	"context"
	"errors"
	"net"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/catnet-io/engine/internal/netutil"
)

// probePorts are the TCP ports tried when a host does not answer ICMP.
// They cover the services most often reachable on Unix, web and Windows hosts.
var probePorts = []int{22, 80, 443, 445, 3389}

// maxProbeStagger is how long Probe waits for an ICMP reply before it also
// starts the TCP probes, so that hosts that answer ping get no extra traffic.
const maxProbeStagger = 100 * time.Millisecond

// wsaeConnRefused is the Windows socket error for a refused connection, which
// does not match syscall.ECONNREFUSED there. The value is unused elsewhere.
const wsaeConnRefused = syscall.Errno(10061)

// Probe reports whether the host is up, without administrator rights.
//
// It sends an ICMP echo request and, if there is no quick answer, tries TCP
// connections to common ports: both an accepted and a refused connection prove
// that the host is up. If those fail too, a host on the local network counts as
// up when the system has just confirmed its link-layer address, unless other IPs
// share it, which means that a router answers for them (proxy ARP). The first
// address behind such a router can still count as up. That last check is available
// on Linux and Windows.
func Probe(ctx context.Context, ip string, timeoutMs int) bool {
	return probe(ctx, ip, timeoutMs, probePorts, osPing, osNeighborReachable)
}

func probe(
	ctx context.Context, ip string, timeoutMs int, tcpPorts []int,
	ping func(context.Context, string, int) bool,
	neighbor func(context.Context, string) bool,
) bool {
	if netutil.ValidateIPv4(ip) != nil || ctx.Err() != nil {
		return false
	}
	if timeoutMs <= 0 {
		timeoutMs = 1000
	}
	timeout := time.Duration(timeoutMs) * time.Millisecond

	probeCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var alive atomic.Bool
	confirm := func() {
		alive.Store(true)
		cancel() // one positive answer is enough: stop the other probes
	}

	var wg sync.WaitGroup
	pingDone := make(chan struct{})
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(pingDone)
		if ping(probeCtx, ip, timeoutMs) {
			confirm()
		}
	}()

	stagger := time.NewTimer(min(maxProbeStagger, timeout/4))
	defer stagger.Stop()
	select {
	case <-pingDone:
	case <-stagger.C:
	case <-probeCtx.Done():
	}

	if probeCtx.Err() == nil {
		for _, port := range tcpPorts {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if tcpAnswers(probeCtx, ip, port, timeout) {
					confirm()
				}
			}()
		}
	}
	wg.Wait()

	if alive.Load() {
		return true
	}
	return ctx.Err() == nil && neighbor(ctx, ip)
}

// tcpAnswers reports whether the host reacts to a TCP connection attempt.
func tcpAnswers(ctx context.Context, ip string, port int, timeout time.Duration) bool {
	dialer := net.Dialer{Timeout: timeout}
	conn, err := dialer.DialContext(ctx, "tcp4", net.JoinHostPort(ip, strconv.Itoa(port)))
	if err == nil {
		_ = conn.Close()
		return true
	}
	return errors.Is(err, syscall.ECONNREFUSED) || errors.Is(err, wsaeConnRefused)
}
