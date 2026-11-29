//go:build darwin

package meshdisc

import (
	"errors"
	"fmt"
	"net"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	applenetwork "github.com/tmc/apple/network"
	"github.com/tmc/apple/objc"
)

// LinkKind classifies a local network interface for mesh transport selection.
type LinkKind string

const (
	LinkThunderbolt LinkKind = "thunderbolt"
	LinkEthernet    LinkKind = "ethernet"
	LinkWiFi        LinkKind = "wifi"
	LinkLoopback    LinkKind = "loopback"
	LinkOther       LinkKind = "other"
)

// LinkInfo describes a local network interface observed via net.Interfaces
// and Network.framework's nw_path_monitor.
type LinkInfo struct {
	Name         string   `json:"name"`
	Index        int      `json:"index"`
	Kind         LinkKind `json:"kind"`
	NWType       string   `json:"nw_type,omitempty"`
	HardwareAddr string   `json:"hardware_addr,omitempty"`
	MTU          int      `json:"mtu"`
	Up           bool     `json:"up"`
	Running      bool     `json:"running"`
	PointToPoint bool     `json:"point_to_point,omitempty"`
	Thunderbolt  bool     `json:"thunderbolt,omitempty"`
	RDMA         bool     `json:"rdma,omitempty"`
	RDMADevices  []string `json:"rdma_devices,omitempty"`
	IPv4         []string `json:"ipv4,omitempty"`
	IPv6         []string `json:"ipv6,omitempty"`
}

// LocalLinks inspects local network interfaces using net.Interfaces,
// Network.framework's nw_path_monitor, and a non-invasive /dev RDMA device probe.
//
// Thunderbolt bridges (such as bridge0 and en* Thunderbolt ports) are identified
// separately from Wi-Fi, wired Ethernet, and loopback interfaces.
func LocalLinks() ([]LinkInfo, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("meshdisc: net.Interfaces: %w", err)
	}

	nwTypes := probeNWPathInterfaces(300 * time.Millisecond)
	rdmaDevs := probeRDMADevices()

	links := make([]LinkInfo, 0, len(ifaces))
	for _, iface := range ifaces {
		addrs, _ := iface.Addrs()
		var ipv4s, ipv6s []string
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil {
				continue
			}
			if v4 := ip.To4(); v4 != nil {
				ipv4s = append(ipv4s, v4.String())
			} else {
				ipv6s = append(ipv6s, ip.String())
			}
		}

		nwType, hasNW := nwTypes[iface.Name]
		nwTypeStr := nwInterfaceTypeLabel(nwType, hasNW)
		kind, tb := classifyInterface(iface, nwType, hasNW)

		info := LinkInfo{
			Name:         iface.Name,
			Index:        iface.Index,
			Kind:         kind,
			NWType:       nwTypeStr,
			HardwareAddr: iface.HardwareAddr.String(),
			MTU:          iface.MTU,
			Up:           iface.Flags&net.FlagUp != 0,
			Running:      iface.Flags&net.FlagRunning != 0,
			PointToPoint: iface.Flags&net.FlagPointToPoint != 0,
			Thunderbolt:  tb,
			IPv4:         ipv4s,
			IPv6:         ipv6s,
		}
		if tb && len(rdmaDevs) > 0 {
			info.RDMA = true
			info.RDMADevices = append([]string(nil), rdmaDevs...)
		}
		links = append(links, info)
	}

	sort.Slice(links, func(i, j int) bool {
		if links[i].Thunderbolt != links[j].Thunderbolt {
			return links[i].Thunderbolt
		}
		if links[i].Up != links[j].Up {
			return links[i].Up
		}
		return links[i].Index < links[j].Index
	})
	return links, nil
}

// probeNWPathInterfaces captures one snapshot of active interfaces from
// Network.framework's nw_path_monitor.
func probeNWPathInterfaces(timeout time.Duration) map[string]applenetwork.NWInterfaceType {
	result := make(map[string]applenetwork.NWInterfaceType)

	monitor := applenetwork.NWPathMonitorCreate()
	if monitor.ID == 0 {
		return result
	}

	var once sync.Once
	gotPath := make(chan map[string]applenetwork.NWInterfaceType, 1)
	cancelled := make(chan struct{})

	applenetwork.NWPathMonitorSetQueue(monitor, pathMonitorQueue())
	applenetwork.NWPathMonitorSetCancelHandler(monitor, func() {
		select {
		case <-cancelled:
		default:
			close(cancelled)
		}
	})
	applenetwork.NWPathMonitorSetUpdateHandler(monitor, func(path applenetwork.NWPath) {
		once.Do(func() {
			m := make(map[string]applenetwork.NWInterfaceType)
			if path.ID != 0 {
				applenetwork.NWPathEnumerateInterfaces(path, func(iface applenetwork.NWInterface) bool {
					if iface.ID == 0 {
						return true
					}
					name := objc.GoString(applenetwork.NWInterfaceGetName(iface))
					if name != "" {
						m[name] = applenetwork.NWInterfaceGetType(iface)
					}
					return true
				})
			}
			gotPath <- m
		})
	})

	applenetwork.NWPathMonitorStart(monitor)

	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case m := <-gotPath:
		result = m
	case <-timer.C:
	}

	applenetwork.NWPathMonitorCancel(monitor)
	select {
	case <-cancelled:
	case <-time.After(200 * time.Millisecond):
	}
	monitor.Release()
	return result
}

func probeRDMADevices() []string {
	entries, err := os.ReadDir("/dev")
	if err != nil {
		return nil
	}
	var devs []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "rdma") {
			devs = append(devs, name)
		}
	}
	sort.Strings(devs)
	return devs
}

func nwInterfaceTypeLabel(t applenetwork.NWInterfaceType, ok bool) string {
	if !ok {
		return ""
	}
	switch t {
	case applenetwork.NWInterfaceTypeWifi:
		return "wifi"
	case applenetwork.NWInterfaceTypeWired:
		return "wired"
	case applenetwork.NWInterfaceTypeCellular:
		return "cellular"
	case applenetwork.NWInterfaceTypeLoopback:
		return "loopback"
	default:
		return "other"
	}
}

func isThunderboltInterfaceName(name string) bool {
	return strings.HasPrefix(name, "bridge") || strings.HasPrefix(name, "rdma_en")
}

func classifyInterface(iface net.Interface, nwType applenetwork.NWInterfaceType, hasNW bool) (LinkKind, bool) {
	if iface.Flags&net.FlagLoopback != 0 || strings.HasPrefix(iface.Name, "lo") {
		return LinkLoopback, false
	}
	if isThunderboltInterfaceName(iface.Name) {
		return LinkThunderbolt, true
	}
	if hasNW {
		switch nwType {
		case applenetwork.NWInterfaceTypeWifi:
			return LinkWiFi, false
		case applenetwork.NWInterfaceTypeWired:
			// Thunderbolt point-to-point Ethernet links on macOS typically use
			// high MTU or bridge membership; mark en* wired interfaces clearly.
			if iface.Flags&net.FlagPointToPoint != 0 {
				return LinkThunderbolt, true
			}
			return LinkEthernet, false
		case applenetwork.NWInterfaceTypeLoopback:
			return LinkLoopback, false
		}
	}
	// Heuristic fallback when an interface is not currently on the default NWPath.
	if iface.Name == "en0" {
		return LinkWiFi, false
	}
	if strings.HasPrefix(iface.Name, "en") {
		if iface.Flags&net.FlagPointToPoint != 0 {
			return LinkThunderbolt, true
		}
		return LinkEthernet, false
	}
	return LinkOther, false
}

// preferredLocalHost selects the best local IPv4 address for advertising to peers,
// preferring an active Thunderbolt link, then wired Ethernet, then Wi-Fi, then loopback.
func preferredLocalHost() string {
	links, err := LocalLinks()
	if err == nil {
		for _, kind := range []LinkKind{LinkThunderbolt, LinkEthernet, LinkWiFi} {
			for _, l := range links {
				if !l.Up || l.Kind != kind {
					continue
				}
				for _, ip := range l.IPv4 {
					if !strings.HasPrefix(ip, "127.") {
						return ip
					}
				}
			}
		}
	}
	if h, err := os.Hostname(); err == nil && h != "" {
		return h
	}
	return "127.0.0.1"
}

// RankAssignment maps one discovered peer to a rank in a rendezvous plan.
type RankAssignment struct {
	Rank        int      `json:"rank"`
	Address     string   `json:"address"`
	Coordinator bool     `json:"coordinator,omitempty"`
	Peer        PeerInfo `json:"peer"`
}

// RendezvousConfig is a deterministic coordinator and rank plan derived from
// discovered peers, suitable for bootstrapping compute mesh or x/jaccl clusters.
type RendezvousConfig struct {
	Coordinator     string           `json:"coordinator"`
	CoordinatorID   string           `json:"coordinator_id"`
	CoordinatorHost string           `json:"coordinator_host,omitempty"`
	CoordinatorPort uint16           `json:"coordinator_port,omitempty"`
	WorldSize       int              `json:"world_size"`
	Backend         string           `json:"backend"`
	ThunderboltMesh bool             `json:"thunderbolt_mesh"`
	Ranks           []RankAssignment `json:"ranks"`
}

// BuildRendezvousConfig builds a deterministic coordinator and rank assignment
// from peers.
//
// Peers are deduplicated by ID (falling back to Name) and ordered
// deterministically so every node in a cluster computes the same coordinator
// (rank 0) and rank table independently. If peers specify a numeric "rank" key
// in TXT, those ranks are honored first; otherwise Thunderbolt-capable peers
// are ordered before non-Thunderbolt peers, then by ID and Name.
func BuildRendezvousConfig(peers []PeerInfo) (RendezvousConfig, error) {
	if len(peers) == 0 {
		return RendezvousConfig{}, errors.New("meshdisc: cannot build rendezvous config with no peers")
	}

	dedup := make(map[string]PeerInfo, len(peers))
	for _, p := range peers {
		key := p.ID
		if key == "" {
			key = p.Name
		}
		if key == "" {
			return RendezvousConfig{}, errors.New("meshdisc: peer missing both ID and Name")
		}
		c := p.Clone()
		if c.ID == "" {
			c.ID = key
		}
		dedup[key] = c
	}

	ordered := make([]PeerInfo, 0, len(dedup))
	for _, p := range dedup {
		ordered = append(ordered, p)
	}

	parseRank := func(p PeerInfo) (int, bool) {
		if p.TXT == nil {
			return 0, false
		}
		raw, ok := p.TXT["rank"]
		if !ok || raw == "" {
			return 0, false
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < 0 {
			return 0, false
		}
		return n, true
	}

	sort.Slice(ordered, func(i, j int) bool {
		ri, oki := parseRank(ordered[i])
		rj, okj := parseRank(ordered[j])
		if oki != okj {
			return oki
		}
		if oki && ri != rj {
			return ri < rj
		}
		if ordered[i].Thunderbolt != ordered[j].Thunderbolt {
			return ordered[i].Thunderbolt
		}
		if ordered[i].ID != ordered[j].ID {
			return ordered[i].ID < ordered[j].ID
		}
		return ordered[i].Name < ordered[j].Name
	})

	allTB := true
	ranks := make([]RankAssignment, len(ordered))
	for i, p := range ordered {
		if !p.Thunderbolt {
			allTB = false
		}
		addr := peerAddress(p)
		ranks[i] = RankAssignment{
			Rank:        i,
			Address:     addr,
			Coordinator: i == 0,
			Peer:        p,
		}
	}

	backend := "ring"
	if allTB {
		backend = "jaccl"
	}

	coord := ranks[0]
	return RendezvousConfig{
		Coordinator:     coord.Address,
		CoordinatorID:   coord.Peer.ID,
		CoordinatorHost: coord.Peer.Host,
		CoordinatorPort: coord.Peer.Port,
		WorldSize:       len(ranks),
		Backend:         backend,
		ThunderboltMesh: allTB,
		Ranks:           ranks,
	}, nil
}

func peerAddress(p PeerInfo) string {
	host := p.Host
	if host == "" {
		host = p.Name
	}
	if host != "" && p.Port != 0 {
		return net.JoinHostPort(host, strconv.FormatUint(uint64(p.Port), 10))
	}
	return host
}
