// Command call3smoke is a fixture for TestRDMACall3ProductionLink. It verifies
// that linking rdma into a main package builds and initializes cleanly.
//
// It lives under testdata so it is not part of ./... and ships no command.
package main

import (
	"fmt"

	_ "github.com/tmc/apple/rdma"
)

func main() {
	// TestRDMACall3ProductionLink asserts on this exact line, so that a binary
	// which links but traps at startup is distinguishable from one that runs.
	fmt.Println("rdma Call3 trampoline: available")
}
