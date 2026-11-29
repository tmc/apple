//go:build darwin

package metalio_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/metalio"
)

func Example() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("ok")
		return
	}

	dir, err := os.MkdirTemp("", "metalio-example-*")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "weights.bin")
	payload := []byte("metalio-weights!")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		fmt.Println(err)
		return
	}

	q, err := metalio.NewQueue(dev, metalio.Options{Label: "example"})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer q.Close()

	f, err := metalio.OpenFile(dev, path)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	buf := dev.NewBufferWithLengthOptions(uint(len(payload)), metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(buf.GetID()).Release()

	if err := q.LoadBuffer(context.Background(), f, 0, buf, 0, uint64(len(payload))); err != nil {
		fmt.Println(err)
		return
	}

	got := unsafe.Slice((*byte)(buf.Contents()), len(payload))
	fmt.Println(string(got))
	// Output: metalio-weights!
}

func ExampleQueue_LoadBatch() {
	dev := metal.MTLCreateSystemDefaultDevice()
	if dev.GetID() == 0 {
		fmt.Println("ok")
		return
	}

	dir, err := os.MkdirTemp("", "metalio-batch-*")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	path := filepath.Join(dir, "tensors.bin")
	if err := os.WriteFile(path, []byte("AAAABBBBCCCC"), 0o600); err != nil {
		fmt.Println(err)
		return
	}

	q, err := metalio.NewQueue(dev, metalio.Options{})
	if err != nil {
		fmt.Println(err)
		return
	}
	defer q.Close()

	f, err := metalio.OpenFile(dev, path)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer f.Close()

	buf := dev.NewBufferWithLengthOptions(8, metal.MTLResourceStorageModeShared)
	defer objectivec.ObjectFromID(buf.GetID()).Release()

	err = q.LoadBatch(context.Background(), []metalio.LoadRequest{
		{File: f, FileOffset: 8, Buffer: buf, BufferOffset: 0, Size: 4},
		{File: f, FileOffset: 0, Buffer: buf, BufferOffset: 4, Size: 4},
	})
	if err != nil {
		fmt.Println(err)
		return
	}

	got := unsafe.Slice((*byte)(buf.Contents()), 8)
	fmt.Println(string(got))
	// Output: CCCCAAAA
}
