//go:build darwin && arm64

package network_test

import (
	"testing"

	"github.com/tmc/apple/swift/network"
)

func TestEndpointPortLive(t *testing.T) {
	port := network.NWEndpointPortHTTPS()
	if port == nil {
		t.Fatal("NWEndpointPortHTTPS returned nil")
	}
	defer port.Close()
	if got := port.RawValue(); got != 443 {
		t.Fatalf("HTTPS port raw value = %d, want 443", got)
	}
}

func TestIPv4LoopbackLive(t *testing.T) {
	addr := network.IPv4AddressLoopback()
	if addr == nil {
		t.Fatal("IPv4AddressLoopback returned nil")
	}
	defer addr.Close()
	if loopback, multicast := addr.IsLoopback(), addr.IsMulticast(); !loopback || multicast {
		t.Fatalf("IPv4 loopback predicates = (%v, %v), want (true, false)", loopback, multicast)
	}
}
