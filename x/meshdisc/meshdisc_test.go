//go:build darwin

package meshdisc

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestTXTRecordRoundTrip(t *testing.T) {
	want := map[string]string{
		"id":     "node-0",
		"hw":     "Apple M3 Max 128GB",
		"tb":     "1",
		"ram_gb": "128",
		"empty":  "",
	}

	rec, err := encodeTXTRecord(want)
	if err != nil {
		t.Fatalf("encodeTXTRecord: %v", err)
	}
	defer rec.Release()

	got := decodeTXTRecord(rec)
	if len(got) != len(want) {
		t.Fatalf("decoded %d keys, want %d: got=%v", len(got), len(want), got)
	}
	for k, wv := range want {
		if gv, ok := got[k]; !ok || gv != wv {
			t.Errorf("TXT[%q] = %q (ok=%v), want %q", k, gv, ok, wv)
		}
	}
}

func TestNormalizeServiceType(t *testing.T) {
	cases := []struct {
		in      string
		want    string
		wantErr bool
	}{
		{in: "_meshdisc._tcp", want: "_meshdisc._tcp"},
		{in: "_meshdisc._tcp.", want: "_meshdisc._tcp"},
		{in: "_mesh._udp", want: "_mesh._udp"},
		{in: "", wantErr: true},
		{in: "meshdisc", wantErr: true},
	}
	for _, tc := range cases {
		got, err := normalizeServiceType(tc.in)
		if tc.wantErr {
			if err == nil {
				t.Errorf("normalizeServiceType(%q) = %q, want error", tc.in, got)
			}
			continue
		}
		if err != nil {
			t.Errorf("normalizeServiceType(%q) unexpected error: %v", tc.in, err)
			continue
		}
		if got != tc.want {
			t.Errorf("normalizeServiceType(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLocalLinks(t *testing.T) {
	links, err := LocalLinks()
	if err != nil {
		t.Fatalf("LocalLinks: %v", err)
	}
	if len(links) == 0 {
		t.Fatal("LocalLinks returned no interfaces")
	}

	var sawLoopback bool
	for _, l := range links {
		if l.Name == "" {
			t.Error("LinkInfo has empty Name")
		}
		if l.Kind == LinkLoopback {
			sawLoopback = true
		}
	}
	if !sawLoopback {
		t.Errorf("expected at least one loopback interface in %+v", links)
	}
}

func TestBuildRendezvousConfig(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		if _, err := BuildRendezvousConfig(nil); err == nil {
			t.Fatal("expected error for empty peers")
		}
	})

	t.Run("thunderbolt_mesh_deterministic", func(t *testing.T) {
		peersA := []PeerInfo{
			{ID: "node-b", Name: "studio-b", Host: "169.254.1.2", Port: 7002, Thunderbolt: true},
			{ID: "node-a", Name: "studio-a", Host: "169.254.1.1", Port: 7001, Thunderbolt: true},
			// Duplicate ID should be deduplicated.
			{ID: "node-a", Name: "studio-a", Host: "169.254.1.1", Port: 7001, Thunderbolt: true},
		}
		peersB := []PeerInfo{peersA[1], peersA[0]}

		cfgA, err := BuildRendezvousConfig(peersA)
		if err != nil {
			t.Fatalf("BuildRendezvousConfig(peersA): %v", err)
		}
		cfgB, err := BuildRendezvousConfig(peersB)
		if err != nil {
			t.Fatalf("BuildRendezvousConfig(peersB): %v", err)
		}

		if cfgA.WorldSize != 2 || cfgB.WorldSize != 2 {
			t.Fatalf("WorldSize = (%d, %d), want (2, 2)", cfgA.WorldSize, cfgB.WorldSize)
		}
		if cfgA.Coordinator != "169.254.1.1:7001" || cfgA.Coordinator != cfgB.Coordinator {
			t.Fatalf("Coordinator = (%q, %q), want 169.254.1.1:7001", cfgA.Coordinator, cfgB.Coordinator)
		}
		if !cfgA.ThunderboltMesh || cfgA.Backend != "jaccl" {
			t.Fatalf("got ThunderboltMesh=%v Backend=%q, want true/jaccl", cfgA.ThunderboltMesh, cfgA.Backend)
		}
		if cfgA.Ranks[0].Rank != 0 || !cfgA.Ranks[0].Coordinator || cfgA.Ranks[1].Rank != 1 {
			t.Fatalf("unexpected ranks: %+v", cfgA.Ranks)
		}
	})

	t.Run("explicit_rank_and_mixed_transport", func(t *testing.T) {
		peers := []PeerInfo{
			{ID: "alpha", Name: "alpha", Host: "10.0.0.1", Port: 9000, Thunderbolt: false, TXT: map[string]string{"rank": "1"}},
			{ID: "zeta", Name: "zeta", Host: "10.0.0.2", Port: 9001, Thunderbolt: true, TXT: map[string]string{"rank": "0"}},
		}
		cfg, err := BuildRendezvousConfig(peers)
		if err != nil {
			t.Fatalf("BuildRendezvousConfig: %v", err)
		}
		if cfg.CoordinatorID != "zeta" {
			t.Fatalf("CoordinatorID = %q, want zeta (explicit rank 0)", cfg.CoordinatorID)
		}
		if cfg.ThunderboltMesh {
			t.Fatal("expected ThunderboltMesh=false for mixed cluster")
		}
		if cfg.Backend != "ring" {
			t.Fatalf("Backend = %q, want ring", cfg.Backend)
		}
	})
}

func TestAdvertiseAndBrowseRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	instanceName := fmt.Sprintf("meshdisc-test-%d-%d", os.Getpid(), time.Now().UnixNano()%100000)
	wantID := "id-" + instanceName
	wantHW := "Apple Silicon Test"

	adv, err := Advertise(ctx, DefaultServiceType, PeerInfo{
		ID:          wantID,
		Name:        instanceName,
		Hardware:    wantHW,
		Thunderbolt: true,
		TXT: map[string]string{
			"role":   "worker",
			"ram_gb": "64",
		},
	})
	if err != nil {
		t.Fatalf("Advertise: %v", err)
	}
	defer adv.Close()

	if adv.Port() == 0 {
		t.Fatal("Advertiser.Port() = 0, want ephemeral non-zero port")
	}
	t.Logf("advertised %s on port %d", instanceName, adv.Port())

	browser, err := Browse(ctx, DefaultServiceType)
	if err != nil {
		t.Fatalf("Browse: %v", err)
	}
	defer browser.Close()

	var found PeerInfo
	var matched bool
	for !matched {
		select {
		case ev, ok := <-browser.Events():
			if !ok {
				t.Fatal("browser events channel closed before discovering advertised peer")
			}
			t.Logf("event=%s name=%q id=%q port=%d iface=%q txt=%v",
				ev.Kind, ev.Peer.Name, ev.Peer.ID, ev.Peer.Port, ev.Peer.Interface, ev.Peer.TXT)
			if ev.Kind != EventRemoved && ev.Peer.Name == instanceName && ev.Peer.Port == adv.Port() {
				found = ev.Peer
				matched = true
			}
		case <-ctx.Done():
			t.Fatalf("timed out waiting to discover %q (snapshot=%+v)", instanceName, browser.Snapshot())
		}
	}

	if found.ID != wantID {
		t.Errorf("discovered ID = %q, want %q", found.ID, wantID)
	}
	if found.Hardware != wantHW {
		t.Errorf("discovered Hardware = %q, want %q", found.Hardware, wantHW)
	}
	if !found.Thunderbolt {
		t.Error("discovered Thunderbolt = false, want true")
	}
	if found.TXT["role"] != "worker" || found.TXT["ram_gb"] != "64" {
		t.Errorf("unexpected TXT metadata: %v", found.TXT)
	}

	snap := browser.Snapshot()
	if len(snap) == 0 {
		t.Fatal("Browser.Snapshot() returned empty slice after discovery")
	}
	cfg, err := BuildRendezvousConfig(snap)
	if err != nil {
		t.Fatalf("BuildRendezvousConfig(snapshot): %v", err)
	}
	if cfg.WorldSize < 1 || cfg.Coordinator == "" {
		t.Fatalf("unexpected RendezvousConfig: %+v", cfg)
	}
}
