//go:build darwin

package fswatch_test

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/tmc/apple/x/fswatch"
)

func Example() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	w, err := fswatch.Watch(ctx, []string{"."}, fswatch.Options{
		Latency:      50 * time.Millisecond,
		Debounce:     100 * time.Millisecond,
		FileEvents:   true,
		IgnoreDotGit: true,
		Ignore:       []string{"build/", "*.tmp"},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer w.Close()

	for batch := range w.Events() {
		for _, ev := range batch {
			fmt.Printf("%s %s\n", ev.Flags, ev.Path)
		}
	}
}

func ExampleFlags_String() {
	flags := fswatch.Created | fswatch.Modified | fswatch.IsFile
	fmt.Println(flags)
	fmt.Println(flags.Has(fswatch.Modified))
	// Output:
	// Created|Modified|IsFile
	// true
}
