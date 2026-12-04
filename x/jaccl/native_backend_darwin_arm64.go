//go:build darwin && arm64

package jaccl

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"unsafe"

	"github.com/tmc/apple/rdma"
)

// directMRMinBytes is the minimum payload size for attempting zero-copy direct
// MR caching. Smaller payloads stage through the pre-registered 512 KiB slots.
const directMRMinBytes = 64 << 10

// nativeBackend owns a connected set of native UC links. Its operation mutex
// serializes collectives and keeps link work-ID epochs monotonic per rank.
type nativeBackend struct {
	cfg Config

	deviceList   *rdma.DeviceList
	devices      map[string]*nativeDevice
	links        map[int]*nativeLink
	allLinks     map[linkKey]*nativeLink
	destinations map[linkKey]nativeDestination
	ring         bool
	ringLeft     []*nativeLink
	ringRight    []*nativeLink
	coordinator  *coordinator
	peer         *controlPeer
	p2p          *p2pBroker
	mrCache      *mrCache

	// Cached peer-indexed slice and reusable scratch buffers for Ring and
	// Size >= 3 mesh collectives (avoids per-op heap allocations).
	meshPeers   []*nativeLink
	meshWires   [][]*nativeLink // [wire][peer]; nil unless the mesh has 2+ wires
	ringScratch []byte
	meshScratch meshScratch
	qos         wireQoSScratch // guarded by operationMu
	wireQoS     WireQoSMode    // resolved from cfg.effectiveWireQoS in bindLinks
	stripes     stripePool     // lazy persistent workers for multi-wire collectives

	closed      chan struct{}
	closeOnce   sync.Once
	closeErr    error
	aborted     chan struct{}
	abortOnce   sync.Once
	abortErr    atomic.Pointer[error]
	onPeerAbort func(error)
	operationMu sync.Mutex
	epoch       uint32
	p2pEpoch    map[int]uint32
}

func (b *nativeBackend) peerAbortErr() error {
	if b != nil {
		if err := b.abortErr.Load(); err != nil && *err != nil {
			return *err
		}
	}
	return ErrPeerAborted
}

func (b *nativeBackend) signalPeerAbort(err error) {
	if b == nil {
		return
	}
	if err == nil {
		err = ErrPeerAborted
	}
	b.abortOnce.Do(func() {
		b.abortErr.Store(&err)
		if b.aborted != nil {
			close(b.aborted)
		}
		if b.onPeerAbort != nil {
			b.onPeerAbort(err)
		}
	})
}

func (b *nativeBackend) localPeerEpoch(peer int) uint32 {
	if b == nil {
		return 0
	}
	if link := b.links[peer]; link != nil {
		return link.opEpoch.Load()
	}
	return 0
}

func (b *nativeBackend) queryPeerEpoch(ctx context.Context, peer int) (uint32, error) {
	if b == nil {
		return 0, ErrClosed
	}
	if b.coordinator != nil {
		return b.coordinator.queryPeerEpoch(ctx, b.cfg, peer)
	}
	if b.peer != nil {
		return b.peer.queryEpoch(ctx, b.cfg, b.peer.incarnation, peer)
	}
	return 0, ErrClosed
}

func (b *nativeBackend) startAbortWatch(onAbort func(error)) {
	if b == nil {
		return
	}
	b.onPeerAbort = onAbort
	handle := func(origin int, reason string) {
		b.signalPeerAbort(formatPeerAbort(origin, reason))
	}
	if b.coordinator != nil {
		b.coordinator.startControlReader(b.cfg, handle, b.localPeerEpoch)
		return
	}
	if b.peer != nil {
		b.peer.startControlReader(b.cfg, b.peer.incarnation, handle, b.localPeerEpoch, nil)
	}
}

func (b *nativeBackend) abortPeers(reason error) {
	if b == nil {
		return
	}
	msg := ""
	if reason != nil {
		msg = reason.Error()
	}
	if b.coordinator != nil {
		_ = b.coordinator.broadcastAbort(b.cfg, b.cfg.Rank, msg)
		return
	}
	if b.peer != nil {
		_ = b.peer.sendAbort(b.cfg, b.cfg.Rank, msg)
	}
}

func (b *nativeBackend) beginClose() {
	if b == nil {
		return
	}
	b.closeOnce.Do(func() {
		close(b.closed)
		b.closeErr = b.closeControl()
	})
}

func (b *nativeBackend) close() error {
	if b == nil {
		return nil
	}
	b.beginClose()
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	b.stripes.close()
	var errs []error
	errs = append(errs, b.closeErr)
	// Teardown order: closeNativeLinks (QP -> MR -> CQ) -> mrCache.Close ->
	// deallocNativeLinkPDs (PD) -> nativeDevice.Close (ctx) -> DeviceList.Close.
	errs = append(errs, closeNativeLinks(b.allLinks))
	if b.mrCache != nil {
		errs = append(errs, b.mrCache.Close())
		b.mrCache = nil
	}
	errs = append(errs, deallocNativeLinkPDs(b.allLinks))
	for _, name := range sortedDeviceNames(b.devices) {
		errs = append(errs, b.devices[name].Close())
		b.devices[name] = nil
	}
	if b.deviceList != nil {
		errs = append(errs, b.deviceList.Close())
		b.deviceList = nil
	}
	b.p2p = nil
	b.coordinator = nil
	b.peer = nil
	return errors.Join(errs...)
}

func (b *nativeBackend) closeControl() error {
	var errs []error
	if b.p2p != nil {
		errs = append(errs, b.p2p.close())
	}
	if b.coordinator != nil {
		errs = append(errs, b.coordinator.close())
	}
	if b.peer != nil {
		errs = append(errs, b.peer.close())
	}
	return errors.Join(errs...)
}

// bindLinks ensures every nativeLink sees b.closed, b.aborted, and the
// configured stall timeout, and populates the cached peer slice for mesh
// collectives. Called under b.operationMu.
func (b *nativeBackend) bindLinks() {
	if b.meshPeers != nil {
		return
	}
	opTimeout := b.cfg.effectiveOpTimeout()
	hasControl := b.coordinator != nil || b.peer != nil
	bind := func(link *nativeLink) {
		if link == nil {
			return
		}
		link.closed = b.closed
		link.aborted = b.aborted
		link.abortErr = b.peerAbortErr
		link.opTimeout = opTimeout
		if hasControl {
			peer := link.peer
			link.queryPeerEpoch = func(ctx context.Context) (uint32, error) {
				return b.queryPeerEpoch(ctx, peer)
			}
		}
	}
	for _, link := range b.allLinks {
		bind(link)
	}
	for _, link := range b.links {
		bind(link)
	}
	for _, link := range b.ringLeft {
		bind(link)
	}
	for _, link := range b.ringRight {
		bind(link)
	}
	peers := make([]*nativeLink, b.cfg.Size)
	for peer, link := range b.links {
		if peer >= 0 && peer < len(peers) {
			peers[peer] = link
		}
	}
	b.meshPeers = peers
	b.meshWires = b.stripeWires()
	b.wireQoS = b.cfg.effectiveWireQoS()
	b.stripes.qosMode = b.wireQoS
}

// stripeWires returns the mesh wires indexed [wire][peer], or nil when the
// backend is a ring or every peer has a single wire.
func (b *nativeBackend) stripeWires() [][]*nativeLink {
	if b.ring {
		return nil
	}
	var wires [][]*nativeLink
	for wire := range jacclMeshMaxWires {
		row := make([]*nativeLink, b.cfg.Size)
		complete := true
		for peer := range row {
			if peer == b.cfg.Rank {
				continue
			}
			if row[peer] = b.allLinks[linkKey{Peer: peer, Wire: wire}]; row[peer] == nil {
				complete = false
			}
		}
		if !complete {
			break
		}
		wires = append(wires, row)
	}
	if len(wires) < 2 {
		return nil
	}
	return wires
}

// stripedAllReduce splits a large mesh all-reduce across every wire, one
// concurrent pipeline per wire. Wire 0 runs inline reusing b.qos; wires 1..W-1
// run on persistent stripePool workers with per-worker sticky QoS state.
func (b *nativeBackend) stripedAllReduce(ctx context.Context, dst, src []byte, dtype DType, op ReduceOp) error {
	elemSize, err := dtype.Size()
	if err != nil {
		return err
	}
	if b.stripes.wire0QoS == nil {
		b.stripes.wire0QoS = &b.qos
	}
	rank, size := b.cfg.Rank, b.cfg.Size
	if size > 2 {
		return b.stripes.dispatch(ctx, len(b.meshWires), len(src), elemSize, runMultiRankStripeAllReduce, stripeJob{
			backend: b,
			dst:     dst,
			src:     src,
			dtype:   dtype,
			op:      op,
			rank:    rank,
			size:    size,
		})
	}
	inSrc := src
	if slicesOverlap(dst, src) {
		// Consuming one stripe must not overwrite bytes another stripe
		// has yet to send.
		inSrc = b.meshScratch.ensureOwn(src)
	}
	return b.stripedTwoRankAllReduce(ctx, dst, inSrc, dtype, op, elemSize)
}

type directSendPin struct {
	link   *nativeLink
	addr   uintptr
	length uintptr
	src    []byte
}

// stripedTwoRankAllReduce drives all 2-rank mesh wires concurrently from the
// caller's single locked UserInteractive OS thread via driveMultiWire, avoiding
// per-op worker wakeup and channel synchronization overhead.
func (b *nativeBackend) stripedTwoRankAllReduce(ctx context.Context, dst, src []byte, dtype DType, op ReduceOp, elemSize int) error {
	wt := lockWireThreadWithMode(&b.qos, b.wireQoS)
	defer wt.unlock(&b.qos)

	rank := b.cfg.Rank
	peer := 1 - rank
	wires := len(b.meshWires)
	if wires > jacclMeshMaxWires {
		wires = jacclMeshMaxWires
	}
	var links [jacclMeshMaxWires]*nativeLink
	var consumers [jacclMeshMaxWires]reduceChunkConsumer
	var srcs [jacclMeshMaxWires][]byte
	var pins [jacclMeshMaxWires]directSendPin
	n := 0
	pinCount := 0
	for w := range wires {
		lo, hi := stripeRange(len(src), elemSize, wires, w)
		if lo >= hi {
			continue
		}
		link := b.meshWires[w][peer]
		stripeSrc := src[lo:hi]
		links[n] = link
		consumers[n] = reduceChunkConsumer{
			dst:   dst[lo:hi],
			src:   stripeSrc,
			dtype: dtype,
			op:    op,
			rank:  rank,
		}
		srcs[n] = stripeSrc
		if addr, length, ok := b.acquireDirectSend(link, stripeSrc); ok {
			pins[pinCount] = directSendPin{link: link, addr: addr, length: length, src: stripeSrc}
			pinCount++
		}
		n++
	}
	err := driveMultiWire(ctx, links[:n], consumers[:n], srcs[:n])
	for i := pinCount - 1; i >= 0; i-- {
		b.releaseDirectSend(pins[i].link, pins[i].addr, pins[i].length, pins[i].src)
	}
	return err
}

// mrCacheStats reports the MR cache counters for benchmark telemetry.
func (b *nativeBackend) mrCacheStats() mrCacheStats {
	if b == nil {
		return mrCacheStats{}
	}
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	return b.mrCache.stats()
}

func (b *nativeBackend) send(ctx context.Context, dst int, src []byte) error {
	if b == nil || dst == b.cfg.Rank || b.links[dst] == nil {
		return fmt.Errorf("send to rank %d: %w", dst, ErrProtocol)
	}
	return b.pointToPoint(ctx, dst, src, nil, true)
}

func (b *nativeBackend) recv(ctx context.Context, src int, dst []byte) error {
	if b == nil || src == b.cfg.Rank || b.links[src] == nil {
		return fmt.Errorf("recv from rank %d: %w", src, ErrProtocol)
	}
	return b.pointToPoint(ctx, src, nil, dst, false)
}

func (b *nativeBackend) pointToPoint(ctx context.Context, peer int, src, dst []byte, sending bool) error {
	if ctx == nil {
		ctx = context.Background()
	}
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	select {
	case <-b.aborted:
		return b.peerAbortErr()
	case <-b.closed:
		return ErrClosed
	default:
	}
	if err := ctx.Err(); err != nil {
		return preWireError{err}
	}
	b.bindLinks()
	links := b.pointToPointLinks(peer, sending)
	if len(links) == 0 {
		return fmt.Errorf("point-to-point link for rank %d: %w", peer, ErrProtocol)
	}
	length := len(src)
	if !sending {
		length = len(dst)
	}
	if length == 0 {
		return nil
	}
	if !b.ring || len(links) == 1 {
		wt := lockWireThreadWithMode(&b.qos, b.wireQoS)
		defer wt.unlock(&b.qos)
		if sending {
			if addr, length, ok := b.acquireDirectSend(links[0], src); ok {
				defer b.releaseDirectSend(links[0], addr, length, src)
			}
			return wireSend(ctx, links[0], src)
		}
		if addr, length, ok := b.acquireDirectRecv(links[0], dst); ok {
			defer b.releaseDirectRecv(links[0], addr, length, dst)
		}
		return wireRecv(ctx, links[0], dst)
	}
	for wire, link := range links {
		start, end := pointToPointWireRange(length, wire, len(links))
		if start == end {
			continue
		}
		if sending {
			if err := wireSend(ctx, link, src[start:end]); err != nil {
				return fmt.Errorf("point-to-point wire %d: %w", wire, err)
			}
		} else if err := wireRecv(ctx, link, dst[start:end]); err != nil {
			return fmt.Errorf("point-to-point wire %d: %w", wire, err)
		}
	}
	return nil
}

func (b *nativeBackend) pointToPointLinks(peer int, sending bool) []*nativeLink {
	if b == nil || !b.ring || len(b.ringLeft) == 0 || len(b.ringRight) == 0 {
		if b == nil || b.links[peer] == nil {
			return nil
		}
		return []*nativeLink{b.links[peer]}
	}
	left := (b.cfg.Rank + b.cfg.Size - 1) % b.cfg.Size
	right := (b.cfg.Rank + 1) % b.cfg.Size
	if sending {
		// Standalone JACCL intentionally biases a two-rank send toward left.
		if peer == left {
			return b.ringLeft
		}
		if peer == right {
			return b.ringRight
		}
		return nil
	}
	// Standalone JACCL intentionally biases a two-rank receive toward right.
	if peer == right {
		return b.ringRight
	}
	if peer == left {
		return b.ringLeft
	}
	return nil
}

func pointToPointWireRange(length, wire, wires int) (int, int) {
	bytesPerWire := (length + wires - 1) / wires
	start := min(length, wire*bytesPerWire)
	end := min(length, (wire+1)*bytesPerWire)
	return start, end
}

func (b *nativeBackend) barrier(ctx context.Context) error {
	return b.collective(ctx, operation{Name: "barrier"}, func(uint32) error { return nil })
}

// uniqueLinkPDs returns the deduplicated non-zero protection domains across
// b.allLinks, falling back to b.links when b.allLinks is empty.
func (b *nativeBackend) uniqueLinkPDs() []uintptr {
	var pds []uintptr
	add := func(link *nativeLink) {
		if link == nil || link.pd == 0 {
			return
		}
		pd := uintptr(link.pd)
		if containsPD(pds, pd) {
			return
		}
		pds = append(pds, pd)
	}
	if len(b.allLinks) > 0 {
		for _, key := range sortedLinkKeys(b.allLinks) {
			add(b.allLinks[key])
		}
		return pds
	}
	for _, link := range b.links {
		add(link)
	}
	sort.Slice(pds, func(i, j int) bool { return pds[i] < pds[j] })
	return pds
}

func (b *nativeBackend) registerBuffer(buf []byte) error {
	if b == nil || b.mrCache == nil || len(buf) < directMRMinBytes || !supportsDynamicMR() {
		return nil
	}
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(buf)))
	length := uintptr(len(buf))
	err := b.mrCache.RegisterOnPDs(b.uniqueLinkPDs(), addr, length)
	runtime.KeepAlive(buf)
	if err != nil && addr+length > providerMRAddrLimit {
		return fmt.Errorf("register buffer at %#x: address is above 1 TiB, which Apple's RDMA provider does not register (Go heap memory lives there; use mmap or Metal memory): %w", addr, err)
	}
	return err
}

// providerMRAddrLimit is the highest end address Apple's RDMA provider has
// been observed to register (macOS 27.2). ibv_reg_mr returns ENOMEM for any
// range that reaches it, which includes all Go heap memory.
const providerMRAddrLimit = 1 << 40

func (b *nativeBackend) unregisterBuffer(buf []byte) error {
	if b == nil || b.mrCache == nil || len(buf) < directMRMinBytes {
		return nil
	}
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(buf)))
	length := uintptr(len(buf))
	err := b.mrCache.UnregisterOnPDs(b.uniqueLinkPDs(), addr, length)
	runtime.KeepAlive(buf)
	return err
}

func (b *nativeBackend) acquireDirectSend(link *nativeLink, src []byte) (uintptr, uintptr, bool) {
	if b.mrCache == nil || link == nil || link.pd == 0 || len(src) < directMRMinBytes {
		return 0, 0, false
	}
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(src)))
	length := uintptr(len(src))
	handle, ok := b.mrCache.Lookup(uintptr(link.pd), addr, length)
	if !ok {
		return 0, 0, false
	}
	link.directSendBase = uint64(addr)
	link.directSendLen = uint64(length)
	link.directSendLKey = handle.lkey
	return addr, length, true
}

func (b *nativeBackend) releaseDirectSend(link *nativeLink, addr, length uintptr, src []byte) {
	link.directSendBase = 0
	link.directSendLen = 0
	link.directSendLKey = 0
	b.mrCache.Release(uintptr(link.pd), addr, length)
	runtime.KeepAlive(src)
}

func (b *nativeBackend) acquireDirectRecv(link *nativeLink, dst []byte) (uintptr, uintptr, bool) {
	if b.mrCache == nil || link == nil || link.pd == 0 || len(dst) < directMRMinBytes {
		return 0, 0, false
	}
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(dst)))
	length := uintptr(len(dst))
	handle, ok := b.mrCache.Lookup(uintptr(link.pd), addr, length)
	if !ok {
		return 0, 0, false
	}
	link.directRecvBase = uint64(addr)
	link.directRecvLen = uint64(length)
	link.directRecvLKey = handle.lkey
	return addr, length, true
}

func (b *nativeBackend) releaseDirectRecv(link *nativeLink, addr, length uintptr, dst []byte) {
	link.directRecvBase = 0
	link.directRecvLen = 0
	link.directRecvLKey = 0
	b.mrCache.Release(uintptr(link.pd), addr, length)
	runtime.KeepAlive(dst)
}

func (b *nativeBackend) enterFastCollective(ctx context.Context) error {
	if b == nil {
		return ErrClosed
	}
	select {
	case <-b.aborted:
		return b.peerAbortErr()
	case <-b.closed:
		return ErrClosed
	default:
	}
	if err := ctx.Err(); err != nil {
		return preWireError{err}
	}
	b.bindLinks()
	return nil
}

func (b *nativeBackend) allGather(ctx context.Context, dst, src []byte) error {
	if ctx == nil {
		ctx = context.Background()
	}
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	if err := b.enterFastCollective(ctx); err != nil {
		return err
	}
	if b.cfg.Size == 1 || len(src) == 0 {
		copy(dst, src)
		return nil
	}
	if b.ring {
		return b.ringGather(ctx, dst, src)
	}
	copy(dst[b.cfg.Rank*len(src):], src)
	if len(b.meshWires) > 1 && len(src) >= effectiveMeshStripeMinBytes() {
		return meshStripedAllGather(ctx, b.cfg.Rank, b.cfg.Size, b.meshWires, dst, len(src), lockWireThreadFuncWithMode(b.wireQoS))
	}
	if b.cfg.Size == 2 {
		peer := 1 - b.cfg.Rank
		link := b.meshPeers[peer]
		if link == nil {
			return fmt.Errorf("all gather link to rank %d: %w", peer, ErrProtocol)
		}
		recvDst := dst[peer*len(src) : (peer+1)*len(src)]
		wt := lockWireThreadWithMode(&b.qos, b.wireQoS)
		defer wt.unlock(&b.qos)
		if !slicesOverlap(dst, src) {
			if addr, length, ok := b.acquireDirectSend(link, src); ok {
				defer b.releaseDirectSend(link, addr, length, src)
			}
			if addr, length, ok := b.acquireDirectRecv(link, recvDst); ok {
				defer b.releaseDirectRecv(link, addr, length, recvDst)
			}
		}
		return wireExchangeInto(ctx, link, src, recvDst, 0)
	}
	return meshAllGatherWithScratch(ctx, b.cfg.Rank, b.cfg.Size, b.meshPeers, dst, len(src), &b.meshScratch)
}

func (b *nativeBackend) allReduce(ctx context.Context, dst, src []byte, dtype DType, op ReduceOp) error {
	if ctx == nil {
		ctx = context.Background()
	}
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	if err := b.enterFastCollective(ctx); err != nil {
		return err
	}
	if b.cfg.Size == 1 || len(src) == 0 {
		copy(dst, src)
		return nil
	}
	if b.ring {
		need := b.cfg.Size * len(src)
		if cap(b.ringScratch) < need {
			b.ringScratch = make([]byte, need)
		}
		gathered := b.ringScratch[:need]
		if err := b.ringGather(ctx, gathered, src); err != nil {
			return err
		}
		return reduceRing(dst, gathered, b.cfg.Size, len(src), dtype, op, len(b.ringLeft))
	}
	if len(b.meshWires) > 1 && len(src) >= effectiveMeshStripeMinBytes() {
		return b.stripedAllReduce(ctx, dst, src, dtype, op)
	}
	if b.cfg.Size == 2 {
		peer := 1 - b.cfg.Rank
		link := b.meshPeers[peer]
		if link == nil {
			return fmt.Errorf("all reduce link to rank %d: %w", peer, ErrProtocol)
		}
		alias := slicesOverlap(dst, src)
		inSrc := src
		if alias && len(src) > nativeSlotBytes {
			// Multi-chunk in-place reduce: copy src so consuming an earlier
			// chunk cannot overwrite bytes not yet staged for sending.
			inSrc = b.meshScratch.ensureOwn(src)
			alias = false
		}
		consumer := reduceChunkConsumer{
			dst:   dst,
			src:   inSrc,
			dtype: dtype,
			op:    op,
			rank:  b.cfg.Rank,
			alias: alias,
		}
		wt := lockWireThreadWithMode(&b.qos, b.wireQoS)
		defer wt.unlock(&b.qos)
		if !alias {
			if addr, length, ok := b.acquireDirectSend(link, inSrc); ok {
				defer b.releaseDirectSend(link, addr, length, inSrc)
			}
		}
		return driveWire(ctx, link, consumer, inSrc, 0)
	}
	return meshAllReduceWithScratch(ctx, b.cfg.Rank, b.cfg.Size, b.meshPeers, dst, src, dtype, op, &b.meshScratch)
}

func (b *nativeBackend) collective(ctx context.Context, op operation, fn func(uint32) error) error {
	if b == nil {
		return ErrClosed
	}
	if ctx == nil {
		ctx = context.Background()
	}
	b.operationMu.Lock()
	defer b.operationMu.Unlock()
	select {
	case <-b.aborted:
		return b.peerAbortErr()
	case <-b.closed:
		return ErrClosed
	default:
	}
	if err := ctx.Err(); err != nil {
		return preWireError{err}
	}
	if b.epoch == ^uint32(0) {
		return fmt.Errorf("operation epoch exhausted: %w", ErrProtocol)
	}
	b.epoch++
	epoch := b.epoch
	var err error
	if b.coordinator != nil {
		err = b.coordinator.agree(ctx, b.cfg, epoch, op)
	} else {
		err = b.peer.agree(ctx, b.cfg, epoch, op)
	}
	if err != nil {
		return fmt.Errorf("agree %s epoch %d: %w", op.Name, epoch, err)
	}
	if err := fn(epoch); err != nil {
		return fmt.Errorf("%s epoch %d: %w", op.Name, epoch, err)
	}
	// Agreement before the payload admits matching work. Agreement after it
	// keeps a faster rank from closing its control sessions while a peer is
	// completing the same collective.
	if b.coordinator != nil {
		err = b.coordinator.agree(ctx, b.cfg, epoch, op)
	} else {
		err = b.peer.agree(ctx, b.cfg, epoch, op)
	}
	if err != nil {
		return fmt.Errorf("complete %s epoch %d: %w", op.Name, epoch, err)
	}
	return nil
}

func sortedLinkKeys(links map[linkKey]*nativeLink) []linkKey {
	keys := make([]linkKey, 0, len(links))
	for key := range links {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].Peer != keys[j].Peer {
			return keys[i].Peer < keys[j].Peer
		}
		if keys[i].Direction != keys[j].Direction {
			return keys[i].Direction < keys[j].Direction
		}
		return keys[i].Wire < keys[j].Wire
	})
	return keys
}

func sortedDeviceNames(devices map[string]*nativeDevice) []string {
	names := make([]string, 0, len(devices))
	for name := range devices {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (b *nativeBackend) primaryDevice() *nativeDevice {
	if b == nil || len(b.devices) == 0 {
		return nil
	}
	var first *nativeDevice
	for _, name := range sortedDeviceNames(b.devices) {
		device := b.devices[name]
		if device == nil {
			continue
		}
		if first == nil {
			first = device
			continue
		}
		if device.name != first.name {
			return nil
		}
	}
	return first
}
