package jaccl

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
)

const (
	// groupStateClosing and groupStatePoisoned occupy bits 62 and 61 of
	// Group.state; the low 61 bits hold the active operation count.
	groupStateClosing   int64 = 1 << 62
	groupStatePoisoned  int64 = 1 << 61
	groupStateCountMask int64 = groupStatePoisoned - 1
)

// Group is a live RDMA communicator.
type Group struct {
	rank int
	size int

	// state packs the active operation count in the low 61 bits and
	// groupStatePoisoned / groupStateClosing in bits 61..62.
	state atomic.Int64

	// backend is set at construction and never mutated afterward.
	backend groupBackend

	mu           sync.Mutex
	closing      bool
	poison       error
	closeDone    chan struct{}
	closeDrained chan struct{}
	closeErr     error
}

type groupBackend interface {
	beginClose()
	close() error
	send(context.Context, int, []byte) error
	recv(context.Context, int, []byte) error
	barrier(context.Context) error
	allGather(context.Context, []byte, []byte) error
	allReduce(context.Context, []byte, []byte, DType, ReduceOp) error
}

type bufferRegistrar interface {
	registerBuffer([]byte) error
	unregisterBuffer([]byte) error
}

type peerAborter interface {
	abortPeers(reason error)
}

// Open validates cfg and opens an RDMA group.
func Open(ctx context.Context, cfg Config) (*Group, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if _, err := cfg.validate(); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return open(ctx, cfg)
}

// OpenEnv reads a standalone JACCL-compatible environment configuration and
// opens the resulting group.
func OpenEnv(ctx context.Context) (*Group, error) {
	cfg, err := ConfigFromEnv()
	if err != nil {
		return nil, err
	}
	return Open(ctx, cfg)
}

// Rank reports the local rank.
func (g *Group) Rank() int {
	if g == nil {
		return -1
	}
	return g.rank
}

// Size reports the number of ranks in the group.
func (g *Group) Size() int {
	if g == nil {
		return 0
	}
	return g.size
}

// Close releases the group's resources. It is safe to call more than once.
func (g *Group) Close() error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	if g.closing {
		done := g.closeDone
		g.mu.Unlock()
		<-done
		return g.closeErr
	}
	g.closing = true
	g.closeDone = make(chan struct{})
	drained := make(chan struct{})
	g.closeDrained = drained
	backend := g.backend
	if g.state.Add(groupStateClosing)&groupStateCountMask == 0 {
		close(drained)
		g.closeDrained = nil
	}
	g.mu.Unlock()

	if backend != nil {
		backend.beginClose()
	}
	<-drained

	var err error
	if backend != nil {
		err = backend.close()
	}
	g.mu.Lock()
	g.closeErr = err
	close(g.closeDone)
	g.mu.Unlock()
	return err
}

// RegisterBuffer pre-registers a page-aligned buffer (e.g. mmap or Metal
// unified-memory slab) across all RDMA links in the group so subsequent
// collectives can use zero-copy direct MRs without hot-path ibv_reg_mr skew.
// Apple's RDMA provider registers only memory below 1 TiB, so a buffer from
// the Go heap cannot be registered; collectives on it use staging copies.
// Shared Metal buffers (macOS 27.2) land below 1 TiB and register.
// Buffers smaller than 64 KiB, or whose start address or length is not a
// multiple of the page size, are not registered and RegisterBuffer returns nil.
// Callers with non-page-multiple logical payloads should register the
// page-aligned backing buffer (e.g. full mmap or Metal allocatedSize) and pass
// any sub-slice to collectives, which still uses zero-copy direct MRs via
// sub-range lookup.
// Callers should synchronize peers (e.g. Barrier) after registration and call
// UnregisterBuffer before freeing or unmapping buf.
func (g *Group) RegisterBuffer(buf []byte) error {
	if g == nil {
		return ErrClosed
	}
	g.mu.Lock()
	if g.closing {
		g.mu.Unlock()
		return ErrClosed
	}
	if g.poison != nil {
		err := g.poison
		g.mu.Unlock()
		return err
	}
	reg, ok := g.backend.(bufferRegistrar)
	if !ok {
		g.mu.Unlock()
		return nil
	}
	g.state.Add(1)
	g.mu.Unlock()
	defer g.leaveOp()
	return reg.registerBuffer(buf)
}

// UnregisterBuffer deregisters a buffer previously registered with RegisterBuffer.
func (g *Group) UnregisterBuffer(buf []byte) error {
	if g == nil {
		return nil
	}
	g.mu.Lock()
	if g.closing {
		g.mu.Unlock()
		return nil
	}
	reg, ok := g.backend.(bufferRegistrar)
	if !ok {
		g.mu.Unlock()
		return nil
	}
	g.state.Add(1)
	g.mu.Unlock()
	defer g.leaveOp()
	return reg.unregisterBuffer(buf)
}

// Send transfers src to dst.
func (g *Group) Send(ctx context.Context, dst int, src []byte) error {
	if g == nil {
		return ErrClosed
	}
	if dst < 0 || dst >= g.size || dst == g.rank {
		return fmt.Errorf("send destination %d: %w", dst, ErrProtocol)
	}
	ctx, backend, err := g.enterOp(ctx, "send")
	if err != nil {
		return err
	}
	err = backend.send(ctx, dst, src)
	if err != nil {
		err = g.finishOpErr("send", backend, err)
	}
	g.leaveOp()
	return err
}

// Recv transfers bytes from src into dst.
func (g *Group) Recv(ctx context.Context, src int, dst []byte) error {
	if g == nil {
		return ErrClosed
	}
	if src < 0 || src >= g.size || src == g.rank {
		return fmt.Errorf("recv source %d: %w", src, ErrProtocol)
	}
	ctx, backend, err := g.enterOp(ctx, "recv")
	if err != nil {
		return err
	}
	err = backend.recv(ctx, src, dst)
	if err != nil {
		err = g.finishOpErr("recv", backend, err)
	}
	g.leaveOp()
	return err
}

// Barrier waits until every rank enters the barrier.
func (g *Group) Barrier(ctx context.Context) error {
	ctx, backend, err := g.enterOp(ctx, "barrier")
	if err != nil {
		return err
	}
	err = backend.barrier(ctx)
	if err != nil {
		err = g.finishOpErr("barrier", backend, err)
	}
	g.leaveOp()
	return err
}

// AllGather gathers src from every rank into rank-major dst.
func (g *Group) AllGather(ctx context.Context, dst, src []byte) error {
	if g == nil {
		return ErrClosed
	}
	if len(src) > 0 && g.size > int(^uint(0)>>1)/len(src) {
		return fmt.Errorf("all gather length overflows: %w", ErrProtocol)
	}
	if len(dst) != g.size*len(src) {
		return fmt.Errorf("all gather destination length %d, want %d: %w", len(dst), g.size*len(src), ErrProtocol)
	}
	ctx, backend, err := g.enterOp(ctx, "all gather")
	if err != nil {
		return err
	}
	err = backend.allGather(ctx, dst, src)
	if err != nil {
		err = g.finishOpErr("all gather", backend, err)
	}
	g.leaveOp()
	return err
}

// AllReduce reduces src into dst.
func (g *Group) AllReduce(ctx context.Context, dst, src []byte, dtype DType, op ReduceOp) error {
	if g == nil {
		return ErrClosed
	}
	width, err := dtype.Size()
	if err != nil {
		return err
	}
	if !op.valid() {
		return fmt.Errorf("reduce operation %d: %w", op, ErrProtocol)
	}
	if len(dst) != len(src) || len(src)%width != 0 {
		return fmt.Errorf("all reduce lengths dst=%d src=%d dtype=%d: %w", len(dst), len(src), dtype, ErrProtocol)
	}
	if slicesOverlap(dst, src) && !sameSlice(dst, src) {
		return fmt.Errorf("all reduce source and destination partially overlap: %w", ErrProtocol)
	}
	ctx, backend, err := g.enterOp(ctx, "all reduce")
	if err != nil {
		return err
	}
	err = backend.allReduce(ctx, dst, src, dtype, op)
	if err != nil {
		err = g.finishOpErr("all reduce", backend, err)
	}
	g.leaveOp()
	return err
}

// AllSum reduces src into dst using addition.
func (g *Group) AllSum(ctx context.Context, dst, src []byte, dtype DType) error {
	return g.AllReduce(ctx, dst, src, dtype, Sum)
}

// AllMax reduces src into dst using the greater value.
func (g *Group) AllMax(ctx context.Context, dst, src []byte, dtype DType) error {
	return g.AllReduce(ctx, dst, src, dtype, Max)
}

// AllMin reduces src into dst using the lesser value.
func (g *Group) AllMin(ctx context.Context, dst, src []byte, dtype DType) error {
	return g.AllReduce(ctx, dst, src, dtype, Min)
}

// preWireError wraps an error that occurred before any work request or control
// message was posted on the wire, so Group returns the underlying error
// without poisoning itself or closing the backend.
type preWireError struct {
	err error
}

func (e preWireError) Error() string { return e.err.Error() }
func (e preWireError) Unwrap() error { return e.err }

// poisonFromPeer records an out-of-band peer abort so subsequent operations
// fail closed with ErrPoisoned wrapping ErrPeerAborted.
func (g *Group) poisonFromPeer(err error) {
	if g == nil {
		return
	}
	if err == nil {
		err = ErrPeerAborted
	}
	g.mu.Lock()
	if !g.closing && g.poison == nil {
		g.poison = err
		g.state.Add(groupStatePoisoned)
	}
	g.mu.Unlock()
}

func opError(operation string, err error) error {
	return fmt.Errorf("%s: %w", operation, err)
}

func (g *Group) enterOp(ctx context.Context, operation string) (context.Context, groupBackend, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, opError(operation, err)
	}
	if g == nil {
		return nil, nil, opError(operation, ErrClosed)
	}
	if g.state.Add(1)&(groupStateClosing|groupStatePoisoned) == 0 {
		if b := g.backend; b != nil {
			return ctx, b, nil
		}
	}
	return nil, nil, g.enterOpSlow(operation)
}

func (g *Group) enterOpSlow(operation string) error {
	g.leaveOp()
	g.mu.Lock()
	closing := g.closing
	poison := g.poison
	backend := g.backend
	g.mu.Unlock()
	if closing {
		return fmt.Errorf("%s: %w", operation, ErrClosed)
	}
	if poison != nil {
		return fmt.Errorf("%s: %w: %w", operation, ErrPoisoned, poison)
	}
	if backend == nil {
		return fmt.Errorf("%s: %w", operation, ErrUnsupported)
	}
	return fmt.Errorf("%s: %w", operation, ErrClosed)
}

func (g *Group) leaveOp() {
	if g.state.Add(-1)&(groupStateClosing|groupStateCountMask) == groupStateClosing {
		g.signalDrained()
	}
}

func (g *Group) signalDrained() {
	g.mu.Lock()
	if g.closeDrained != nil {
		close(g.closeDrained)
		g.closeDrained = nil
	}
	g.mu.Unlock()
}

func (g *Group) finishOpErr(operation string, backend groupBackend, err error) error {
	if errors.Is(err, ErrClosed) {
		return err
	}
	var preWire preWireError
	if errors.As(err, &preWire) {
		return fmt.Errorf("%s: %w", operation, preWire.err)
	}
	g.mu.Lock()
	if !g.closing && g.poison == nil {
		g.poison = err
		g.state.Add(groupStatePoisoned)
	}
	g.mu.Unlock()
	if !errors.Is(err, ErrPeerAborted) {
		if aborter, ok := backend.(peerAborter); ok {
			aborter.abortPeers(err)
		}
	}
	backend.beginClose()
	return err
}
