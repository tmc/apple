package jaccl

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"
)

// stripedWires returns, for each rank, the [wire][peer] transports of a
// size-rank mesh with the given number of strict UC wires per link.
func stripedWires(size, wires, slotSize int) ([][][]*strictUCTransport, []*strictUCMesh) {
	meshes := make([]*strictUCMesh, wires)
	for w := range meshes {
		meshes[w] = newStrictUCMesh(size, slotSize)
	}
	out := make([][][]*strictUCTransport, size)
	for r := range out {
		out[r] = make([][]*strictUCTransport, wires)
		for w := range wires {
			out[r][w] = meshes[w].peers[r]
		}
	}
	return out, meshes
}

func stripeTestInput(rng *rand.Rand, dtype DType, bytesLen int) []byte {
	b := make([]byte, bytesLen)
	rng.Read(b)
	switch dtype {
	case Bool:
		for i := range b {
			b[i] &= 1
		}
	case Float16, BFloat16, Float32, Float64, Complex64:
		// Keep values finite and small so Sum stays order-sensitive but
		// not saturated: clear the top exponent bit of every element.
		size, _ := dtype.Size()
		comp := size
		if dtype == Complex64 {
			comp = 4
		}
		for i := 0; i+comp <= len(b); i += comp {
			b[i+comp-1] &= 0x3f
		}
	}
	return b
}

var stripeTestDTypes = []struct {
	name  string
	dtype DType
}{
	{"bool", Bool}, {"int8", Int8}, {"int16", Int16}, {"int32", Int32}, {"int64", Int64},
	{"uint8", UInt8}, {"uint16", UInt16}, {"uint32", UInt32}, {"uint64", UInt64},
	{"float16", Float16}, {"bfloat16", BFloat16}, {"float32", Float32}, {"float64", Float64},
	{"complex64", Complex64},
}

func TestStripeRange(t *testing.T) {
	for _, elem := range []int{1, 2, 4, 8} {
		for _, wires := range []int{2, 3, 4} {
			for _, total := range []int{meshStripeMinBytes, meshStripeMinBytes + 8, 3<<20 + 24} {
				next := 0
				for i := range wires {
					lo, hi := stripeRange(total, elem, wires, i)
					if lo > hi {
						t.Fatalf("elem=%d wires=%d total=%d stripe %d: lo %d > hi %d", elem, wires, total, i, lo, hi)
					}
					if lo != hi {
						if lo != next {
							t.Fatalf("elem=%d wires=%d total=%d stripe %d starts at %d, want %d", elem, wires, total, i, lo, next)
						}
						if lo%meshStripeAlign != 0 || (hi != total && hi%meshStripeAlign != 0) {
							t.Fatalf("stripe %d [%d,%d) not %d aligned", i, lo, hi, meshStripeAlign)
						}
						next = hi
					}
				}
				if next != total {
					t.Fatalf("elem=%d wires=%d total=%d covered %d", elem, wires, total, next)
				}
			}
		}
	}
}

func TestMeshStripedAllReduce(t *testing.T) {
	const payload = 528 << 10
	for _, size := range []int{2, 3} {
		for _, wires := range []int{2, 4} {
			for _, tc := range stripeTestDTypes {
				for _, op := range []ReduceOp{Sum, Min, Max} {
					name := fmt.Sprintf("N=%d/wires=%d/%s/%s", size, wires, tc.name, reduceName(op))
					t.Run(name, func(t *testing.T) {
						t.Parallel()
						rng := rand.New(rand.NewSource(int64(size*100 + wires)))
						ws, meshes := stripedWires(size, wires, 64<<10)
						inputs := make([][]byte, size)
						outputs := make([][]byte, size)
						var gathered []byte
						for r := range size {
							inputs[r] = stripeTestInput(rng, tc.dtype, payload)
							outputs[r] = make([]byte, payload)
							gathered = append(gathered, inputs[r]...)
						}
						want := make([]byte, payload)
						if err := reduceRankMajor(want, gathered, size, payload, tc.dtype, op); err != nil {
							t.Fatal(err)
						}
						ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
						defer cancel()
						errCh := make(chan error, size)
						for r := range size {
							go func() {
								if r == size-1 { // in place
									copy(outputs[r], inputs[r])
									errCh <- meshStripedAllReduce(ctx, r, size, ws[r], outputs[r], outputs[r], tc.dtype, op)
									return
								}
								errCh <- meshStripedAllReduce(ctx, r, size, ws[r], outputs[r], inputs[r], tc.dtype, op)
							}()
						}
						for range size {
							if err := <-errCh; err != nil {
								t.Fatal(err)
							}
						}
						for _, m := range meshes {
							if d := m.totalDrops(); d != 0 {
								t.Fatalf("strict UC drops = %d", d)
							}
						}
						for r := range size {
							if !bytes.Equal(outputs[r], want) {
								t.Fatalf("rank %d differs from reduceRankMajor", r)
							}
						}
					})
				}
			}
		}
	}
}

func TestMeshStripedAllReduceBelowThresholdUsesWireZero(t *testing.T) {
	const size, payload = 3, 4096
	ws, meshes := stripedWires(size, 2, 256)
	inputs := make([][]byte, size)
	outputs := make([][]byte, size)
	for r := range size {
		inputs[r] = make([]byte, payload)
		for i := 0; i < payload; i += 4 {
			binary.LittleEndian.PutUint32(inputs[r][i:], uint32(r+i))
		}
		outputs[r] = make([]byte, payload)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	errCh := make(chan error, size)
	for r := range size {
		go func() { errCh <- meshStripedAllReduce(ctx, r, size, ws[r], outputs[r], inputs[r], UInt32, Sum) }()
	}
	for range size {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	for r := range size {
		for j := range size {
			if got := meshes[1].peers[r][j]; got != nil && got.bytesSent.Load() != 0 {
				t.Fatalf("wire 1 carried %d bytes below the stripe threshold", got.bytesSent.Load())
			}
		}
	}
}

func TestMeshStripedAllGather(t *testing.T) {
	const elemLen = 528 << 10
	for _, size := range []int{2, 3} {
		for _, wires := range []int{2, 4} {
			t.Run(fmt.Sprintf("N=%d/wires=%d", size, wires), func(t *testing.T) {
				rng := rand.New(rand.NewSource(7))
				ws, meshes := stripedWires(size, wires, 64<<10)
				outputs := make([][]byte, size)
				var want []byte
				for r := range size {
					in := make([]byte, elemLen)
					rng.Read(in)
					want = append(want, in...)
					outputs[r] = make([]byte, size*elemLen)
					copy(outputs[r][r*elemLen:], in)
				}
				ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
				defer cancel()
				errCh := make(chan error, size)
				for r := range size {
					go func() { errCh <- meshStripedAllGather(ctx, r, size, ws[r], outputs[r], elemLen, nil) }()
				}
				for range size {
					if err := <-errCh; err != nil {
						t.Fatal(err)
					}
				}
				for _, m := range meshes {
					if d := m.totalDrops(); d != 0 {
						t.Fatalf("strict UC drops = %d", d)
					}
				}
				for r := range size {
					if !bytes.Equal(outputs[r], want) {
						t.Fatalf("rank %d gather mismatch", r)
					}
				}
			})
		}
	}
}

func TestMeshStripedErrorPropagation(t *testing.T) {
	const size, wires, payload = 2, 4, 528 << 10
	for _, kind := range []string{"allreduce", "allgather"} {
		t.Run(kind, func(t *testing.T) {
			ws, meshes := stripedWires(size, wires, 64<<10)
			meshes[2].peers[0][1].injectStatus = 4 // IBV_WC_LOC_PROT_ERR on wire 2
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			errCh := make(chan error, size)
			for r := range size {
				go func() {
					in := make([]byte, payload)
					switch kind {
					case "allreduce":
						errCh <- meshStripedAllReduce(ctx, r, size, ws[r], make([]byte, payload), in, UInt8, Sum)
					default:
						out := make([]byte, size*payload)
						errCh <- meshStripedAllGather(ctx, r, size, ws[r], out, payload, nil)
					}
				}()
			}
			err0 := <-errCh
			if err0 == nil {
				t.Fatal("want error from injected wire failure")
			}
			cancel()
			<-errCh
			if !strings.Contains(err0.Error(), "wire") {
				t.Fatalf("error %q does not name the failed wire", err0)
			}
		})
	}
}

func TestMeshWireCountPlans(t *testing.T) {
	devices := [][][]string{
		{nil, {"rdma_en2", "rdma_en3"}},
		{{"rdma_en2", "rdma_en3"}, nil},
	}
	for rank := range 2 {
		cfg := Config{Rank: rank, Size: 2, GroupID: "g", Coordinator: "127.0.0.1:1", Port: 1, Topology: Mesh(2), Devices: devices}
		plans, err := cfg.linkPlans()
		if err != nil {
			t.Fatal(err)
		}
		if len(plans) != 2 || plans[0].Wire != 0 || plans[1].Wire != 1 || plans[1].Device != "rdma_en3" {
			t.Fatalf("rank %d plans = %+v", rank, plans)
		}
	}
	devices[0][1] = []string{"a", "b", "c", "d", "e"}
	devices[1][0] = []string{"a", "b", "c", "d", "e"}
	cfg := Config{Rank: 0, Size: 2, GroupID: "g", Coordinator: "127.0.0.1:1", Port: 1, Topology: Mesh(2), Devices: devices}
	plans, err := cfg.linkPlans()
	if err != nil || len(plans) != jacclMeshMaxWires {
		t.Fatalf("plans = %d, %v; want cap %d", len(plans), err, jacclMeshMaxWires)
	}
}

func TestParseStripeMinBytes(t *testing.T) {
	tests := []struct {
		raw  string
		want int
	}{
		{"", meshStripeMinBytes},
		{"   ", meshStripeMinBytes},
		{"65536", 65536},
		{"256k", 256 << 10},
		{"256KB", 256 << 10},
		{"256KiB", 256 << 10},
		{"1m", 1 << 20},
		{"1MB", 1 << 20},
		{"2MiB", 2 << 20},
		{"0", meshStripeMinBytes},
		{"-1", meshStripeMinBytes},
		{"notanumber", meshStripeMinBytes},
		{"9999999999999999999m", meshStripeMinBytes},
	}
	for _, tc := range tests {
		if got := parseStripeMinBytes(tc.raw); got != tc.want {
			t.Errorf("parseStripeMinBytes(%q) = %d, want %d", tc.raw, got, tc.want)
		}
	}
}

func TestMeshStripedAllReduceAtDefaultThreshold(t *testing.T) {
	const size, payload = 2, meshStripeMinBytes
	ws, meshes := stripedWires(size, 2, 64<<10)
	inputs := make([][]byte, size)
	outputs := make([][]byte, size)
	for r := range size {
		inputs[r] = make([]byte, payload)
		for i := 0; i < payload; i += 4 {
			binary.LittleEndian.PutUint32(inputs[r][i:], uint32(r+i))
		}
		outputs[r] = make([]byte, payload)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	errCh := make(chan error, size)
	for r := range size {
		go func() { errCh <- meshStripedAllReduce(ctx, r, size, ws[r], outputs[r], inputs[r], UInt32, Sum) }()
	}
	for range size {
		if err := <-errCh; err != nil {
			t.Fatal(err)
		}
	}
	var wire1Bytes int64
	for r := range size {
		for j := range size {
			if got := meshes[1].peers[r][j]; got != nil {
				wire1Bytes += got.bytesSent.Load()
			}
		}
	}
	if wire1Bytes == 0 {
		t.Fatalf("wire 1 carried 0 bytes at default threshold %d", payload)
	}
}
