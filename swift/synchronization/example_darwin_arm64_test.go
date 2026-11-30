//go:build darwin && arm64

package synchronization_test

import (
	"fmt"
	"testing"

	"github.com/tmc/apple/swift/synchronization"
)

func ExampleLibrary_AtomicLoadOrdering() {
	lib, err := synchronization.Open()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer lib.Close()
	typ, err := lib.AtomicLoadOrdering().SwiftType()
	fmt.Println(typ.Valid(), err)
	// Output: true <nil>
}

func TestAtomicLoadOrderingMetadata(t *testing.T) {
	lib, err := synchronization.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	typ, err := lib.AtomicLoadOrdering().SwiftType()
	if err != nil {
		t.Fatal(err)
	}
	if got := typ.Name(); got != "Synchronization.AtomicLoadOrdering" {
		t.Fatalf("metadata name = %q, want Synchronization.AtomicLoadOrdering", got)
	}
}
