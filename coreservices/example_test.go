//go:build darwin

package coreservices_test

import (
	"fmt"

	"github.com/tmc/apple/coreservices"
)

func ExampleAbortErrConstants() {
	err := coreservices.AbortErr
	fmt.Printf("%s (%d)\n", err, int(err))

	// Output:
	// AbortErr (-27)
}

func ExampleLSHandlerOptions() {
	opt := coreservices.IgnoreCreator
	fmt.Println(opt)

	// Output:
	// IgnoreCreator
}

func ExampleLSLaunchFlags() {
	flag := coreservices.AndDisplayErrors
	fmt.Println(flag)

	// Output:
	// AndDisplayErrors
}
