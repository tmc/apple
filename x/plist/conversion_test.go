package plist

import (
	"errors"
	"io"
	"math"
	"strings"
	"testing"
	"time"
)

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteXMLError(t *testing.T) {
	for _, size := range []int{1, 8192} {
		err := WriteXML(failedWriter{}, []any{strings.Repeat("x", size)})
		if !errors.Is(err, io.ErrClosedPipe) {
			t.Errorf("size %d: got %v, want closed pipe", size, err)
		}
	}
}

func TestNumericConversions(t *testing.T) {
	if _, err := Marshal(uint64(math.MaxUint64), FormatBinary); err == nil {
		t.Error("accepted unsigned integer beyond int64")
	}
	for _, tc := range []struct {
		value any
		dst   any
	}{
		{256, new(uint8)}, {-1, new(uint64)}, {-129, new(int8)},
		{1.5, new(int)}, {float64(1 << 63), new(int64)}, {math.NaN(), new(int64)},
		{math.MaxFloat64, new(float32)}, {"true", new(bool)},
		{"1", new(int)}, {true, new(float64)},
	} {
		data, err := Marshal(tc.value, FormatBinary)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := Unmarshal(data, tc.dst); err == nil {
			t.Errorf("accepted %v into %T", tc.value, tc.dst)
		}
	}
	for _, format := range []Format{FormatBinary, FormatJSON, FormatXML} {
		want := []int64{math.MinInt64, 1<<53 + 1, math.MaxInt64}
		data, err := Marshal(want, format)
		if err != nil {
			t.Fatal(err)
		}
		var got []int64
		if _, err := Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		for i, n := range want {
			if got[i] != n {
				t.Errorf("format %v: got %d, want %d", format, got[i], n)
			}
		}
	}
}

func TestBinaryDatesOutsideDuration(t *testing.T) {
	for _, want := range []time.Time{
		{},
		time.Date(1600, 2, 29, 1, 2, 3, 250000000, time.UTC),
		time.Date(2500, 1, 1, 0, 0, 0, 500000000, time.UTC),
		time.Unix(appleEpochUnix-1, 999999999).UTC(),
	} {
		data, err := Marshal(want, FormatBinary)
		if err != nil {
			t.Fatal(err)
		}
		var got time.Time
		if _, err := Unmarshal(data, &got); err != nil {
			t.Fatal(err)
		}
		if !got.Equal(want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
}
