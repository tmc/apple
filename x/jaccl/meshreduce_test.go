package jaccl

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"sync/atomic"
	"testing"
	"time"
)

type strictUCMesh struct {
	size  int
	peers [][]*strictUCTransport
}

func newStrictUCMesh(size, slotSize int) *strictUCMesh {
	peers := make([][]*strictUCTransport, size)
	for r := 0; r < size; r++ {
		peers[r] = make([]*strictUCTransport, size)
	}
	for i := 0; i < size; i++ {
		for j := i + 1; j < size; j++ {
			a, b := newStrictUCTransportPair(i, j, slotSize)
			peers[i][j] = a
			peers[j][i] = b
		}
	}
	return &strictUCMesh{size: size, peers: peers}
}

func (m *strictUCMesh) totalDrops() int64 {
	var total int64
	for i := 0; i < m.size; i++ {
		for j := 0; j < m.size; j++ {
			if m.peers[i][j] != nil {
				total += m.peers[i][j].drops.Load()
			}
		}
	}
	return total
}

func (m *strictUCMesh) rankBytesSent(rank int) int64 {
	var total int64
	for j := 0; j < m.size; j++ {
		if m.peers[rank][j] != nil {
			total += m.peers[rank][j].bytesSent.Load()
		}
	}
	return total
}

func TestMeshAllReduceWireBytes(t *testing.T) {
	// Verify that meshAllReduce moves exactly 2*(N-1)*P/N bytes per rank per
	// direction (when P is evenly divisible by N*elemSize), vs (N-1)*P for
	// full all-gather.
	for _, size := range []int{3, 4} {
		t.Run(fmt.Sprintf("ranks=%d", size), func(t *testing.T) {
			const payloadBytes = 12 * 4096 // divisible by 3, 4, and 8
			mesh := newStrictUCMesh(size, 4096)
			inputs := make([][]byte, size)
			outputs := make([][]byte, size)
			for r := 0; r < size; r++ {
				inputs[r] = make([]byte, payloadBytes)
				outputs[r] = make([]byte, payloadBytes)
				for i := 0; i < payloadBytes/4; i++ {
					binary.LittleEndian.PutUint32(inputs[r][4*i:], math.Float32bits(float32(r+1)+float32(i)*0.01))
				}
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			errCh := make(chan error, size)
			for r := 0; r < size; r++ {
				go func(r int) {
					errCh <- meshAllReduce(ctx, r, size, mesh.peers[r], outputs[r], inputs[r], Float32, Sum)
				}(r)
			}
			for range size {
				if err := <-errCh; err != nil {
					t.Fatal(err)
				}
			}
			if drops := mesh.totalDrops(); drops != 0 {
				t.Fatalf("strict UC drops = %d, want 0", drops)
			}
			wantBytes := int64(2 * (size - 1) * payloadBytes / size)
			for r := 0; r < size; r++ {
				if got := mesh.rankBytesSent(r); got != wantBytes {
					t.Fatalf("rank %d bytes sent = %d, want %d (2*(N-1)*P/N)", r, got, wantBytes)
				}
			}
		})
	}
}

func TestMeshAllReduceBitIdentityAllDTypes(t *testing.T) {
	dtypes := []struct {
		name  string
		dtype DType
		make  func(rank, count int) []byte
	}{
		{"bool", Bool, func(r, n int) []byte {
			b := make([]byte, n)
			for i := range b {
				b[i] = byte((r + i) % 2)
			}
			return b
		}},
		{"int8", Int8, func(r, n int) []byte {
			b := make([]byte, n)
			for i := range b {
				b[i] = byte(int8(r*3 - i%7 - 2))
			}
			return b
		}},
		{"int16", Int16, func(r, n int) []byte {
			b := make([]byte, n*2)
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint16(b[2*i:], uint16(int16(r*11-i*3)))
			}
			return b
		}},
		{"int32", Int32, func(r, n int) []byte {
			b := make([]byte, n*4)
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint32(b[4*i:], uint32(int32(r*100-i*7)))
			}
			return b
		}},
		{"int64", Int64, func(r, n int) []byte {
			b := make([]byte, n*8)
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint64(b[8*i:], uint64(int64(r*1000-i*13)))
			}
			return b
		}},
		{"uint8", UInt8, func(r, n int) []byte {
			b := make([]byte, n)
			for i := range b {
				b[i] = byte(r*5 + i*3)
			}
			return b
		}},
		{"uint16", UInt16, func(r, n int) []byte {
			b := make([]byte, n*2)
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint16(b[2*i:], uint16(r*17+i*5))
			}
			return b
		}},
		{"uint32", UInt32, func(r, n int) []byte {
			b := make([]byte, n*4)
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint32(b[4*i:], uint32(r*19+i*11))
			}
			return b
		}},
		{"uint64", UInt64, func(r, n int) []byte {
			b := make([]byte, n*8)
			for i := 0; i < n; i++ {
				binary.LittleEndian.PutUint64(b[8*i:], uint64(r*23+i*17))
			}
			return b
		}},
		{"float16", Float16, func(r, n int) []byte {
			b := make([]byte, n*2)
			for i := 0; i < n; i++ {
				v := float32(r+1)*0.33 + float32(i%5)*0.125
				if i == 0 && r == 1 {
					v = float32(math.NaN())
				}
				binary.LittleEndian.PutUint16(b[2*i:], float32ToHalf(v))
			}
			return b
		}},
		{"bfloat16", BFloat16, func(r, n int) []byte {
			b := make([]byte, n*2)
			for i := 0; i < n; i++ {
				v := float32(r+1)*1.25 - float32(i%7)*0.5
				binary.LittleEndian.PutUint16(b[2*i:], float32ToBFloat16(v))
			}
			return b
		}},
		{"float32", Float32, func(r, n int) []byte {
			b := make([]byte, n*4)
			for i := 0; i < n; i++ {
				// Non-associative values so any rank-order discrepancy is caught.
				v := float32(math.Pow(10, float64(r*2-2))) + float32(i)*0.125
				if i == n-1 && r == 2 {
					v = float32(math.NaN())
				}
				binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(v))
			}
			return b
		}},
		{"float64", Float64, func(r, n int) []byte {
			b := make([]byte, n*8)
			for i := 0; i < n; i++ {
				v := math.Pow(10, float64(r*4-4)) + float64(i)*0.125
				binary.LittleEndian.PutUint64(b[8*i:], math.Float64bits(v))
			}
			return b
		}},
		{"complex64", Complex64, func(r, n int) []byte {
			b := make([]byte, n*8)
			for i := 0; i < n; i++ {
				re := float32(math.Pow(10, float64(r*2-2))) + float32(i)*0.25
				im := float32(r+1)*0.5 - float32(i)*0.125
				binary.LittleEndian.PutUint32(b[8*i:], math.Float32bits(re))
				binary.LittleEndian.PutUint32(b[8*i+4:], math.Float32bits(im))
			}
			return b
		}},
	}

	// Element counts covering: 1 (trailing empty segments), 7 (uneven), 137 (multi-chunk at slotSize=256).
	for _, size := range []int{3, 4} {
		for _, count := range []int{1, 7, 137} {
			for _, tc := range dtypes {
				for _, op := range []ReduceOp{Sum, Min, Max} {
					name := fmt.Sprintf("N=%d/elems=%d/%s/%s", size, count, tc.name, reduceName(op))
					t.Run(name, func(t *testing.T) {
						mesh := newStrictUCMesh(size, 256)
						inputs := make([][]byte, size)
						outputs := make([][]byte, size)
						var gathered []byte
						for r := 0; r < size; r++ {
							inputs[r] = tc.make(r, count)
							outputs[r] = make([]byte, len(inputs[r]))
							gathered = append(gathered, inputs[r]...)
						}
						want := make([]byte, len(inputs[0]))
						if err := reduceRankMajor(want, gathered, size, len(inputs[0]), tc.dtype, op); err != nil {
							t.Fatalf("reference reduceRankMajor: %v", err)
						}

						ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
						defer cancel()
						errCh := make(chan error, size)
						for r := 0; r < size; r++ {
							go func(r int) {
								// Test in-place aliasing on rank 1 to exercise the overlap guard.
								if r == 1 {
									copy(outputs[r], inputs[r])
									errCh <- meshAllReduce(ctx, r, size, mesh.peers[r], outputs[r], outputs[r], tc.dtype, op)
									return
								}
								errCh <- meshAllReduce(ctx, r, size, mesh.peers[r], outputs[r], inputs[r], tc.dtype, op)
							}(r)
						}
						for range size {
							if err := <-errCh; err != nil {
								t.Fatal(err)
							}
						}
						if drops := mesh.totalDrops(); drops != 0 {
							t.Fatalf("strict UC drops = %d, want 0", drops)
						}
						for r := 0; r < size; r++ {
							if !bytes.Equal(outputs[r], want) {
								t.Fatalf("rank %d mismatch:\n got %x\nwant %x", r, outputs[r], want)
							}
						}
					})
				}
			}
		}
	}
}

func TestMeshAllGather(t *testing.T) {
	for _, size := range []int{3, 4} {
		t.Run(fmt.Sprintf("ranks=%d", size), func(t *testing.T) {
			const elemLen = 1500
			mesh := newStrictUCMesh(size, 256)
			inputs := make([][]byte, size)
			outputs := make([][]byte, size)
			var want []byte
			for r := 0; r < size; r++ {
				inputs[r] = make([]byte, elemLen)
				for i := range inputs[r] {
					inputs[r][i] = byte(r*31 + i)
				}
				want = append(want, inputs[r]...)
				outputs[r] = make([]byte, size*elemLen)
				copy(outputs[r][r*elemLen:], inputs[r])
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			errCh := make(chan error, size)
			for r := 0; r < size; r++ {
				go func(r int) {
					errCh <- meshAllGather(ctx, r, size, mesh.peers[r], outputs[r], elemLen)
				}(r)
			}
			for range size {
				if err := <-errCh; err != nil {
					t.Fatal(err)
				}
			}
			if drops := mesh.totalDrops(); drops != 0 {
				t.Fatalf("strict UC drops = %d, want 0", drops)
			}
			for r := 0; r < size; r++ {
				if !bytes.Equal(outputs[r], want) {
					t.Fatalf("rank %d meshAllGather mismatch", r)
				}
			}
		})
	}
}

func TestMeshAllReducePhase1FailNeverPostsPhase2Sends(t *testing.T) {
	// H1: When Phase-1 fails on peer 1, exchangeMeshSegments calls cancel()
	// then close(ready). The peer 2 goroutine blocked on ready must never post
	// Phase-2 sends of unreduced/stale dst[lo:hi] onto the wire.
	const (
		size         = 3
		slotSize     = 256
		payloadBytes = 3 * 4 * slotSize // 4 chunks per segment
		iterations   = 200
	)
	for iter := range iterations {
		mesh := newStrictUCMesh(size, slotSize)
		// Inject a Phase-1 send completion error on rank 0 <-> rank 1.
		mesh.peers[0][1].injectStatus = 4 // IBV_WC_LOC_PROT_ERR
		mesh.peers[0][1].injectAfter = 0

		// Track any Phase-2 send (opEpoch >= 2) posted by rank 0 -> rank 2.
		var phase2Sends atomic.Int64
		mesh.peers[0][2].onSend = func(id uint64, _ []byte) {
			if decodeWorkID(id).Epoch >= 2 {
				phase2Sends.Add(1)
			}
		}

		inputs := make([][]byte, size)
		outputs := make([][]byte, size)
		for r := range size {
			inputs[r] = bytes.Repeat([]byte{byte(r + 1)}, payloadBytes)
			outputs[r] = make([]byte, payloadBytes)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		errCh := make(chan error, size)
		for r := range size {
			go func(r int) {
				errCh <- meshAllReduce(ctx, r, size, mesh.peers[r], outputs[r], inputs[r], Float32, Sum)
			}(r)
		}
		err0 := <-errCh
		cancel()
		for range size - 1 {
			<-errCh
		}
		if err0 == nil {
			t.Fatalf("iter %d: expected Phase-1 failure, got nil", iter)
		}
		if got := phase2Sends.Load(); got != 0 {
			t.Fatalf("iter %d: rank 0 posted %d Phase-2 sends after Phase-1 failure, want 0", iter, got)
		}
	}
}
