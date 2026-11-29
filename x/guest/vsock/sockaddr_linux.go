//go:build linux

package vsock

const sockaddrLen = linuxSockaddrLen

func marshalSockaddr(a Addr) []byte {
	b := marshalSockaddrLinux(a)
	return b[:]
}

func unmarshalSockaddr(b []byte) (Addr, error) {
	return unmarshalSockaddrLinux(b)
}
