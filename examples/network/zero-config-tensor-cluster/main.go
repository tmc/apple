//go:build darwin

// Command zero-config-tensor-cluster demonstrates a zero-configuration Bonjour
// + QUIC distributed Metal 4 tensor allreduce cluster with P-256 node identity
// attestation and zero macOS Keychain or GUI prompts (CGO_ENABLED=0).
//
// It composes four packages:
//   - github.com/tmc/apple/x/meshdisc (Bonjour auto-discovery, local link
//     inventory, and deterministic rendezvous planning)
//   - github.com/tmc/apple/x/nwquic (headless PSK-bound TLS 1.3 multiplexed
//     QUIC streams, RFC 9221 control datagrams, and NWDataTransferReport)
//   - github.com/tmc/apple/x/enclave (hardware/software P-256 node identity
//     signing and verifying the mutual rendezvous handshake)
//   - github.com/tmc/apple/x/metal4 (Metal 4 GPU compute filling and reducing
//     each rank's float32 tensor slice)
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/tmc/apple/x/enclave"
	"github.com/tmc/apple/x/meshdisc"
	"github.com/tmc/apple/x/nwquic"
)

const (
	defaultServiceType = "_tensormesh._tcp"
	defaultALPN        = "zctc-v1"
)

type clusterConfig struct {
	Role            string
	ServiceType     string
	Cluster         string
	PSK             string
	NodeName        string
	Streams         int
	TensorMiB       int
	WorldSize       int
	DiscoverTimeout time.Duration
	Timeout         time.Duration
}

type clusterResult struct {
	Cluster          string
	ServiceType      string
	Links            []meshdisc.LinkInfo
	EnclaveProbe     enclave.ProbeResult
	Rendezvous       meshdisc.RendezvousConfig
	DiscoveredAddr   string
	DiscoveryElapsed time.Duration
	TensorBytes      int
	NumElems         int
	Streams          int
	Rank0            rankMetrics
	Rank1            rankMetrics
	BitIdentical     bool
	TotalElapsed     time.Duration
}

func deriveClusterPSK(cluster, rawPSK string) []byte {
	sum := sha256.Sum256([]byte("zctc-psk-v1:" + cluster + ":" + rawPSK))
	return sum[:]
}

func detectHardware() (hardware string, ramGB int) {
	brand, _ := syscall.Sysctl("machdep.cpu.brand_string")
	brand = strings.TrimSpace(brand)
	if brand == "" {
		brand = "Apple Silicon (" + runtime.GOARCH + ")"
	}
	if out, err := exec.Command("sysctl", "-n", "hw.memsize").Output(); err == nil {
		if n, err := strconv.ParseUint(strings.TrimSpace(string(out)), 10, 64); err == nil {
			ramGB = int(n / (1024 * 1024 * 1024))
		}
	}
	if ramGB > 0 {
		return fmt.Sprintf("%s (%dGB)", brand, ramGB), ramGB
	}
	return brand, 0
}

func preferredLANHost(links []meshdisc.LinkInfo) string {
	for _, kind := range []meshdisc.LinkKind{meshdisc.LinkThunderbolt, meshdisc.LinkEthernet, meshdisc.LinkWiFi} {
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
	return "127.0.0.1"
}

func hasThunderboltLink(links []meshdisc.LinkInfo) (bool, []string) {
	var names []string
	for _, l := range links {
		if l.Thunderbolt {
			names = append(names, l.Name)
		}
	}
	sort.Strings(names)
	return len(names) > 0, names
}

// discoverClusterPeers browses Bonjour for serviceType and returns as soon as
// wantPeers peers belonging to cluster (with non-empty TXT["quic_port"] and
// TXT["pub"]) have been discovered.
func discoverClusterPeers(ctx context.Context, serviceType, cluster string, wantPeers int) ([]meshdisc.PeerInfo, error) {
	browser, err := meshdisc.Browse(ctx, serviceType)
	if err != nil {
		return nil, fmt.Errorf("meshdisc browse: %w", err)
	}
	defer browser.Close()

	matching := func() []meshdisc.PeerInfo {
		snap := browser.Snapshot()
		var out []meshdisc.PeerInfo
		for _, p := range snap {
			if p.TXT == nil {
				continue
			}
			if p.TXT["cluster"] != cluster {
				continue
			}
			if p.TXT["quic_port"] == "" || p.TXT["pub"] == "" {
				continue
			}
			out = append(out, p)
		}
		return out
	}

	if peers := matching(); len(peers) >= wantPeers {
		return peers, nil
	}

	for {
		select {
		case _, ok := <-browser.Events():
			if !ok {
				peers := matching()
				if len(peers) >= wantPeers {
					return peers, nil
				}
				return nil, fmt.Errorf("meshdisc: browser closed after discovering %d/%d peers in cluster %q", len(peers), wantPeers, cluster)
			}
			if peers := matching(); len(peers) >= wantPeers {
				return peers, nil
			}
		case <-ctx.Done():
			peers := matching()
			if len(peers) >= wantPeers {
				return peers, nil
			}
			return nil, fmt.Errorf("meshdisc: timed out discovering %d/%d peers in cluster %q: %w", len(peers), wantPeers, cluster, ctx.Err())
		}
	}
}

func runLoopback(ctx context.Context, cfg clusterConfig) (clusterResult, error) {
	totalStart := time.Now()
	if cfg.Streams < 1 {
		return clusterResult{}, fmt.Errorf("streams must be >= 1, got %d", cfg.Streams)
	}
	if cfg.TensorMiB < 1 {
		return clusterResult{}, fmt.Errorf("mib must be >= 1, got %d", cfg.TensorMiB)
	}
	if cfg.ServiceType == "" {
		cfg.ServiceType = defaultServiceType
	}
	if cfg.Cluster == "" {
		cfg.Cluster = fmt.Sprintf("zctc-%d-%d", os.Getpid(), time.Now().UnixNano()%1000000)
	}

	tensorBytes := cfg.TensorMiB << 20
	numElems := tensorBytes / 4

	// 1. Local link inventory + Secure Enclave probe.
	links, err := meshdisc.LocalLinks()
	if err != nil {
		return clusterResult{}, fmt.Errorf("local links: %w", err)
	}
	probe := enclave.Probe()
	hw, ramGB := detectHardware()
	hasTB, tbNames := hasThunderboltLink(links)

	// 2. Generate P-256 node identity keys for Rank 0 and Rank 1 via x/enclave.
	rank0Key, err := enclave.Generate(enclave.Options{ApplicationTag: []byte(cfg.Cluster + "-rank0")})
	if err != nil {
		return clusterResult{}, fmt.Errorf("rank0 enclave key: %w", err)
	}
	defer rank0Key.Close()

	rank1Key, err := enclave.Generate(enclave.Options{ApplicationTag: []byte(cfg.Cluster + "-rank1")})
	if err != nil {
		return clusterResult{}, fmt.Errorf("rank1 enclave key: %w", err)
	}
	defer rank1Key.Close()

	rank0ID := cfg.Cluster + "-rank0"
	rank1ID := cfg.Cluster + "-rank1"
	rank0PubHex := hex.EncodeToString(rank0Key.PublicKeyBytes())
	rank1PubHex := hex.EncodeToString(rank1Key.PublicKeyBytes())

	// 3. Start Rank 0 headless PSK-bound QUIC listener on an ephemeral UDP port.
	quicCfg := nwquic.Config{
		ALPN:            defaultALPN,
		PSK:             deriveClusterPSK(cfg.Cluster, cfg.PSK),
		Identity:        []byte(cfg.Cluster),
		MaxBidiStreams:  uint64(cfg.Streams) + 8,
		EnableDatagrams: true,
	}
	ln, err := nwquic.ListenContext(ctx, "127.0.0.1:0", quicCfg)
	if err != nil {
		return clusterResult{}, fmt.Errorf("rank0 quic listen: %w", err)
	}
	defer ln.Close()

	udpAddr, ok := ln.Addr().(*net.UDPAddr)
	if !ok || udpAddr.Port == 0 {
		return clusterResult{}, fmt.Errorf("rank0 invalid listener addr %v", ln.Addr())
	}
	quicPortStr := strconv.Itoa(udpAddr.Port)

	// 4. Advertise both ranks via Bonjour (x/meshdisc) with no hardcoded ports.
	baseTXT := func(rankStr, qport, pubHex string) map[string]string {
		m := map[string]string{
			"cluster":   cfg.Cluster,
			"rank":      rankStr,
			"quic_port": qport,
			"pub":       pubHex,
			"alpn":      defaultALPN,
			"arch":      runtime.GOARCH,
			"ram_gb":    strconv.Itoa(ramGB),
		}
		if hasTB {
			m["tb_links"] = strings.Join(tbNames, ",")
		}
		return m
	}

	discStart := time.Now()
	adv0, err := meshdisc.Advertise(ctx, cfg.ServiceType, meshdisc.PeerInfo{
		ID:          rank0ID,
		Name:        rank0ID,
		Host:        "127.0.0.1",
		Hardware:    hw,
		Thunderbolt: hasTB,
		TXT:         baseTXT("0", quicPortStr, rank0PubHex),
	})
	if err != nil {
		return clusterResult{}, fmt.Errorf("rank0 advertise: %w", err)
	}
	defer adv0.Close()

	adv1, err := meshdisc.Advertise(ctx, cfg.ServiceType, meshdisc.PeerInfo{
		ID:          rank1ID,
		Name:        rank1ID,
		Host:        "127.0.0.1",
		Hardware:    hw,
		Thunderbolt: hasTB,
		TXT:         baseTXT("1", "0", rank1PubHex),
	})
	if err != nil {
		return clusterResult{}, fmt.Errorf("rank1 advertise: %w", err)
	}
	defer adv1.Close()

	// 5. Rank 1 discovers Rank 0 (and cluster topology) automatically via Bonjour.
	discTimeout := cfg.DiscoverTimeout
	if discTimeout <= 0 {
		discTimeout = 8 * time.Second
	}
	discCtx, cancelDisc := context.WithTimeout(ctx, discTimeout)
	peers, err := discoverClusterPeers(discCtx, cfg.ServiceType, cfg.Cluster, 2)
	cancelDisc()
	if err != nil {
		return clusterResult{}, err
	}
	discElapsed := time.Since(discStart)

	rendezvous, err := meshdisc.BuildRendezvousConfig(peers)
	if err != nil {
		return clusterResult{}, fmt.Errorf("build rendezvous: %w", err)
	}
	if rendezvous.WorldSize != 2 {
		return clusterResult{}, fmt.Errorf("rendezvous world_size = %d, want 2", rendezvous.WorldSize)
	}

	coordPeer := rendezvous.Ranks[0].Peer
	workerPeer := rendezvous.Ranks[1].Peer
	discoveredPort := coordPeer.TXT["quic_port"]
	if discoveredPort == "" || discoveredPort == "0" {
		return clusterResult{}, fmt.Errorf("discovered coordinator missing quic_port TXT: %+v", coordPeer.TXT)
	}
	discoveredAddr := net.JoinHostPort(coordPeer.Host, discoveredPort)

	// 6. Run Rank 0 (accept) and Rank 1 (dial discovered addr) concurrently.
	type rankOutcome struct {
		metrics rankMetrics
		err     error
	}
	r0Ch := make(chan rankOutcome, 1)
	go func() {
		srvConn, err := ln.Accept(ctx)
		if err != nil {
			r0Ch <- rankOutcome{err: fmt.Errorf("rank0 accept: %w", err)}
			return
		}
		defer srvConn.Close()
		m, err := runRankSession(ctx, srvConn, false, cfg.Cluster, rank0ID, 0, rank0Key, workerPeer.TXT["pub"], numElems, cfg.Streams)
		r0Ch <- rankOutcome{metrics: m, err: err}
	}()

	cliConn, err := nwquic.Dial(ctx, discoveredAddr, quicCfg)
	if err != nil {
		return clusterResult{}, fmt.Errorf("rank1 dial %s: %w", discoveredAddr, err)
	}
	defer cliConn.Close()

	r1Metrics, err := runRankSession(ctx, cliConn, true, cfg.Cluster, rank1ID, 1, rank1Key, coordPeer.TXT["pub"], numElems, cfg.Streams)
	if err != nil {
		return clusterResult{}, err
	}

	r0Out := <-r0Ch
	if r0Out.err != nil {
		return clusterResult{}, r0Out.err
	}

	bitIdentical := r0Out.metrics.ReducedDigest == r1Metrics.ReducedDigest
	if !bitIdentical {
		return clusterResult{}, fmt.Errorf("rank0 digest %x != rank1 digest %x", r0Out.metrics.ReducedDigest, r1Metrics.ReducedDigest)
	}

	return clusterResult{
		Cluster:          cfg.Cluster,
		ServiceType:      cfg.ServiceType,
		Links:            links,
		EnclaveProbe:     probe,
		Rendezvous:       rendezvous,
		DiscoveredAddr:   discoveredAddr,
		DiscoveryElapsed: discElapsed,
		TensorBytes:      tensorBytes,
		NumElems:         numElems,
		Streams:          cfg.Streams,
		Rank0:            r0Out.metrics,
		Rank1:            r1Metrics,
		BitIdentical:     bitIdentical,
		TotalElapsed:     time.Since(totalStart),
	}, nil
}

// runNode runs a single Mac in multi-Mac LAN mode (-role=node). Every node
// starts a QUIC listener on its preferred Thunderbolt/LAN IP with an ephemeral
// port, advertises via Bonjour, discovers peers in the same -cluster, computes
// the deterministic RendezvousConfig, and runs either Rank 0 (coordinator) or
// Rank 1 (worker) automatically.
func runNode(ctx context.Context, cfg clusterConfig) error {
	if cfg.ServiceType == "" {
		cfg.ServiceType = defaultServiceType
	}
	if cfg.Cluster == "" {
		cfg.Cluster = "zctc-lan"
	}
	if cfg.WorldSize < 2 {
		cfg.WorldSize = 2
	}
	if cfg.WorldSize != 2 {
		return errors.New("node mode currently supports -world-size=2")
	}

	links, err := meshdisc.LocalLinks()
	if err != nil {
		return fmt.Errorf("local links: %w", err)
	}
	probe := enclave.Probe()
	hw, ramGB := detectHardware()
	hasTB, tbNames := hasThunderboltLink(links)
	localHost := preferredLANHost(links)

	nodeName := cfg.NodeName
	if nodeName == "" {
		if h, herr := os.Hostname(); herr == nil && h != "" {
			nodeName = strings.TrimSuffix(h, ".local")
		} else {
			nodeName = fmt.Sprintf("mac-node-%d", os.Getpid())
		}
	}

	key, err := enclave.Generate(enclave.Options{ApplicationTag: []byte(cfg.Cluster + "-" + nodeName)})
	if err != nil {
		return fmt.Errorf("enclave key: %w", err)
	}
	defer key.Close()
	pubHex := hex.EncodeToString(key.PublicKeyBytes())

	quicCfg := nwquic.Config{
		ALPN:            defaultALPN,
		PSK:             deriveClusterPSK(cfg.Cluster, cfg.PSK),
		Identity:        []byte(cfg.Cluster),
		MaxBidiStreams:  uint64(cfg.Streams) + 8,
		EnableDatagrams: true,
	}
	ln, err := nwquic.ListenContext(ctx, net.JoinHostPort(localHost, "0"), quicCfg)
	if err != nil {
		return fmt.Errorf("quic listen on %s:0: %w", localHost, err)
	}
	defer ln.Close()
	udpAddr := ln.Addr().(*net.UDPAddr)

	txt := map[string]string{
		"cluster":   cfg.Cluster,
		"quic_port": strconv.Itoa(udpAddr.Port),
		"pub":       pubHex,
		"alpn":      defaultALPN,
		"arch":      runtime.GOARCH,
		"ram_gb":    strconv.Itoa(ramGB),
	}
	if hasTB {
		txt["tb_links"] = strings.Join(tbNames, ",")
	}

	adv, err := meshdisc.Advertise(ctx, cfg.ServiceType, meshdisc.PeerInfo{
		ID:          nodeName,
		Name:        nodeName,
		Host:        localHost,
		Hardware:    hw,
		Thunderbolt: hasTB,
		TXT:         txt,
	})
	if err != nil {
		return fmt.Errorf("advertise: %w", err)
	}
	defer adv.Close()

	fmt.Printf("Node %s advertising %s on %s:%d (cluster=%s, enclave_hw=%t)\n",
		nodeName, cfg.ServiceType, localHost, udpAddr.Port, cfg.Cluster, probe.Available)
	fmt.Printf("Waiting up to %v to discover %d peers...\n", cfg.DiscoverTimeout, cfg.WorldSize)

	discCtx, cancelDisc := context.WithTimeout(ctx, cfg.DiscoverTimeout)
	peers, err := discoverClusterPeers(discCtx, cfg.ServiceType, cfg.Cluster, cfg.WorldSize)
	cancelDisc()
	if err != nil {
		return err
	}

	rendezvous, err := meshdisc.BuildRendezvousConfig(peers)
	if err != nil {
		return fmt.Errorf("build rendezvous: %w", err)
	}

	myRank := -1
	var peer meshdisc.PeerInfo
	for _, r := range rendezvous.Ranks {
		if r.Peer.ID == nodeName {
			myRank = r.Rank
		} else {
			peer = r.Peer
		}
	}
	if myRank < 0 {
		return fmt.Errorf("local node %q not found in rendezvous plan", nodeName)
	}

	numElems := (cfg.TensorMiB << 20) / 4
	var metrics rankMetrics
	if myRank == 0 {
		fmt.Printf("Elected Rank 0 (coordinator). Waiting for Rank 1 (%s)...\n", peer.ID)
		conn, err := ln.Accept(ctx)
		if err != nil {
			return fmt.Errorf("accept: %w", err)
		}
		defer conn.Close()
		metrics, err = runRankSession(ctx, conn, false, cfg.Cluster, nodeName, 0, key, peer.TXT["pub"], numElems, cfg.Streams)
		if err != nil {
			return err
		}
	} else {
		coordPeer := rendezvous.Ranks[0].Peer
		target := net.JoinHostPort(coordPeer.Host, coordPeer.TXT["quic_port"])
		fmt.Printf("Elected Rank %d (worker). Dialing coordinator %s at %s...\n", myRank, coordPeer.ID, target)
		conn, err := nwquic.Dial(ctx, target, quicCfg)
		if err != nil {
			return fmt.Errorf("dial %s: %w", target, err)
		}
		defer conn.Close()
		metrics, err = runRankSession(ctx, conn, true, cfg.Cluster, nodeName, myRank, key, coordPeer.TXT["pub"], numElems, cfg.Streams)
		if err != nil {
			return err
		}
	}

	fmt.Printf("Node %s (rank %d) allreduce complete on %s:\n", nodeName, metrics.Rank, metrics.GPUName)
	fmt.Printf("  attestation  : OK (peer=%s pub=%s in %v)\n", metrics.Attest.PeerNodeID, metrics.Attest.PeerPubFingerprint, metrics.Attest.Elapsed.Round(time.Microsecond))
	fmt.Printf("  gpu fill     : %v | quic exchange: %v | gpu reduce-add: %v\n",
		metrics.FillElapsed.Round(time.Microsecond),
		metrics.ExchangeTime.Round(time.Microsecond),
		metrics.ReduceElapsed.Round(time.Microsecond))
	fmt.Printf("  streams      : %v\n", metrics.StreamIDs)
	fmt.Printf("  datagram RTT : sync=%v done=%v\n",
		metrics.SyncDatagramRT.Round(time.Microsecond),
		metrics.DoneDatagramRT.Round(time.Microsecond))
	fmt.Printf("  tensor sha256: %x (matches peer: %t)\n", metrics.ReducedDigest, hex.EncodeToString(metrics.ReducedDigest[:]) == metrics.PeerDigestHex)
	fmt.Printf("  transfer     : sentApp=%d recvApp=%d sentWire=%d recvWire=%d retrans=%d paths=%d\n",
		metrics.Report.SentAppBytes, metrics.Report.ReceivedAppBytes,
		metrics.Report.SentWireBytes, metrics.Report.ReceivedWireBytes,
		metrics.Report.RetransmittedBytes, metrics.Report.PathCount)
	return nil
}

func printLoopbackReport(res clusterResult) {
	mib := float64(res.TensorBytes) / (1024 * 1024)
	// Bidirectional allreduce moves mib from rank1->rank0 and mib from rank0->rank1.
	biMiB := 2 * mib
	aggThroughput := biMiB / res.Rank1.ExchangeTime.Seconds()

	fmt.Printf("Zero-Config Tensor Cluster Allreduce (%s, %s)\n", res.ServiceType, res.Cluster)
	fmt.Printf("  GPU            : %s (Metal 4 compute)\n", res.Rank0.GPUName)
	if res.EnclaveProbe.Available {
		fmt.Printf("  Enclave P-256  : hardware Secure Enclave active\n")
	} else {
		fmt.Printf("  Enclave P-256  : ephemeral Security.framework software P-256 (%s)\n", res.EnclaveProbe.Reason)
	}

	var linkSummaries []string
	for _, l := range res.Links {
		if l.Thunderbolt || (l.Up && (len(l.IPv4) > 0 || l.Kind == meshdisc.LinkLoopback)) {
			tag := string(l.Kind)
			if l.Thunderbolt {
				tag += "+tb"
			}
			if l.RDMA {
				tag += "+rdma"
			}
			linkSummaries = append(linkSummaries, fmt.Sprintf("%s(%s,mtu=%d)", l.Name, tag, l.MTU))
		}
	}
	fmt.Printf("  Local links    : %s\n", strings.Join(linkSummaries, ", "))
	fmt.Printf("  Discovery      : Bonjour %s -> %s in %v (world_size=%d backend=%s tb_mesh=%t)\n",
		res.ServiceType, res.DiscoveredAddr, res.DiscoveryElapsed.Round(time.Microsecond),
		res.Rendezvous.WorldSize, res.Rendezvous.Backend, res.Rendezvous.ThunderboltMesh)
	fmt.Printf("  Attestation    : mutual P-256 ECDSA-SHA256 OK (rank0->rank1=%s in %v, rank1->rank0=%s in %v)\n",
		res.Rank0.Attest.PeerPubFingerprint, res.Rank0.Attest.Elapsed.Round(time.Microsecond),
		res.Rank1.Attest.PeerPubFingerprint, res.Rank1.Attest.Elapsed.Round(time.Microsecond))
	fmt.Printf("  Tensor         : %.2f MiB (%d float32s) per rank across %d bidirectional QUIC streams (IDs=%v)\n",
		mib, res.NumElems, res.Streams, res.Rank1.StreamIDs)
	fmt.Printf("  QUIC exchange  : %.2f MiB bidirectional in %v (%.2f MiB/s aggregate)\n",
		biMiB, res.Rank1.ExchangeTime.Round(time.Microsecond), aggThroughput)
	fmt.Printf("  Datagrams      : sync RTT=%v, done-parity RTT=%v (RFC 9221 OK)\n",
		res.Rank1.SyncDatagramRT.Round(time.Microsecond), res.Rank1.DoneDatagramRT.Round(time.Microsecond))
	fmt.Printf("  Metal 4 GPU    : rank0 fill=%v reduce=%v | rank1 fill=%v reduce=%v\n",
		res.Rank0.FillElapsed.Round(time.Microsecond), res.Rank0.ReduceElapsed.Round(time.Microsecond),
		res.Rank1.FillElapsed.Round(time.Microsecond), res.Rank1.ReduceElapsed.Round(time.Microsecond))
	fmt.Printf("  Allreduce hash : %x (rank0 == rank1 bit-identical: %t)\n",
		res.Rank0.ReducedDigest, res.BitIdentical)
	fmt.Printf("  TransferReport : sentApp=%d recvApp=%d sentWire=%d recvWire=%d retrans=%d minRTT=%v smoothedRTT=%v paths=%d\n",
		res.Rank1.Report.SentAppBytes, res.Rank1.Report.ReceivedAppBytes,
		res.Rank1.Report.SentWireBytes, res.Rank1.Report.ReceivedWireBytes,
		res.Rank1.Report.RetransmittedBytes, res.Rank1.Report.MinRTT,
		res.Rank1.Report.SmoothedRTT, res.Rank1.Report.PathCount)
	fmt.Printf("  Total elapsed  : %v\n", res.TotalElapsed.Round(time.Microsecond))
}

func main() {
	var cfg clusterConfig
	flag.StringVar(&cfg.Role, "role", "loopback", "execution mode: loopback (2-rank self-contained) or node (multi-Mac LAN)")
	flag.StringVar(&cfg.ServiceType, "service", defaultServiceType, "Bonjour service type (_tensormesh._tcp or _tensormesh._udp)")
	flag.StringVar(&cfg.Cluster, "cluster", "", "cluster session name (auto-generated in loopback mode)")
	flag.StringVar(&cfg.PSK, "psk", "zero-config-tensor-cluster-demo-psk", "pre-shared key secret for headless TLS 1.3 QUIC")
	flag.StringVar(&cfg.NodeName, "name", "", "node name in -role=node mode (default: hostname)")
	flag.IntVar(&cfg.Streams, "streams", 4, "number of concurrent bidirectional QUIC streams")
	flag.IntVar(&cfg.TensorMiB, "mib", 16, "per-rank float32 tensor size in MiB (8-16 MiB recommended)")
	flag.IntVar(&cfg.WorldSize, "world-size", 2, "number of peers in -role=node mode")
	flag.DurationVar(&cfg.DiscoverTimeout, "discover-timeout", 10*time.Second, "Bonjour peer discovery timeout")
	flag.DurationVar(&cfg.Timeout, "timeout", 25*time.Second, "overall operation timeout")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	switch cfg.Role {
	case "loopback":
		res, err := runLoopback(ctx, cfg)
		if err != nil {
			log.Fatalf("zero-config-tensor-cluster: %v", err)
		}
		printLoopbackReport(res)
	case "node":
		if err := runNode(ctx, cfg); err != nil {
			log.Fatalf("zero-config-tensor-cluster: %v", err)
		}
	default:
		log.Fatalf("zero-config-tensor-cluster: unknown -role %q (expected loopback or node)", cfg.Role)
	}
}
