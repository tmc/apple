//go:build darwin && arm64

package foundationmodels_test

import (
	"fmt"

	"github.com/tmc/apple/swift/foundationmodels"
)

func ExampleNewGeneratedContentJSON() {
	content, err := foundationmodels.NewGeneratedContentJSON(`{"message":"hello"}`)
	if err != nil {
		panic(err)
	}
	defer content.Close()

	fmt.Println(content.IsComplete())
	// Output: true
}
