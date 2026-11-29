package jaccl

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

// steadyUCBackend is a pre-allocated, zero-allocation groupBackend backed by
// receiveSlots. It models the steady-state UC credit/repost and reduction path
// after MR and slot buffer warm-up so Group.AllSum and Group.AllGather can be
// benchmarked and allocation-gated offline.
type steadyUCBackend struct {
	size      int
	chunkSize int
	wire      *receiveSlots
	slotBufs  [][]byte
	peerInput []byte
	peerRecv  []byte
	dropped   int
}

func newSteadyUCGroup(size, maxBytes, chunkSize, depth int) (*Group, *steadyUCBackend, error) {
	if size < 2 {
		return nil, nil, fmt.Errorf("steadyUCGroup size = %d, want >= 2", size)
	}
	if chunkSize <= 0 {
		chunkSize = 4096
	}
	recv, err := newReceiveSlots(1, 1, depth)
	if err != nil {
		return nil, nil, err
	}
	if _, err := recv.postInitial(); err != nil {
		return nil, nil, err
	}
	slotBufs := make([][]byte, depth)
	for i := range slotBufs {
		slotBufs[i] = make([]byte, chunkSize)
	}
	peerInput := make([]byte, maxBytes)
	peerRecv := make([]byte, maxBytes)
	b := &steadyUCBackend{
		size:      size,
		chunkSize: chunkSize,
		wire:      recv,
		slotBufs:  slotBufs,
		peerInput: peerInput,
		peerRecv:  peerRecv,
	}
	return &Group{rank: 0, size: size, backend: b}, b, nil
}

func (b *steadyUCBackend) beginClose()                             {}
func (b *steadyUCBackend) close() error                            { return nil }
func (b *steadyUCBackend) send(context.Context, int, []byte) error { return nil }
func (b *steadyUCBackend) recv(context.Context, int, []byte) error { return nil }
func (b *steadyUCBackend) barrier(context.Context) error           { return nil }

func resetReceiveSlotsEpoch(r *receiveSlots) {
	r.epoch++
	r.credits = len(r.slots)
	for i := range r.slots {
		r.slots[i] = receiveSlot{state: receiveSlotPosted, generation: 0}
	}
}

func (b *steadyUCBackend) transferZeroAlloc(dst, src []byte) error {
	for off := 0; off < len(src); off += b.chunkSize {
		n := min(b.chunkSize, len(src)-off)
		id, err := b.wire.takeCredit()
		if err != nil {
			b.dropped++
			return err
		}
		slot, err := b.wire.complete(id)
		if err != nil {
			return err
		}
		copy(b.slotBufs[slot][:n], src[off:off+n])
		if err := b.wire.consume(slot); err != nil {
			return err
		}
		copy(dst[off:off+n], b.slotBufs[slot][:n])
		if b.wire.slots[slot].generation == workIDGenerationMax {
			resetReceiveSlotsEpoch(b.wire)
			continue
		}
		if _, err := b.wire.repost(slot); err != nil {
			return err
		}
	}
	return nil
}

func (b *steadyUCBackend) allGather(_ context.Context, dst, src []byte) error {
	n := len(src)
	copy(dst[:n], src)
	peer := b.peerInput[:n]
	for rank := 1; rank < b.size; rank++ {
		if err := b.transferZeroAlloc(dst[rank*n:(rank+1)*n], peer); err != nil {
			return err
		}
	}
	return nil
}

func (b *steadyUCBackend) allReduce(_ context.Context, dst, src []byte, dtype DType, op ReduceOp) error {
	n := len(src)
	copy(dst, src)
	peer := b.peerInput[:n]
	recv := b.peerRecv[:n]
	for rank := 1; rank < b.size; rank++ {
		if err := b.transferZeroAlloc(recv, peer); err != nil {
			return err
		}
		if err := reduce(dst, recv, dtype, op); err != nil {
			return err
		}
	}
	return nil
}

func TestAllSumSteadyStateZeroAllocs(t *testing.T) {
	const (
		payloadBytes = 16384
		chunkSize    = 4096
		depth        = 4
	)
	ctx := context.Background()
	g, backend, err := newSteadyUCGroup(2, payloadBytes, chunkSize, depth)
	if err != nil {
		t.Fatal(err)
	}

	src := make([]byte, payloadBytes)
	dst := make([]byte, payloadBytes)
	for i := 0; i < payloadBytes/4; i++ {
		binary.LittleEndian.PutUint32(src[4*i:], math.Float32bits(1.25))
		binary.LittleEndian.PutUint32(backend.peerInput[4*i:], math.Float32bits(2.75))
	}

	// Verify numerical correctness before checking steady-state allocations.
	if err := g.AllSum(ctx, dst, src, Float32); err != nil {
		t.Fatalf("AllSum warm-up: %v", err)
	}
	for i := 0; i < payloadBytes/4; i++ {
		if got := math.Float32frombits(binary.LittleEndian.Uint32(dst[4*i:])); got != 4.0 {
			t.Fatalf("AllSum[%d] = %g, want 4.0", i, got)
		}
	}

	for _, tc := range []struct {
		name  string
		dtype DType
	}{
		{"float32", Float32},
		{"bfloat16", BFloat16},
		{"uint8", UInt8},
	} {
		t.Run("AllSum/"+tc.name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(200, func() {
				if err := g.AllSum(ctx, dst, src, tc.dtype); err != nil {
					t.Fatalf("AllSum(%s): %v", tc.name, err)
				}
			})
			if allocs != 0 {
				t.Fatalf("AllSum(%s) steady-state allocs = %v, want 0", tc.name, allocs)
			}
		})
	}

	gathered := make([]byte, 2*payloadBytes)
	if err := g.AllGather(ctx, gathered, src); err != nil {
		t.Fatalf("AllGather warm-up: %v", err)
	}
	if !bytes.Equal(gathered[:payloadBytes], src) || !bytes.Equal(gathered[payloadBytes:], backend.peerInput) {
		t.Fatal("AllGather warm-up payload mismatch")
	}
	if allocs := testing.AllocsPerRun(200, func() {
		if err := g.AllGather(ctx, gathered, src); err != nil {
			t.Fatalf("AllGather: %v", err)
		}
	}); allocs != 0 {
		t.Fatalf("AllGather steady-state allocs = %v, want 0", allocs)
	}
	if backend.dropped != 0 {
		t.Fatalf("strict UC dropped = %d, want 0", backend.dropped)
	}
}

func BenchmarkAllSumSteadyState(b *testing.B) {
	sizes := []struct {
		name  string
		bytes int
	}{
		{"4KiB", 4 << 10},
		{"16KiB", 16 << 10},
		{"64KiB", 64 << 10},
		{"256KiB", 256 << 10},
		{"1MiB", 1 << 20},
		{"4MiB", 4 << 20},
	}
	ctx := context.Background()
	for _, sz := range sizes {
		b.Run(sz.name, func(b *testing.B) {
			g, backend, err := newSteadyUCGroup(2, sz.bytes, 16<<10, 4)
			if err != nil {
				b.Fatal(err)
			}
			src := make([]byte, sz.bytes)
			dst := make([]byte, sz.bytes)
			for i := 0; i < sz.bytes/4; i++ {
				binary.LittleEndian.PutUint32(src[4*i:], math.Float32bits(1.5))
				binary.LittleEndian.PutUint32(backend.peerInput[4*i:], math.Float32bits(2.5))
			}
			// Warm up once before timing.
			if err := g.AllSum(ctx, dst, src, Float32); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(sz.bytes))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := g.AllSum(ctx, dst, src, Float32); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkAllGatherSteadyState(b *testing.B) {
	sizes := []struct {
		name  string
		bytes int
	}{
		{"4KiB", 4 << 10},
		{"64KiB", 64 << 10},
		{"1MiB", 1 << 20},
	}
	ctx := context.Background()
	for _, sz := range sizes {
		b.Run(sz.name, func(b *testing.B) {
			g, backend, err := newSteadyUCGroup(2, sz.bytes, 16<<10, 4)
			if err != nil {
				b.Fatal(err)
			}
			src := make([]byte, sz.bytes)
			dst := make([]byte, 2*sz.bytes)
			for i := range src {
				src[i] = byte(i)
				backend.peerInput[i] = byte(i ^ 0x5a)
			}
			if err := g.AllGather(ctx, dst, src); err != nil {
				b.Fatal(err)
			}
			b.SetBytes(int64(2 * sz.bytes))
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				if err := g.AllGather(ctx, dst, src); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
