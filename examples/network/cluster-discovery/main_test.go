//go:build darwin

package main

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/tmc/apple/x/meshdisc"
)

func TestClusterDiscoverySelfRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	nodeName := fmt.Sprintf("cluster-demo-%d-%d", os.Getpid(), time.Now().UnixNano()%100000)
	res, err := discoverCluster(ctx, runConfig{
		ServiceType: meshdisc.DefaultServiceType,
		Name:        nodeName,
		ID:          "id-" + nodeName,
		Rank:        "0",
		Duration:    2 * time.Second,
	})
	if err != nil {
		t.Fatalf("discoverCluster: %v", err)
	}

	if res.Local.Port == 0 {
		t.Fatal("expected non-zero local listener port")
	}
	if len(res.Links) == 0 {
		t.Fatal("expected at least one local network link")
	}

	var sawSelf bool
	for _, p := range res.Peers {
		if p.Name == nodeName {
			sawSelf = true
			if p.ID != "id-"+nodeName {
				t.Errorf("self peer ID = %q, want %q", p.ID, "id-"+nodeName)
			}
			if p.Port != res.Local.Port {
				t.Errorf("self peer Port = %d, want %d", p.Port, res.Local.Port)
			}
			if p.TXT["rank"] != "0" {
				t.Errorf("self peer TXT[rank] = %q, want 0", p.TXT["rank"])
			}
			if p.TXT["arch"] == "" || p.TXT["cpus"] == "" {
				t.Errorf("expected arch/cpus in self peer TXT, got %v", p.TXT)
			}
		}
	}
	if !sawSelf {
		t.Fatalf("did not discover self %q via Bonjour browse (peers=%+v)", nodeName, res.Peers)
	}

	if res.Rendezvous.WorldSize < 1 || res.Rendezvous.Coordinator == "" {
		t.Fatalf("invalid rendezvous config: %+v", res.Rendezvous)
	}
}
