//go:build darwin

package vsock

const sockaddrLen = darwinSockaddrLen

func marshalSockaddr(a Addr) []byte {
	b := marshalSockaddrDarwin(a)
	return b[:]
}

func unmarshalSockaddr(b []byte) (Addr, error) {
	return unmarshalSockaddrDarwin(b)
}
