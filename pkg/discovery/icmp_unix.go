//go:build unix

package discovery

import (
	"context"
	"crypto/rand"
	"net"
	"os"
	"syscall"
	"time"
)

// openICMPSocket opens an unprivileged ICMP socket. Linux allows it for the
// groups in net.ipv4.ping_group_range, and macOS allows it for every user.
func openICMPSocket() (net.PacketConn, error) {
	syscall.ForkLock.RLock()
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, syscall.IPPROTO_ICMP)
	if err == nil {
		syscall.CloseOnExec(fd)
	}
	syscall.ForkLock.RUnlock()
	if err != nil {
		return nil, os.NewSyscallError("socket", err)
	}
	if err := syscall.SetNonblock(fd, true); err != nil {
		_ = syscall.Close(fd)
		return nil, os.NewSyscallError("setnonblock", err)
	}
	if err := syscall.Bind(fd, &syscall.SockaddrInet4{}); err != nil {
		_ = syscall.Close(fd)
		return nil, os.NewSyscallError("bind", err)
	}
	f := os.NewFile(uintptr(fd), "icmp")
	defer f.Close()
	return net.FilePacketConn(f)
}

// socketPing sends one echo request through an unprivileged ICMP socket.
// supported is false when the system does not allow such sockets.
func socketPing(ctx context.Context, ip string, timeout time.Duration) (alive, supported bool) {
	conn, err := openICMPSocket()
	if err != nil {
		return false, false
	}
	defer conn.Close()

	_ = conn.SetDeadline(time.Now().Add(timeout))
	stop := context.AfterFunc(ctx, func() { _ = conn.SetDeadline(time.Unix(1, 0)) })
	defer stop()

	// A random payload ties the reply to this request.
	payload := make([]byte, 16)
	if _, err := rand.Read(payload); err != nil {
		return false, false
	}
	dst := net.ParseIP(ip).To4()
	if _, err := conn.WriteTo(buildEchoRequest(0, 1, payload), &net.UDPAddr{IP: dst}); err != nil {
		return false, true
	}

	buf := make([]byte, 512)
	for {
		n, from, err := conn.ReadFrom(buf)
		if err != nil {
			return false, true
		}
		if addr, ok := from.(*net.UDPAddr); ok && addr.IP.Equal(dst) && isEchoReply(buf[:n], payload) {
			return true, true
		}
	}
}
