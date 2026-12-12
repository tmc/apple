package plist

import (
	"bytes"
	"testing"
	"time"
)

func TestJSONScalar(t *testing.T) {
	for _, want := range []any{"hello", int64(-1), int64(42), 1.25, true, false, nil} {
		data, err := Marshal(want, FormatJSON)
		if err != nil {
			t.Fatal(err)
		}
		var got any
		f, err := Unmarshal(data, &got)
		if err != nil || f != FormatJSON || got != want {
			t.Errorf("decoding %q = %v, format %d, %v", data, got, f, err)
		}
	}
}

func TestJSONTypedValues(t *testing.T) {
	type record struct {
		Data  [][]byte
		Dates map[string]time.Time
	}
	want := record{[][]byte{{0, 1, 255}}, map[string]time.Time{"when": time.Unix(1234567, 123456789).UTC()}}
	data, err := Marshal(want, FormatJSON)
	if err != nil {
		t.Fatal(err)
	}
	var got record
	if _, err := Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Data) != 1 || !bytes.Equal(got.Data[0], want.Data[0]) || !got.Dates["when"].Equal(want.Dates["when"]) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestXMLCarriageReturn(t *testing.T) {
	const key = "key\r"
	const value = "one\r\ntwo\rthree"
	data, err := Marshal(map[string]string{key: value}, FormatXML)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]string
	if _, err := Unmarshal(data, &got); err != nil || got[key] != value {
		t.Errorf("got %q, %v", got, err)
	}
}

func TestXMLIncompleteDocument(t *testing.T) {
	for _, input := range []string{
		"<plist><true/>",
		"<plist><false>",
		"<plist><string>a</string><string>b</string></plist>",
		"<plist><dict><key>x</key></dict></plist>",
		"<plist><array><unknown/><true/></array></plist>",
		"<plist><true/></plist><plist><false/></plist>",
		"<plist><dict><string>ignored</string></dict></plist>",
		"<plist><string>x<false/></string></plist>",
	} {
		if err := Lint([]byte(input)); err == nil {
			t.Errorf("accepted %s", input)
		}
	}
}
