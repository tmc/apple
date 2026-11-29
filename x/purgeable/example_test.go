//go:build darwin

package purgeable_test

import (
	"errors"
	"fmt"
	"log"

	"github.com/tmc/apple/x/purgeable"
)

func Example() {
	slab, err := purgeable.Alloc(64<<10, purgeable.Options{Behavior: purgeable.FIFO})
	if err != nil {
		log.Fatal(err)
	}
	defer slab.Close()

	copy(slab.Bytes(), "prefix-block-0")

	if err := slab.MarkVolatile(purgeable.FIFO); err != nil {
		log.Fatal(err)
	}
	purged, err := slab.MarkNonVolatile()
	if err != nil {
		log.Fatal(err)
	}
	if !purged {
		fmt.Println(string(slab.Bytes()[:14]))
	}
	// Output:
	// prefix-block-0
}

func ExampleSlab_Pin() {
	slab, err := purgeable.Alloc(64<<10, purgeable.Options{})
	if err != nil {
		log.Fatal(err)
	}
	defer slab.Close()

	if err := slab.MarkEmpty(); err != nil {
		log.Fatal(err)
	}
	err = slab.Pin()
	fmt.Println("purged:", errors.Is(err, purgeable.ErrPurged))

	state, err := slab.State()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("state:", state)
	// Output:
	// purged: true
	// state: nonvolatile
}

func ExamplePool() {
	pool, err := purgeable.NewPool(purgeable.PoolConfig{
		SlabSize: 64 << 10,
		Capacity: 2,
	})
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	slab, purged, err := pool.Acquire()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("initial purged:", purged)

	if err := pool.Release(slab, purgeable.LIFO); err != nil {
		log.Fatal(err)
	}
	if err := pool.MarkAllEmpty(); err != nil {
		log.Fatal(err)
	}
	_, purged, err = pool.Acquire()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("after empty purged:", purged)
	// Output:
	// initial purged: false
	// after empty purged: true
}
