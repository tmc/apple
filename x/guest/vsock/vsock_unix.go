//go:build darwin || linux

package vsock

import (
	"context"
	"net"
	"os"
	"syscall"
	"time"
	"unsafe"
)

const listenBacklog = 128

func dialContext(ctx context.Context, cid, port uint32) (net.Conn, error) {
	target := Addr{ContextID: cid, Port: port}
	opErr := func(err error) error {
		return &net.OpError{
			Op:   "dial",
			Net:  "vsock",
			Addr: &Addr{ContextID: cid, Port: port},
			Err:  err,
		}
	}

	fd, err := syscall.Socket(afVsock, syscall.SOCK_STREAM, 0)
	if err != nil {
		return nil, opErr(err)
	}
	syscall.CloseOnExec(fd)
	if err := syscall.SetNonblock(fd, true); err != nil {
		syscall.Close(fd)
		return nil, opErr(err)
	}

	sa := marshalSockaddr(target)
	_, _, errno := syscall.Syscall(
		syscall.SYS_CONNECT,
		uintptr(fd),
		uintptr(unsafe.Pointer(&sa[0])),
		uintptr(len(sa)),
	)
	if errno != 0 && errno != syscall.EINPROGRESS {
		syscall.Close(fd)
		return nil, opErr(errno)
	}

	f := os.NewFile(uintptr(fd), "vsock")
	if errno == syscall.EINPROGRESS {
		if err := waitConnect(ctx, f); err != nil {
			f.Close()
			return nil, opErr(err)
		}
	}

	local, err := getsockname(fd)
	if err != nil {
		local = Addr{}
	}
	remote, err := getpeername(fd)
	if err != nil {
		remote = target
	}
	return &conn{
		file:   f,
		local:  local,
		remote: remote,
	}, nil
}

func waitConnect(ctx context.Context, f *os.File) error {
	raw, err := f.SyscallConn()
	if err != nil {
		return err
	}

	if deadline, ok := ctx.Deadline(); ok {
		if err := f.SetWriteDeadline(deadline); err != nil {
			return err
		}
		defer f.SetWriteDeadline(time.Time{})
	}

	stop := context.AfterFunc(ctx, func() {
		_ = f.SetWriteDeadline(time.Now())
	})
	defer func() {
		if !stop() {
			_ = f.SetWriteDeadline(time.Time{})
		}
	}()

	waited := false
	var sockErr int
	var getErr error
	werr := raw.Write(func(u uintptr) bool {
		if !waited {
			waited = true
			return false
		}
		sockErr, getErr = syscall.GetsockoptInt(int(u), syscall.SOL_SOCKET, syscall.SO_ERROR)
		return true
	})
	if werr != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		return werr
	}
	if getErr != nil {
		return getErr
	}
	if sockErr != 0 {
		return syscall.Errno(sockErr)
	}
	return nil
}

func listenCID(cid, port uint32) (net.Listener, error) {
	req := Addr{ContextID: cid, Port: port}
	opErr := func(err error) error {
		return &net.OpError{
			Op:   "listen",
			Net:  "vsock",
			Addr: &Addr{ContextID: cid, Port: port},
			Err:  err,
		}
	}

	fd, err := syscall.Socket(afVsock, syscall.SOCK_STREAM, 0)
	if err != nil {
		return nil, opErr(err)
	}
	syscall.CloseOnExec(fd)
	if err := syscall.SetNonblock(fd, true); err != nil {
		syscall.Close(fd)
		return nil, opErr(err)
	}

	sa := marshalSockaddr(req)
	if _, _, errno := syscall.Syscall(
		syscall.SYS_BIND,
		uintptr(fd),
		uintptr(unsafe.Pointer(&sa[0])),
		uintptr(len(sa)),
	); errno != 0 {
		syscall.Close(fd)
		return nil, opErr(errno)
	}

	if _, _, errno := syscall.Syscall(
		syscall.SYS_LISTEN,
		uintptr(fd),
		listenBacklog,
		0,
	); errno != 0 {
		syscall.Close(fd)
		return nil, opErr(errno)
	}

	local, err := getsockname(fd)
	if err != nil {
		local = req
	}
	return &listener{
		file: os.NewFile(uintptr(fd), "vsock"),
		addr: local,
	}, nil
}

func getsockname(fd int) (Addr, error) {
	var buf [sockaddrLen]byte
	n := uint32(len(buf))
	_, _, errno := syscall.Syscall(
		syscall.SYS_GETSOCKNAME,
		uintptr(fd),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&n)),
	)
	if errno != 0 {
		return Addr{}, errno
	}
	return unmarshalSockaddr(buf[:n])
}

func getpeername(fd int) (Addr, error) {
	var buf [sockaddrLen]byte
	n := uint32(len(buf))
	_, _, errno := syscall.Syscall(
		syscall.SYS_GETPEERNAME,
		uintptr(fd),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(unsafe.Pointer(&n)),
	)
	if errno != 0 {
		return Addr{}, errno
	}
	return unmarshalSockaddr(buf[:n])
}

type listener struct {
	file *os.File
	addr Addr
}

func (l *listener) Accept() (net.Conn, error) {
	raw, err := l.file.SyscallConn()
	if err != nil {
		return nil, &net.OpError{
			Op:   "accept",
			Net:  "vsock",
			Addr: &Addr{ContextID: l.addr.ContextID, Port: l.addr.Port},
			Err:  err,
		}
	}

	var (
		nfd     int
		peerBuf [sockaddrLen]byte
		peerLen uint32
		accErr  error
	)
	rerr := raw.Read(func(fd uintptr) bool {
		peerLen = uint32(len(peerBuf))
		r1, _, errno := syscall.Syscall(
			syscall.SYS_ACCEPT,
			fd,
			uintptr(unsafe.Pointer(&peerBuf[0])),
			uintptr(unsafe.Pointer(&peerLen)),
		)
		if errno != 0 {
			if errno == syscall.EAGAIN || errno == syscall.EWOULDBLOCK || errno == syscall.EINTR {
				return false
			}
			accErr = errno
			return true
		}
		nfd = int(r1)
		return true
	})
	if rerr != nil {
		return nil, &net.OpError{
			Op:   "accept",
			Net:  "vsock",
			Addr: &Addr{ContextID: l.addr.ContextID, Port: l.addr.Port},
			Err:  rerr,
		}
	}
	if accErr != nil {
		return nil, &net.OpError{
			Op:   "accept",
			Net:  "vsock",
			Addr: &Addr{ContextID: l.addr.ContextID, Port: l.addr.Port},
			Err:  accErr,
		}
	}

	syscall.CloseOnExec(nfd)
	if err := syscall.SetNonblock(nfd, true); err != nil {
		syscall.Close(nfd)
		return nil, &net.OpError{
			Op:   "accept",
			Net:  "vsock",
			Addr: &Addr{ContextID: l.addr.ContextID, Port: l.addr.Port},
			Err:  err,
		}
	}

	remote, err := unmarshalSockaddr(peerBuf[:peerLen])
	if err != nil {
		remote = Addr{}
	}
	local, err := getsockname(nfd)
	if err != nil {
		local = l.addr
	}
	return &conn{
		file:   os.NewFile(uintptr(nfd), "vsock"),
		local:  local,
		remote: remote,
	}, nil
}

func (l *listener) Close() error {
	return l.file.Close()
}

func (l *listener) Addr() net.Addr {
	return &Addr{ContextID: l.addr.ContextID, Port: l.addr.Port}
}

func (l *listener) SyscallConn() (syscall.RawConn, error) {
	return l.file.SyscallConn()
}

type conn struct {
	file   *os.File
	local  Addr
	remote Addr
}

func (c *conn) Read(b []byte) (int, error) {
	return c.file.Read(b)
}

func (c *conn) Write(b []byte) (int, error) {
	return c.file.Write(b)
}

func (c *conn) Close() error {
	return c.file.Close()
}

func (c *conn) CloseRead() error {
	return c.shutdown(syscall.SHUT_RD)
}

func (c *conn) CloseWrite() error {
	return c.shutdown(syscall.SHUT_WR)
}

func (c *conn) shutdown(how int) error {
	raw, err := c.file.SyscallConn()
	if err != nil {
		return err
	}
	var serr error
	if err := raw.Control(func(fd uintptr) {
		serr = syscall.Shutdown(int(fd), how)
	}); err != nil {
		return err
	}
	return serr
}

func (c *conn) LocalAddr() net.Addr {
	return &Addr{ContextID: c.local.ContextID, Port: c.local.Port}
}

func (c *conn) RemoteAddr() net.Addr {
	return &Addr{ContextID: c.remote.ContextID, Port: c.remote.Port}
}

func (c *conn) SetDeadline(t time.Time) error {
	return c.file.SetDeadline(t)
}

func (c *conn) SetReadDeadline(t time.Time) error {
	return c.file.SetReadDeadline(t)
}

func (c *conn) SetWriteDeadline(t time.Time) error {
	return c.file.SetWriteDeadline(t)
}

func (c *conn) SyscallConn() (syscall.RawConn, error) {
	return c.file.SyscallConn()
}
