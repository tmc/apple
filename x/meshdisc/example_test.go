//go:build darwin

package meshdisc_test

import (
	"fmt"
	"log"

	"github.com/tmc/apple/x/meshdisc"
)

func ExampleBuildRendezvousConfig() {
	peers := []meshdisc.PeerInfo{
		{
			ID:          "node-b",
			Name:        "mac-studio-b",
			Host:        "169.254.10.2",
			Port:        7778,
			Thunderbolt: true,
			Hardware:    "Apple M3 Ultra 256GB",
		},
		{
			ID:          "node-a",
			Name:        "mac-studio-a",
			Host:        "169.254.10.1",
			Port:        7777,
			Thunderbolt: true,
			Hardware:    "Apple M3 Ultra 256GB",
		},
	}

	cfg, err := meshdisc.BuildRendezvousConfig(peers)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("coordinator=%s backend=%s world_size=%d\n", cfg.Coordinator, cfg.Backend, cfg.WorldSize)
	for _, r := range cfg.Ranks {
		fmt.Printf("rank=%d id=%s addr=%s\n", r.Rank, r.Peer.ID, r.Address)
	}
	// Output:
	// coordinator=169.254.10.1:7777 backend=jaccl world_size=2
	// rank=0 id=node-a addr=169.254.10.1:7777
	// rank=1 id=node-b addr=169.254.10.2:7778
}
