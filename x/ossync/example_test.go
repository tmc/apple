//go:build darwin

package ossync_test

import (
	"errors"
	"fmt"
	"sync/atomic"

	"github.com/tmc/apple/x/ossync"
)

func Example() {
	var state uint32

	go func() {
		atomic.StoreUint32(&state, 1)
		_ = ossync.WakeOne(&state, ossync.Local)
	}()

	for atomic.LoadUint32(&state) == 0 {
		err := ossync.WaitUint32(&state, 0, ossync.Local)
		if err != nil && !errors.Is(err, ossync.ErrInterrupted) {
			panic(err)
		}
	}
	fmt.Println("state:", atomic.LoadUint32(&state))
	// Output:
	// state: 1
}

func ExampleUnfairLock() {
	var mu ossync.UnfairLock
	total := 0

	mu.Lock()
	total += 42
	mu.Unlock()

	fmt.Println("total:", total)
	// Output:
	// total: 42
}

func ExampleRing() {
	buf := make([]byte, ossync.RingSize(8, 16))
	prod, err := ossync.InitRing(buf, 8, 16, ossync.Local)
	if err != nil {
		panic(err)
	}
	cons, err := ossync.OpenRing(buf)
	if err != nil {
		panic(err)
	}

	msg := []byte("hello-ossync-shm")
	if err := prod.Push(msg); err != nil {
		panic(err)
	}
	got := make([]byte, 16)
	if err := cons.Pop(got); err != nil {
		panic(err)
	}
	fmt.Println(string(got))
	// Output:
	// hello-ossync-shm
}
