//go:build (amd64 || arm64) && (darwin || freebsd || linux || netbsd)

package appleffi_test

import (
	"bytes"
	"runtime"
	"sync"
	"testing"
	"unsafe"

	ffi "github.com/tmc/apple/internal/appleffi"
)

const srcSIMD = `
#include <stdint.h>

typedef uint8_t u8x16 __attribute__((ext_vector_type(16)));

int64_t simd_status0(u8x16 v) {
    int64_t sum = 0;
    for (int i = 0; i < 16; i++) {
        sum += (int64_t)v[i] * (i + 1);
    }
    return sum;
}

u8x16 simd_xor0(u8x16 v) {
    u8x16 out;
    for (int i = 0; i < 16; i++) {
        out[i] = v[i] ^ (uint8_t)(0xA5 + i);
    }
    return out;
}

int64_t simd_status6(int64_t a1, int64_t a2, int64_t a3, int64_t a4, int64_t a5, uint8_t *out, u8x16 v) {
    for (int i = 0; i < 16; i++) {
        out[i] = v[i];
    }
    return a1 + a2*10 + a3*100 + a4*1000 + a5*10000;
}

u8x16 simd_xform6(int64_t a1, int64_t a2, int64_t a3, int64_t a4, int64_t a5, int64_t a6, u8x16 v) {
    uint8_t mix = (uint8_t)(a1 + a2*2 + a3*3 + a4*4 + a5*5 + a6*6);
    u8x16 out;
    for (int i = 0; i < 16; i++) {
        out[i] = v[i] ^ (uint8_t)(mix + i);
    }
    return out;
}

int64_t simd_status8(int64_t a1, int64_t a2, int64_t a3, int64_t a4,
                     int64_t a5, int64_t a6, int64_t a7, uint8_t *out, u8x16 v) {
    for (int i = 0; i < 16; i++) {
        out[i] = v[i];
    }
    return a1 + a2*2 + a3*3 + a4*4 + a5*5 + a6*6 + a7*7;
}

u8x16 simd_xform8(int64_t a1, int64_t a2, int64_t a3, int64_t a4,
                  int64_t a5, int64_t a6, int64_t a7, int64_t a8, u8x16 v) {
    uint8_t mix = (uint8_t)(a1 + a2 + a3 + a4 + a5 + a6 + a7 + a8);
    u8x16 out;
    for (int i = 0; i < 16; i++) {
        out[i] = (uint8_t)(v[i] + mix + i);
    }
    return out;
}

u8x16 simd_ptr_xform(const uint8_t *in, uint8_t *out, int64_t tag, u8x16 v) {
    u8x16 ret;
    for (int i = 0; i < 16; i++) {
        out[i] = (uint8_t)(v[i] + in[i] + (uint8_t)tag);
        ret[i] = (uint8_t)(v[i] ^ in[i]);
    }
    return ret;
}
`

func TestCallV128_ZeroScalarArgs(t *testing.T) {
	v0 := [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}

	t.Run("status", func(t *testing.T) {
		fn := buildSym(t, srcSIMD, "simd_status0")
		var args [ffi.MaxArgs]uintptr
		r1, _ := ffi.CallV128(fn, 0, &args, v0)
		var want int64
		for i, b := range v0 {
			want += int64(b) * int64(i+1)
		}
		if int64(r1) != want {
			t.Fatalf("CallV128 simd_status0 r1 = %d, want %d", int64(r1), want)
		}
	})

	t.Run("vector", func(t *testing.T) {
		fn := buildSym(t, srcSIMD, "simd_xor0")
		var args [ffi.MaxArgs]uintptr
		_, retV0 := ffi.CallV128(fn, 0, &args, v0)
		var want [16]byte
		for i, b := range v0 {
			want[i] = b ^ byte(0xA5+i)
		}
		if retV0 != want {
			t.Fatalf("CallV128 simd_xor0 retV0 = %x, want %x", retV0, want)
		}
	})
}

func TestCallV128_ScalarPrefix6(t *testing.T) {
	v0 := [16]byte{0x10, 0x21, 0x32, 0x43, 0x54, 0x65, 0x76, 0x87, 0x98, 0xa9, 0xba, 0xcb, 0xdc, 0xed, 0xfe, 0x0f}

	t.Run("status-and-write", func(t *testing.T) {
		fn := buildSym(t, srcSIMD, "simd_status6")
		out := new([16]byte)
		var p runtime.Pinner
		p.Pin(out)
		defer p.Unpin()

		var args [ffi.MaxArgs]uintptr
		args[0], args[1], args[2], args[3], args[4] = 1, 2, 3, 4, 5
		args[5] = uintptr(unsafe.Pointer(&out[0]))
		r1, _ := ffi.CallV128(fn, 6, &args, v0)
		if int64(r1) != 54321 {
			t.Fatalf("CallV128 simd_status6 r1 = %d, want 54321", int64(r1))
		}
		if *out != v0 {
			t.Fatalf("CallV128 simd_status6 out = %x, want %x", *out, v0)
		}
	})

	t.Run("vector-return", func(t *testing.T) {
		fn := buildSym(t, srcSIMD, "simd_xform6")
		var args [ffi.MaxArgs]uintptr
		args[0], args[1], args[2], args[3], args[4], args[5] = 3, 5, 7, 11, 13, 17
		_, retV0 := ffi.CallV128(fn, 6, &args, v0)
		mix := byte(3 + 5*2 + 7*3 + 11*4 + 13*5 + 17*6)
		var want [16]byte
		for i, b := range v0 {
			want[i] = b ^ (mix + byte(i))
		}
		if retV0 != want {
			t.Fatalf("CallV128 simd_xform6 retV0 = %x, want %x", retV0, want)
		}
	})
}

func TestCallV128_ScalarPrefix8Arm64(t *testing.T) {
	if runtime.GOARCH != "arm64" {
		t.Skip("arm64-only: SysV amd64 supports at most 6 scalar register args")
	}
	v0 := [16]byte{0xf0, 0xe1, 0xd2, 0xc3, 0xb4, 0xa5, 0x96, 0x87, 0x78, 0x69, 0x5a, 0x4b, 0x3c, 0x2d, 0x1e, 0x0f}

	t.Run("status-and-write", func(t *testing.T) {
		fn := buildSym(t, srcSIMD, "simd_status8")
		out := new([16]byte)
		var p runtime.Pinner
		p.Pin(out)
		defer p.Unpin()

		var args [ffi.MaxArgs]uintptr
		args[0], args[1], args[2], args[3], args[4], args[5], args[6] = 1, 2, 3, 4, 5, 6, 7
		args[7] = uintptr(unsafe.Pointer(&out[0]))
		r1, _ := ffi.CallV128(fn, 8, &args, v0)
		want := int64(1 + 4 + 9 + 16 + 25 + 36 + 49)
		if int64(r1) != want {
			t.Fatalf("CallV128 simd_status8 r1 = %d, want %d", int64(r1), want)
		}
		if *out != v0 {
			t.Fatalf("CallV128 simd_status8 out = %x, want %x", *out, v0)
		}
	})

	t.Run("vector-return", func(t *testing.T) {
		fn := buildSym(t, srcSIMD, "simd_xform8")
		var args [ffi.MaxArgs]uintptr
		for i := 0; i < 8; i++ {
			args[i] = uintptr(i + 1)
		}
		_, retV0 := ffi.CallV128(fn, 8, &args, v0)
		mix := byte(36)
		var want [16]byte
		for i, b := range v0 {
			want[i] = b + mix + byte(i)
		}
		if retV0 != want {
			t.Fatalf("CallV128 simd_xform8 retV0 = %x, want %x", retV0, want)
		}
	})
}

func callSIMDPinned(fn uintptr, in, out *[16]byte, tag int64, v0 [16]byte) [16]byte {
	var p runtime.Pinner
	p.Pin(in)
	p.Pin(out)
	defer p.Unpin()
	var args [ffi.MaxArgs]uintptr
	args[0] = uintptr(unsafe.Pointer(&in[0]))
	args[1] = uintptr(unsafe.Pointer(&out[0]))
	args[2] = uintptr(tag)
	_, retV0 := ffi.CallV128(fn, 3, &args, v0)
	return retV0
}

func TestCallV128_PinnedUnderStress(t *testing.T) {
	fn := buildSym(t, srcSIMD, "simd_ptr_xform")
	stop := gcSpin()
	defer stop()

	const workers = 200
	var wg sync.WaitGroup
	errs := make(chan string, workers)
	for i := 1; i <= workers; i++ {
		wg.Add(1)
		go func(iter int) {
			defer wg.Done()
			in := new([16]byte)
			out := new([16]byte)
			var v0 [16]byte
			for k := 0; k < 16; k++ {
				in[k] = byte(iter + k)
				v0[k] = byte(iter*3 ^ k)
			}
			beforeIn := uintptr(unsafe.Pointer(in))
			beforeOut := uintptr(unsafe.Pointer(out))
			growStack(64)
			if uintptr(unsafe.Pointer(in)) != beforeIn || uintptr(unsafe.Pointer(out)) != beforeOut {
				errs <- "pinned buffer moved across stack growth"
				return
			}
			retV0 := callSIMDPinned(fn, in, out, int64(iter), v0)
			var wantOut, wantRet [16]byte
			for k := 0; k < 16; k++ {
				wantOut[k] = v0[k] + in[k] + byte(iter)
				wantRet[k] = v0[k] ^ in[k]
			}
			if !bytes.Equal(out[:], wantOut[:]) || retV0 != wantRet {
				errs <- "pinned CallV128 result mismatch"
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for msg := range errs {
		t.Fatal(msg)
	}
}

func TestCallV128_AllocBudget(t *testing.T) {
	v0 := [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	t.Run("n6", func(t *testing.T) {
		fn := buildSym(t, srcSIMD, "simd_xform6")
		var args [ffi.MaxArgs]uintptr
		for i := 0; i < 6; i++ {
			args[i] = uintptr(i + 1)
		}
		if allocs := testing.AllocsPerRun(1000, func() {
			ffi.CallV128(fn, 6, &args, v0)
		}); allocs != 0 {
			t.Fatalf("CallV128(n=6) = %v allocs/op, want 0", allocs)
		}
	})
	if runtime.GOARCH == "arm64" {
		t.Run("n8-arm64", func(t *testing.T) {
			fn := buildSym(t, srcSIMD, "simd_xform8")
			var args [ffi.MaxArgs]uintptr
			for i := 0; i < 8; i++ {
				args[i] = uintptr(i + 1)
			}
			if allocs := testing.AllocsPerRun(1000, func() {
				ffi.CallV128(fn, 8, &args, v0)
			}); allocs != 0 {
				t.Fatalf("CallV128(n=8) = %v allocs/op, want 0", allocs)
			}
		})
	}
}

func TestCallV128_Validation(t *testing.T) {
	var args [ffi.MaxArgs]uintptr
	var v0 [16]byte
	cases := []struct {
		name string
		fn   func()
	}{
		{"zero fn", func() { ffi.CallV128(0, 0, &args, v0) }},
		{"nil args n=0", func() { ffi.CallV128(1, 0, nil, v0) }},
		{"nil args n=1", func() { ffi.CallV128(1, 1, nil, v0) }},
		{"negative n", func() { ffi.CallV128(1, -1, &args, v0) }},
		{"n > 8", func() { ffi.CallV128(1, 9, &args, v0) }},
	}
	if runtime.GOARCH == "amd64" {
		cases = append(cases, struct {
			name string
			fn   func()
		}{"amd64 n > 6", func() { ffi.CallV128(1, 7, &args, v0) }})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatalf("CallV128 %s did not panic", tc.name)
				}
			}()
			tc.fn()
		})
	}
}
