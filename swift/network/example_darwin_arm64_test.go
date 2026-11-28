//go:build darwin && arm64

package network_test

import (
	"fmt"

	"github.com/tmc/apple/swift/network"
)

func ExampleNWEndpointPortHTTPS() {
	port := network.NWEndpointPortHTTPS()
	defer port.Close()

	fmt.Println(port.RawValue())
	// Output: 443
}
