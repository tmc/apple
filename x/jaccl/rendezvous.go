package jaccl

import (
	"context"
	cryptorand "crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

const (
	abortWriteTimeout = 100 * time.Millisecond
	epochQueryTimeout = 500 * time.Millisecond
)

type helloPayload struct {
	Size  int   `json:"size"`
	Peers []int `json:"peers"`
}

type abortPayload struct {
	Origin int    `json:"origin"`
	Reason string `json:"reason,omitempty"`
}

func formatPeerAbort(source int, reason string) error {
	if reason == "" {
		return fmt.Errorf("peer rank %d aborted: %w", source, ErrPeerAborted)
	}
	return fmt.Errorf("peer rank %d aborted (%s): %w", source, reason, ErrPeerAborted)
}

// epochAtOrPast reports whether peerEpoch has reached or passed myEpoch
// (wrap-safe; epoch 0 means the peer has not entered any operation yet).
func epochAtOrPast(peerEpoch, myEpoch uint32) bool {
	return peerEpoch != 0 && int32(peerEpoch-myEpoch) >= 0
}

type frameResult struct {
	frame controlFrame
	err   error
}

type controlPeer struct {
	conn net.Conn
	mu   sync.Mutex

	rank        int
	groupID     string
	incarnation uint64

	closeOnce sync.Once
	closeErr  error

	readerOnce   sync.Once
	incoming     chan frameResult
	epochReplies chan controlFrame
	queryMu      sync.Mutex
	closing      chan struct{}
	readerDone   chan struct{}
	aborted      chan struct{}
	abortOnce    sync.Once
	abortErr     atomic.Pointer[error]
}

func (p *controlPeer) send(f controlFrame) error {
	if p == nil || p.conn == nil {
		return fmt.Errorf("control peer: %w", ErrClosed)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return writeControlFrame(p.conn, f)
}

func (p *controlPeer) sendWithTimeout(f controlFrame, timeout time.Duration) error {
	if p == nil || p.conn == nil {
		return fmt.Errorf("control peer: %w", ErrClosed)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	_ = p.conn.SetWriteDeadline(time.Now().Add(timeout))
	err := writeControlFrame(p.conn, f)
	_ = p.conn.SetWriteDeadline(time.Time{})
	return err
}

func (p *controlPeer) sendAbort(cfg Config, origin int, reason string) error {
	if p == nil {
		return fmt.Errorf("control peer: %w", ErrClosed)
	}
	return p.sendAbortWithIncarnation(cfg, p.incarnation, origin, reason)
}

func (p *controlPeer) sendAbortWithIncarnation(cfg Config, incarnation uint64, origin int, reason string) error {
	if p == nil || p.conn == nil {
		return fmt.Errorf("control peer: %w", ErrClosed)
	}
	if incarnation == 0 {
		incarnation = p.incarnation
	}
	payload, err := json.Marshal(abortPayload{Origin: origin, Reason: reason})
	if err != nil {
		return fmt.Errorf("encode abort payload: %w", err)
	}
	frame := controlFrame{
		Magic:       protocolMagic,
		Version:     protocolVersion,
		Kind:        frameAbort,
		GroupID:     cfg.GroupID,
		Incarnation: incarnation,
		Source:      cfg.Rank,
		Destination: p.rank,
		Epoch:       0,
		Payload:     payload,
	}
	return p.sendWithTimeout(frame, abortWriteTimeout)
}

func (p *controlPeer) startReader(cfg Config, incarnation uint64, onAbort func(origin int, reason string)) {
	p.startControlReader(cfg, incarnation, onAbort, nil, nil)
}

func (p *controlPeer) startControlReader(
	cfg Config,
	incarnation uint64,
	onAbort func(origin int, reason string),
	localEpoch func(peer int) uint32,
	relay func(frame controlFrame),
) {
	if p == nil || p.conn == nil {
		return
	}
	if incarnation == 0 {
		incarnation = p.incarnation
	}
	p.readerOnce.Do(func() {
		p.incoming = make(chan frameResult, 1)
		p.epochReplies = make(chan controlFrame, 4)
		p.closing = make(chan struct{})
		p.readerDone = make(chan struct{})
		p.aborted = make(chan struct{})
		go p.readLoop(cfg, incarnation, onAbort, localEpoch, relay)
	})
}

func (p *controlPeer) readLoop(
	cfg Config,
	incarnation uint64,
	onAbort func(origin int, reason string),
	localEpoch func(peer int) uint32,
	relay func(frame controlFrame),
) {
	defer close(p.readerDone)
	for {
		frame, err := readControlFrame(p.conn)
		if err != nil {
			select {
			case p.incoming <- frameResult{err: err}:
			case <-p.closing:
			}
			return
		}
		if frame.Kind == frameAbort && frame.Epoch == 0 && frame.GroupID == cfg.GroupID && frame.Incarnation == incarnation {
			origin := frame.Source
			var reason string
			if len(frame.Payload) > 0 {
				var ap abortPayload
				if json.Unmarshal(frame.Payload, &ap) == nil {
					origin = ap.Origin
					reason = ap.Reason
				}
			}
			abortErr := formatPeerAbort(origin, reason)
			p.abortOnce.Do(func() {
				p.abortErr.Store(&abortErr)
				close(p.aborted)
			})
			if onAbort != nil {
				onAbort(origin, reason)
			}
			return
		}
		if frame.Kind == frameEpochQuery && frame.GroupID == cfg.GroupID && frame.Incarnation == incarnation {
			if frame.Destination != cfg.Rank {
				if relay != nil {
					relay(frame)
				}
				continue
			}
			var epoch uint32
			if localEpoch != nil {
				epoch = localEpoch(frame.Source)
			}
			_ = p.sendWithTimeout(controlFrame{
				Magic:       protocolMagic,
				Version:     protocolVersion,
				Kind:        frameEpochReply,
				GroupID:     cfg.GroupID,
				Incarnation: incarnation,
				Source:      cfg.Rank,
				Destination: frame.Source,
				Epoch:       epoch,
			}, abortWriteTimeout)
			continue
		}
		if frame.Kind == frameEpochReply && frame.GroupID == cfg.GroupID && frame.Incarnation == incarnation {
			if frame.Destination != cfg.Rank {
				if relay != nil {
					relay(frame)
				}
				continue
			}
			select {
			case p.epochReplies <- frame:
			default:
				select {
				case <-p.epochReplies:
				default:
				}
				select {
				case p.epochReplies <- frame:
				default:
				}
			}
			continue
		}
		select {
		case p.incoming <- frameResult{frame: frame}:
		case <-p.closing:
			return
		}
	}
}

func (p *controlPeer) queryEpoch(ctx context.Context, cfg Config, incarnation uint64, target int) (uint32, error) {
	if p == nil || p.conn == nil || p.epochReplies == nil {
		return 0, ErrClosed
	}
	if incarnation == 0 {
		incarnation = p.incarnation
	}
	if ctx == nil {
		ctx = context.Background()
	}
	p.queryMu.Lock()
	defer p.queryMu.Unlock()
	// Drain any stale replies before issuing the query.
	for {
		select {
		case <-p.epochReplies:
		default:
			goto drained
		}
	}
drained:
	if err := p.sendWithTimeout(controlFrame{
		Magic:       protocolMagic,
		Version:     protocolVersion,
		Kind:        frameEpochQuery,
		GroupID:     cfg.GroupID,
		Incarnation: incarnation,
		Source:      cfg.Rank,
		Destination: target,
	}, abortWriteTimeout); err != nil {
		return 0, err
	}
	timer := time.NewTimer(epochQueryTimeout)
	defer timer.Stop()
	for {
		select {
		case <-p.aborted:
			if err := p.abortErr.Load(); err != nil && *err != nil {
				return 0, *err
			}
			return 0, ErrPeerAborted
		case <-p.closing:
			return 0, ErrClosed
		case <-p.readerDone:
			return 0, ErrClosed
		case <-ctx.Done():
			return 0, ctx.Err()
		case reply := <-p.epochReplies:
			if reply.Source == target {
				return reply.Epoch, nil
			}
		case <-timer.C:
			return 0, context.DeadlineExceeded
		}
	}
}

func (p *controlPeer) readFrame(ctx context.Context) (controlFrame, error) {
	if p == nil || p.conn == nil {
		return controlFrame{}, fmt.Errorf("read control frame: %w", ErrClosed)
	}
	if p.incoming == nil {
		return readControlFrameContext(ctx, p.conn)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	select {
	case <-p.aborted:
		if err := p.abortErr.Load(); err != nil && *err != nil {
			return controlFrame{}, *err
		}
		return controlFrame{}, ErrPeerAborted
	case res := <-p.incoming:
		return res.frame, res.err
	case <-ctx.Done():
		return controlFrame{}, ctx.Err()
	}
}

func (p *controlPeer) close() error {
	if p == nil || p.conn == nil {
		return nil
	}
	p.closeOnce.Do(func() {
		if p.closing != nil {
			close(p.closing)
		}
		p.closeErr = p.conn.Close()
		if p.readerDone != nil {
			<-p.readerDone
		}
	})
	return p.closeErr
}

// coordinator owns control connections accepted by rank zero. It stays open
// after setup so out-of-band abort frames and barriers share the same framed
// TCP peers without touching the RDMA fast path.
type coordinator struct {
	listener    net.Listener
	peers       map[int]*controlPeer
	incarnation uint64
	topology    [][]int
}

func (c *coordinator) startReader(cfg Config, onAbort func(origin int, reason string)) {
	c.startControlReader(cfg, onAbort, nil)
}

func (c *coordinator) startControlReader(cfg Config, onAbort func(origin int, reason string), localEpoch func(peer int) uint32) {
	if c == nil {
		return
	}
	relay := func(frame controlFrame) {
		if dst := c.peers[frame.Destination]; dst != nil {
			_ = dst.sendWithTimeout(frame, abortWriteTimeout)
		}
	}
	for rank, peer := range c.peers {
		peerRank := rank
		peer.startControlReader(cfg, c.incarnation, func(origin int, reason string) {
			_ = c.broadcastAbortExcept(cfg, origin, reason, peerRank)
			if onAbort != nil {
				onAbort(origin, reason)
			}
		}, localEpoch, relay)
	}
}

func (c *coordinator) queryPeerEpoch(ctx context.Context, cfg Config, target int) (uint32, error) {
	if c == nil {
		return 0, ErrClosed
	}
	peer := c.peers[target]
	if peer == nil {
		return 0, fmt.Errorf("query peer %d epoch: %w", target, ErrProtocol)
	}
	return peer.queryEpoch(ctx, cfg, c.incarnation, target)
}

func (c *coordinator) broadcastAbort(cfg Config, origin int, reason string) error {
	return c.broadcastAbortExcept(cfg, origin, reason, -1)
}

func (c *coordinator) broadcastAbortExcept(cfg Config, origin int, reason string, skipRank int) error {
	if c == nil {
		return nil
	}
	var errs []error
	for rank, peer := range c.peers {
		if rank == skipRank {
			continue
		}
		if err := peer.sendAbortWithIncarnation(cfg, c.incarnation, origin, reason); err != nil {
			errs = append(errs, fmt.Errorf("abort rank %d: %w", rank, err))
		}
	}
	return errors.Join(errs...)
}

func (c *coordinator) close() error {
	if c == nil {
		return nil
	}
	var stack closeStack
	if c.listener != nil {
		stack.add(c.listener.Close)
	}
	for _, peer := range c.peers {
		stack.add(peer.close)
	}
	return stack.close()
}

func listenRendezvous(ctx context.Context, cfg Config) (*coordinator, error) {
	if cfg.Rank != 0 {
		return nil, fmt.Errorf("listen rendezvous rank %d: %w", cfg.Rank, ErrProtocol)
	}
	listener, err := net.Listen("tcp", cfg.Coordinator)
	if err != nil {
		return nil, fmt.Errorf("listen coordinator %q: %w", cfg.Coordinator, err)
	}
	return listenRendezvousWithListener(ctx, cfg, listener)
}

func listenRendezvousWithListener(ctx context.Context, cfg Config, listener net.Listener) (*coordinator, error) {
	if cfg.Rank != 0 || listener == nil {
		return nil, fmt.Errorf("listen rendezvous: %w", ErrProtocol)
	}
	incarnation, err := randomIncarnation()
	if err != nil {
		_ = listener.Close()
		return nil, err
	}
	coordinator := &coordinator{listener: listener, peers: make(map[int]*controlPeer), incarnation: incarnation}
	localPeers, _ := cfg.validate()
	topology := make([][]int, cfg.Size)
	topology[0] = localPeers
	for len(coordinator.peers) != cfg.Size-1 {
		conn, err := acceptContext(ctx, listener)
		if err != nil {
			_ = coordinator.close()
			return nil, err
		}
		peer, hello, err := acceptHello(conn, cfg)
		if err != nil {
			_ = conn.Close()
			_ = coordinator.close()
			return nil, err
		}
		if coordinator.peers[peer.rank] != nil {
			_ = conn.Close()
			_ = coordinator.close()
			return nil, fmt.Errorf("duplicate rank %d: %w", peer.rank, ErrProtocol)
		}
		topology[peer.rank] = hello.Peers
		coordinator.peers[peer.rank] = peer
	}
	if err := validateReciprocalTopology(topology); err != nil {
		_ = coordinator.close()
		return nil, err
	}
	coordinator.topology = topology
	for rank, peer := range coordinator.peers {
		peer.incarnation = incarnation
		if err := peer.send(controlFrame{
			Magic:       protocolMagic,
			Version:     protocolVersion,
			Kind:        frameHello,
			GroupID:     cfg.GroupID,
			Incarnation: incarnation,
			Source:      0,
			Destination: rank,
		}); err != nil {
			_ = coordinator.close()
			return nil, fmt.Errorf("acknowledge rank %d: %w", rank, err)
		}
	}
	return coordinator, nil
}

func dialRendezvous(ctx context.Context, cfg Config) (*controlPeer, error) {
	if cfg.Rank == 0 {
		return nil, fmt.Errorf("dial rendezvous rank zero: %w", ErrProtocol)
	}
	dialer := net.Dialer{}
	conn, err := dialer.DialContext(ctx, "tcp", cfg.Coordinator)
	if err != nil {
		return nil, fmt.Errorf("dial coordinator %q: %w", cfg.Coordinator, err)
	}
	peers, _ := cfg.validate()
	payload, err := json.Marshal(helloPayload{Size: cfg.Size, Peers: peers})
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("encode rendezvous hello: %w", err)
	}
	if err := writeControlFrame(conn, controlFrame{
		Magic:       protocolMagic,
		Version:     protocolVersion,
		Kind:        frameHello,
		GroupID:     cfg.GroupID,
		Source:      cfg.Rank,
		Destination: 0,
		Payload:     payload,
	}); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("send rendezvous hello: %w", err)
	}
	ack, err := readControlFrameContext(ctx, conn)
	if err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("read rendezvous acknowledgement: %w", err)
	}
	if ack.Kind != frameHello || ack.GroupID != cfg.GroupID || ack.Source != 0 || ack.Destination != cfg.Rank || ack.Incarnation == 0 {
		_ = conn.Close()
		return nil, fmt.Errorf("rendezvous acknowledgement: %w", ErrProtocol)
	}
	return &controlPeer{conn: conn, rank: 0, groupID: cfg.GroupID, incarnation: ack.Incarnation}, nil
}

func acceptHello(conn net.Conn, cfg Config) (*controlPeer, helloPayload, error) {
	hello, err := readControlFrame(conn)
	if err != nil {
		return nil, helloPayload{}, fmt.Errorf("read rendezvous hello: %w", err)
	}
	if hello.Kind != frameHello || hello.GroupID != cfg.GroupID || hello.Destination != 0 || hello.Source <= 0 || hello.Source >= cfg.Size || hello.Incarnation != 0 {
		return nil, helloPayload{}, fmt.Errorf("rendezvous hello: %w", ErrProtocol)
	}
	var payload helloPayload
	if err := json.Unmarshal(hello.Payload, &payload); err != nil {
		return nil, helloPayload{}, fmt.Errorf("decode rendezvous hello: %w", err)
	}
	if payload.Size != cfg.Size || !validPeerSet(payload.Peers, hello.Source, cfg.Size) {
		return nil, helloPayload{}, fmt.Errorf("rendezvous hello topology: %w", ErrProtocol)
	}
	return &controlPeer{conn: conn, rank: hello.Source, groupID: cfg.GroupID}, payload, nil
}

func acceptContext(ctx context.Context, listener net.Listener) (net.Conn, error) {
	type result struct {
		conn net.Conn
		err  error
	}
	accepted := make(chan result, 1)
	go func() {
		conn, err := listener.Accept()
		accepted <- result{conn: conn, err: err}
	}()
	select {
	case result := <-accepted:
		if result.err != nil {
			return nil, fmt.Errorf("accept coordinator connection: %w", result.err)
		}
		return result.conn, nil
	case <-ctx.Done():
		_ = listener.Close()
		return nil, ctx.Err()
	}
}

func validateReciprocalTopology(topology [][]int) error {
	for rank, peers := range topology {
		if !validPeerSet(peers, rank, len(topology)) {
			return fmt.Errorf("topology rank %d: %w", rank, ErrProtocol)
		}
		for _, peer := range peers {
			if !containsRank(topology[peer], rank) {
				return fmt.Errorf("topology %d -> %d is not reciprocal: %w", rank, peer, ErrProtocol)
			}
		}
	}
	return nil
}

func validPeerSet(peers []int, rank, size int) bool {
	if rank < 0 || rank >= size {
		return false
	}
	seen := make(map[int]bool, len(peers))
	for _, peer := range peers {
		if peer < 0 || peer >= size || peer == rank || seen[peer] {
			return false
		}
		seen[peer] = true
	}
	return true
}

func containsRank(peers []int, want int) bool {
	for _, peer := range peers {
		if peer == want {
			return true
		}
	}
	return false
}

func sortedPeers(peers []int) []int {
	copy := append([]int(nil), peers...)
	sort.Ints(copy)
	return copy
}

func randomIncarnation() (uint64, error) {
	var data [8]byte
	if _, err := cryptorand.Read(data[:]); err != nil {
		return 0, fmt.Errorf("generate group incarnation: %w", err)
	}
	value := uint64(0)
	for _, b := range data {
		value = value<<8 | uint64(b)
	}
	if value == 0 {
		value = 1
	}
	return value, nil
}
