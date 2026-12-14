//go:build darwin && arm64

package foundationmodels

import (
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"unicode"
	"unsafe"

	"github.com/tmc/swiftgo/swiftcall"
)

// SchemaFor builds an owned GenerationSchema for the exported fields of a
// Go struct. Call Close when done. The supported fields are string, bool,
// int, float64, structs and slices of these. A pointer field or an omitempty
// or omitzero tag makes a property optional. Use json:"-" to omit a field.
// Recursive types, embedding, custom JSON decoding and the string tag option
// are unsupported. Use [Session.RespondSchema] for hand-built schemas.
func SchemaFor[T any]() (*GenerationSchema, error) {
	return schemaFor(Default(), reflect.TypeFor[T]())
}

func schemaFor(l *Library, t reflect.Type) (*GenerationSchema, error) {
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("foundationmodels: %v is not a struct", t)
	}
	if err := l.ready(); err != nil {
		return nil, err
	}
	name := t.Name()
	if name == "" || strings.Contains(name, "[") {
		name = "Result"
	}
	b := schemaBuilder{lib: l, visiting: make(map[reflect.Type]bool)}
	root, err := b.build(name, t)
	if err != nil {
		return nil, fmt.Errorf("foundationmodels: schema for %v: %w", t, err)
	}
	defer root.Close()
	return l.GenerationSchema().NewRoot(root, nil)
}

type schemaBuilder struct {
	lib      *Library
	visiting map[reflect.Type]bool
}

func (b *schemaBuilder) build(name string, t reflect.Type) (*DynamicGenerationSchema, error) {
	if b.visiting[t] {
		return nil, fmt.Errorf("recursive type %v", t)
	}
	if reflect.PointerTo(t).Implements(reflect.TypeFor[json.Unmarshaler]()) ||
		reflect.PointerTo(t).Implements(reflect.TypeFor[encoding.TextUnmarshaler]()) {
		return nil, fmt.Errorf("custom decoder for %v", t)
	}
	switch t.Kind() {
	case reflect.String:
		return b.scalar("SS")
	case reflect.Int:
		return b.scalar("Si")
	case reflect.Bool:
		return b.scalar("Sb")
	case reflect.Float64:
		return b.scalar("Sd")
	case reflect.Struct, reflect.Slice:
	default:
		return nil, fmt.Errorf("unsupported type %v", t)
	}
	b.visiting[t] = true
	defer delete(b.visiting, t)
	if t.Kind() == reflect.Slice {
		elem, err := b.build(name+"Item", t.Elem())
		if err != nil {
			return nil, err
		}
		defer elem.Close()
		return b.lib.DynamicGenerationSchema().swiftgenCallNewArrayOf(elem)
	}
	var props []*DynamicGenerationSchemaProperty
	names := make(map[string]bool)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		if f.Anonymous {
			return nil, fmt.Errorf("embedded field %s", f.Name)
		}
		if !f.IsExported() {
			continue
		}
		key, opts, _ := strings.Cut(tag, ",")
		if key == "" {
			key = f.Name
		}
		for _, c := range key {
			if !unicode.IsLetter(c) && !unicode.IsDigit(c) && !strings.ContainsRune("!#$%&()*+-./:;<=>?@[]^_{|}~ ", c) {
				return nil, fmt.Errorf("invalid JSON name %q", key)
			}
		}
		if names[key] {
			return nil, fmt.Errorf("duplicate JSON name %q", key)
		}
		names[key] = true
		ft := f.Type
		optional := ft.Kind() == reflect.Pointer
		if optional {
			ft = ft.Elem()
		}
		for opt := range strings.SplitSeq(opts, ",") {
			switch opt {
			case "":
			case "omitempty", "omitzero":
				optional = true
			default:
				return nil, fmt.Errorf("%s: unsupported JSON option %q", f.Name, opt)
			}
		}
		sub, err := b.build(name+"_"+f.Name, ft)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		prop, err := b.lib.DynamicGenerationSchemaProperty().swiftgenCallNewNameDescriptionSchemaIsOptional(key, nil, sub, optional)
		sub.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f.Name, err)
		}
		defer prop.Close()
		props = append(props, prop)
	}
	if len(props) == 0 {
		return nil, errors.New("no JSON fields")
	}
	return b.lib.DynamicGenerationSchema().swiftgenCallNewNameProperties(name, props)
}

// SwiftGen omits DynamicGenerationSchema.init<Value>(type:guides:).
// Swift passes Value.self twice, once as a parameter and once as generic
// metadata, followed by the Generable witness table. It consumes guides.
func (b *schemaBuilder) scalar(mangled string) (*DynamicGenerationSchema, error) {
	l := b.lib
	rt, err := l.lib.Runtime()
	if err != nil {
		return nil, err
	}
	t, err := rt.TypeByMangledName(mangled)
	if err != nil {
		return nil, err
	}
	proto, err := l.GenerableProtocol()
	if err != nil {
		return nil, err
	}
	witness, err := t.WitnessTable(proto)
	if err != nil {
		return nil, err
	}
	fn, err := l.lib.Resolve("$s16FoundationModels23DynamicGenerationSchemaV4type6guidesACxm_SayAA0D5GuideVyxGGtcAA9GenerableRzlufC")
	if err != nil {
		return nil, err
	}
	result, err := l.DynamicGenerationSchema().SwiftType()
	if err != nil {
		return nil, err
	}
	builder, err := l.lib.ArrayBuilder("16FoundationModels15GenerationGuideVy" + mangled + "G")
	if err != nil {
		return nil, err
	}
	v, err := l.lib.NewValue(result, func(dst unsafe.Pointer) error {
		guides, err := builder.Build(0, nil)
		if err != nil {
			return err
		}
		_, err = swiftcall.Invoke(fn, 0, uintptr(dst), []swiftcall.Arg{
			swiftcall.Int(t.Pointer()), swiftcall.Int(guides.Word()),
			swiftcall.Int(t.Pointer()), swiftcall.Int(witness),
		})
		if err != nil {
			guides.Close()
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	return &DynamicGenerationSchema{lib: l, val: v}, nil
}
