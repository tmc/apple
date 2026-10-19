//go:build darwin

package objc

import (
	"fmt"
	"os"
	"strconv"
	"sync"
	"testing"
	"unsafe"

	"github.com/ebitengine/purego"
	pobjc "github.com/ebitengine/purego/objc"
)

func selectorLookupNumber(tb testing.TB) ID {
	tb.Helper()
	if _, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
		tb.Fatal(err)
	}
	id := Send[ID](ID(GetClass("NSNumber")), Sel("numberWithDouble:"), float64(3.5))
	if id == 0 {
		tb.Fatal("numberWithDouble: returned nil")
	}
	return id
}

func TestSendScalarGetters(t *testing.T) {
	AutoreleasePool(func() {
		id := selectorLookupNumber(t)
		if got := Send[float32](id, Sel("floatValue")); got != 3.5 {
			t.Errorf("floatValue = %v, want 3.5", got)
		}
		if got := Send[float64](id, Sel("doubleValue")); got != 3.5 {
			t.Errorf("doubleValue = %v, want 3.5", got)
		}
		if got := Send[int32](id, Sel("intValue")); got != 3 {
			t.Errorf("intValue = %v, want 3", got)
		}
	})
}

var selectorLookupArrayClass struct {
	once  sync.Once
	class Class
	err   error
}

func TestSendCountPairedArray(t *testing.T) {
	selector := Sel("sumValues:count:")
	selectorLookupArrayClass.once.Do(func() {
		selectorLookupArrayClass.class, selectorLookupArrayClass.err = pobjc.RegisterClass("GoSelectorLookupArrayTest", GetClass("NSObject"), nil, nil, []pobjc.MethodDef{{
			Cmd: selector,
			Fn: func(_ ID, _ SEL, values unsafe.Pointer, count uintptr) int64 {
				var sum int64
				for _, value := range unsafe.Slice((*int32)(values), count) {
					sum += int64(value)
				}
				return sum
			},
		}})
	})
	if selectorLookupArrayClass.err != nil {
		t.Fatal(selectorLookupArrayClass.err)
	}
	id := Send[ID](ID(selectorLookupArrayClass.class), Sel("new"))
	defer Send[struct{}](id, Sel("release"))
	for _, test := range []struct {
		name     string
		values   []int32
		explicit bool
		want     int64
	}{
		{"implicit", []int32{2, 3, 7}, false, 12},
		{"explicit", []int32{2, 3, 7}, true, 12},
		{"implicit empty", nil, false, 0},
		{"explicit empty", nil, true, 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			var values any = test.values
			if test.explicit {
				values = CArray(test.values)
			}
			if got := Send[int64](id, selector, values, uintptr(len(test.values))); got != test.want {
				t.Errorf("sumValues:count: = %d, want %d", got, test.want)
			}
		})
	}
}

var selectorLookupFloat float32

// Run each cache size in a fresh process. Selectors live for the process lifetime.
func BenchmarkSendFloatGetter(b *testing.B) {
	count := 0
	if text := os.Getenv("APPLE_OBJC_BENCH_SELECTORS"); text != "" {
		var err error
		count, err = strconv.Atoi(text)
		if err != nil || count < 0 || count > 10000 {
			b.Fatal("APPLE_OBJC_BENCH_SELECTORS must be between 0 and 10000")
		}
	}
	AutoreleasePool(func() {
		for i := 0; i < count; i++ {
			Sel(fmt.Sprintf("goSelectorLookupBenchmark%d", i))
		}
		id := selectorLookupNumber(b)
		selector := Sel("floatValue")
		if got := Send[float32](id, selector); got != 3.5 {
			b.Fatalf("floatValue = %v, want 3.5", got)
		}
		cacheCount := 0
		selCache.Range(func(_, _ any) bool { cacheCount++; return true })
		b.ReportAllocs()
		b.ResetTimer()
		for b.Loop() {
			selectorLookupFloat = Send[float32](id, selector)
		}
		b.ReportMetric(float64(cacheCount), "selectors")
	})
}
