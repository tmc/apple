// Package vsock provides stream connections and listeners over AF_VSOCK sockets
// on Darwin and Linux without CGo or external dependencies.
//
// AF_VSOCK is the standard host-guest virtual socket address family used by
// Apple Virtualization.framework and Linux KVM/virtio-vsock. Each endpoint is
// addressed by a 32-bit context identifier (CID) and a 32-bit port ([Addr]).
//
// Basic usage:
//
//	ln, err := vsock.Listen(1024)
//	if err != nil {
//		return err
//	}
//	defer ln.Close()
//
//	conn, err := vsock.Dial(vsock.CIDHost, 1024)
//	if err != nil {
//		return err
//	}
//	defer conn.Close()
//
// On Darwin, sockaddr_vm is 12 bytes with a leading length byte; on Linux,
// sockaddr_vm is 16 bytes without a length prefix. This package handles both
// layouts transparently using only the Go standard library. On other platforms,
// [Dial], [DialContext], [Listen], and [ListenCID] return [ErrUnsupported].
package vsock
