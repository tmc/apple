package coreimage

import "testing"

func TestCIFormatGlobalsNonZeroDistinct(t *testing.T) {
	formats := []struct {
		name string
		val  CIFormat
	}{
		{"KCIFormatA8", KCIFormatA8},
		{"KCIFormatA16", KCIFormatA16},
		{"KCIFormatABGR8", KCIFormatABGR8},
		{"KCIFormatARGB8", KCIFormatARGB8},
		{"KCIFormatAf", KCIFormatAf},
		{"KCIFormatAh", KCIFormatAh},
		{"KCIFormatBGRA8", KCIFormatBGRA8},
		{"KCIFormatL8", KCIFormatL8},
		{"KCIFormatL16", KCIFormatL16},
		{"KCIFormatLA8", KCIFormatLA8},
		{"KCIFormatLA16", KCIFormatLA16},
	}

	seen := make(map[CIFormat]string, len(formats))
	for _, f := range formats {
		if f.val == 0 {
			t.Errorf("%s = 0, want non-zero CIFormat", f.name)
			continue
		}
		if prev, dup := seen[f.val]; dup {
			t.Errorf("%s and %s have identical CIFormat value %d", prev, f.name, f.val)
		}
		seen[f.val] = f.name
		t.Logf("%s = %d", f.name, f.val)
	}
}
