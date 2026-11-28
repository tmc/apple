//go:build darwin

package sockbuf

import (
	"net"
	"syscall"
	"testing"
)

func TestMaxSockBuf(t *testing.T) {
	max, err := MaxSockBuf()
	if err != nil {
		t.Fatalf("MaxSockBuf: %v", err)
	}
	if max <= 0 {
		t.Fatalf("MaxSockBuf = %d, want > 0", max)
	}
	t.Logf("kern.ipc.maxsockbuf = %d", max)
}

func TestSetRecvBufferReportsClamp(t *testing.T) {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_DGRAM, 0)
	if err != nil {
		t.Fatalf("socket: %v", err)
	}
	defer syscall.Close(fd)

	max, err := MaxSockBuf()
	if err != nil {
		t.Fatalf("MaxSockBuf: %v", err)
	}

	// Ask for more than the ceiling: setsockopt fails with ENOBUFS on some
	// releases and silently clamps on others. Either way the caller must end
	// up knowing the installed size, so try the oversized request first and
	// fall back to the ceiling itself.
	actual, err := SetRecvBuffer(fd, max+1<<20)
	if err != nil {
		actual, err = SetRecvBuffer(fd, max)
		if err != nil {
			t.Fatalf("SetRecvBuffer(max): %v", err)
		}
	}
	if actual <= 0 {
		t.Fatalf("SetRecvBuffer reported %d, want > 0", actual)
	}
	if actual > max {
		t.Errorf("installed %d exceeds kern.ipc.maxsockbuf %d", actual, max)
	}
	t.Logf("requested > max, kernel installed %d (ceiling %d)", actual, max)

	// A modest request should be visible via read-back too.
	small, err := SetSendBuffer(fd, 64<<10)
	if err != nil {
		t.Fatalf("SetSendBuffer: %v", err)
	}
	if small < 64<<10 {
		t.Errorf("SetSendBuffer(64KiB) installed %d, want >= 64KiB", small)
	}
}

func TestRawConnAndNetConns(t *testing.T) {
	if _, err := SetRecvBufferRawConn(nil, 64<<10); err == nil {
		t.Error("SetRecvBufferRawConn(nil) = nil, want error")
	}
	if _, err := SetSendBufferConn(nil, 64<<10); err == nil {
		t.Error("SetSendBufferConn(nil) = nil, want error")
	}

	// *net.UDPConn via syscall.RawConn and syscall.Conn
	uc, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatalf("ListenUDP: %v", err)
	}
	defer uc.Close()

	uraw, err := uc.SyscallConn()
	if err != nil {
		t.Fatalf("UDP SyscallConn: %v", err)
	}
	if got, err := SetRecvBufferRawConn(uraw, 64<<10); err != nil || got < 64<<10 {
		t.Errorf("SetRecvBufferRawConn(UDP, 64KiB) = (%d, %v), want (>= 64KiB, nil)", got, err)
	}
	if got, err := SetSendBufferRawConn(uraw, 64<<10); err != nil || got < 64<<10 {
		t.Errorf("SetSendBufferRawConn(UDP, 64KiB) = (%d, %v), want (>= 64KiB, nil)", got, err)
	}
	if got, err := SetRecvBufferConn(uc, 128<<10); err != nil || got < 128<<10 {
		t.Errorf("SetRecvBufferConn(UDP, 128KiB) = (%d, %v), want (>= 128KiB, nil)", got, err)
	}

	// *net.TCPConn via syscall.Conn
	ln, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatalf("ListenTCP: %v", err)
	}
	defer ln.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		if c, err := ln.AcceptTCP(); err == nil {
			c.Close()
		}
	}()

	tc, err := net.DialTCP("tcp4", nil, ln.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatalf("DialTCP: %v", err)
	}
	defer tc.Close()
	<-done

	if got, err := SetRecvBufferConn(tc, 64<<10); err != nil || got < 64<<10 {
		t.Errorf("SetRecvBufferConn(TCP, 64KiB) = (%d, %v), want (>= 64KiB, nil)", got, err)
	}
	if got, err := SetSendBufferConn(tc, 64<<10); err != nil || got < 64<<10 {
		t.Errorf("SetSendBufferConn(TCP, 64KiB) = (%d, %v), want (>= 64KiB, nil)", got, err)
	}
}
