//go:build darwin

package ane

import (
	"fmt"
	"strings"
	"testing"

	"github.com/tmc/apple/x/ane/mil"
)

func FuzzPreflightMIL(f *testing.F) {
	f.Add(uint8(1), uint8(3), uint8(15))
	f.Add(uint8(15), uint8(15), uint8(63))
	f.Fuzz(func(t *testing.T, a, b, c uint8) {
		in, out, n := 1+int(a%32), 1+int(b%32), 1+int(c)
		text := mil.GenConv(in, out, n)
		for _, shape := range []string{
			fmt.Sprintf("[1, %d, 1, %d]> x)", in, n),
			fmt.Sprintf("[%d, %d, 1, 1]> W", out, in),
			fmt.Sprintf("[1, %d, 1, %d]> y =", out, n),
		} {
			if !strings.Contains(text, shape) {
				t.Fatalf("missing %q in generated convolution", shape)
			}
		}
		blob, err := mil.BuildWeightBlob(make([]float32, in*out), out, in)
		if err != nil {
			t.Fatal(err)
		}
		opts := CompileOptions{ModelType: ModelTypeMIL, MILText: []byte(text), WeightBlob: blob}
		if err := PreflightMIL(opts); err != nil {
			t.Fatal(err)
		}
		opts.WeightFiles = []WeightFile{{Path: "@model_path/weights/weight.bin", Blob: blob}}
		opts.WeightBlob = nil
		if err := PreflightMIL(opts); err != nil {
			t.Fatal(err)
		}
	})
}
