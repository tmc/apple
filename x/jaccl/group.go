package jaccl

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// Group is a live RDMA communicator.
type Group struct {
	rank int
	size int

	mu         sync.Mutex
	closing    bool
	poison     error
	closeDone  chan struct{}
	closeErr   error
	operations sync.WaitGroup
	backend    groupBackend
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
	backend := g.backend
	g.mu.Unlock()

	if backend != nil {
		backend.beginClose()
	}
	g.operations.Wait()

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
	g.operations.Add(1)
	g.mu.Unlock()
	defer g.operations.Done()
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
	g.operations.Add(1)
	g.mu.Unlock()
	defer g.operations.Done()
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
	return g.call(ctx, "send", func(b groupBackend) error { return b.send(ctx, dst, src) })
}

// Recv transfers bytes from src into dst.
func (g *Group) Recv(ctx context.Context, src int, dst []byte) error {
	if g == nil {
		return ErrClosed
	}
	if src < 0 || src >= g.size || src == g.rank {
		return fmt.Errorf("recv source %d: %w", src, ErrProtocol)
	}
	return g.call(ctx, "recv", func(b groupBackend) error { return b.recv(ctx, src, dst) })
}

// Barrier waits until every rank enters the barrier.
func (g *Group) Barrier(ctx context.Context) error {
	return g.call(ctx, "barrier", func(b groupBackend) error { return b.barrier(ctx) })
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
	return g.call(ctx, "all gather", func(b groupBackend) error { return b.allGather(ctx, dst, src) })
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
	return g.call(ctx, "all reduce", func(b groupBackend) error { return b.allReduce(ctx, dst, src, dtype, op) })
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
// message was posted on the wire, so Group.call returns the underlying error
// without poisoning the Group or closing the backend.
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
	}
	g.mu.Unlock()
}

func (g *Group) call(ctx context.Context, operation string, fn func(groupBackend) error) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("%s: %w", operation, err)
	}
	if g == nil {
		return fmt.Errorf("%s: %w", operation, ErrClosed)
	}
	g.mu.Lock()
	if g.closing {
		g.mu.Unlock()
		return fmt.Errorf("%s: %w", operation, ErrClosed)
	}
	if g.poison != nil {
		err := g.poison
		g.mu.Unlock()
		return fmt.Errorf("%s: %w: %w", operation, ErrPoisoned, err)
	}
	backend := g.backend
	if backend == nil {
		g.mu.Unlock()
		return fmt.Errorf("%s: %w", operation, ErrUnsupported)
	}
	g.operations.Add(1)
	g.mu.Unlock()
	defer g.operations.Done()
	err := fn(backend)
	if err == nil || errors.Is(err, ErrClosed) {
		return err
	}
	var preWire preWireError
	if errors.As(err, &preWire) {
		return fmt.Errorf("%s: %w", operation, preWire.err)
	}
	g.mu.Lock()
	if !g.closing && g.poison == nil {
		g.poison = err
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
