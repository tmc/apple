//go:build darwin && arm64

package foundationmodels_test

import (
	"fmt"
	"log"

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

func ExampleAvailable() {
	available, reason, err := foundationmodels.Available()
	if err != nil {
		panic(err)
	}
	if !available {
		log.Println("on-device model unavailable", reason)
		return
	}
	log.Println("on-device model ready")
	// Output:
}
