package jaccl

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"sync"
)

// segmentRange reports the byte range of segment i when a payload of total
// bytes, whose elements are elemSize wide, is split into parts segments.
//
// The split is ceil(elements/parts) elements per segment, so trailing segments
// can be short or empty; both bounds are clamped to total.
func segmentRange(total, elemSize, parts, i int) (lo, hi int) {
	if total <= 0 || elemSize <= 0 || parts <= 0 || i < 0 {
		return 0, 0
	}
	per := ((total/elemSize + parts - 1) / parts) * elemSize
	lo = min(i*per, total)
	hi = min(lo+per, total)
	return lo, hi
}

// meshScratch holds reusable buffers for 3+-rank mesh collectives so steady-state
// calls avoid per-operation heap allocations.
type meshScratch struct {
	stage      []byte
	own        []byte
	plan       [][]byte
	phase1Errs []error
	phase2Errs []error
}

func (s *meshScratch) ensureStage(n int) []byte {
	if cap(s.stage) < n {
		s.stage = make([]byte, n)
	}
	return s.stage[:n]
}

func (s *meshScratch) ensureOwn(src []byte) []byte {
	if cap(s.own) < len(src) {
		s.own = make([]byte, len(src))
	}
	out := s.own[:len(src)]
	copy(out, src)
	return out
}

func (s *meshScratch) ensurePlan(n int) [][]byte {
	if cap(s.plan) < n {
		s.plan = make([][]byte, n)
	}
	out := s.plan[:n]
	clear(out)
	return out
}

func (s *meshScratch) ensureErrs(size int) ([]error, []error) {
	if cap(s.phase1Errs) < size {
		s.phase1Errs = make([]error, size)
	}
	if cap(s.phase2Errs) < size {
		s.phase2Errs = make([]error, size)
	}
	e1 := s.phase1Errs[:size]
	e2 := s.phase2Errs[:size]
	clear(e1)
	clear(e2)
	return e1, e2
}

// reduceSegment folds every rank's contribution to this rank's segment into
// acc in ascending rank order (seeded from rank 0), guaranteeing bit-identity
// with reduceRankMajor across all 14 dtypes and all 3 operators.
func reduceSegment(acc, own []byte, peers [][]byte, rank int, dtype DType, op ReduceOp) error {
	if len(acc) == 0 {
		return nil
	}
	r0 := peers[0]
	if rank == 0 {
		r0 = own
	}
	if len(peers) >= 2 {
		r1 := peers[1]
		if rank == 1 {
			r1 = own
		}
		handled, err := fuseReduce(acc, r0, r1, dtype, op)
		if err != nil {
			return err
		}
		startRank := 2
		if !handled {
			copy(acc, r0)
			startRank = 1
		}
		for r := startRank; r < len(peers); r++ {
			val := peers[r]
			if r == rank {
				val = own
			}
			if err := reduce(acc, val, dtype, op); err != nil {
				return err
			}
		}
		return nil
	}
	copy(acc, r0)
	return nil
}

// meshAllReduce reduces src into dst across a fully connected group (size >= 3)
// as a direct reduce-scatter followed by a direct all-gather. Each rank moves
// 2*(N-1)*P/N bytes per direction (vs (N-1)*P for all-gather) and folds in
// ascending rank order for bit-identity with reduceRankMajor.
//
// peers is indexed by peer rank (0..size-1); peers[rank] is unused.
func meshAllReduce[T wireTransport](ctx context.Context, rank, size int, peers []T, dst, src []byte, dtype DType, op ReduceOp) error {
	return meshAllReduceWithScratch(ctx, rank, size, peers, dst, src, dtype, op, nil)
}

func meshAllReduceWithScratch[T wireTransport](ctx context.Context, rank, size int, peers []T, dst, src []byte, dtype DType, op ReduceOp, scratch *meshScratch) error {
	if len(src) == 0 {
		return nil
	}
	elemSize, err := dtype.Size()
	if err != nil {
		return err
	}
	lo, hi := segmentRange(len(src), elemSize, size, rank)

	// Guard against in-place aliasing on rank != 0: reduceSegment seeds dst[lo:hi]
	// from rank 0, which would overwrite src[lo:hi] before rank's own fold reads it.
	own := src[lo:hi]
	if rank != 0 && lo < hi && slicesOverlap(dst, src) {
		if scratch != nil {
			own = scratch.ensureOwn(own)
		} else {
			own = append([]byte(nil), own...)
		}
	}

	var plan [][]byte
	if scratch != nil {
		plan = scratch.ensurePlan(4 * size)
	} else {
		plan = make([][]byte, 4*size)
	}
	scatterSend, scatterRecv := plan[0:size], plan[size:2*size]
	gatherSend, gatherRecv := plan[2*size:3*size], plan[3*size:4*size]

	segLen := hi - lo
	var stage []byte
	if scratch != nil {
		stage = scratch.ensureStage((size - 1) * segLen)
	} else {
		stage = make([]byte, (size-1)*segLen)
	}
	off := 0
	for peer := 0; peer < size; peer++ {
		if peer == rank {
			continue
		}
		plo, phi := segmentRange(len(src), elemSize, size, peer)
		scatterSend[peer] = src[plo:phi]
		scatterRecv[peer] = stage[off : off+segLen : off+segLen]
		gatherSend[peer] = dst[lo:hi]
		gatherRecv[peer] = dst[plo:phi]
		off += segLen
	}

	return exchangeMeshSegments(ctx, rank, size, peers, scatterSend, scatterRecv, gatherSend, gatherRecv, scratch, func() error {
		return reduceSegment(dst[lo:hi], own, scatterRecv, rank, dtype, op)
	})
}

// meshAllGather gathers each rank's elemLen bytes directly into dst in rank order
// without intermediate staging. Caller must already have copied its own slice
// into dst[rank*elemLen : (rank+1)*elemLen].
func meshAllGather[T wireTransport](ctx context.Context, rank, size int, peers []T, dst []byte, elemLen int) error {
	return meshAllGatherWithScratch(ctx, rank, size, peers, dst, elemLen, nil)
}

func meshAllGatherWithScratch[T wireTransport](ctx context.Context, rank, size int, peers []T, dst []byte, elemLen int, scratch *meshScratch) error {
	if elemLen == 0 {
		return nil
	}
	own := dst[rank*elemLen : (rank+1)*elemLen]
	peerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	last := -1
	for peer := 0; peer < size; peer++ {
		if peer != rank {
			last = peer
		}
	}
	var wg sync.WaitGroup
	var errs []error
	if scratch != nil {
		errs, _ = scratch.ensureErrs(size)
	} else {
		errs = make([]error, size)
	}
	for peer := 0; peer < size; peer++ {
		if peer == rank || peer == last {
			continue
		}
		wg.Add(1)
		go func(peer int) {
			defer wg.Done()
			recvDst := dst[peer*elemLen : (peer+1)*elemLen]
			if err := wireExchangeInto(peerCtx, peers[peer], own, recvDst, 0); err != nil {
				errs[peer] = err
				cancel()
			}
		}(peer)
	}
	if last >= 0 {
		recvDst := dst[last*elemLen : (last+1)*elemLen]
		if err := wireExchangeInto(peerCtx, peers[last], own, recvDst, 0); err != nil {
			errs[last] = err
			cancel()
		}
	}
	wg.Wait()
	return firstMeshPeerError(errs)
}

// exchangeMeshSegments runs a two-phase segment exchange with every peer:
// phase 1 exchanges first[p] / firstInto[p], then step runs locally, then
// phase 2 exchanges second[p] / secondInto[p].
//
// One goroutine per peer spans both phases so phase-2 receives are armed as
// soon as phase 1 finishes on that wire (before step runs), while phase-2 sends
// are held on the ready channel until step completes.
func exchangeMeshSegments[T wireTransport](
	ctx context.Context,
	rank, size int,
	peers []T,
	first, firstInto, second, secondInto [][]byte,
	scratch *meshScratch,
	step func() error,
) error {
	peerCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	ready := make(chan struct{})
	var scattered, done sync.WaitGroup
	var phase1Errs, phase2Errs []error
	if scratch != nil {
		phase1Errs, phase2Errs = scratch.ensureErrs(size)
	} else {
		phase1Errs = make([]error, size)
		phase2Errs = make([]error, size)
	}
	for peer := 0; peer < size; peer++ {
		if peer == rank {
			continue
		}
		scattered.Add(1)
		done.Add(1)
		go func(peer int) {
			defer done.Done()
			err := driveMeshWire(peerCtx, peers[peer], first[peer], firstInto[peer], nil)
			if err != nil {
				phase1Errs[peer] = err
				cancel()
			}
			scattered.Done()
			if err != nil {
				return
			}
			if peerCtx.Err() != nil {
				return
			}
			if err := driveMeshWire(peerCtx, peers[peer], second[peer], secondInto[peer], ready); err != nil {
				phase2Errs[peer] = err
				cancel()
			}
		}(peer)
	}

	scattered.Wait()
	err := firstMeshPeerError(phase1Errs)
	if err == nil {
		if stepErr := step(); stepErr != nil {
			err = stepErr
			cancel()
		}
	}
	// Always close ready so peer goroutines blocked on the send gate wake up
	// cleanly even on failure.
	close(ready)
	done.Wait()
	if err != nil {
		return err
	}
	return firstMeshPeerError(phase2Errs)
}

func driveMeshWire[T wireTransport](ctx context.Context, t T, send, recv []byte, ready <-chan struct{}) error {
	if len(send) == 0 && len(recv) == 0 {
		return nil
	}
	if ready == nil && len(send) == len(recv) {
		return wireExchangeInto(ctx, t, send, recv, 0)
	}
	return driveSplitPipeline(ctx, t, copyConsumer{dst: recv}, send, len(recv), 0, ready)
}

func firstMeshPeerError(errs []error) error {
	for peer, err := range errs {
		if err != nil {
			return fmt.Errorf("peer %d: %w", peer, err)
		}
	}
	return nil
}

const (
	// meshStripeMinBytes is the default smallest payload striped across
	// multiple wires; smaller payloads stay on wire 0. Override with the
	// JACCL_STRIPE_MIN_BYTES environment variable.
	meshStripeMinBytes = 256 << 10
	// meshStripeAlign keeps stripe boundaries page aligned so each stripe
	// can register directly with the MR cache.
	meshStripeAlign = 16 << 10
)

var stripeMinBytesCache struct {
	once sync.Once
	val  int
}

// effectiveMeshStripeMinBytes returns the active multi-wire striping threshold
// in bytes, reading JACCL_STRIPE_MIN_BYTES once and falling back to
// meshStripeMinBytes.
func effectiveMeshStripeMinBytes() int {
	stripeMinBytesCache.once.Do(func() {
		stripeMinBytesCache.val = parseStripeMinBytes(os.Getenv("JACCL_STRIPE_MIN_BYTES"))
	})
	return stripeMinBytesCache.val
}

// parseStripeMinBytes parses JACCL_STRIPE_MIN_BYTES (plain byte counts or
// optional K/KB/KiB/M/MB/MiB suffixes). Invalid or non-positive values fall
// back to meshStripeMinBytes.
func parseStripeMinBytes(raw string) int {
	s := strings.TrimSpace(raw)
	if s == "" {
		return meshStripeMinBytes
	}
	var shift uint
	lower := strings.ToLower(s)
	switch {
	case strings.HasSuffix(lower, "mib"):
		shift, s = 20, strings.TrimSpace(s[:len(s)-3])
	case strings.HasSuffix(lower, "mb"):
		shift, s = 20, strings.TrimSpace(s[:len(s)-2])
	case strings.HasSuffix(lower, "m"):
		shift, s = 20, strings.TrimSpace(s[:len(s)-1])
	case strings.HasSuffix(lower, "kib"):
		shift, s = 10, strings.TrimSpace(s[:len(s)-3])
	case strings.HasSuffix(lower, "kb"):
		shift, s = 10, strings.TrimSpace(s[:len(s)-2])
	case strings.HasSuffix(lower, "k"):
		shift, s = 10, strings.TrimSpace(s[:len(s)-1])
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return meshStripeMinBytes
	}
	if shift > 0 && n > math.MaxInt>>shift {
		return meshStripeMinBytes
	}
	return int(n << shift)
}

// stripeRange reports the byte range of stripe i when total bytes of
// elemSize-wide elements are split across wires stripes. Boundaries are
// meshStripeAlign aligned when elemSize divides that alignment. Trailing
// stripes can be short or empty.
func stripeRange(total, elemSize, wires, i int) (lo, hi int) {
	if total <= 0 || elemSize <= 0 || wires <= 0 || i < 0 || i >= wires {
		return 0, 0
	}
	per := ((total/elemSize + wires - 1) / wires) * elemSize
	if meshStripeAlign%elemSize == 0 {
		per = (per + meshStripeAlign - 1) / meshStripeAlign * meshStripeAlign
	}
	lo = min(i*per, total)
	hi = min(lo+per, total)
	return lo, hi
}

// runStripes runs fn concurrently for every non-empty stripe. The first
// failure cancels the remaining stripes; all errors are joined.
func runStripes(ctx context.Context, total, elemSize, wires int, fn func(ctx context.Context, wire, lo, hi int) error) error {
	stripeCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	errs := make([]error, wires)
	var wg sync.WaitGroup
	for wire := range wires {
		lo, hi := stripeRange(total, elemSize, wires, wire)
		if lo >= hi {
			continue
		}
		wg.Add(1)
		go func(wire, lo, hi int) {
			defer wg.Done()
			if err := fn(stripeCtx, wire, lo, hi); err != nil {
				errs[wire] = fmt.Errorf("wire %d: %w", wire, err)
				cancel()
			}
		}(wire, lo, hi)
	}
	wg.Wait()
	return errors.Join(errs...)
}

// meshStripedAllReduce reduces src into dst by running an independent
// meshAllReduce per stripe over that stripe's wires. wires is indexed
// [wire][peer]. Reduction is element-wise, so the result is bit-identical to
// the single-wire path.
func meshStripedAllReduce[T wireTransport](ctx context.Context, rank, size int, wires [][]T, dst, src []byte, dtype DType, op ReduceOp) error {
	elemSize, err := dtype.Size()
	if err != nil {
		return err
	}
	if len(wires) < 2 || len(src) < effectiveMeshStripeMinBytes() {
		if len(wires) == 0 {
			return fmt.Errorf("mesh all reduce has no wires: %w", ErrProtocol)
		}
		return meshAllReduce(ctx, rank, size, wires[0], dst, src, dtype, op)
	}
	return runStripes(ctx, len(src), elemSize, len(wires), func(ctx context.Context, wire, lo, hi int) error {
		return meshAllReduce(ctx, rank, size, wires[wire], dst[lo:hi], src[lo:hi], dtype, op)
	})
}

// meshStripedAllGather gathers every rank's elemLen bytes into dst in rank
// order, striping each rank's contribution across wires. Caller must already
// have copied its own slice into dst. lock, if non-nil, is called around each
// wire exchange and returns the matching release.
func meshStripedAllGather[T wireTransport](ctx context.Context, rank, size int, wires [][]T, dst []byte, elemLen int, lock func() func()) error {
	if len(wires) == 0 {
		return fmt.Errorf("mesh all gather has no wires: %w", ErrProtocol)
	}
	own := dst[rank*elemLen : (rank+1)*elemLen]
	return runStripes(ctx, elemLen, 1, len(wires), func(ctx context.Context, wire, lo, hi int) error {
		peerCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		errs := make([]error, size)
		var wg sync.WaitGroup
		for peer := range size {
			if peer == rank {
				continue
			}
			wg.Add(1)
			go func(peer int) {
				defer wg.Done()
				if lock != nil {
					defer lock()()
				}
				recv := dst[peer*elemLen+lo : peer*elemLen+hi]
				if err := wireExchangeInto(peerCtx, wires[wire][peer], own[lo:hi], recv, 0); err != nil {
					errs[peer] = err
					cancel()
				}
			}(peer)
		}
		wg.Wait()
		return firstMeshPeerError(errs)
	})
}
