package jaccl

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"strconv"
	"sync"
	"testing"
	"time"
)

// defaultSoakIters covers every dtype with every reduce op once. Set
// JACCL_SOAK_ITERS for a longer soak.
const defaultSoakIters = 42

var allSoakDTypes = []DType{
	Bool,
	Int8,
	Int16,
	Int32,
	Int64,
	UInt8,
	UInt16,
	UInt32,
	UInt64,
	Float16,
	BFloat16,
	Float32,
	Float64,
	Complex64,
}

func soakIterations(t *testing.T) int {
	t.Helper()
	raw := os.Getenv("JACCL_SOAK_ITERS")
	if raw == "" {
		return defaultSoakIters
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		t.Fatalf("invalid JACCL_SOAK_ITERS=%q: must be a positive integer", raw)
	}
	return n
}

func fillSoakInput(rng *rand.Rand, buf []byte, dtype DType) {
	switch dtype {
	case Bool:
		for i := range buf {
			buf[i] = byte(rng.Intn(2))
		}
	case Int8, UInt8:
		for i := range buf {
			buf[i] = byte(rng.Intn(256))
		}
	case Int16, UInt16:
		for i := 0; i < len(buf); i += 2 {
			binary.LittleEndian.PutUint16(buf[i:], uint16(rng.Intn(1<<16)))
		}
	case Int32, UInt32:
		for i := 0; i < len(buf); i += 4 {
			binary.LittleEndian.PutUint32(buf[i:], rng.Uint32())
		}
	case Int64, UInt64:
		for i := 0; i < len(buf); i += 8 {
			binary.LittleEndian.PutUint64(buf[i:], rng.Uint64())
		}
	case Float16:
		for i := 0; i < len(buf); i += 2 {
			v := float32(rng.Intn(65)-32) * 0.25
			binary.LittleEndian.PutUint16(buf[i:], float32ToHalf(v))
		}
	case BFloat16:
		for i := 0; i < len(buf); i += 2 {
			v := float32(rng.Intn(65)-32) * 0.25
			binary.LittleEndian.PutUint16(buf[i:], float32ToBFloat16(v))
		}
	case Float32:
		for i := 0; i < len(buf); i += 4 {
			v := float32(rng.Intn(1025)-512) * 0.125
			binary.LittleEndian.PutUint32(buf[i:], math.Float32bits(v))
		}
	case Float64:
		for i := 0; i < len(buf); i += 8 {
			v := float64(rng.Intn(1025)-512) * 0.125
			binary.LittleEndian.PutUint64(buf[i:], math.Float64bits(v))
		}
	case Complex64:
		for i := 0; i < len(buf); i += 8 {
			re := float32(rng.Intn(257)-128) * 0.25
			im := float32(rng.Intn(257)-128) * 0.25
			binary.LittleEndian.PutUint32(buf[i:], math.Float32bits(re))
			binary.LittleEndian.PutUint32(buf[i+4:], math.Float32bits(im))
		}
	}
}

func soakPayloadBytes(rng *rand.Rand, iter, width int) int {
	const pageSize = 16384
	switch iter % 16 {
	case 0:
		// Just below 16 KiB page boundary.
		return pageSize - width
	case 1:
		// Exact 16 KiB page boundary.
		return pageSize
	case 2:
		// Crossing 16 KiB page boundary by 1 or 3 elements.
		return pageSize + (1+2*rng.Intn(2))*width
	case 3:
		// Crossing 32 KiB (2 pages) boundary.
		return 2*pageSize + (rng.Intn(3)-1)*width
	case 4, 5, 6, 7:
		// Odd / small non-power-of-2 element counts.
		oddElems := []int{1, 3, 5, 7, 13, 17, 31, 63, 127, 257}
		return oddElems[rng.Intn(len(oddElems))] * width
	default:
		// Random non-power-of-2 size up to 2 KiB.
		maxElems := max(1, 2048/width)
		return (1 + rng.Intn(maxElems)) * width
	}
}

// TestSoakRandomizedCollectives runs randomized payload sizes (including
// odd/non-power-of-2 byte lengths and 16 KiB page-boundary crossings) across
// all 14 dtypes and checks every rank-major reduction against an
// element-wise reference.
//
// Payloads move through receiveSlots credit, complete, consume and repost
// calls, one chunk at a time and in order. That checks slot bookkeeping
// across chunk sizes, not the native transport: there is no reordering, no
// loss and no pipelining. Set JACCL_SOAK_ITERS=100000 for a long soak.
func TestSoakRandomizedCollectives(t *testing.T) {
	if testing.Short() && os.Getenv("JACCL_SOAK_ITERS") == "" {
		t.Skip("soak skipped in -short mode; set JACCL_SOAK_ITERS to run it")
	}
	const (
		maxBytes = 2*16384 + 3*8
		numRanks = 3
	)
	iters := soakIterations(t)
	rng := rand.New(rand.NewSource(20261126))
	ops := []ReduceOp{Sum, Min, Max}

	// Build reusable per-link slot rings across 3 ranks so long soaks run in
	// bounded memory.
	type soakWire struct {
		recv *receiveSlots
		bufs [][]byte
	}
	const (
		depth     = 4
		chunkSize = 4096
	)
	wires := make(map[[2]int]*soakWire, numRanks*(numRanks-1))
	for src := 0; src < numRanks; src++ {
		for dst := 0; dst < numRanks; dst++ {
			if src == dst {
				continue
			}
			r, err := newReceiveSlots(1, 1, depth)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := r.postInitial(); err != nil {
				t.Fatal(err)
			}
			bufs := make([][]byte, depth)
			for i := range bufs {
				bufs[i] = make([]byte, chunkSize)
			}
			wires[[2]int{src, dst}] = &soakWire{recv: r, bufs: bufs}
		}
	}

	transfer := func(srcRank, dstRank int, dst, src []byte, stepChunk int) error {
		w := wires[[2]int{srcRank, dstRank}]
		for off := 0; off < len(src); off += stepChunk {
			n := min(stepChunk, len(src)-off)
			id, err := w.recv.takeCredit()
			if err != nil {
				return err
			}
			slot, err := w.recv.complete(id)
			if err != nil {
				return err
			}
			copy(w.bufs[slot][:n], src[off:off+n])
			if err := w.recv.consume(slot); err != nil {
				return err
			}
			copy(dst[off:off+n], w.bufs[slot][:n])
			if w.recv.slots[slot].generation == workIDGenerationMax {
				resetReceiveSlotsEpoch(w.recv)
				continue
			}
			if _, err := w.recv.repost(slot); err != nil {
				return err
			}
		}
		return nil
	}

	inputs := make([][]byte, numRanks)
	gathered := make([][]byte, numRanks)
	outputs := make([][]byte, numRanks)
	for r := 0; r < numRanks; r++ {
		inputs[r] = make([]byte, maxBytes)
		gathered[r] = make([]byte, numRanks*maxBytes)
		outputs[r] = make([]byte, maxBytes)
	}
	oracle := make([]byte, maxBytes)
	wantGathered := make([]byte, numRanks*maxBytes)

	// The reference must disagree with a wrong reduction; check that once.
	soakReference(oracle[:4], int32Bytes(1, 2, 3), numRanks, Int32, Sum)
	if got := int32(binary.LittleEndian.Uint32(oracle)); got != 6 {
		t.Fatalf("soakReference int32 sum = %d, want 6", got)
	}

	chunkSizes := []int{512, 1024, 1536, 4096}
	for iter := 0; iter < iters; iter++ {
		dtype := allSoakDTypes[iter%len(allSoakDTypes)]
		op := ops[(iter/len(allSoakDTypes))%len(ops)]
		width, err := dtype.Size()
		if err != nil {
			t.Fatalf("iter %d: dtype %d Size: %v", iter, dtype, err)
		}
		nbytes := soakPayloadBytes(rng, iter, width)
		stepChunk := chunkSizes[iter%len(chunkSizes)]

		for r := 0; r < numRanks; r++ {
			fillSoakInput(rng, inputs[r][:nbytes], dtype)
			copy(wantGathered[r*nbytes:(r+1)*nbytes], inputs[r][:nbytes])
		}

		// Transfer every rank's payload to every peer through the slot rings.
		for dstRank := 0; dstRank < numRanks; dstRank++ {
			for srcRank := 0; srcRank < numRanks; srcRank++ {
				dstSlice := gathered[dstRank][srcRank*nbytes : (srcRank+1)*nbytes]
				if srcRank == dstRank {
					copy(dstSlice, inputs[srcRank][:nbytes])
					continue
				}
				if err := transfer(srcRank, dstRank, dstSlice, inputs[srcRank][:nbytes], stepChunk); err != nil {
					t.Fatalf("iter %d (dtype=%d op=%s bytes=%d): slot transfer %d->%d: %v",
						iter, dtype, reduceName(op), nbytes, srcRank, dstRank, err)
				}
			}
		}

		// Compute the element-wise reference in rank order. It shares no
		// code with reduce or reduceRankMajor beyond the float16 and
		// bfloat16 conversions.
		soakReference(oracle[:nbytes], wantGathered[:numRanks*nbytes], numRanks, dtype, op)

		// Verify every rank's gather and rank-major reduction match bit-for-bit.
		for r := 0; r < numRanks; r++ {
			if !bytes.Equal(gathered[r][:numRanks*nbytes], wantGathered[:numRanks*nbytes]) {
				t.Fatalf("iter %d (dtype=%d bytes=%d): rank %d all-gather mismatch", iter, dtype, nbytes, r)
			}
			if err := reduceRankMajor(outputs[r][:nbytes], gathered[r][:numRanks*nbytes], numRanks, nbytes, dtype, op); err != nil {
				t.Fatalf("iter %d: rank %d reduceRankMajor: %v", iter, r, err)
			}
			if !bytes.Equal(outputs[r][:nbytes], oracle[:nbytes]) {
				t.Fatalf("iter %d (dtype=%d op=%s bytes=%d): rank %d reduction mismatch",
					iter, dtype, reduceName(op), nbytes, r)
			}
		}
	}
}

// TestSoakLifecycleAndCancelChurn stresses rapid Group open -> AllReduce ->
// Close cycles and mid-collective context cancellation under -race, verifying
// clean group poisoning and zero goroutine leaks.
func TestSoakLifecycleAndCancelChurn(t *testing.T) {
	// Let any background runtime goroutines settle before recording baseline.
	runtime.GC()
	time.Sleep(5 * time.Millisecond)
	baseline := runtime.NumGoroutine()

	t.Run("OpenAllReduceClose", func(t *testing.T) {
		cycles := 100
		if raw := os.Getenv("JACCL_SOAK_ITERS"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil && n > 0 {
				cycles = min(n, 500)
			}
		}
		ops := []ReduceOp{Sum, Min, Max}
		for c := 0; c < cycles; c++ {
			size := 2 + (c % 2) // alternate 2-rank and 3-rank groups
			groups := newMemoryGroups(size)
			op := ops[c%len(ops)]
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)

			var wg sync.WaitGroup
			errs := make([]error, size)
			for rank, g := range groups {
				wg.Add(1)
				go func(rank int, g *Group) {
					defer wg.Done()
					src := int32Bytes(int32(rank+1), int32(10-rank))
					dst := make([]byte, len(src))
					errs[rank] = g.AllReduce(ctx, dst, src, Int32, op)
				}(rank, g)
			}
			wg.Wait()
			cancel()

			for rank, err := range errs {
				if err != nil {
					t.Fatalf("cycle %d rank %d AllReduce: %v", c, rank, err)
				}
			}
			for rank, g := range groups {
				if err := g.Close(); err != nil {
					t.Fatalf("cycle %d rank %d Close: %v", c, rank, err)
				}
				if err := g.AllSum(context.Background(), make([]byte, 4), make([]byte, 4), Int32); !errors.Is(err, ErrClosed) {
					t.Fatalf("cycle %d rank %d post-close AllSum = %v, want ErrClosed", c, rank, err)
				}
			}
		}
	})

	t.Run("MidCollectiveCancelPoisonsCleanly", func(t *testing.T) {
		const cycles = 32
		for c := 0; c < cycles; c++ {
			groups := newMemoryGroups(2)
			ctx, cancel := context.WithCancel(context.Background())

			done := make(chan error, 1)
			go func() {
				// Only rank 0 enters; rank 1 never joins, simulating a stalled peer.
				src := float32Bytes(1.0, 2.0, 3.0, 4.0)
				dst := make([]byte, len(src))
				done <- groups[0].AllSum(ctx, dst, src, Float32)
			}()

			// Cancel only once rank 0 is parked in the backend waiting for
			// rank 1. Cancelling earlier makes Group.call return before the
			// backend runs, which leaves the group unpoisoned.
			waitMemoryEntered(t, groups[0], 0)
			cancel()

			select {
			case err := <-done:
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("cycle %d: cancelled AllSum = %v, want context.Canceled", c, err)
				}
			case <-time.After(2 * time.Second):
				t.Fatalf("cycle %d: AllSum did not unblock after context.Cancel", c)
			}

			// Group must be poisoned after the mid-collective cancellation.
			// The deadline turns a missing poison into a failure, not a hang.
			postCtx, postCancel := context.WithTimeout(context.Background(), 2*time.Second)
			err := groups[0].AllSum(postCtx, make([]byte, 4), make([]byte, 4), Float32)
			postCancel()
			if !errors.Is(err, ErrPoisoned) {
				t.Fatalf("cycle %d: post-cancel AllSum = %v, want ErrPoisoned", c, err)
			}

			for rank, g := range groups {
				if err := g.Close(); err != nil {
					t.Fatalf("cycle %d rank %d Close: %v", c, rank, err)
				}
			}
		}
	})

	// Verify no goroutines were leaked across all open/close/cancel cycles.
	deadline := time.Now().Add(2 * time.Second)
	for {
		runtime.GC()
		cur := runtime.NumGoroutine()
		if cur <= baseline+2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak detected: baseline=%d current=%d", baseline, cur)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// waitMemoryEntered waits until rank has entered the current collective on
// g's memory fabric.
func waitMemoryEntered(t *testing.T, g *Group, rank int) {
	t.Helper()
	fabric := g.backend.(*memoryBackend).fabric
	deadline := time.Now().Add(2 * time.Second)
	for {
		fabric.mu.Lock()
		entered := fabric.round != nil && fabric.round.entered[rank]
		fabric.mu.Unlock()
		if entered {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("rank %d did not enter the collective", rank)
		}
		runtime.Gosched()
	}
}

// soakReference writes to dst the rank-order reduction of the size
// rank-major blocks in gathered, one element at a time. Max and Min follow
// upstream JACCL: out = out > in ? out : in.
func soakReference(dst, gathered []byte, size int, dtype DType, op ReduceOp) {
	block := len(gathered) / size
	width, err := dtype.Size()
	if err != nil {
		panic(err)
	}
	for off := 0; off < block; off += width {
		elems := make([][]byte, size)
		for r := range size {
			elems[r] = gathered[r*block+off : r*block+off+width]
		}
		out := dst[off : off+width]
		le := binary.LittleEndian
		switch dtype {
		case Bool:
			v := elems[0][0] != 0
			for _, e := range elems[1:] {
				if op == Min {
					v = v && e[0] != 0
				} else {
					v = v || e[0] != 0
				}
			}
			out[0] = 0
			if v {
				out[0] = 1
			}
		case Int8:
			out[0] = byte(soakFold(op, elems, func(b []byte) int8 { return int8(b[0]) }))
		case UInt8:
			out[0] = soakFold(op, elems, func(b []byte) uint8 { return b[0] })
		case Int16:
			le.PutUint16(out, uint16(soakFold(op, elems, func(b []byte) int16 { return int16(le.Uint16(b)) })))
		case UInt16:
			le.PutUint16(out, soakFold(op, elems, le.Uint16))
		case Int32:
			le.PutUint32(out, uint32(soakFold(op, elems, func(b []byte) int32 { return int32(le.Uint32(b)) })))
		case UInt32:
			le.PutUint32(out, soakFold(op, elems, le.Uint32))
		case Int64:
			le.PutUint64(out, uint64(soakFold(op, elems, func(b []byte) int64 { return int64(le.Uint64(b)) })))
		case UInt64:
			le.PutUint64(out, soakFold(op, elems, le.Uint64))
		case Float32:
			le.PutUint32(out, math.Float32bits(soakFold(op, elems, func(b []byte) float32 { return math.Float32frombits(le.Uint32(b)) })))
		case Float64:
			le.PutUint64(out, math.Float64bits(soakFold(op, elems, func(b []byte) float64 { return math.Float64frombits(le.Uint64(b)) })))
		case Float16, BFloat16:
			decode, encode := halfToFloat32, float32ToHalf
			if dtype == BFloat16 {
				decode, encode = bfloat16ToFloat32, float32ToBFloat16
			}
			acc := le.Uint16(elems[0])
			for _, e := range elems[1:] {
				a, b := decode(acc), decode(le.Uint16(e))
				switch op {
				case Sum:
					acc = encode(a + b)
				case Max:
					if !(a > b) {
						acc = le.Uint16(e)
					}
				case Min:
					if !(a < b) {
						acc = le.Uint16(e)
					}
				}
			}
			le.PutUint16(out, acc)
		case Complex64:
			c := func(b []byte) complex64 {
				return complex(math.Float32frombits(le.Uint32(b)), math.Float32frombits(le.Uint32(b[4:])))
			}
			less := func(x, y complex64) bool {
				return real(x) < real(y) || (real(x) == real(y) && imag(x) < imag(y))
			}
			acc := c(elems[0])
			for _, e := range elems[1:] {
				v := c(e)
				switch op {
				case Sum:
					acc += v
				case Max:
					if !less(v, acc) {
						acc = v
					}
				case Min:
					if !less(acc, v) {
						acc = v
					}
				}
			}
			le.PutUint32(out, math.Float32bits(real(acc)))
			le.PutUint32(out[4:], math.Float32bits(imag(acc)))
		default:
			panic(fmt.Sprintf("soakReference: dtype %d", dtype))
		}
	}
}

type soakNumber interface {
	~int8 | ~int16 | ~int32 | ~int64 | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

func soakFold[T soakNumber](op ReduceOp, elems [][]byte, get func([]byte) T) T {
	acc := get(elems[0])
	for _, e := range elems[1:] {
		v := get(e)
		switch op {
		case Sum:
			acc += v
		case Max:
			if !(acc > v) {
				acc = v
			}
		case Min:
			if !(acc < v) {
				acc = v
			}
		}
	}
	return acc
}
