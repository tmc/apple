package plist

import (
	"bytes"
	"math"
	"strings"
	"testing"
	"time"
)

func FuzzTaggedRoundTrip(f *testing.F) {
	f.Add("", []byte{}, int64(0), int32(0))
	f.Add("é & <🍏>\r\n", []byte{0, 255}, int64(math.MaxInt64), int32(-1))
	f.Add(" ", []byte("ab"), int64(math.MinInt64), int32(math.MaxInt32))
	type record struct {
		Text     string `plist:"text"`
		Optional int64  `plist:"optional,omitempty"`
		Data     []byte
		Date     time.Time
		Ignore   bool `plist:"-"`
	}
	f.Fuzz(func(t *testing.T, text string, data []byte, n int64, seconds int32) {
		if len(text) > 512 || len(data) > 512 {
			return
		}
		// Restrict text to the XML character set shared by all formats.
		text = strings.Map(func(r rune) rune {
			if r < ' ' && r != '\t' && r != '\r' && r != '\n' || r == 0xfffe || r == 0xffff {
				return '\uFFFD'
			}
			return r
		}, text)
		input := record{text, n, append([]byte{}, data...), time.Unix(int64(seconds), 0).UTC(), true}
		for _, format := range []Format{FormatBinary, FormatJSON, FormatXML} {
			b, err := Marshal(input, format)
			if err != nil {
				t.Fatalf("marshal %v: %v", format, err)
			}
			v, err := ParseBytes(b)
			if err != nil {
				t.Fatalf("parse %v: %v", format, err)
			}
			m := v.(map[string]any)
			_, optional := m["optional"]
			_, ignored := m["Ignore"]
			if m["text"] != text || optional != (n != 0) || ignored {
				t.Fatalf("format %v: incorrect tagged fields %#v", format, m)
			}
			var got record
			out, err := Unmarshal(b, &got)
			if err != nil || out != format {
				t.Fatalf("unmarshal %v: got format %v, err %v", format, out, err)
			}
			if got.Text != text || got.Optional != n || got.Ignore ||
				!got.Date.Equal(input.Date) || !bytes.Equal(got.Data, data) {
				t.Fatalf("format %v: decoded %#v from %#v", format, got, input)
			}
		}
	})
}

func FuzzFloatRoundTrip(f *testing.F) {
	f.Add(0.0)
	f.Add(math.SmallestNonzeroFloat64)
	f.Add(math.MaxFloat64)
	f.Add(1e19)
	f.Add(-0x1p63)
	f.Fuzz(func(t *testing.T, x float64) {
		if math.IsNaN(x) || math.IsInf(x, 0) {
			return
		}
		want := []float64{x, -x}
		for _, format := range []Format{FormatBinary, FormatJSON, FormatXML} {
			b, err := Marshal(want, format)
			if err != nil {
				t.Fatalf("marshal %v: %v", format, err)
			}
			var got []float64
			if _, err := Unmarshal(b, &got); err != nil {
				t.Fatalf("unmarshal %v: %v", format, err)
			}
			if len(got) != 2 || math.Float64bits(got[0]) != math.Float64bits(x) || math.Float64bits(got[1]) != math.Float64bits(-x) {
				t.Fatalf("format %v: got %v, want %v", format, got, want)
			}
		}
	})
}
