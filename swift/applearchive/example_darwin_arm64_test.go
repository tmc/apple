//go:build darwin && arm64

package applearchive_test

import (
	"fmt"

	"github.com/tmc/apple/swift/applearchive"
)

func ExampleArchiveHeaderEntryMessageStatusOk() {
	status := applearchive.ArchiveHeaderEntryMessageStatusOk()
	defer status.Close()
	fmt.Println(status.RawValue())
	// Output: 0
}
