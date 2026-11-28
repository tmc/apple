//go:build darwin && arm64

package spatial_test

import (
	"testing"

	"github.com/tmc/apple/swift/spatial"
)

func TestDimension3DSetRoundTrip(t *testing.T) {
	x := spatial.Dimension3DSetX()
	if x == nil {
		t.Fatal("Dimension3DSetX returned nil")
	}
	defer x.Close()
	if got := x.RawValue(); got != 1 {
		t.Fatalf("x.RawValue() = %d, want 1", got)
	}

	const mask = 5 // Swift Spatial Dimension3DSet.x and .z.
	set := spatial.NewDimension3DSetRawValue(mask)
	if set == nil {
		t.Fatal("NewDimension3DSetRawValue returned nil")
	}
	defer set.Close()
	if got := set.RawValue(); got != mask {
		t.Fatalf("set.RawValue() = %d, want %d", got, mask)
	}
}
