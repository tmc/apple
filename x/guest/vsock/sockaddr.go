package vsock

import (
	"encoding/binary"
	"fmt"
)

const (
	darwinSockaddrLen = 12
	linuxSockaddrLen  = 16
)

// marshalSockaddrDarwin encodes a into a 12-byte Darwin sockaddr_vm:
//
//	uint8  svm_len      (12)
//	uint8  svm_family   (AF_VSOCK = 40)
//	uint16 svm_reserved (0)
//	uint32 svm_port     (little-endian)
//	uint32 svm_cid      (little-endian)
func marshalSockaddrDarwin(a Addr) [darwinSockaddrLen]byte {
	var b [darwinSockaddrLen]byte
	b[0] = darwinSockaddrLen
	b[1] = afVsock
	binary.LittleEndian.PutUint32(b[4:8], a.Port)
	binary.LittleEndian.PutUint32(b[8:12], a.ContextID)
	return b
}

// unmarshalSockaddrDarwin decodes a Darwin sockaddr_vm into an Addr.
func unmarshalSockaddrDarwin(b []byte) (Addr, error) {
	if len(b) < darwinSockaddrLen {
		return Addr{}, fmt.Errorf("vsock: darwin sockaddr too short: %d bytes", len(b))
	}
	if b[0] < darwinSockaddrLen {
		return Addr{}, fmt.Errorf("vsock: invalid darwin sockaddr length %d", b[0])
	}
	if b[1] != afVsock {
		return Addr{}, fmt.Errorf("vsock: unexpected address family %d", b[1])
	}
	return Addr{
		Port:      binary.LittleEndian.Uint32(b[4:8]),
		ContextID: binary.LittleEndian.Uint32(b[8:12]),
	}, nil
}

// marshalSockaddrLinux encodes a into a 16-byte Linux sockaddr_vm:
//
//	uint16 svm_family   (AF_VSOCK = 40, little-endian)
//	uint16 svm_reserved (0)
//	uint32 svm_port     (little-endian)
//	uint32 svm_cid      (little-endian)
//	uint8  svm_zero[4]  (0)
func marshalSockaddrLinux(a Addr) [linuxSockaddrLen]byte {
	var b [linuxSockaddrLen]byte
	binary.LittleEndian.PutUint16(b[0:2], afVsock)
	binary.LittleEndian.PutUint32(b[4:8], a.Port)
	binary.LittleEndian.PutUint32(b[8:12], a.ContextID)
	return b
}

// unmarshalSockaddrLinux decodes a Linux sockaddr_vm into an Addr.
func unmarshalSockaddrLinux(b []byte) (Addr, error) {
	if len(b) < linuxSockaddrLen {
		return Addr{}, fmt.Errorf("vsock: linux sockaddr too short: %d bytes", len(b))
	}
	if fam := binary.LittleEndian.Uint16(b[0:2]); fam != afVsock {
		return Addr{}, fmt.Errorf("vsock: unexpected address family %d", fam)
	}
	return Addr{
		Port:      binary.LittleEndian.Uint32(b[4:8]),
		ContextID: binary.LittleEndian.Uint32(b[8:12]),
	}, nil
}
