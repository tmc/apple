//go:build darwin

package espresso

import (
	"math"
	"path/filepath"
	"testing"

	"github.com/tmc/apple/x/ane"
)

const minimalReluMIL = `program(1.3)
[buildInfo = dict<string, string>({{"coremlc-component-MIL", "3510.2.1"}, {"coremlc-version", "3505.4.1"}, {"coremltools-component-milinternal", ""}, {"coremltools-version", "9.0"}})]
{
    func main<ios18>(tensor<fp32, [1, 1, 1, 4]> x) {
        string to16 = const()[name = string("to16"), val = string("fp16")];
        tensor<fp16, [1, 1, 1, 4]> x16 = cast(dtype = to16, x = x)[name = string("cin")];
        tensor<fp16, [1, 1, 1, 4]> y16 = relu(x = x16)[name = string("relu0")];
        string to32 = const()[name = string("to32"), val = string("fp32")];
        tensor<fp32, [1, 1, 1, 4]> y = cast(dtype = to32, x = y16)[name = string("cout")];
    } -> (y);
}
`

func hasANE() bool {
	info, err := ane.Probe()
	return err == nil && info.HasANE
}

func TestBackendParityCPU_GPU_ANE(t *testing.T) {
	netPath := writeMinimalReluNet(t)
	input := []float32{-2.5, -0.25, 0.0, 3.75}
	want := []float32{0.0, 0.0, 0.0, 3.75}

	results := make(map[string][]float32, 4)
	for _, tc := range []struct {
		name     string
		platform Platform
		storage  StorageType
	}{
		{"CPU", PlatformCPU, StorageFP32},
		{"GPU", PlatformGPU, StorageFP32},
		{"ANE", PlatformANE, StorageFP16},
	} {
		t.Run("Espresso_"+tc.name, func(t *testing.T) {
			if tc.platform == PlatformANE && !hasANE() {
				t.Skip("no ANE hardware available")
			}
			plan, err := OpenPlan(WithPlatform(tc.platform))
			if err != nil {
				t.Fatalf("OpenPlan(%s): %v", tc.name, err)
			}
			defer plan.Close()

			net, err := plan.AddNetwork(netPath, tc.storage)
			if err != nil {
				t.Fatalf("AddNetwork(%s): %v", tc.name, err)
			}
			if err := plan.Build(); err != nil {
				t.Fatalf("Build(%s): %v", tc.name, err)
			}

			inBuf, err := net.BindBuffer("x")
			if err != nil {
				t.Fatalf("BindBuffer(x): %v", err)
			}
			outBuf, err := net.BindBuffer("y")
			if err != nil {
				t.Fatalf("BindBuffer(y): %v", err)
			}
			copy(inBuf.Float32(), input)

			if err := plan.ExecuteSync(); err != nil {
				t.Fatalf("ExecuteSync(%s): %v", tc.name, err)
			}

			got := append([]float32(nil), outBuf.Float32()[:len(want)]...)
			for i, w := range want {
				if math.Abs(float64(got[i]-w)) > 1e-2 {
					t.Errorf("%s out[%d] = %v, want %v (got=%v)", tc.name, i, got[i], w, got)
				}
			}
			results[tc.name] = got
		})
	}

	if hasANE() {
		t.Run("DirectANE_MIL", func(t *testing.T) {
			c, err := ane.Open()
			if err != nil {
				t.Fatalf("ane.Open: %v", err)
			}
			defer c.Close()

			m, err := c.Compile(ane.CompileOptions{
				ModelType: ane.ModelTypeMIL,
				MILText:   []byte(minimalReluMIL),
			})
			if err != nil {
				t.Fatalf("ane.Compile: %v", err)
			}
			defer m.Close()

			if err := m.WriteInputF32(0, input); err != nil {
				t.Fatalf("WriteInputF32: %v", err)
			}
			if err := m.Eval(); err != nil {
				t.Fatalf("Eval: %v", err)
			}
			got := make([]float32, len(want))
			if err := m.ReadOutputF32(0, got); err != nil {
				t.Fatalf("ReadOutputF32: %v", err)
			}
			for i, w := range want {
				if math.Abs(float64(got[i]-w)) > 1e-2 {
					t.Errorf("DirectANE out[%d] = %v, want %v (got=%v)", i, got[i], w, got)
				}
			}
			results["DirectANE"] = got
		})
	}

	// Cross-backend pairwise parity check against CPU reference.
	cpu := results["CPU"]
	if len(cpu) == 0 {
		t.Fatal("missing CPU reference result")
	}
	if _, ok := results["GPU"]; !ok {
		t.Error("missing GPU result")
	}
	if hasANE() {
		if _, ok := results["ANE"]; !ok {
			t.Error("missing Espresso ANE result")
		}
		if _, ok := results["DirectANE"]; !ok {
			t.Error("missing DirectANE result")
		}
	}
	for name, got := range results {
		if name == "CPU" {
			continue
		}
		for i := range cpu {
			if diff := math.Abs(float64(got[i] - cpu[i])); diff > 1e-2 {
				t.Errorf("parity mismatch %s vs CPU at [%d]: %v vs %v (diff=%v)", name, i, got[i], cpu[i], diff)
			}
		}
	}
}

func TestCompileAndLoadPackage(t *testing.T) {
	if !hasANE() {
		t.Skip("no ANE hardware available")
	}

	// Nil receiver must be safe to close.
	var nilPkg *CompiledPackage
	if err := nilPkg.Close(); err != nil {
		t.Fatalf("(*CompiledPackage)(nil).Close() = %v, want nil", err)
	}

	// Nonexistent package path must fail cleanly.
	if pkg, err := CompileAndLoadPackage(filepath.Join(t.TempDir(), "missing.mlmodelc"), ane.CompileOptions{}); err == nil {
		_ = pkg.Close()
		t.Fatal("CompileAndLoadPackage on nonexistent path succeeded, want error")
	}

	// _ANEEspressoIRTranslator loads a package directory containing model.espresso.net.
	pkgDir := filepath.Dir(writeMinimalReluNet(t))
	pkg, err := CompileAndLoadPackage(pkgDir, ane.CompileOptions{})
	if err != nil {
		t.Fatalf("CompileAndLoadPackage: %v", err)
	}
	defer pkg.Close()

	input := []float32{-2.5, -0.25, 0.0, 3.75}
	want := []float32{0.0, 0.0, 0.0, 3.75}
	if err := pkg.Model.WriteInputFP16(0, input); err != nil {
		t.Fatalf("WriteInputFP16: %v", err)
	}
	if err := pkg.Model.Eval(); err != nil {
		t.Fatalf("Eval: %v", err)
	}
	got := make([]float32, len(want))
	if err := pkg.Model.ReadOutputFP16(0, got); err != nil {
		t.Fatalf("ReadOutputFP16: %v", err)
	}
	for i, w := range want {
		if math.Abs(float64(got[i]-w)) > 1e-2 {
			t.Errorf("package out[%d] = %v, want %v (got=%v)", i, got[i], w, got)
		}
	}

	// Idempotent close.
	if err := pkg.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}
	if err := pkg.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
}
