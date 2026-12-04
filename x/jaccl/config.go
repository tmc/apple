package jaccl

import (
	"fmt"
	"strings"
	"time"
)

// DefaultOpTimeout is the built-in wire-stall (no-progress) timeout applied to
// RDMA operations when the caller's context has no deadline and
// Config.OpTimeout is zero. It bounds wire stalls after both ranks have entered
// the operation (resetting on each completion), NOT peer arrival or Barrier
// agreement (which remain bounded only by the caller's context). Quiet-host
// 64 MiB collectives measure p99 = 7.34 ms; 10s provides >1300x headroom over
// normal tail latency while bounding silent UC message loss.
const DefaultOpTimeout = 10 * time.Second

// WireQoSMode controls darwin/arm64 OS-thread QoS management during RDMA
// operations. On other platforms it has no effect.
type WireQoSMode uint8

const (
	// WireQoSDefault defers to the JACCL_WIRE_QOS environment variable, or
	// WireQoSSticky when unset.
	WireQoSDefault WireQoSMode = iota
	// WireQoSSticky promotes each OS thread to UserInteractive on its first
	// operation and leaves it promoted across subsequent calls.
	WireQoSSticky
	// WireQoSPerOp raises the thread to UserInteractive on entry and restores
	// its prior QoS class on return.
	WireQoSPerOp
	// WireQoSNone disables thread QoS management while still pinning the
	// goroutine to its OS thread during RDMA completion polling.
	WireQoSNone
)

// String returns the canonical name of m.
func (m WireQoSMode) String() string {
	switch m {
	case WireQoSDefault:
		return "default"
	case WireQoSSticky:
		return "sticky"
	case WireQoSPerOp:
		return "per_op"
	case WireQoSNone:
		return "none"
	default:
		return fmt.Sprintf("WireQoSMode(%d)", m)
	}
}

func (m WireQoSMode) valid() bool {
	return m <= WireQoSNone
}

func parseWireQoSConfigMode(raw string) (WireQoSMode, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "default":
		return WireQoSDefault, nil
	case "sticky", "pinned":
		return WireQoSSticky, nil
	case "per_op", "per-op":
		return WireQoSPerOp, nil
	case "none", "off":
		return WireQoSNone, nil
	default:
		return WireQoSDefault, fmt.Errorf("wire qos mode %q: %w", raw, ErrInvalidConfig)
	}
}

// Config describes one rank in a group.
type Config struct {
	Rank        int
	Size        int
	GroupID     string
	Coordinator string
	Device      string
	// Devices is the upstream JACCL directed connectivity matrix. Each cell
	// names zero or more RDMA devices for one source-to-destination link.
	Devices [][][]string
	// PreferRing asks ConfigFromEnv to choose a valid ring before a mesh.
	PreferRing bool
	Port       uint8
	Topology   Topology
	// OpTimeout bounds how long an operation waits without wire progress after
	// both ranks have entered the operation when the caller's context has no
	// deadline. It does not bound peer arrival or Barrier agreement. Zero
	// selects DefaultOpTimeout; a negative value disables the built-in timeout.
	OpTimeout time.Duration
	// WireQoS controls darwin/arm64 OS-thread QoS management during RDMA
	// operations. Zero (WireQoSDefault) defers to JACCL_WIRE_QOS or
	// WireQoSSticky when unset.
	WireQoS WireQoSMode
}

func (c Config) effectiveOpTimeout() time.Duration {
	if c.OpTimeout < 0 {
		return 0
	}
	if c.OpTimeout == 0 {
		return DefaultOpTimeout
	}
	return c.OpTimeout
}

// effectiveWireQoS resolves c.WireQoS, deferring WireQoSDefault to
// JACCL_WIRE_QOS (or WireQoSSticky when unset or unrecognized).
func (c Config) effectiveWireQoS() WireQoSMode {
	if c.WireQoS != WireQoSDefault && c.WireQoS.valid() {
		return c.WireQoS
	}
	if raw, ok := firstEnv("JACCL_WIRE_QOS", "MLX_JACCL_WIRE_QOS"); ok {
		if mode, err := parseWireQoSConfigMode(raw); err == nil && mode != WireQoSDefault {
			return mode
		}
	}
	return WireQoSSticky
}

// Topology reports the directly connected peers for a rank.
//
// Peers must return no duplicate, self, or out-of-range ranks. Open validates
// both the local report and reciprocal reports exchanged with peers.
type Topology interface {
	Peers(rank int) []int
}

// Validate reports whether c is a valid group configuration.
func (c Config) Validate() error {
	_, err := c.validate()
	return err
}

func (c Config) validate() ([]int, error) {
	if !c.WireQoS.valid() {
		return nil, fmt.Errorf("wire qos mode %d: %w", c.WireQoS, ErrInvalidConfig)
	}
	peers, err := c.validateTopology()
	if err != nil {
		return nil, err
	}
	if _, err := c.linkPlans(); err != nil {
		return nil, err
	}
	return peers, nil
}

func (c Config) validateTopology() ([]int, error) {
	if c.Size < 2 {
		return nil, fmt.Errorf("size %d: %w", c.Size, ErrInvalidConfig)
	}
	if c.Rank < 0 || c.Rank >= c.Size {
		return nil, fmt.Errorf("rank %d for size %d: %w", c.Rank, c.Size, ErrInvalidConfig)
	}
	if strings.TrimSpace(c.GroupID) == "" {
		return nil, fmt.Errorf("group id is empty: %w", ErrInvalidConfig)
	}
	if strings.TrimSpace(c.Coordinator) == "" {
		return nil, fmt.Errorf("coordinator is empty: %w", ErrInvalidConfig)
	}
	if c.Port == 0 {
		return nil, fmt.Errorf("port is zero: %w", ErrInvalidConfig)
	}
	if c.Topology == nil {
		return nil, fmt.Errorf("topology is nil: %w", ErrInvalidConfig)
	}
	peers := append([]int(nil), c.Topology.Peers(c.Rank)...)
	seen := make(map[int]bool, len(peers))
	for _, peer := range peers {
		if peer < 0 || peer >= c.Size {
			return nil, fmt.Errorf("peer %d out of range for size %d: %w", peer, c.Size, ErrInvalidConfig)
		}
		if peer == c.Rank {
			return nil, fmt.Errorf("peer %d is self: %w", peer, ErrInvalidConfig)
		}
		if seen[peer] {
			return nil, fmt.Errorf("peer %d is duplicated: %w", peer, ErrInvalidConfig)
		}
		seen[peer] = true
	}
	return peers, nil
}

// Mesh returns a topology in which every rank connects directly to every other rank.
func Mesh(size int) Topology {
	return meshTopology{size: size}
}

// Ring returns a topology in which each rank connects to its two neighbors.
// A two-rank ring has one peer per rank.
func Ring(size int) Topology {
	return ringTopology{size: size}
}

type meshTopology struct {
	size int
}

func (t meshTopology) Peers(rank int) []int {
	if t.size <= 0 {
		return nil
	}
	peers := make([]int, 0, t.size-1)
	for peer := 0; peer < t.size; peer++ {
		if peer != rank {
			peers = append(peers, peer)
		}
	}
	return peers
}

type ringTopology struct {
	size int
}

func (t ringTopology) Peers(rank int) []int {
	if t.size < 2 || rank < 0 || rank >= t.size {
		return nil
	}
	if t.size == 2 {
		return []int{1 - rank}
	}
	left := (rank + t.size - 1) % t.size
	right := (rank + 1) % t.size
	return []int{left, right}
}
