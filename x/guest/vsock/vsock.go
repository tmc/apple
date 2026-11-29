package vsock

import (
	"context"
	"errors"
	"fmt"
	"net"
)

// Well-known AF_VSOCK context identifiers (CIDs) and port values.
const (
	// CIDAny binds a listener to any available context ID (VMADDR_CID_ANY).
	CIDAny uint32 = 0xFFFFFFFF

	// CIDHypervisor addresses the hypervisor (VMADDR_CID_HYPERVISOR).
	CIDHypervisor uint32 = 0

	// CIDLocal addresses the local host for loopback vsock connections (VMADDR_CID_LOCAL).
	CIDLocal uint32 = 1

	// CIDHost addresses the host from within a guest VM (VMADDR_CID_HOST).
	CIDHost uint32 = 2

	// PortAny requests an ephemeral port when binding (VMADDR_PORT_ANY).
	PortAny uint32 = 0xFFFFFFFF
)

// afVsock is the AF_VSOCK address family number on both Darwin and Linux.
const afVsock = 40

// ErrUnsupported is returned on operating systems that do not support AF_VSOCK.
var ErrUnsupported = errors.New("vsock: unsupported platform")

// Addr represents an AF_VSOCK endpoint address.
type Addr struct {
	ContextID uint32
	Port      uint32
}

// Network returns the address's network name, "vsock".
func (Addr) Network() string { return "vsock" }

// String formats the address as "cid:port".
func (a Addr) String() string {
	return fmt.Sprintf("%d:%d", a.ContextID, a.Port)
}

// Dial connects to the given vsock context ID and port.
func Dial(cid, port uint32) (net.Conn, error) {
	return DialContext(context.Background(), cid, port)
}

// DialContext connects to the given vsock context ID and port, respecting
// cancellation and deadlines from ctx.
func DialContext(ctx context.Context, cid, port uint32) (net.Conn, error) {
	if ctx == nil {
		return nil, &net.OpError{
			Op:   "dial",
			Net:  "vsock",
			Addr: &Addr{ContextID: cid, Port: port},
			Err:  errors.New("nil context"),
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, &net.OpError{
			Op:   "dial",
			Net:  "vsock",
			Addr: &Addr{ContextID: cid, Port: port},
			Err:  err,
		}
	}
	return dialContext(ctx, cid, port)
}

// Listen announces on the given vsock port using [CIDAny].
func Listen(port uint32) (net.Listener, error) {
	return ListenCID(CIDAny, port)
}

// ListenCID announces on the given vsock context ID and port.
func ListenCID(cid, port uint32) (net.Listener, error) {
	return listenCID(cid, port)
}
