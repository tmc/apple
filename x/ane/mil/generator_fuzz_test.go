package mil

import (
	"fmt"
	"strings"
	"testing"
)

func FuzzDynamicMatmul(f *testing.F) {
	f.Add(uint8(7), uint8(3), uint8(0))
	f.Add(uint8(15), uint8(31), uint8(8))
	f.Fuzz(func(t *testing.T, a, b, c uint8) {
		in, out, batch := int(a)+1, int(b)+1, int(c)+1
		text := GenDynamicMatmul(in, out, batch)
		// Activations and weights occupy adjacent slices of one input.
		for _, want := range []string{
			fmt.Sprintf("tensor<fp32, [1, %d, 1, %d]> x)", in, batch+out),
			fmt.Sprintf("tensor<fp16, [1, %d, 1, %d]> act =", in, batch),
			fmt.Sprintf("([0, 0, 0, %d])", batch),
			fmt.Sprintf("tensor<fp16, [1, %d, 1, %d]> wt =", in, out),
			fmt.Sprintf("tensor<fp16, [1, 1, %d, %d]> yh = matmul", batch, out),
			fmt.Sprintf("tensor<fp32, [1, %d, 1, %d]> y =", out, batch),
		} {
			if !strings.Contains(text, want) {
				t.Fatalf("missing %q in generated matmul", want)
			}
		}
	})
}
