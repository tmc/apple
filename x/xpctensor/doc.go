//go:build darwin

// Package xpctensor shares GPU-accessible tensors across macOS processes
// without copying, combining Apple XPC, IOSurface, and Metal buffers.
//
// A [Broker] registers named IOSurface-backed tensors and serves them over an
// anonymous XPC listener or a named Mach service (with optional
// [xpc.PeerRequirement] code-signing checks). When a [Client] calls
// [Client.Fetch], the broker encodes the IOSurface as an XPC Mach send right
// via [EncodeSurface] (IOSurfaceCreateXPCObject) and records a lease for the
// peer. The client decodes the surface via [DecodeSurface]
// (IOSurfaceLookupFromXPCObject) and wraps it with [zerocopy.SurfacePool] to
// obtain a zero-copy [metal.MTLBufferObject] aliasing the same physical pages.
//
// Because each lease is tied to the peer's XPC connection or session, peer
// disconnect or abnormal termination (including SIGKILL) causes the kernel to
// tear down the XPC channel and notify the broker, which releases all leases
// and decrements the IOSurface use counts automatically.
//
// Basic usage with an anonymous XPC broker:
//
//	pool, _ := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
//	defer pool.Close()
//	slab, _ := pool.Acquire(4096)
//	defer slab.Release()
//
//	broker, _ := xpctensor.NewBroker(xpctensor.BrokerOptions{})
//	defer broker.Close()
//	_ = broker.Register(xpctensor.TensorDesc{
//		Name:       "weights.0",
//		Shape:      []int64{32, 64},
//		DType:      xpctensor.DTypeFloat16,
//		ByteLength: 4096,
//	}, slab.Surface())
//
//	ep, _ := broker.Endpoint()
//	client, _ := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: pool})
//	defer client.Close()
//
//	tensor, _ := client.Fetch(context.Background(), "weights.0")
//	defer tensor.Close()
//	_ = tensor.Verify() // proves IOSurface and MetalBuffer alias the same pages
package xpctensor
