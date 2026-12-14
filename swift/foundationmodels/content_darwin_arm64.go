//go:build darwin && arm64

package foundationmodels

import (
	"errors"
	"unsafe"

	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftcall"
	"github.com/tmc/swiftgo/swiftruntime"
	"github.com/tmc/swiftgo/swiftstring"
)

// SwiftGen emits the specialized wrappers but omits the generic content
// getters. Use the public getters, not offsets into the resilient structs.
const responseContent = "$s16FoundationModels20LanguageModelSessionC8ResponseV7contentxvg"

// Both getters take the instantiated receiver metadata in x0 and the
// borrowed receiver in swiftself. The caller supplies the result in x8.
func readContent(l *Library, v *swiftgo.Value, getter string, typ swiftruntime.Type) (*swiftgo.Value, error) {
	bp, err := l.bind(swiftcall.Plan{
		Symbol: getter, Self: swiftcall.SelfPointer, IndirectResult: true,
		Hidden: []swiftcall.ArgSpec{{Kind: swiftcall.KindInt, Width: 8, Align: 8, Reg: 0, Stack: -1}},
		Result: swiftcall.ResultSpec{Kind: swiftcall.ResultNone, Ownership: swiftcall.OwnershipTake, Cleanup: swiftcall.CleanupDestroy},
	})
	if err != nil {
		return nil, err
	}
	meta := v.Type().Pointer()
	return l.lib.NewValue(typ, func(dst unsafe.Pointer) error {
		_, err := bp.ExecuteOn(v, uintptr(dst), nil, meta)
		return err
	})
}

func responseText(l *Library, v *swiftgo.Value, getter string) (string, error) {
	rt, err := l.lib.Runtime()
	if err != nil {
		return "", err
	}
	typ, err := rt.TypeByMangledName("SS")
	if err != nil {
		return "", err
	}
	if typ.Layout().Size != unsafe.Sizeof(swiftstring.String{}) {
		return "", errors.New("foundationmodels: unsupported Swift.String layout")
	}
	value, err := readContent(l, v, getter, typ)
	if err != nil {
		return "", err
	}
	defer value.Close()
	var text string
	err = value.Borrow(func(ptr unsafe.Pointer) error {
		var err error
		text, err = (*swiftstring.String)(ptr).UTF8()
		return err
	})
	return text, err
}
