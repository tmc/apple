//go:build darwin

package workgroup_test

import (
	"context"
	"fmt"
	"log"
	"runtime"

	"github.com/tmc/apple/x/workgroup"
)

func Example() {
	g, err := workgroup.New("example.decode")
	if err != nil {
		log.Fatal(err)
	}
	defer g.Close()

	err = workgroup.RunPinned(context.Background(), workgroup.UserInteractive, g, func(ctx context.Context) error {
		qos, _, err := workgroup.CurrentThreadQoS()
		if err != nil {
			return err
		}
		fmt.Println(qos)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	// Output:
	// UserInteractive
}

func ExampleRunPinned() {
	err := workgroup.RunPinned(context.Background(), workgroup.Background, nil, func(ctx context.Context) error {
		qos, _, err := workgroup.CurrentThreadQoS()
		if err != nil {
			return err
		}
		fmt.Println(qos)
		return nil
	})
	if err != nil {
		log.Fatal(err)
	}
	// Output:
	// Background
}

func ExampleSetThreadQoS() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	prev, rel, err := workgroup.CurrentThreadQoS()
	if err != nil {
		log.Fatal(err)
	}
	if prev == workgroup.Unspecified {
		prev, rel = workgroup.Default, 0
	}
	defer workgroup.SetThreadQoS(prev, rel)

	if err := workgroup.SetThreadQoS(workgroup.UserInitiated, 0); err != nil {
		log.Fatal(err)
	}
	got, _, err := workgroup.CurrentThreadQoS()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(got)
	// Output:
	// UserInitiated
}
