//go:build darwin && arm64

package foundationmodels

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/tmc/swiftgo"
)

func TestInvalidSchemas(t *testing.T) {
	type node struct{ Next *node }
	type items []items
	type embedded struct{ A int }
	duplicate := reflect.StructOf([]reflect.StructField{
		{Name: "One", Type: reflect.TypeFor[int](), Tag: `json:"count"`},
		{Name: "Two", Type: reflect.TypeFor[int](), Tag: `json:"count"`},
	})
	for _, tc := range []struct {
		name string
		typ  reflect.Type
		want string
	}{
		{"scalar", reflect.TypeFor[int](), "not a struct"},
		{"empty", reflect.TypeFor[struct{ ignored int }](), "no JSON fields"},
		{"duplicate", duplicate, "duplicate JSON name"},
		{"recursive", reflect.TypeFor[node](), "recursive type"},
		{"recursive slice", reflect.TypeFor[struct{ Items items }](), "recursive type"},
		{"embedded", reflect.TypeFor[struct{ embedded }](), "embedded field"},
		{"custom", reflect.TypeFor[struct{ Start time.Time }](), "custom decoder"},
		{"unsupported", reflect.TypeFor[struct{ Data map[string]any }](), "unsupported type"},
		{"quoted number", reflect.TypeFor[struct {
			N int `json:",string"`
		}](), "unsupported JSON option"},
		{"unsupported bytes", reflect.TypeFor[struct{ Data []byte }](), "unsupported type"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			schema, err := schemaFor(Default(), tc.typ)
			defer schema.Close()
			if schema != nil || err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("schema = %v, %v, want %q", schema, err, tc.want)
			}
		})
	}
}

func TestDecodeGeneratedContent(t *testing.T) {
	content, err := NewGeneratedContentJSON(`{"unreadable":"not a number"}`)
	if err != nil {
		t.Fatal(err)
	}
	defer content.Close()
	var dst struct{ Unreadable int }
	if err := decodeContent(content, &dst); err == nil {
		t.Fatal("accepted a string for an int")
	}
	if err := content.Close(); err != nil {
		t.Fatal(err)
	}
	if err := decodeContent(content, &dst); !errors.Is(err, swiftgo.ErrClosed) {
		t.Fatalf("closed: %v", err)
	}
}
