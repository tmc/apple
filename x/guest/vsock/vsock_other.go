//go:build !darwin && !linux

package vsock

import (
	"context"
	"net"
)

func dialContext(_ context.Context, cid, port uint32) (net.Conn, error) {
	return nil, &net.OpError{
		Op:   "dial",
		Net:  "vsock",
		Addr: &Addr{ContextID: cid, Port: port},
		Err:  ErrUnsupported,
	}
}

func listenCID(cid, port uint32) (net.Listener, error) {
	return nil, &net.OpError{
		Op:   "listen",
		Net:  "vsock",
		Addr: &Addr{ContextID: cid, Port: port},
		Err:  ErrUnsupported,
	}
}
