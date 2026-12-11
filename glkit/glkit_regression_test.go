//go:build darwin

package glkit_test

import (
	"math"
	"testing"

	"github.com/tmc/apple/glkit"
)

func TestGLKQuaternionSlerpAndAxis(t *testing.T) {
	want := float32(math.Sqrt(0.5))
	cases := []struct {
		name string
		a, b struct{ Q [4]float32 }
		t    float32
		want [4]float32
	}{
		{
			name: "y-axis-half",
			a:    struct{ Q [4]float32 }{Q: [4]float32{0, 0, 0, 1}},
			b:    struct{ Q [4]float32 }{Q: [4]float32{0, 1, 0, 0}},
			t:    0.5,
			want: [4]float32{0, want, 0, want},
		},
		{
			name: "xy-orthogonal-half",
			a:    struct{ Q [4]float32 }{Q: [4]float32{1, 0, 0, 0}},
			b:    struct{ Q [4]float32 }{Q: [4]float32{0, 1, 0, 0}},
			t:    0.5,
			want: [4]float32{want, want, 0, 0},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := glkit.TryGLKQuaternionSlerp(tc.a, tc.b, tc.t)
			if err != nil {
				t.Fatalf("TryGLKQuaternionSlerp: %v", err)
			}
			for i := range tc.want {
				if math.Abs(float64(got.Q[i]-tc.want[i])) > 1e-4 {
					t.Fatalf("GLKQuaternionSlerp = %v, want %v", got.Q, tc.want)
				}
			}
		})
	}

	rotY := struct{ Q [4]float32 }{Q: [4]float32{0, want, 0, want}}
	axis := glkit.GLKQuaternionAxis(rotY)
	wantAxis := [3]float32{0, 1, 0}
	for i := range wantAxis {
		if math.Abs(float64(axis.V[i]-wantAxis[i])) > 1e-4 {
			t.Fatalf("GLKQuaternionAxis = %v, want %v", axis.V, wantAxis)
		}
	}
}
