package plist

import (
	"fmt"
	"testing"
)

type label string

func (l label) String() string { return "label:" + string(l) }

func TestNamedStringKey(t *testing.T) {
	data, err := Marshal(map[label]int{"key": 7}, FormatBinary)
	if err != nil {
		t.Fatal(err)
	}
	var got map[label]int
	if _, err := Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if got["key"] != 7 {
		t.Fatalf("decoded %v", got)
	}
}

func TestInterfaceValue(t *testing.T) {
	n := 3
	data, err := Marshal(map[string]any{"n": &n}, FormatBinary)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]int
	if _, err := Unmarshal(data, &got); err != nil || got["n"] != n {
		t.Fatalf("decoded %v, %v", got, err)
	}
	var wrong map[string]fmt.Stringer
	if _, err := Unmarshal(data, &wrong); err == nil {
		t.Error("decoded integer as fmt.Stringer")
	}
}

func TestEmbeddedTags(t *testing.T) {
	type Nested struct{ Value int }
	type Ignored struct{ Skip int }
	type Record struct {
		*Nested `plist:"child"`
		Ignored `plist:"-"`
	}
	data, err := Marshal(Record{&Nested{3}, Ignored{4}}, FormatBinary)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if _, err := Unmarshal(data, &m); err != nil || len(m) != 1 || m["child"] == nil {
		t.Fatalf("decoded %v, %v", m, err)
	}
	var got Record
	if _, err := Unmarshal([]byte(`{"child":{"Value":5},"Skip":9}`), &got); err != nil {
		t.Fatal(err)
	}
	if got.Nested == nil || got.Value != 5 || got.Skip != 0 {
		t.Fatalf("decoded %+v", got)
	}
}
