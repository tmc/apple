//go:build darwin && arm64

package foundationmodels

import (
	"context"
	"encoding/json"
	"sync"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftproto"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
)

// Call the Tool.name dispatch thunk with indirect self, the concrete
// type's metadata and its Tool witness table.
func nativeToolName(v *swiftgo.Value) (string, error) {
	l := Default()
	p, err := l.ToolProtocol()
	if err != nil {
		return "", err
	}
	typ := v.Type()
	witness, err := typ.WitnessTable(p)
	if err != nil {
		return "", err
	}
	get, err := l.lib.Resolve("$s16FoundationModels4ToolP4nameSSvgTj")
	if err != nil {
		return "", err
	}
	var name string
	err = v.Borrow(func(self unsafe.Pointer) error {
		args := [7]uintptr{typ.Pointer(), witness}
		r1, r2, _, _, err := swiftcall.Call(get, uintptr(self), &args, 2)
		if err != nil {
			return err
		}
		name, err = swiftgo.DecodeStringResult(r1, r2, true)
		return err
	})
	return name, err
}

// Swift caches conformances for the life of the process. Register one type,
// with a different ID for each tool in each session. Swift owns the stored
// properties, so even a copy retained past Close has valid nonthrowing getters.
var goToolType = sync.OnceValues(defineGoTool)

type toolType struct {
	typ, schema, content              swiftruntime.Type
	id, name, description, parameters uintptr
}

func defineGoTool() (*toolType, error) {
	l := Default()
	if err := l.ready(); err != nil {
		return nil, err
	}
	rt, err := l.lib.Runtime()
	if err != nil {
		return nil, err
	}
	integer, err := rt.TypeByMangledName("Si")
	if err != nil {
		return nil, err
	}
	str, err := rt.TypeByMangledName("SS")
	if err != nil {
		return nil, err
	}
	schema, err := l.GenerationSchema().SwiftType()
	if err != nil {
		return nil, err
	}
	content, err := l.GeneratedContent().SwiftType()
	if err != nil {
		return nil, err
	}
	tool, err := l.ToolProtocol()
	if err != nil {
		return nil, err
	}
	fromContent, err := l.ConvertibleFromGeneratedContentProtocol()
	if err != nil {
		return nil, err
	}
	arguments, err := content.WitnessTable(fromContent)
	if err != nil {
		return nil, err
	}
	prompt, err := l.PromptRepresentableProtocol()
	if err != nil {
		return nil, err
	}
	output, err := str.WitnessTable(prompt)
	if err != nil {
		return nil, err
	}

	st, err := swiftproto.DefineStruct(rt, swiftproto.StructSpec{
		Module: "GoFoundationModels",
		Name:   "GoTool",
		Fields: []swiftproto.Field{
			{Name: "id", Type: integer, ReadOnly: true},
			{Name: "name", Type: str, ReadOnly: true},
			{Name: "description", Type: str, ReadOnly: true},
			{Name: "parameters", Type: schema, ReadOnly: true},
		},
	})
	if err != nil {
		return nil, err
	}
	offsets := st.FieldOffsets()
	t := &toolType{typ: st.Type(), schema: schema, content: content,
		id: offsets[0], name: offsets[1], description: offsets[2], parameters: offsets[3]}

	// String returns in x0 and x1. GenerationSchema is resilient and
	// returns indirectly in x8. Both getters return an owned copy.
	getString := func(offset uintptr) func(*swiftproto.Frame) {
		return func(f *swiftproto.Frame) {
			_ = str.Copy(unsafe.Pointer(&f.X[0]), toolPointer(f.Self+offset))
		}
	}
	getSchema := func(f *swiftproto.Frame) {
		_ = schema.Copy(toolPointer(f.Ret), toolPointer(f.Self+t.parameters))
	}
	resolve := func(name string) uintptr {
		if err != nil {
			return 0
		}
		var addr uintptr
		addr, err = l.lib.Resolve(name)
		return addr
	}
	const p = "$s16FoundationModels4ToolP"
	witnesses := []swiftproto.Witness{
		swiftproto.AssociatedTypeWitness(resolve("$s9Arguments16FoundationModels4ToolPTl"), content),
		swiftproto.AssociatedTypeWitness(resolve("$s6Output16FoundationModels4ToolPTl"), str),
		swiftproto.AssociatedConformanceWitness(resolve(p+"9ArgumentsAC_AA31ConvertibleFromGeneratedContentTn"), arguments),
		swiftproto.AssociatedConformanceWitness(resolve(p+"6OutputAC_AA19PromptRepresentableTn"), output),
		swiftproto.MethodWitness(resolve(p+"4nameSSvgTq"), getString(t.name)),
		swiftproto.MethodWitness(resolve(p+"11descriptionSSvgTq"), getString(t.description)),
		swiftproto.MethodWitness(resolve(p+"10parametersAA16GenerationSchemaVvgTq"), getSchema),
		swiftproto.MethodWitness(resolve(p+"28includesSchemaInInstructionsSbvgTq"), func(f *swiftproto.Frame) { f.X[0] = 1 }),
		swiftproto.AsyncThrowingMethodWitness(resolve(p+"4call9arguments6OutputQz9ArgumentsQz_tYaKFTq"), t.call),
	}
	if err != nil {
		return nil, err
	}
	_, err = swiftproto.RegisterConformance(rt, swiftproto.ConformanceSpec{
		Type: st, Protocol: tool, Witnesses: witnesses,
	})
	if err != nil {
		return nil, err
	}
	return t, nil
}

// toolPointer projects an address in the Swift-owned witness frame. The
// address is valid only until the witness returns.
func toolPointer(addr uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&addr))
}

type nativeGoTool struct {
	val *swiftgo.Value
}

func (v nativeGoTool) SwiftValue() *swiftgo.Value            { return v.val }
func (v nativeGoTool) SwiftType() (swiftruntime.Type, error) { return v.val.Type(), nil }

func (t *toolType) value(id uint64, name, description string, schema *GenerationSchema) (*swiftgo.Value, error) {
	return Default().lib.NewValue(t.typ, func(dst unsafe.Pointer) error {
		n, err := swiftstring.FromUTF8(name)
		if err != nil {
			return err
		}
		d, err := swiftstring.FromUTF8(description)
		if err != nil {
			n.Release()
			return err
		}
		err = schema.val.Borrow(func(src unsafe.Pointer) error {
			return t.schema.Copy(unsafe.Add(dst, t.parameters), src)
		})
		if err != nil {
			n.Release()
			d.Release()
			return err
		}
		// Move both strings into the struct. Its destroy witness releases them.
		*(*uint64)(unsafe.Add(dst, t.id)) = id
		*(*swiftstring.String)(unsafe.Add(dst, t.name)) = n
		*(*swiftstring.String)(unsafe.Add(dst, t.description)) = d
		return nil
	})
}

// call implements Tool.call(arguments:) async throws -> String. Both the
// result (x0) and the borrowed GeneratedContent argument (x1) are indirect.
func (t *toolType) call(ctx context.Context, f *swiftproto.Frame) error {
	id := *(*uint64)(toolPointer(f.Self + t.id))
	entry, ok := activeTools.Load(id)
	if !ok {
		return swiftproto.ErrRevoked
	}
	call := entry.(toolCall)
	args, err := t.arguments(toolPointer(f.X[1]))
	if err != nil {
		return call.fail(err)
	}
	text, err := call.execute(ctx, args)
	if err != nil {
		return call.fail(err)
	}
	out, err := swiftstring.FromUTF8(text)
	if err != nil {
		return call.fail(err)
	}
	*(*swiftstring.String)(toolPointer(f.X[0])) = out
	return nil
}

func (t *toolType) arguments(src unsafe.Pointer) (json.RawMessage, error) {
	l := Default()
	v, err := l.lib.NewValue(t.content, func(dst unsafe.Pointer) error {
		return t.content.Copy(dst, src)
	})
	if err != nil {
		return nil, err
	}
	defer v.Close()
	var args json.RawMessage
	if err := decodeContent(&GeneratedContent{lib: l, val: v}, &args); err != nil {
		return nil, err
	}
	return args, nil
}
