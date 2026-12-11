//go:build (amd64 || arm64) && (darwin || freebsd || linux || netbsd)

package appleffi_test

import (
	"math"
	"runtime"
	"sync"
	"testing"
	"unsafe"

	ffi "github.com/tmc/apple/internal/appleffi"
)

const srcHFATypes = `
#include <stdint.h>

typedef struct { double a, b; } d2_t;
typedef struct { double a, b, c; } d3_t;
typedef struct { double a, b, c, d; } d4_t;
typedef struct { float a, b, c; } f3_t;
typedef struct { float a, b, c, d; } f4_t;

d2_t hfa_d2(double x, double y) {
    return (d2_t){ x * 1.5, y - 3.25 };
}

d3_t hfa_d3(double x, double y, double z) {
    return (d3_t){ x + 1.0, y * 2.0, z - 0.5 };
}

d4_t hfa_d4(double a, double b, double c, double d) {
    return (d4_t){ a + 0.25, b + 0.5, c + 0.75, d + 1.25 };
}

f3_t hfa_f3(float a, float b, float c) {
    return (f3_t){ a + 0.5f, b * 3.0f, c - 1.25f };
}

f4_t hfa_f4(float a, float b, float c, float d) {
    return (f4_t){ a + 1.5f, b * 2.0f, c - 0.25f, d * 4.0f };
}

d2_t hfa_mixed_d2(int64_t a, float b, int64_t c, double d) {
    return (d2_t){ (double)a + (double)b, (double)c * d };
}

d4_t hfa_mixed_d4(int64_t a, float b, int64_t c, double d, float e, int64_t f) {
    return (d4_t){ (double)a + (double)b, (double)c * d, (double)e, (double)f - 0.5 };
}

d2_t hfa_stack_d2(int64_t a1, int64_t a2, int64_t a3, int64_t a4,
                  int64_t a5, int64_t a6, int64_t a7, int64_t a8,
                  int32_t s1, int16_t s2, uint8_t s3, int32_t s4,
                  double f1, float f2) {
    int64_t isum = a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8;
    int64_t ssum = (int64_t)s1 + (int64_t)s2 + (int64_t)s3 + (int64_t)s4;
    return (d2_t){ (double)isum + f1, (double)ssum + (double)f2 };
}

d2_t hfa_ptr_d2(double *in, int64_t *out, double scale) {
    *out = (int64_t)(*in * scale);
    return (d2_t){ *in + 1.0, *in * scale };
}

d2_t hfa_d2_4args(double a, double b, double c, double d) {
    return (d2_t){ a + c, b + d };
}
`

func TestCallFloat4_Arm64HFA_Doubles(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-only: >16-byte HFA uses sret on amd64")
	}
	t.Run("3-double", func(t *testing.T) {
		fn := buildSym(t, srcHFATypes, "hfa_d3")
		var args [ffi.MaxArgs]uintptr
		args[0] = uintptr(math.Float64bits(2.5))
		args[1] = uintptr(math.Float64bits(-4.0))
		args[2] = uintptr(math.Float64bits(7.25))
		f1, f2, f3, _ := ffi.CallFloat4(fn, 3, &args, 0b111)
		got1 := math.Float64frombits(uint64(f1))
		got2 := math.Float64frombits(uint64(f2))
		got3 := math.Float64frombits(uint64(f3))
		if got1 != 3.5 || got2 != -8.0 || got3 != 6.75 {
			t.Fatalf("CallFloat4 hfa_d3 = (%v, %v, %v), want (3.5, -8, 6.75)", got1, got2, got3)
		}
	})
	t.Run("4-double", func(t *testing.T) {
		fn := buildSym(t, srcHFATypes, "hfa_d4")
		var args [ffi.MaxArgs]uintptr
		args[0] = uintptr(math.Float64bits(1.0))
		args[1] = uintptr(math.Float64bits(2.0))
		args[2] = uintptr(math.Float64bits(3.0))
		args[3] = uintptr(math.Float64bits(-4.0))
		f1, f2, f3, f4 := ffi.CallFloat4(fn, 4, &args, 0b1111)
		got1 := math.Float64frombits(uint64(f1))
		got2 := math.Float64frombits(uint64(f2))
		got3 := math.Float64frombits(uint64(f3))
		got4 := math.Float64frombits(uint64(f4))
		if got1 != 1.25 || got2 != 2.5 || got3 != 3.75 || got4 != -2.75 {
			t.Fatalf("CallFloat4 hfa_d4 = (%v, %v, %v, %v), want (1.25, 2.5, 3.75, -2.75)", got1, got2, got3, got4)
		}
	})
}

func TestCallFloat4_Arm64HFA_Floats(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-only: arm64 returns 4x float32 in S0..S3")
	}
	t.Run("3-float", func(t *testing.T) {
		fn := buildSym(t, srcHFATypes, "hfa_f3")
		var args [ffi.MaxArgs]uintptr
		args[0] = uintptr(math.Float32bits(1.0))
		args[1] = uintptr(math.Float32bits(2.5))
		args[2] = uintptr(math.Float32bits(4.0))
		f1, f2, f3, _ := ffi.CallFloat4(fn, 3, &args, 0b111)
		got1 := math.Float32frombits(uint32(f1))
		got2 := math.Float32frombits(uint32(f2))
		got3 := math.Float32frombits(uint32(f3))
		if got1 != 1.5 || got2 != 7.5 || got3 != 2.75 {
			t.Fatalf("CallFloat4 hfa_f3 = (%v, %v, %v), want (1.5, 7.5, 2.75)", got1, got2, got3)
		}
	})
	t.Run("4-float", func(t *testing.T) {
		fn := buildSym(t, srcHFATypes, "hfa_f4")
		var args [ffi.MaxArgs]uintptr
		args[0] = uintptr(math.Float32bits(2.0))
		args[1] = uintptr(math.Float32bits(-3.0))
		args[2] = uintptr(math.Float32bits(1.5))
		args[3] = uintptr(math.Float32bits(0.5))
		f1, f2, f3, f4 := ffi.CallFloat4(fn, 4, &args, 0b1111)
		got1 := math.Float32frombits(uint32(f1))
		got2 := math.Float32frombits(uint32(f2))
		got3 := math.Float32frombits(uint32(f3))
		got4 := math.Float32frombits(uint32(f4))
		if got1 != 3.5 || got2 != -6.0 || got3 != 1.25 || got4 != 2.0 {
			t.Fatalf("CallFloat4 hfa_f4 = (%v, %v, %v, %v), want (3.5, -6, 1.25, 2)", got1, got2, got3, got4)
		}
	})
}

func TestCallFloat4_Double2(t *testing.T) {
	fn := buildSym(t, srcHFATypes, "hfa_d2")
	var args [ffi.MaxArgs]uintptr
	args[0] = uintptr(math.Float64bits(6.0))
	args[1] = uintptr(math.Float64bits(10.5))
	f1, f2, f3, f4 := ffi.CallFloat4(fn, 2, &args, 0b11)
	got1 := math.Float64frombits(uint64(f1))
	got2 := math.Float64frombits(uint64(f2))
	if got1 != 9.0 || got2 != 7.25 {
		t.Fatalf("CallFloat4 hfa_d2 = (%v, %v), want (9, 7.25)", got1, got2)
	}
	if runtime.GOARCH == "amd64" && (f3 != 0 || f4 != 0) {
		t.Fatalf("CallFloat4 on amd64 returned f3=%#x f4=%#x, want 0, 0", f3, f4)
	}
}

func TestCallFloat4_Amd64PackedFloat4(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("amd64-only: SysV amd64 packs 4x float32 into XMM0..XMM1")
	}
	fn := buildSym(t, srcHFATypes, "hfa_f4")
	var args [ffi.MaxArgs]uintptr
	args[0] = uintptr(math.Float32bits(2.0))
	args[1] = uintptr(math.Float32bits(-3.0))
	args[2] = uintptr(math.Float32bits(1.5))
	args[3] = uintptr(math.Float32bits(0.5))
	f1, f2, f3, f4 := ffi.CallFloat4(fn, 4, &args, 0b1111)
	gotA := math.Float32frombits(uint32(uint64(f1)))
	gotB := math.Float32frombits(uint32(uint64(f1) >> 32))
	gotC := math.Float32frombits(uint32(uint64(f2)))
	gotD := math.Float32frombits(uint32(uint64(f2) >> 32))
	if gotA != 3.5 || gotB != -6.0 || gotC != 1.25 || gotD != 2.0 {
		t.Fatalf("CallFloat4 packed float4 = (%v, %v, %v, %v), want (3.5, -6, 1.25, 2)", gotA, gotB, gotC, gotD)
	}
	if f3 != 0 || f4 != 0 {
		t.Fatalf("CallFloat4 packed float4 on amd64 returned f3=%#x f4=%#x, want 0, 0", f3, f4)
	}
}

func TestCallFloat4_Amd64ZeroesUnusedF3F4(t *testing.T) {
	if runtime.GOARCH != "amd64" {
		t.Skip("amd64-only: SysV amd64 only returns XMM0..XMM1 and must zero f3..f4")
	}
	fn := buildSym(t, srcHFATypes, "hfa_d2_4args")
	var args [ffi.MaxArgs]uintptr
	args[0] = uintptr(math.Float64bits(1.0))
	args[1] = uintptr(math.Float64bits(2.0))
	args[2] = uintptr(math.Float64bits(3.0))
	args[3] = uintptr(math.Float64bits(4.0))

	f1, f2, f3, f4 := ffi.CallFloat4(fn, 4, &args, 0b1111)
	if math.Float64frombits(uint64(f1)) != 4.0 || math.Float64frombits(uint64(f2)) != 6.0 {
		t.Fatalf("CallFloat4 hfa_d2_4args = (%v, %v), want (4, 6)", math.Float64frombits(uint64(f1)), math.Float64frombits(uint64(f2)))
	}
	if f3 != 0 || f4 != 0 {
		t.Fatalf("CallFloat4 on amd64 leaked input floats into f3=%#x f4=%#x, want 0, 0", f3, f4)
	}

	f1, f2, f3, f4 = ffi.CallFloat4Widths(fn, 4, &args, 0b1111, 0)
	if math.Float64frombits(uint64(f1)) != 4.0 || math.Float64frombits(uint64(f2)) != 6.0 {
		t.Fatalf("CallFloat4Widths hfa_d2_4args = (%v, %v), want (4, 6)", math.Float64frombits(uint64(f1)), math.Float64frombits(uint64(f2)))
	}
	if f3 != 0 || f4 != 0 {
		t.Fatalf("CallFloat4Widths on amd64 leaked input floats into f3=%#x f4=%#x, want 0, 0", f3, f4)
	}
}

func TestCallFloat4_MixedIntFloat(t *testing.T) {
	t.Run("portable-d2", func(t *testing.T) {
		fn := buildSym(t, srcHFATypes, "hfa_mixed_d2")
		var args [ffi.MaxArgs]uintptr
		args[0] = 10
		args[1] = uintptr(math.Float32bits(2.5))
		args[2] = 3
		args[3] = uintptr(math.Float64bits(4.5))
		f1, f2, f3, f4 := ffi.CallFloat4(fn, 4, &args, 1<<1|1<<3)
		got1 := math.Float64frombits(uint64(f1))
		got2 := math.Float64frombits(uint64(f2))
		if got1 != 12.5 || got2 != 13.5 {
			t.Fatalf("CallFloat4 mixed_d2 = (%v, %v), want (12.5, 13.5)", got1, got2)
		}
		if runtime.GOARCH == "amd64" && (f3 != 0 || f4 != 0) {
			t.Fatalf("CallFloat4 on amd64 returned f3=%#x f4=%#x, want 0, 0", f3, f4)
		}
	})
	t.Run("arm64-d4", func(t *testing.T) {
		if runtime.GOARCH != "arm64" {
			t.Skip("arm64-only: >16-byte HFA uses sret on amd64")
		}
		fn := buildSym(t, srcHFATypes, "hfa_mixed_d4")
		var args [ffi.MaxArgs]uintptr
		args[0] = 10
		args[1] = uintptr(math.Float32bits(1.5))
		args[2] = 4
		args[3] = uintptr(math.Float64bits(2.25))
		args[4] = uintptr(math.Float32bits(-3.5))
		args[5] = 8
		f1, f2, f3, f4 := ffi.CallFloat4(fn, 6, &args, 1<<1|1<<3|1<<4)
		got1 := math.Float64frombits(uint64(f1))
		got2 := math.Float64frombits(uint64(f2))
		got3 := math.Float64frombits(uint64(f3))
		got4 := math.Float64frombits(uint64(f4))
		if got1 != 11.5 || got2 != 9.0 || got3 != -3.5 || got4 != 7.5 {
			t.Fatalf("CallFloat4 mixed_d4 = (%v, %v, %v, %v), want (11.5, 9, -3.5, 7.5)", got1, got2, got3, got4)
		}
	})
}

func TestCallFloat4Widths_StackArgs(t *testing.T) {
	fn := buildSym(t, srcHFATypes, "hfa_stack_d2")
	w := func(i int, code uint64) uint64 { return code << (2 * i) }
	neg := func(v int64) uintptr { return uintptr(v) }

	var args [ffi.MaxArgs]uintptr
	for i := 0; i < 8; i++ {
		args[i] = uintptr(i + 1) // sum = 36
	}
	args[8] = neg(-2)     // int32_t s1
	args[9] = neg(-3)     // int16_t s2
	args[10] = 200        // uint8_t s3
	args[11] = 0x7fffffff // int32_t s4
	args[12] = uintptr(math.Float64bits(1.25))
	args[13] = uintptr(math.Float32bits(0.5))

	floatMask := uint32(1<<12 | 1<<13)
	widths := w(8, ffi.Width4) | w(9, ffi.Width2) | w(10, ffi.Width1) | w(11, ffi.Width4) | w(13, ffi.Width4)

	f1, f2, f3, f4 := ffi.CallFloat4Widths(fn, 14, &args, floatMask, widths)
	got1 := math.Float64frombits(uint64(f1))
	got2 := math.Float64frombits(uint64(f2))
	want1 := 36.0 + 1.25
	want2 := float64(-2-3+200+0x7fffffff) + 0.5
	if got1 != want1 || got2 != want2 {
		t.Fatalf("CallFloat4Widths stack_d2 = (%v, %v), want (%v, %v)", got1, got2, want1, want2)
	}
	if runtime.GOARCH == "amd64" && (f3 != 0 || f4 != 0) {
		t.Fatalf("CallFloat4Widths on amd64 returned f3=%#x f4=%#x, want 0, 0", f3, f4)
	}
}

func callHFAPtrPinned(fn uintptr, in *float64, out *int64, scale float64) (float64, float64) {
	var p runtime.Pinner
	p.Pin(in)
	p.Pin(out)
	defer p.Unpin()
	var args [ffi.MaxArgs]uintptr
	args[0] = uintptr(unsafe.Pointer(in))
	args[1] = uintptr(unsafe.Pointer(out))
	args[2] = uintptr(math.Float64bits(scale))
	f1, f2, _, _ := ffi.CallFloat4(fn, 3, &args, 1<<2)
	return math.Float64frombits(uint64(f1)), math.Float64frombits(uint64(f2))
}

func TestCallFloat4_PinnedUnderStress(t *testing.T) {
	fn := buildSym(t, srcHFATypes, "hfa_ptr_d2")
	stop := gcSpin()
	defer stop()

	const workers = 200
	var wg sync.WaitGroup
	errs := make(chan string, workers)
	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go func(v int64) {
			defer wg.Done()
			in := new(float64)
			*in = float64(v)
			out := new(int64)
			beforeIn := uintptr(unsafe.Pointer(in))
			beforeOut := uintptr(unsafe.Pointer(out))
			growStack(64)
			if uintptr(unsafe.Pointer(in)) != beforeIn || uintptr(unsafe.Pointer(out)) != beforeOut {
				errs <- "pinned pointer moved across stack growth"
				return
			}
			r1, r2 := callHFAPtrPinned(fn, in, out, 3.0)
			if *out != v*3 || r1 != float64(v)+1.0 || r2 != float64(v)*3.0 {
				errs <- "pinned CallFloat4 returned mismatched result"
			}
		}(int64(i))
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}

func TestCallFloat4_AllocBudget(t *testing.T) {
	t.Run("CallFloat4", func(t *testing.T) {
		fn := buildSym(t, srcHFATypes, "hfa_d2")
		var args [ffi.MaxArgs]uintptr
		args[0] = uintptr(math.Float64bits(1.5))
		args[1] = uintptr(math.Float64bits(2.5))
		if allocs := testing.AllocsPerRun(1000, func() {
			ffi.CallFloat4(fn, 2, &args, 0b11)
		}); allocs != 0 {
			t.Fatalf("CallFloat4 = %v allocs/op, want 0", allocs)
		}
	})
	t.Run("CallFloat4Widths", func(t *testing.T) {
		fn := buildSym(t, srcHFATypes, "hfa_stack_d2")
		var args [ffi.MaxArgs]uintptr
		for i := 0; i < 12; i++ {
			args[i] = uintptr(i + 1)
		}
		args[12] = uintptr(math.Float64bits(1.25))
		args[13] = uintptr(math.Float32bits(0.5))
		widths := uint64(ffi.Width4)<<16 | uint64(ffi.Width2)<<18 | uint64(ffi.Width1)<<20 | uint64(ffi.Width4)<<22 | uint64(ffi.Width4)<<26
		if allocs := testing.AllocsPerRun(1000, func() {
			ffi.CallFloat4Widths(fn, 14, &args, 1<<12|1<<13, widths)
		}); allocs != 0 {
			t.Fatalf("CallFloat4Widths = %v allocs/op, want 0", allocs)
		}
	})
}

func TestCallFloat4_Validation(t *testing.T) {
	var args [ffi.MaxArgs]uintptr
	cases := []struct {
		name string
		fn   func()
	}{
		{"CallFloat4 zero fn", func() { ffi.CallFloat4(0, 1, &args, 0) }},
		{"CallFloat4 nil args", func() { ffi.CallFloat4(1, 1, nil, 0) }},
		{"CallFloat4 negative n", func() { ffi.CallFloat4(1, -1, &args, 0) }},
		{"CallFloat4 n too large", func() { ffi.CallFloat4(1, ffi.MaxArgs+1, &args, 0) }},
		{"CallFloat4 floatMask beyond n", func() { ffi.CallFloat4(1, 2, &args, 1<<4) }},
		{"CallFloat4 more than 8 floats", func() { ffi.CallFloat4(1, 9, &args, 0x1FF) }},
		{"CallFloat4Widths zero fn", func() { ffi.CallFloat4Widths(0, 1, &args, 0, 0) }},
		{"CallFloat4Widths nil args", func() { ffi.CallFloat4Widths(1, 1, nil, 0, 0) }},
		{"CallFloat4Widths negative n", func() { ffi.CallFloat4Widths(1, -1, &args, 0, 0) }},
		{"CallFloat4Widths n too large", func() { ffi.CallFloat4Widths(1, ffi.MaxArgs+1, &args, 0, 0) }},
		{"CallFloat4Widths floatMask beyond n", func() { ffi.CallFloat4Widths(1, 2, &args, 1<<3, 0) }},
		{"CallFloat4Widths widths beyond n", func() { ffi.CallFloat4Widths(1, 2, &args, 0, ffi.Width1<<6) }},
		{"CallFloat4Widths more than 8 floats", func() { ffi.CallFloat4Widths(1, 9, &args, 0x1FF, 0) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("%s did not panic", tc.name)
				}
			}()
			tc.fn()
		})
	}
}
