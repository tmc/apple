package diskimages_test

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/tmc/apple/x/diskimages"
)

func Example() {
	if !diskimages.Available() {
		fmt.Println("unavailable")
		return
	}
	devices, err := diskimages.ListAttached()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("found %d attached disk image(s)\n", len(devices))
}

func ExampleDetach() {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := diskimages.Detach(ctx, "/dev/disk4", diskimages.DetachOptions{Force: true}); err != nil {
		log.Fatal(err)
	}
}
