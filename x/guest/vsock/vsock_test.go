package vsock

import (
	"bytes"
	"context"
	"errors"
	"net"
	"testing"
	"time"
)

var (
	_ net.Addr = Addr{}
	_ net.Addr = (*Addr)(nil)
)

func TestAddr(t *testing.T) {
	tests := []struct {
		name string
		addr Addr
		want string
	}{
		{
			name: "host",
			addr: Addr{ContextID: CIDHost, Port: 1024},
			want: "2:1024",
		},
		{
			name: "hypervisor",
			addr: Addr{ContextID: CIDHypervisor, Port: 0},
			want: "0:0",
		},
		{
			name: "local",
			addr: Addr{ContextID: CIDLocal, Port: 5000},
			want: "1:5000",
		},
		{
			name: "any",
			addr: Addr{ContextID: CIDAny, Port: PortAny},
			want: "4294967295:4294967295",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.addr.Network(); got != "vsock" {
				t.Errorf("Network() = %q, want %q", got, "vsock")
			}
			if got := tt.addr.String(); got != tt.want {
				t.Errorf("String() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestMarshalUnmarshalSockaddrDarwin(t *testing.T) {
	tests := []struct {
		name string
		addr Addr
		want [darwinSockaddrLen]byte
	}{
		{
			name: "host port 1024",
			addr: Addr{ContextID: CIDHost, Port: 1024},
			want: [darwinSockaddrLen]byte{
				12, afVsock, 0, 0,
				0x00, 0x04, 0x00, 0x00,
				0x02, 0x00, 0x00, 0x00,
			},
		},
		{
			name: "any cid port 0x12345678",
			addr: Addr{ContextID: CIDAny, Port: 0x12345678},
			want: [darwinSockaddrLen]byte{
				12, afVsock, 0, 0,
				0x78, 0x56, 0x34, 0x12,
				0xff, 0xff, 0xff, 0xff,
			},
		},
		{
			name: "zero addr",
			addr: Addr{},
			want: [darwinSockaddrLen]byte{
				12, afVsock, 0, 0,
				0, 0, 0, 0,
				0, 0, 0, 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := marshalSockaddrDarwin(tt.addr)
			if !bytes.Equal(raw[:], tt.want[:]) {
				t.Fatalf("marshalSockaddrDarwin(%v) = %x, want %x", tt.addr, raw, tt.want)
			}
			got, err := unmarshalSockaddrDarwin(raw[:])
			if err != nil {
				t.Fatalf("unmarshalSockaddrDarwin() error = %v", err)
			}
			if got != tt.addr {
				t.Errorf("unmarshalSockaddrDarwin() = %+v, want %+v", got, tt.addr)
			}
		})
	}
}

func TestMarshalUnmarshalSockaddrLinux(t *testing.T) {
	tests := []struct {
		name string
		addr Addr
		want [linuxSockaddrLen]byte
	}{
		{
			name: "host port 1024",
			addr: Addr{ContextID: CIDHost, Port: 1024},
			want: [linuxSockaddrLen]byte{
				afVsock, 0, 0, 0,
				0x00, 0x04, 0x00, 0x00,
				0x02, 0x00, 0x00, 0x00,
				0, 0, 0, 0,
			},
		},
		{
			name: "any cid port 0x12345678",
			addr: Addr{ContextID: CIDAny, Port: 0x12345678},
			want: [linuxSockaddrLen]byte{
				afVsock, 0, 0, 0,
				0x78, 0x56, 0x34, 0x12,
				0xff, 0xff, 0xff, 0xff,
				0, 0, 0, 0,
			},
		},
		{
			name: "zero addr",
			addr: Addr{},
			want: [linuxSockaddrLen]byte{
				afVsock, 0, 0, 0,
				0, 0, 0, 0,
				0, 0, 0, 0,
				0, 0, 0, 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw := marshalSockaddrLinux(tt.addr)
			if !bytes.Equal(raw[:], tt.want[:]) {
				t.Fatalf("marshalSockaddrLinux(%v) = %x, want %x", tt.addr, raw, tt.want)
			}
			got, err := unmarshalSockaddrLinux(raw[:])
			if err != nil {
				t.Fatalf("unmarshalSockaddrLinux() error = %v", err)
			}
			if got != tt.addr {
				t.Errorf("unmarshalSockaddrLinux() = %+v, want %+v", got, tt.addr)
			}
		})
	}
}

func TestUnmarshalSockaddrErrors(t *testing.T) {
	darwinTests := []struct {
		name string
		in   []byte
	}{
		{name: "empty", in: nil},
		{name: "short", in: make([]byte, darwinSockaddrLen-1)},
		{name: "bad len field", in: []byte{4, afVsock, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
		{name: "wrong family", in: []byte{12, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
	}
	for _, tt := range darwinTests {
		t.Run("darwin/"+tt.name, func(t *testing.T) {
			if _, err := unmarshalSockaddrDarwin(tt.in); err == nil {
				t.Errorf("unmarshalSockaddrDarwin(%x) succeeded, want error", tt.in)
			}
		})
	}

	linuxTests := []struct {
		name string
		in   []byte
	}{
		{name: "empty", in: nil},
		{name: "short", in: make([]byte, linuxSockaddrLen-1)},
		{name: "wrong family", in: []byte{2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}},
	}
	for _, tt := range linuxTests {
		t.Run("linux/"+tt.name, func(t *testing.T) {
			if _, err := unmarshalSockaddrLinux(tt.in); err == nil {
				t.Errorf("unmarshalSockaddrLinux(%x) succeeded, want error", tt.in)
			}
		})
	}
}

func TestDialContextErrors(t *testing.T) {
	t.Run("nil context", func(t *testing.T) {
		var nilCtx context.Context
		_, err := DialContext(nilCtx, CIDHost, 1024)
		if err == nil {
			t.Fatal("DialContext(nil) succeeded, want error")
		}
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			t.Fatalf("error type = %T, want *net.OpError", err)
		}
		if opErr.Op != "dial" || opErr.Net != "vsock" {
			t.Errorf("OpError = %+v, want Op=dial Net=vsock", opErr)
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err := DialContext(ctx, CIDHost, 1024)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("DialContext(canceled) error = %v, want context.Canceled", err)
		}
		var opErr *net.OpError
		if !errors.As(err, &opErr) {
			t.Fatalf("error type = %T, want *net.OpError", err)
		}
		if opErr.Addr == nil || opErr.Addr.String() != "2:1024" {
			t.Errorf("OpError.Addr = %v, want 2:1024", opErr.Addr)
		}
	})

	t.Run("expired deadline", func(t *testing.T) {
		ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancel()
		_, err := DialContext(ctx, CIDLocal, 2048)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("DialContext(expired) error = %v, want context.DeadlineExceeded", err)
		}
	})
}
