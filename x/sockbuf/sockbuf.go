//go:build darwin

package sockbuf

import (
	"errors"
	"fmt"
	"syscall"
)

// MaxSockBuf reports the kern.ipc.maxsockbuf sysctl, the ceiling the kernel
// applies to SO_SNDBUF and SO_RCVBUF requests.
//
// A request larger than this value is silently truncated rather than
// rejected, so callers that need to distinguish "asked for too much" from
// "got what I asked for" should consult it before sizing.
func MaxSockBuf() (int, error) {
	v, err := syscall.SysctlUint32("kern.ipc.maxsockbuf")
	if err != nil {
		return 0, fmt.Errorf("sysctl kern.ipc.maxsockbuf: %w", err)
	}
	return int(v), nil
}

// SetRecvBuffer requests bytes for the socket's receive buffer and reports
// the size the kernel installed, which may be smaller than requested.
func SetRecvBuffer(fd, bytes int) (actual int, err error) {
	return setAndReport(fd, syscall.SO_RCVBUF, bytes)
}

// SetSendBuffer requests bytes for the socket's send buffer and reports the
// size the kernel installed, which may be smaller than requested.
func SetSendBuffer(fd, bytes int) (actual int, err error) {
	return setAndReport(fd, syscall.SO_SNDBUF, bytes)
}

// SetRecvBufferRawConn requests bytes for raw's receive buffer inside
// raw.Control and reports the size the kernel installed.
func SetRecvBufferRawConn(raw syscall.RawConn, bytes int) (actual int, err error) {
	return setRawConn(raw, syscall.SO_RCVBUF, bytes)
}

// SetSendBufferRawConn requests bytes for raw's send buffer inside
// raw.Control and reports the size the kernel installed.
func SetSendBufferRawConn(raw syscall.RawConn, bytes int) (actual int, err error) {
	return setRawConn(raw, syscall.SO_SNDBUF, bytes)
}

// SetRecvBufferConn requests bytes for conn's receive buffer (such as a
// *net.UDPConn or *net.TCPConn) and reports the size the kernel installed.
func SetRecvBufferConn(conn syscall.Conn, bytes int) (actual int, err error) {
	return setConn(conn, syscall.SO_RCVBUF, bytes)
}

// SetSendBufferConn requests bytes for conn's send buffer (such as a
// *net.UDPConn or *net.TCPConn) and reports the size the kernel installed.
func SetSendBufferConn(conn syscall.Conn, bytes int) (actual int, err error) {
	return setConn(conn, syscall.SO_SNDBUF, bytes)
}

func setConn(conn syscall.Conn, opt, bytes int) (int, error) {
	if conn == nil {
		return 0, errors.New("sockbuf: nil conn")
	}
	raw, err := conn.SyscallConn()
	if err != nil {
		return 0, fmt.Errorf("sockbuf: syscall conn: %w", err)
	}
	return setRawConn(raw, opt, bytes)
}

func setRawConn(raw syscall.RawConn, opt, bytes int) (int, error) {
	if raw == nil {
		return 0, errors.New("sockbuf: nil raw conn")
	}
	var (
		actual  int
		sockErr error
	)
	if err := raw.Control(func(fd uintptr) {
		actual, sockErr = setAndReport(int(fd), opt, bytes)
	}); err != nil {
		return 0, fmt.Errorf("sockbuf: raw conn control: %w", err)
	}
	if sockErr != nil {
		return 0, sockErr
	}
	return actual, nil
}

func setAndReport(fd, opt, bytes int) (int, error) {
	if err := syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, opt, bytes); err != nil {
		return 0, fmt.Errorf("setsockopt: %w", err)
	}
	actual, err := syscall.GetsockoptInt(fd, syscall.SOL_SOCKET, opt)
	if err != nil {
		return 0, fmt.Errorf("getsockopt: %w", err)
	}
	return actual, nil
}
