//go:build darwin

package xpctensor_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/iosurface"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/xpctensor"
	"github.com/tmc/apple/x/zerocopy"
	"github.com/tmc/apple/xpc"
)

func TestTensorDescValidate(t *testing.T) {
	tests := []struct {
		name    string
		desc    xpctensor.TensorDesc
		wantErr bool
	}{
		{
			name: "valid fp16 64MiB",
			desc: xpctensor.TensorDesc{
				Name:       "weights.qkv",
				Shape:      []int64{4096, 8192},
				DType:      xpctensor.DTypeFloat16,
				ByteLength: 64 << 20,
			},
		},
		{
			name: "valid raw bytes without shape",
			desc: xpctensor.TensorDesc{
				Name:       "kv.cache",
				ByteLength: 4096,
			},
		},
		{
			name:    "empty name",
			desc:    xpctensor.TensorDesc{ByteLength: 4096},
			wantErr: true,
		},
		{
			name:    "non-positive byte length",
			desc:    xpctensor.TensorDesc{Name: "x", ByteLength: 0},
			wantErr: true,
		},
		{
			name: "negative shape dimension",
			desc: xpctensor.TensorDesc{
				Name:       "x",
				Shape:      []int64{4, -2},
				DType:      xpctensor.DTypeFloat32,
				ByteLength: 1024,
			},
			wantErr: true,
		},
		{
			name: "byte length smaller than shape*dtype",
			desc: xpctensor.TensorDesc{
				Name:       "x",
				Shape:      []int64{1024, 1024},
				DType:      xpctensor.DTypeFloat16,
				ByteLength: 1024,
			},
			wantErr: true,
		},
		{
			name: "shape multiplication overflows int64",
			desc: xpctensor.TensorDesc{
				Name:       "x",
				Shape:      []int64{1 << 31, 1 << 31},
				DType:      xpctensor.DTypeFloat16,
				ByteLength: 4096,
			},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.desc.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestEncodeDecodeSurface(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	if _, err := xpctensor.EncodeSurface(0); err == nil {
		t.Fatal("EncodeSurface(0) = nil, want error")
	}
	if _, err := xpctensor.DecodeSurface(xpc.Xpc_object_t{}); err == nil {
		t.Fatal("DecodeSurface(zero) = nil, want error")
	}

	slab, err := pool.Acquire(8192)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	defer slab.Release()

	xpcObj, err := xpctensor.EncodeSurface(slab.Surface())
	if err != nil {
		t.Fatalf("EncodeSurface: %v", err)
	}
	defer xpctensor.ReleaseXPCObject(xpcObj)

	decoded, err := xpctensor.DecodeSurface(xpcObj)
	if err != nil {
		t.Fatalf("DecodeSurface: %v", err)
	}
	defer xpctensor.ReleaseSurface(decoded)

	if iosurface.IOSurfaceGetID(decoded) != iosurface.IOSurfaceGetID(slab.Surface()) {
		t.Fatalf("surface ID mismatch: got %d, want %d",
			iosurface.IOSurfaceGetID(decoded), iosurface.IOSurfaceGetID(slab.Surface()))
	}

	wrapped, err := pool.Wrap(decoded)
	if err != nil {
		t.Fatalf("Wrap: %v", err)
	}
	defer wrapped.Close()

	if err := zerocopy.Check(slab.Bytes(), wrapped.Bytes()); err != nil {
		t.Fatalf("zerocopy.Check failed: %v", err)
	}
}

func TestBrokerFetchAliasAndLeaseCleanup(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	const size = 64 << 20 // 64 MiB FP16 tensor [4096, 8192]
	slab, err := pool.Acquire(size)
	if err != nil {
		t.Fatalf("Acquire(64 MiB): %v", err)
	}
	defer slab.Release()

	disconnected := make(chan []string, 1)
	broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{
		OnPeerDisconnect: func(_ uint64, released []string) {
			disconnected <- released
		},
	})
	if err != nil {
		t.Fatalf("NewBroker: %v", err)
	}
	defer broker.Close()

	desc := xpctensor.TensorDesc{
		Name:       "model.layers.0.mlp",
		Shape:      []int64{4096, 8192},
		DType:      xpctensor.DTypeFloat16,
		ByteLength: size,
	}
	if err := broker.Register(desc, slab.Surface()); err != nil {
		t.Fatalf("Register: %v", err)
	}

	ep, err := broker.Endpoint()
	if err != nil {
		t.Fatalf("Endpoint: %v", err)
	}
	client, err := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: pool})
	if err != nil {
		t.Fatalf("ConnectEndpoint: %v", err)
	}

	list, err := client.List(context.Background())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].Name != desc.Name || list[0].ByteLength != size {
		t.Fatalf("List() = %+v, want [%+v]", list, desc)
	}

	if _, err := client.Fetch(context.Background(), "nonexistent"); !errors.Is(err, xpctensor.ErrNotFound) {
		t.Fatalf("Fetch(nonexistent) = %v, want ErrNotFound", err)
	}

	tensor, err := client.Fetch(context.Background(), desc.Name)
	if err != nil {
		t.Fatalf("Fetch: %v", err)
	}

	if tensor.Surface == 0 {
		t.Fatal("tensor.Surface == 0")
	}
	if tensor.MetalBuffer.GetID() == 0 {
		t.Fatal("tensor.MetalBuffer is nil")
	}
	if len(tensor.Bytes()) != size {
		t.Fatalf("len(tensor.Bytes()) = %d, want %d", len(tensor.Bytes()), size)
	}
	if err := tensor.Verify(); err != nil {
		t.Fatalf("tensor.Verify: %v", err)
	}
	if err := zerocopy.Check(slab.Bytes()[:size], tensor.Bytes()); err != nil {
		t.Fatalf("zerocopy.Check(broker, client): %v", err)
	}

	if got := broker.LeaseCount(desc.Name); got != 1 {
		t.Fatalf("LeaseCount = %d, want 1", got)
	}
	if got := iosurface.IOSurfaceGetUseCount(slab.Surface()); got < 1 {
		t.Fatalf("IOSurfaceGetUseCount = %d, want >= 1", got)
	}

	// Simulate abrupt client disconnect (without closing tensor first):
	// broker must reclaim the lease and decrement IOSurface use count.
	if err := client.Close(); err != nil {
		t.Fatalf("client.Close: %v", err)
	}

	select {
	case released := <-disconnected:
		if len(released) != 1 || released[0] != desc.Name {
			t.Fatalf("released = %v, want [%s]", released, desc.Name)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for broker peer disconnect cleanup")
	}

	if got := broker.LeaseCount(desc.Name); got != 0 {
		t.Fatalf("LeaseCount after disconnect = %d, want 0", got)
	}
	if got := iosurface.IOSurfaceGetUseCount(slab.Surface()); got != 0 {
		t.Fatalf("IOSurfaceGetUseCount after disconnect = %d, want 0", got)
	}

	_ = tensor.Close()
}

func TestClientAndBrokerErrors(t *testing.T) {
	if _, err := xpctensor.Connect("", xpctensor.ClientOptions{}); err == nil {
		t.Error("Connect empty name = nil, want error")
	}
	if _, err := xpctensor.ConnectEndpoint(xpc.Endpoint{}, xpctensor.ClientOptions{}); err == nil {
		t.Error("ConnectEndpoint zero = nil, want error")
	}

	broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{})
	if err != nil {
		t.Fatalf("NewBroker: %v", err)
	}
	if err := broker.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := broker.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := broker.Endpoint(); !errors.Is(err, xpctensor.ErrClosed) {
		t.Errorf("Endpoint after Close = %v, want ErrClosed", err)
	}
}

func TestAnonymousCallRespectsContextCancellation(t *testing.T) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	q := dispatch.QueueCreate("xpctensor.cancel.test")
	broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{TargetQueue: q})
	if err != nil {
		t.Fatalf("NewBroker: %v", err)
	}
	defer broker.Close()

	ep, err := broker.Endpoint()
	if err != nil {
		t.Fatalf("Endpoint: %v", err)
	}
	client, err := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: pool})
	if err != nil {
		t.Fatalf("ConnectEndpoint: %v", err)
	}
	defer client.Close()

	// Warm up peer acceptance before blocking the broker's serial queue.
	if _, err := client.List(context.Background()); err != nil {
		t.Fatalf("warm List: %v", err)
	}

	entered := make(chan struct{})
	release := make(chan struct{})
	q.Async(func() {
		close(entered)
		<-release
	})
	<-entered

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	start := time.Now()
	_, err = client.List(ctx)
	elapsed := time.Since(start)
	close(release)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("List with cancelled ctx = %v, want context.DeadlineExceeded", err)
	}
	if elapsed > 2*time.Second {
		t.Fatalf("List blocked for %v after cancellation", elapsed)
	}

	// Subsequent call after releasing the queue still succeeds.
	if _, err := client.List(context.Background()); err != nil {
		t.Fatalf("post-cancel List: %v", err)
	}
}

func TestGrantLifecycle(t *testing.T) {
	for _, mode := range []string{"inOrder", "reverse", "stale", "wrapError", "expired", "abandonedLate"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			const size = 64 << 10
			desc := xpctensor.TensorDesc{
				Name:       "weights",
				ByteLength: size,
				DType:      xpctensor.DTypeFloat16,
				Shape:      []int64{size / 2},
			}
			pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
			if err != nil {
				t.Skipf("Metal unavailable: %v", err)
			}
			defer pool.Close()

			a, err := pool.Acquire(size)
			if err != nil {
				t.Fatalf("Acquire A: %v", err)
			}
			defer a.Release()
			b, err := pool.Acquire(size)
			if err != nil {
				t.Fatalf("Acquire B: %v", err)
			}
			defer b.Release()
			if a.Surface() == b.Surface() {
				t.Fatal("expected distinct surfaces")
			}

			q := dispatch.QueueCreate("xpctensor.grants.test")
			defer q.Release()

			done := make(chan []string, 1)
			broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{
				TargetQueue: q,
				OnPeerDisconnect: func(_ uint64, names []string) {
					done <- names
				},
			})
			if err != nil {
				t.Fatalf("NewBroker: %v", err)
			}
			defer broker.Close()

			if err := broker.Register(desc, a.Surface()); err != nil {
				t.Fatalf("Register A: %v", err)
			}
			ep, err := broker.Endpoint()
			if err != nil {
				t.Fatalf("Endpoint: %v", err)
			}

			clientPool := pool
			if mode == "wrapError" {
				clientPool, err = zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
				if err != nil {
					t.Fatalf("NewSurfacePool: %v", err)
				}
				defer clientPool.Close()
			}
			client, err := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: clientPool})
			if err != nil {
				t.Fatalf("ConnectEndpoint: %v", err)
			}
			defer client.Close()

			fence := func() {
				t.Helper()
				list, err := client.List(ctx)
				if err != nil || len(list) != 1 {
					t.Fatalf("List() = %v, %v", list, err)
				}
			}
			fence()

			check := func(phase string, wantA, wantB int) {
				t.Helper()
				gotA := int(iosurface.IOSurfaceGetUseCount(a.Surface()))
				gotB := int(iosurface.IOSurfaceGetUseCount(b.Surface()))
				gotLeases := broker.LeaseCount(desc.Name)
				if gotA != wantA || gotB != wantB || gotLeases != wantA+wantB {
					t.Errorf("%s: got leases=%d A=%d B=%d, want leases=%d A=%d B=%d",
						phase, gotLeases, gotA, gotB, wantA+wantB, wantA, wantB)
				}
			}
			check("baseline", 0, 0)

			switch mode {
			case "inOrder", "reverse", "stale":
				first, err := client.Fetch(ctx, desc.Name)
				if err != nil {
					t.Fatalf("Fetch A: %v", err)
				}
				defer first.Close()
				check("after fetch A", 1, 0)

				if mode == "stale" {
					if !broker.Unregister(desc.Name) {
						t.Fatal("Unregister returned false")
					}
					check("after unregister", 0, 0)
				}
				if err := broker.Register(desc, b.Surface()); err != nil {
					t.Fatalf("Register B: %v", err)
				}
				second, err := client.Fetch(ctx, desc.Name)
				if err != nil {
					t.Fatalf("Fetch B: %v", err)
				}
				defer second.Close()

				if mode == "stale" {
					check("after re-register fetch B", 0, 1)
				} else {
					check("both live", 1, 1)
				}

				if mode == "reverse" {
					if err := second.Close(); err != nil {
						t.Fatalf("Close B: %v", err)
					}
					check("after closing B first", 1, 0)
					if err := first.Close(); err != nil {
						t.Fatalf("Close A: %v", err)
					}
				} else {
					if err := first.Close(); err != nil {
						t.Fatalf("Close A: %v", err)
					}
					check("after closing A first", 0, 1)
					if err := second.Close(); err != nil {
						t.Fatalf("Close B: %v", err)
					}
				}
				check("after closing both", 0, 0)

			case "wrapError":
				if err := clientPool.Close(); err != nil {
					t.Fatalf("clientPool.Close: %v", err)
				}
				got, err := client.Fetch(ctx, desc.Name)
				if got != nil || err == nil {
					t.Fatalf("Fetch on closed pool = (%v, %v), want error", got, err)
				}
				fence()
				check("after wrap failure", 0, 0)

			case "expired", "abandonedLate":
				entered, release := make(chan struct{}), make(chan struct{})
				q.Async(func() {
					close(entered)
					<-release
				})
				<-entered

				timeout := 150 * time.Millisecond
				if mode == "expired" {
					timeout = 0
				}
				reqCtx, cancel := context.WithTimeout(ctx, timeout)
				got, err := client.Fetch(reqCtx, desc.Name)
				cancel()
				close(release)
				if got != nil || !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("Fetch() = (%v, %v), want DeadlineExceeded", got, err)
				}

				deadline := time.Now().Add(3 * time.Second)
				for time.Now().Before(deadline) {
					fence()
					if broker.LeaseCount(desc.Name) == 0 && iosurface.IOSurfaceGetUseCount(a.Surface()) == 0 {
						break
					}
					time.Sleep(25 * time.Millisecond)
				}
				check("after abandoned fetch cleanup", 0, 0)
			}

			if err := client.Close(); err != nil {
				t.Fatalf("client.Close: %v", err)
			}
			select {
			case <-done:
				check("after disconnect", 0, 0)
			case <-time.After(3 * time.Second):
				t.Fatal("timed out waiting for disconnect callback")
			}
		})
	}
}

func BenchmarkFetch64MiB(b *testing.B) {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		b.Skipf("Metal unavailable: %v", err)
	}
	defer pool.Close()

	const size = 64 << 20
	slab, err := pool.Acquire(size)
	if err != nil {
		b.Fatalf("Acquire: %v", err)
	}
	defer slab.Release()

	broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{})
	if err != nil {
		b.Fatalf("NewBroker: %v", err)
	}
	defer broker.Close()

	desc := xpctensor.TensorDesc{
		Name:       "bench.64m",
		Shape:      []int64{4096, 8192},
		DType:      xpctensor.DTypeFloat16,
		ByteLength: size,
	}
	if err := broker.Register(desc, slab.Surface()); err != nil {
		b.Fatalf("Register: %v", err)
	}
	ep, err := broker.Endpoint()
	if err != nil {
		b.Fatalf("Endpoint: %v", err)
	}
	client, err := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: pool})
	if err != nil {
		b.Fatalf("ConnectEndpoint: %v", err)
	}
	defer client.Close()

	ctx := context.Background()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		tensor, err := client.Fetch(ctx, desc.Name)
		if err != nil {
			b.Fatalf("Fetch: %v", err)
		}
		_ = tensor.Close()
	}
}
