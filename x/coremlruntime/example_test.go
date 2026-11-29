//go:build darwin

package coremlruntime_test

import (
	"fmt"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/x/coremlruntime"
)

func Example() {
	backing := foundation.NewStringWithString("output-backing")
	defer backing.Release()

	dict, err := coremlruntime.OutputBackingsDictionary(map[string]objectivec.IObject{
		"logits": backing,
	})
	if err != nil {
		fmt.Println("error:", err)
		return
	}
	fmt.Println("backings:", dict.Count())
	// Output:
	// backings: 1
}
