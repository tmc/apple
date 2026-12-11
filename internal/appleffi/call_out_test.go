//go:build (amd64 || arm64) && (darwin || freebsd || linux || netbsd)

package appleffi_test

import (
	"math"
	"sync"
	"testing"
	"unsafe"

	ffi "github.com/tmc/apple/internal/appleffi"
)

const srcCallOut = `
#include <stdbool.h>
#include <stdint.h>

int64_t out1(uint64_t *out) {
    *out = 0x8000000000000001ULL;
    return 101;
}

int64_t out2(int64_t a1, uint64_t *out) {
    *out = 0x8000000000000000ULL | (uint64_t)a1;
    return 102 + a1;
}

int64_t out3(int64_t a1, int64_t a2, uint64_t *out) {
    *out = 0x8000000000000000ULL | (uint64_t)(a1 + a2*10);
    return 103 + a1 + a2*2;
}

int64_t out4(int64_t a1, int64_t a2, int64_t a3, uint64_t *out) {
    *out = 0x8000000000000000ULL | (uint64_t)(a1 + a2*10 + a3*100);
    return 104 + a1 + a2*2 + a3*3;
}

int64_t out5(int64_t a1, int64_t a2, int64_t a3, int64_t a4, uint64_t *out) {
    *out = 0x8000000000000000ULL | (uint64_t)(a1 + a2*10 + a3*100 + a4*1000);
    return 105 + a1 + a2*2 + a3*3 + a4*4;
}

int64_t out6(int64_t a1, int64_t a2, int64_t a3, int64_t a4, int64_t a5, uint64_t *out) {
    *out = 0x8000000000000000ULL | (uint64_t)(a1 + a2*10 + a3*100 + a4*1000 + a5*10000);
    return 106 + a1 + a2*2 + a3*3 + a4*4 + a5*5;
}

int64_t out7(int64_t a1, int64_t a2, int64_t a3, int64_t a4, int64_t a5, int64_t a6, uint64_t *out) {
    *out = 0x8000000000000000ULL | (uint64_t)(a1 + a2*10 + a3*100 + a4*1000 + a5*10000 + a6*100000);
    return 107 + a1 + a2*2 + a3*3 + a4*4 + a5*5 + a6*6;
}

int64_t out_u64(uint64_t val, uint64_t *out) {
    *out = val;
    return 0;
}

int64_t out_u32(uint32_t val, uint32_t *out) {
    *out = val;
    return 0;
}

int64_t out_i32(int32_t val, int32_t *out) {
    *out = val;
    return 0;
}

int64_t out_bool(int64_t val, bool *out) {
    *out = (val != 0);
    return 0;
}

int64_t out_bool4_sentinel(int32_t *out) {
    *out = 0x100;
    return 0;
}

int64_t out1_maybe(int64_t fail, uint64_t *out) {
    return -1;
}

int64_t out1_cond(uint64_t *out) {
    *out = 0xdeadbeefcafebabeULL;
    return 0;
}

int64_t out2_cond(int64_t fail, uint64_t *out) {
    if (fail) {
        return -2;
    }
    *out = 0xdeadbeefcafebabeULL;
    return 0;
}

int64_t out3_cond(int64_t fail, int64_t a2, uint64_t *out) {
    if (fail) {
        return -3;
    }
    *out = 0xdeadbeefcafebabeULL ^ (uint64_t)a2;
    return 0;
}

int64_t out4_cond(int64_t fail, int64_t a2, int64_t a3, uint64_t *out) {
    if (fail) {
        return -4;
    }
    *out = 0xdeadbeefcafebabeULL ^ (uint64_t)(a2 + a3);
    return 0;
}

int64_t out5_cond(int64_t fail, int64_t a2, int64_t a3, int64_t a4, uint64_t *out) {
    if (fail) {
        return -5;
    }
    *out = 0xdeadbeefcafebabeULL ^ (uint64_t)(a2 + a3 + a4);
    return 0;
}

int64_t out6_cond(int64_t fail, int64_t a2, int64_t a3, int64_t a4, int64_t a5, uint64_t *out) {
    if (fail) {
        return -6;
    }
    *out = 0xdeadbeefcafebabeULL ^ (uint64_t)(a2 + a3 + a4 + a5);
    return 0;
}

int64_t out7_cond(int64_t fail, int64_t a2, int64_t a3, int64_t a4, int64_t a5, int64_t a6, uint64_t *out) {
    if (fail) {
        return -7;
    }
    *out = 0xdeadbeefcafebabeULL ^ (uint64_t)(a2 + a3 + a4 + a5 + a6);
    return 0;
}

int64_t ptr_out2(const int64_t *in, uint64_t *out) {
    *out = (uint64_t)(*in) ^ 0x55aa55aa55aa55aaULL;
    return 1;
}

int64_t ptr_out3(int64_t a1, const int64_t *in, uint64_t *out) {
    *out = (uint64_t)(*in + a1) ^ 0x55aa55aa55aa55aaULL;
    return 1;
}

int64_t ptr_out4(int64_t a1, int64_t a2, const int64_t *in, uint64_t *out) {
    *out = (uint64_t)(*in + a1 + a2) ^ 0x55aa55aa55aa55aaULL;
    return 1;
}

int64_t ptr_out5(int64_t a1, int64_t a2, int64_t a3, const int64_t *in, uint64_t *out) {
    *out = (uint64_t)(*in + a1 + a2 + a3) ^ 0x55aa55aa55aa55aaULL;
    return 1;
}

int64_t ptr_out6(int64_t a1, int64_t a2, int64_t a3, int64_t a4, const int64_t *in, uint64_t *out) {
    *out = (uint64_t)(*in + a1 + a2 + a3 + a4) ^ 0x55aa55aa55aa55aaULL;
    return 1;
}

int64_t ptr_out7(int64_t a1, int64_t a2, int64_t a3, int64_t a4, int64_t a5, const int64_t *in, uint64_t *out) {
    *out = (uint64_t)(*in + a1 + a2 + a3 + a4 + a5) ^ 0x55aa55aa55aa55aaULL;
    return 1;
}
`

func TestCallOut_Arities(t *testing.T) {
	t.Run("CallOut1", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out1")
		r1, out := ffi.CallOut1(fn)
		if int64(r1) != 101 || uint64(out) != 0x8000000000000001 {
			t.Fatalf("CallOut1 = (%d, %#x), want (101, 0x8000000000000001)", int64(r1), uint64(out))
		}
	})
	t.Run("CallOut2", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out2")
		r1, out := ffi.CallOut2(fn, 7)
		if int64(r1) != 109 || uint64(out) != 0x8000000000000007 {
			t.Fatalf("CallOut2 = (%d, %#x), want (109, 0x8000000000000007)", int64(r1), uint64(out))
		}
	})
	t.Run("CallOut3", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out3")
		r1, out := ffi.CallOut3(fn, 1, 2)
		if int64(r1) != 108 || uint64(out) != 0x8000000000000000|21 {
			t.Fatalf("CallOut3 = (%d, %#x), want (108, %#x)", int64(r1), uint64(out), uint64(0x8000000000000000|21))
		}
	})
	t.Run("CallOut4", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out4")
		r1, out := ffi.CallOut4(fn, 1, 2, 3)
		if int64(r1) != 118 || uint64(out) != 0x8000000000000000|321 {
			t.Fatalf("CallOut4 = (%d, %#x), want (118, %#x)", int64(r1), uint64(out), uint64(0x8000000000000000|321))
		}
	})
	t.Run("CallOut5", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out5")
		r1, out := ffi.CallOut5(fn, 1, 2, 3, 4)
		if int64(r1) != 135 || uint64(out) != 0x8000000000000000|4321 {
			t.Fatalf("CallOut5 = (%d, %#x), want (135, %#x)", int64(r1), uint64(out), uint64(0x8000000000000000|4321))
		}
	})
	t.Run("CallOut6", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out6")
		r1, out := ffi.CallOut6(fn, 1, 2, 3, 4, 5)
		if int64(r1) != 161 || uint64(out) != 0x8000000000000000|54321 {
			t.Fatalf("CallOut6 = (%d, %#x), want (161, %#x)", int64(r1), uint64(out), uint64(0x8000000000000000|54321))
		}
	})
	t.Run("CallOut7", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out7")
		r1, out := ffi.CallOut7(fn, 1, 2, 3, 4, 5, 6)
		if int64(r1) != 198 || uint64(out) != 0x8000000000000000|654321 {
			t.Fatalf("CallOut7 = (%d, %#x), want (198, %#x)", int64(r1), uint64(out), uint64(0x8000000000000000|654321))
		}
	})
}

func TestCallOut_ScalarWidths(t *testing.T) {
	t.Run("uint64", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out_u64")
		const want = uint64(0xfeedfacecafebeef)
		_, out := ffi.CallOut2(fn, uintptr(want))
		if uint64(out) != want {
			t.Fatalf("uint64 out = %#x, want %#x", uint64(out), want)
		}
	})
	t.Run("uint32", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out_u32")
		const want = uint32(0x80000001)
		_, out := ffi.CallOut2(fn, uintptr(want))
		if uint32(out) != want || uint64(out) != uint64(want) {
			t.Fatalf("uint32 out = %#x (uint32=%#x), want %#x", uint64(out), uint32(out), want)
		}
	})
	t.Run("int32-negative", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out_i32")
		for _, want := range []int32{-1, -42, math.MinInt32} {
			_, out := ffi.CallOut2(fn, uintptr(int64(want)))
			got32 := int32(out)
			got64 := int64(int32(out))
			if got32 != want || got64 != int64(want) {
				t.Fatalf("int32 out = %#x (int32=%d, int64=%d), want %d", uint64(out), got32, got64, want)
			}
			if uint64(out) != uint64(uint32(want)) {
				t.Fatalf("int32 upper bits not zeroed: out = %#x, want %#x", uint64(out), uint64(uint32(want)))
			}
		}
	})
	t.Run("bool", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out_bool")
		_, outFalse := ffi.CallOut2(fn, 0)
		if outFalse != 0 {
			t.Fatalf("bool false out = %#x, want 0", outFalse)
		}
		_, outTrue := ffi.CallOut2(fn, 1)
		if outTrue == 0 {
			t.Fatalf("bool true out = 0, want != 0")
		}
	})
	t.Run("bool-0x100-sentinel", func(t *testing.T) {
		fn := buildSym(t, srcCallOut, "out_bool4_sentinel")
		_, out := ffi.CallOut1(fn)
		if out == 0 {
			t.Fatalf("bool4 sentinel out = 0, want != 0")
		}
		if out != 0x100 {
			t.Fatalf("bool4 sentinel out = %#x, want 0x100", out)
		}
	})
}

func TestCallOut_UnwrittenOnError(t *testing.T) {
	t.Run("CallOut1", func(t *testing.T) {
		fnWrite := buildSym(t, srcCallOut, "out1_cond")
		fnFail := buildSym(t, srcCallOut, "out1_maybe")
		_, poison := ffi.CallOut1(fnWrite)
		if uint64(poison) != 0xdeadbeefcafebabe {
			t.Fatalf("poison = %#x, want 0xdeadbeefcafebabe", uint64(poison))
		}
		r1, out := ffi.CallOut1(fnFail)
		if int64(r1) != -1 || out != 0 {
			t.Fatalf("CallOut1 error = (%d, %#x), want (-1, 0)", int64(r1), out)
		}
	})

	cases := []struct {
		name string
		sym  string
		call func(fn uintptr, fail uintptr) (uintptr, uintptr)
		want int64
	}{
		{"CallOut2", "out2_cond", func(fn, fail uintptr) (uintptr, uintptr) { return ffi.CallOut2(fn, fail) }, -2},
		{"CallOut3", "out3_cond", func(fn, fail uintptr) (uintptr, uintptr) { return ffi.CallOut3(fn, fail, 2) }, -3},
		{"CallOut4", "out4_cond", func(fn, fail uintptr) (uintptr, uintptr) { return ffi.CallOut4(fn, fail, 2, 3) }, -4},
		{"CallOut5", "out5_cond", func(fn, fail uintptr) (uintptr, uintptr) { return ffi.CallOut5(fn, fail, 2, 3, 4) }, -5},
		{"CallOut6", "out6_cond", func(fn, fail uintptr) (uintptr, uintptr) { return ffi.CallOut6(fn, fail, 2, 3, 4, 5) }, -6},
		{"CallOut7", "out7_cond", func(fn, fail uintptr) (uintptr, uintptr) { return ffi.CallOut7(fn, fail, 2, 3, 4, 5, 6) }, -7},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fn := buildSym(t, srcCallOut, tc.sym)
			r1ok, poison := tc.call(fn, 0)
			if int64(r1ok) != 0 || poison == 0 {
				t.Fatalf("%s success = (%d, %#x), want (0, nonzero)", tc.name, int64(r1ok), poison)
			}
			r1err, out := tc.call(fn, 1)
			if int64(r1err) != tc.want || out != 0 {
				t.Fatalf("%s error = (%d, %#x), want (%d, 0)", tc.name, int64(r1err), out, tc.want)
			}
		})
	}
}

func TestCallOut_UintptrEscapesSurvival(t *testing.T) {
	fn2 := buildSym(t, srcCallOut, "ptr_out2")
	fn3 := buildSym(t, srcCallOut, "ptr_out3")
	fn4 := buildSym(t, srcCallOut, "ptr_out4")
	fn5 := buildSym(t, srcCallOut, "ptr_out5")
	fn6 := buildSym(t, srcCallOut, "ptr_out6")
	fn7 := buildSym(t, srcCallOut, "ptr_out7")

	stop := gcSpin()
	defer stop()

	const mask = uint64(0x55aa55aa55aa55aa)
	const workers = 200
	var wg sync.WaitGroup
	errs := make(chan string, workers*6)

	check := func(name string, gotR1, gotOut uintptr, wantOut uint64) {
		if int64(gotR1) != 1 || uint64(gotOut) != wantOut {
			errs <- name + " mismatch"
		}
	}

	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go func(v int64) {
			defer wg.Done()

			x2 := new(int64)
			*x2 = v
			b2 := uintptr(unsafe.Pointer(x2))
			growStack(32)
			if uintptr(unsafe.Pointer(x2)) != b2 {
				errs <- "CallOut2 pointer moved across growStack(32)"
				return
			}
			r1, out := ffi.CallOut2(fn2, uintptr(unsafe.Pointer(x2)))
			check("CallOut2", r1, out, uint64(v)^mask)

			x3 := new(int64)
			*x3 = v
			b3 := uintptr(unsafe.Pointer(x3))
			growStack(32)
			if uintptr(unsafe.Pointer(x3)) != b3 {
				errs <- "CallOut3 pointer moved across growStack(32)"
				return
			}
			r1, out = ffi.CallOut3(fn3, 1, uintptr(unsafe.Pointer(x3)))
			check("CallOut3", r1, out, uint64(v+1)^mask)

			x4 := new(int64)
			*x4 = v
			b4 := uintptr(unsafe.Pointer(x4))
			growStack(32)
			if uintptr(unsafe.Pointer(x4)) != b4 {
				errs <- "CallOut4 pointer moved across growStack(32)"
				return
			}
			r1, out = ffi.CallOut4(fn4, 1, 2, uintptr(unsafe.Pointer(x4)))
			check("CallOut4", r1, out, uint64(v+3)^mask)

			x5 := new(int64)
			*x5 = v
			b5 := uintptr(unsafe.Pointer(x5))
			growStack(32)
			if uintptr(unsafe.Pointer(x5)) != b5 {
				errs <- "CallOut5 pointer moved across growStack(32)"
				return
			}
			r1, out = ffi.CallOut5(fn5, 1, 2, 3, uintptr(unsafe.Pointer(x5)))
			check("CallOut5", r1, out, uint64(v+6)^mask)

			x6 := new(int64)
			*x6 = v
			b6 := uintptr(unsafe.Pointer(x6))
			growStack(32)
			if uintptr(unsafe.Pointer(x6)) != b6 {
				errs <- "CallOut6 pointer moved across growStack(32)"
				return
			}
			r1, out = ffi.CallOut6(fn6, 1, 2, 3, 4, uintptr(unsafe.Pointer(x6)))
			check("CallOut6", r1, out, uint64(v+10)^mask)

			x7 := new(int64)
			*x7 = v
			b7 := uintptr(unsafe.Pointer(x7))
			growStack(32)
			if uintptr(unsafe.Pointer(x7)) != b7 {
				errs <- "CallOut7 pointer moved across growStack(32)"
				return
			}
			r1, out = ffi.CallOut7(fn7, 1, 2, 3, 4, 5, uintptr(unsafe.Pointer(x7)))
			check("CallOut7", r1, out, uint64(v+15)^mask)
		}(int64(i))
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}

func TestCallOut_AllocBudget(t *testing.T) {
	fn1 := buildSym(t, srcCallOut, "out1")
	fn2 := buildSym(t, srcCallOut, "out2")
	fn3 := buildSym(t, srcCallOut, "out3")
	fn4 := buildSym(t, srcCallOut, "out4")
	fn5 := buildSym(t, srcCallOut, "out5")
	fn6 := buildSym(t, srcCallOut, "out6")
	fn7 := buildSym(t, srcCallOut, "out7")

	cases := []struct {
		name string
		call func()
	}{
		{"CallOut1", func() { ffi.CallOut1(fn1) }},
		{"CallOut2", func() { ffi.CallOut2(fn2, 1) }},
		{"CallOut3", func() { ffi.CallOut3(fn3, 1, 2) }},
		{"CallOut4", func() { ffi.CallOut4(fn4, 1, 2, 3) }},
		{"CallOut5", func() { ffi.CallOut5(fn5, 1, 2, 3, 4) }},
		{"CallOut6", func() { ffi.CallOut6(fn6, 1, 2, 3, 4, 5) }},
		{"CallOut7", func() { ffi.CallOut7(fn7, 1, 2, 3, 4, 5, 6) }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if allocs := testing.AllocsPerRun(1000, tc.call); allocs != 0 {
				t.Fatalf("%s = %v allocs/op, want 0", tc.name, allocs)
			}
		})
	}
}

func TestCallOut_Validation(t *testing.T) {
	cases := []struct {
		name string
		fn   func()
	}{
		{"CallOut1 zero fn", func() { ffi.CallOut1(0) }},
		{"CallOut2 zero fn", func() { ffi.CallOut2(0, 1) }},
		{"CallOut3 zero fn", func() { ffi.CallOut3(0, 1, 2) }},
		{"CallOut4 zero fn", func() { ffi.CallOut4(0, 1, 2, 3) }},
		{"CallOut5 zero fn", func() { ffi.CallOut5(0, 1, 2, 3, 4) }},
		{"CallOut6 zero fn", func() { ffi.CallOut6(0, 1, 2, 3, 4, 5) }},
		{"CallOut7 zero fn", func() { ffi.CallOut7(0, 1, 2, 3, 4, 5, 6) }},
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
