//go:build darwin

package mempressure_test

import (
	"fmt"

	"github.com/tmc/apple/x/mempressure"
)

func Example() {
	ctrl := mempressure.NewController(mempressure.Config{
		BaseLimit:           512 << 20,
		DisableFreeOSMemory: true,
		OnReport: func(rep mempressure.Report) {
			fmt.Printf("level=%s freed=%dMiB limit=%dMiB\n",
				rep.Level, rep.FreedBytes>>20, rep.NewMemoryLimit>>20)
		},
	})
	defer ctrl.Close()

	ctrl.Register(func(level mempressure.Level) uint64 {
		switch level {
		case mempressure.Warn:
			return 64 << 20
		case mempressure.Critical:
			return 128 << 20
		default:
			return 0
		}
	})

	w := mempressure.NewWatcher(func(level mempressure.Level) {
		ctrl.Handle(level)
	})
	defer w.Close()

	w.Notify(mempressure.Warn)
	w.Notify(mempressure.Critical)
	w.Notify(mempressure.Normal)

	// Output:
	// level=warn freed=64MiB limit=384MiB
	// level=critical freed=128MiB limit=256MiB
	// level=normal freed=0MiB limit=512MiB
}

func ExampleSnapshot() {
	st, err := mempressure.Snapshot()
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println(st.PhysFootprint > 0, st.ResidentSize > 0, st.VirtualSize > 0, st.MaxRSS > 0)

	// Output:
	// true true true true
}

func ExampleWatcher_Notify() {
	w := mempressure.NewWatcher(func(level mempressure.Level) {
		fmt.Println("pressure:", level)
	})
	defer w.Close()

	w.Notify(mempressure.Warn)
	w.Notify(mempressure.Normal)
	fmt.Println("current:", w.Level())

	// Output:
	// pressure: warn
	// pressure: normal
	// current: normal
}

func ExampleController_Handle() {
	ctrl := mempressure.NewController(mempressure.Config{
		BaseLimit:           256 << 20,
		DisableFreeOSMemory: true,
	})
	defer ctrl.Close()

	unregister := ctrl.Register(func(level mempressure.Level) uint64 {
		if level == mempressure.Warn {
			return 32 << 20
		}
		return 0
	})

	rep := ctrl.Handle(mempressure.Warn)
	fmt.Printf("%s: freed=%dMiB limit=%dMiB\n", rep.Level, rep.FreedBytes>>20, rep.NewMemoryLimit>>20)

	unregister()
	rep = ctrl.Handle(mempressure.Normal)
	fmt.Printf("%s: freed=%dMiB limit=%dMiB\n", rep.Level, rep.FreedBytes>>20, rep.NewMemoryLimit>>20)

	// Output:
	// warn: freed=32MiB limit=192MiB
	// normal: freed=0MiB limit=256MiB
}
