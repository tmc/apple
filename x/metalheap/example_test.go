//go:build darwin

package metalheap_test

import (
	"fmt"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metalheap"
)

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("unsupported")
		return
	}

	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        1 << 20, // 1 MiB
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
		Label:       "example-heap",
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer h.Close()

	buf, err := h.AllocBuffer(4096)
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer h.Free(buf)

	fmt.Printf("offset=%d length=%d\n", buf.Offset(), buf.Length())
	// Output:
	// offset=0 length=4096
}

func ExampleNewResidency() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("unsupported")
		return
	}

	h, err := metalheap.NewHeap(dev, metalheap.Config{
		Size:        1 << 20,
		Type:        metal.MTLHeapTypePlacement,
		StorageMode: metal.MTLStorageModeShared,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer h.Close()

	rs, err := metalheap.NewResidency(dev, metalheap.ResidencyConfig{
		Label:           "example-residency",
		InitialCapacity: 4,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	defer rs.Close()

	if err := rs.AddHeap(h); err != nil {
		fmt.Println("error:", err)
		return
	}
	if err := rs.Commit(); err != nil {
		fmt.Println("error:", err)
		return
	}

	fmt.Printf("count=%d resident=%v\n", rs.AllocationCount(), rs.AllocatedSize() >= uint64(h.Size()))
	// Output:
	// count=1 resident=true
}
