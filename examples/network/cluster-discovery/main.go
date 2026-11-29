//go:build darwin

// Command cluster-discovery demonstrates zero-configuration Bonjour peer
// discovery, local Thunderbolt/LAN interface inspection, and deterministic
// rendezvous planning using github.com/tmc/apple/x/meshdisc.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/tmc/apple/x/meshdisc"
)

type runConfig struct {
	ServiceType string
	Name        string
	ID          string
	Rank        string
	Duration    time.Duration
	JSON        bool
}

type runResult struct {
	Local      meshdisc.PeerInfo         `json:"local"`
	Links      []meshdisc.LinkInfo       `json:"links"`
	Peers      []meshdisc.PeerInfo       `json:"peers"`
	Rendezvous meshdisc.RendezvousConfig `json:"rendezvous"`
}

func main() {
	var cfg runConfig
	flag.StringVar(&cfg.ServiceType, "service", meshdisc.DefaultServiceType, "Bonjour service type to advertise and browse")
	flag.StringVar(&cfg.Name, "name", "", "Bonjour instance name (default: hostname)")
	flag.StringVar(&cfg.ID, "id", "", "node identifier (default: instance name)")
	flag.StringVar(&cfg.Rank, "rank", "", "optional explicit rank hint in TXT record")
	flag.DurationVar(&cfg.Duration, "duration", 2*time.Second, "how long to browse for LAN/local peers")
	flag.BoolVar(&cfg.JSON, "json", false, "emit machine-readable JSON output")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	res, err := discoverCluster(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}

	if cfg.JSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(res); err != nil {
			log.Fatal(err)
		}
		return
	}

	printHumanReport(res)
}

func discoverCluster(ctx context.Context, cfg runConfig) (runResult, error) {
	if cfg.ServiceType == "" {
		cfg.ServiceType = meshdisc.DefaultServiceType
	}
	if cfg.Duration <= 0 {
		cfg.Duration = 2 * time.Second
	}

	links, err := meshdisc.LocalLinks()
	if err != nil {
		return runResult{}, fmt.Errorf("local links: %w", err)
	}

	hw, ramGB := detectHardware()
	tbLinks := thunderboltLinkNames(links)
	hasTB := len(tbLinks) > 0

	name := cfg.Name
	if name == "" {
		if h, err := os.Hostname(); err == nil && h != "" {
			name = strings.TrimSuffix(h, ".local")
		} else {
			name = "mac-node"
		}
	}
	id := cfg.ID
	if id == "" {
		id = name
	}

	txt := map[string]string{
		"arch":   runtime.GOARCH,
		"cpus":   strconv.Itoa(runtime.NumCPU()),
		"ram_gb": strconv.Itoa(ramGB),
	}
	if hasTB {
		txt["tb_links"] = strings.Join(tbLinks, ",")
	}
	if cfg.Rank != "" {
		txt["rank"] = cfg.Rank
	}

	adv, err := meshdisc.Advertise(ctx, cfg.ServiceType, meshdisc.PeerInfo{
		ID:          id,
		Name:        name,
		Hardware:    hw,
		Thunderbolt: hasTB,
		TXT:         txt,
	})
	if err != nil {
		return runResult{}, fmt.Errorf("advertise: %w", err)
	}
	defer adv.Close()

	browseCtx, cancelBrowse := context.WithTimeout(ctx, cfg.Duration)
	defer cancelBrowse()

	browser, err := meshdisc.Browse(browseCtx, cfg.ServiceType)
	if err != nil {
		return runResult{}, fmt.Errorf("browse: %w", err)
	}
	defer browser.Close()

	// Drain discovery events until browseCtx expires or is cancelled.
	for range browser.Events() {
	}

	peers := browser.Snapshot()
	if len(peers) == 0 {
		peers = []meshdisc.PeerInfo{adv.Info()}
	}

	rendezvous, err := meshdisc.BuildRendezvousConfig(peers)
	if err != nil {
		return runResult{}, fmt.Errorf("build rendezvous: %w", err)
	}

	return runResult{
		Local:      adv.Info(),
		Links:      links,
		Peers:      peers,
		Rendezvous: rendezvous,
	}, nil
}

func detectHardware() (hardware string, ramGB int) {
	brand, _ := syscall.Sysctl("machdep.cpu.brand_string")
	brand = strings.TrimSpace(brand)
	if brand == "" {
		brand = "Apple Silicon (" + runtime.GOARCH + ")"
	}
	if out, err := exec.Command("sysctl", "-n", "hw.memsize").Output(); err == nil {
		if bytes, err := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64); err == nil {
			ramGB = int(bytes / (1024 * 1024 * 1024))
		}
	}
	if ramGB > 0 {
		return fmt.Sprintf("%s (%dGB)", brand, ramGB), ramGB
	}
	return brand, 0
}

func thunderboltLinkNames(links []meshdisc.LinkInfo) []string {
	var names []string
	for _, l := range links {
		if l.Thunderbolt {
			names = append(names, l.Name)
		}
	}
	sort.Strings(names)
	return names
}

func printHumanReport(res runResult) {
	fmt.Printf("Cluster Discovery (%s)\n", meshdisc.DefaultServiceType)
	fmt.Printf("  Local node : %s (id=%s)\n", res.Local.Name, res.Local.ID)
	fmt.Printf("  Hardware   : %s\n", res.Local.Hardware)
	fmt.Printf("  Endpoint   : %s:%d (domain=%s)\n", res.Local.Host, res.Local.Port, res.Local.Domain)
	fmt.Println()

	fmt.Println("Local Links (up or Thunderbolt):")
	for _, l := range res.Links {
		if !l.Up && !l.Thunderbolt {
			continue
		}
		if len(l.IPv4) == 0 && len(l.IPv6) == 0 && !l.Thunderbolt {
			continue
		}
		addrs := append(append([]string(nil), l.IPv4...), l.IPv6...)
		if len(addrs) == 0 {
			addrs = []string{"(no ip)"}
		}
		flags := string(l.Kind)
		if l.Thunderbolt {
			flags += ",tb"
		}
		if l.RDMA {
			flags += ",rdma"
		}
		if l.NWType != "" {
			flags += ",nw:" + l.NWType
		}
		fmt.Printf("  %-10s %-24s mtu=%-5d up=%-5v %s\n",
			l.Name, flags, l.MTU, l.Up, strings.Join(addrs, ", "))
	}
	fmt.Println()

	fmt.Printf("Discovered Peers (%d):\n", len(res.Peers))
	for _, p := range res.Peers {
		fmt.Printf("  - %s (id=%s host=%s:%d iface=%s tb=%v hw=%q)\n",
			p.Name, p.ID, p.Host, p.Port, p.Interface, p.Thunderbolt, p.Hardware)
		if len(p.TXT) > 0 {
			keys := make([]string, 0, len(p.TXT))
			for k := range p.TXT {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			parts := make([]string, 0, len(keys))
			for _, k := range keys {
				parts = append(parts, fmt.Sprintf("%s=%s", k, p.TXT[k]))
			}
			fmt.Printf("    TXT: %s\n", strings.Join(parts, " "))
		}
	}
	fmt.Println()

	fmt.Println("Rendezvous Plan:")
	fmt.Printf("  Coordinator : %s (id=%s)\n", res.Rendezvous.Coordinator, res.Rendezvous.CoordinatorID)
	fmt.Printf("  Backend     : %s (thunderbolt_mesh=%v world_size=%d)\n",
		res.Rendezvous.Backend, res.Rendezvous.ThunderboltMesh, res.Rendezvous.WorldSize)
	for _, r := range res.Rendezvous.Ranks {
		role := "worker"
		if r.Coordinator {
			role = "coordinator"
		}
		fmt.Printf("  rank %d      : %-11s id=%s addr=%s\n", r.Rank, role, r.Peer.ID, r.Address)
	}
}
