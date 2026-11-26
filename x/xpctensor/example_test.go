//go:build darwin

package xpctensor_test

import (
	"context"
	"fmt"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/xpctensor"
	"github.com/tmc/apple/x/zerocopy"
)

func Example() {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer pool.Close()

	slab, err := pool.Acquire(4096)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer slab.Release()

	broker, err := xpctensor.NewBroker(xpctensor.BrokerOptions{})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer broker.Close()

	desc := xpctensor.TensorDesc{
		Name:       "kv.layer0",
		Shape:      []int64{32, 64},
		DType:      xpctensor.DTypeFloat16,
		ByteLength: 4096,
	}
	if err := broker.Register(desc, slab.Surface()); err != nil {
		fmt.Println("error:", err)
		return
	}

	ep, err := broker.Endpoint()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	client, err := xpctensor.ConnectEndpoint(ep, xpctensor.ClientOptions{Pool: pool})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer client.Close()

	tensor, err := client.Fetch(context.Background(), "kv.layer0")
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer tensor.Close()

	fmt.Printf("name=%s dtype=%s bytes=%d aliased=%v\n",
		tensor.Desc.Name, tensor.Desc.DType, len(tensor.Bytes()),
		zerocopy.Check(slab.Bytes()[:4096], tensor.Bytes()) == nil)
	// Output:
	// name=kv.layer0 dtype=float16 bytes=4096 aliased=true
}

func ExampleEncodeSurface() {
	pool, err := zerocopy.NewSurfacePool(metal.MTLDeviceObject{})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer pool.Close()

	slab, err := pool.Acquire(4096)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer slab.Release()

	xpcObj, err := xpctensor.EncodeSurface(slab.Surface())
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer xpctensor.ReleaseXPCObject(xpcObj)

	surf, err := xpctensor.DecodeSurface(xpcObj)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer xpctensor.ReleaseSurface(surf)

	fmt.Println("decoded:", surf != 0)
	// Output:
	// decoded: true
}
