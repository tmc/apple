//go:build darwin && arm64

package tabulardata_test

import (
	"fmt"
	"testing"

	"github.com/tmc/apple/swift/tabulardata"
)

func ExampleNewDataFrame() {
	frame := tabulardata.NewDataFrame()
	if frame == nil {
		fmt.Println(tabulardata.Default().Err())
		return
	}
	defer frame.Close()
	fmt.Println(frame.Shape())
	// Output: 0 0
}

func TestEmptyDataFrameShape(t *testing.T) {
	lib, err := tabulardata.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	frame := lib.DataFrame().New()
	if frame == nil {
		t.Fatalf("create data frame: %v", lib.Err())
	}
	defer frame.Close()
	if rows, columns := frame.Shape(); rows != 0 || columns != 0 {
		t.Fatalf("shape = %d rows, %d columns, want 0 rows and 0 columns", rows, columns)
	}
	if err := lib.Err(); err != nil {
		t.Fatal(err)
	}
}
