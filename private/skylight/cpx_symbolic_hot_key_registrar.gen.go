// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXSymbolicHotKeyRegistrar] class.
var (
	_CPXSymbolicHotKeyRegistrarClass     CPXSymbolicHotKeyRegistrarClass
	_CPXSymbolicHotKeyRegistrarClassOnce sync.Once
)

func getCPXSymbolicHotKeyRegistrarClass() CPXSymbolicHotKeyRegistrarClass {
	_CPXSymbolicHotKeyRegistrarClassOnce.Do(func() {
		_CPXSymbolicHotKeyRegistrarClass = CPXSymbolicHotKeyRegistrarClass{class: objc.GetClass("_CPXSymbolicHotKeyRegistrar")}
	})
	return _CPXSymbolicHotKeyRegistrarClass
}

// GetCPXSymbolicHotKeyRegistrarClass returns the class object for _CPXSymbolicHotKeyRegistrar.
func GetCPXSymbolicHotKeyRegistrarClass() CPXSymbolicHotKeyRegistrarClass {
	return getCPXSymbolicHotKeyRegistrarClass()
}

type CPXSymbolicHotKeyRegistrarClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXSymbolicHotKeyRegistrarClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXSymbolicHotKeyRegistrarClass) Alloc() CPXSymbolicHotKeyRegistrar {
	rv := objc.SendIfResponds[CPXSymbolicHotKeyRegistrar](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXSymbolicHotKeyRegistrar.GetSymbolicHotKeyValueOutTriggerOutKeyCharOutVirtualKeyOutModifiers]
//   - [CPXSymbolicHotKeyRegistrar.RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFunc]
//   - [CPXSymbolicHotKeyRegistrar.UnregisterHotKeyConnectionHotKeyID]
//   - [CPXSymbolicHotKeyRegistrar.DebugDescription]
//   - [CPXSymbolicHotKeyRegistrar.Description]
//   - [CPXSymbolicHotKeyRegistrar.Hash]
//   - [CPXSymbolicHotKeyRegistrar.Superclass]
type CPXSymbolicHotKeyRegistrar struct {
	objectivec.Object
}

// CPXSymbolicHotKeyRegistrarFromID constructs a [CPXSymbolicHotKeyRegistrar] from an objc.ID.
func CPXSymbolicHotKeyRegistrarFromID(id objc.ID) CPXSymbolicHotKeyRegistrar {
	return CPXSymbolicHotKeyRegistrar{objectivec.Object{ID: id}}
}

// Ensure CPXSymbolicHotKeyRegistrar implements ICPXSymbolicHotKeyRegistrar.
var _ ICPXSymbolicHotKeyRegistrar = CPXSymbolicHotKeyRegistrar{}

// An interface definition for the [CPXSymbolicHotKeyRegistrar] class.
//
// # Methods
//
//   - [ICPXSymbolicHotKeyRegistrar.GetSymbolicHotKeyValueOutTriggerOutKeyCharOutVirtualKeyOutModifiers]
//   - [ICPXSymbolicHotKeyRegistrar.RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFunc]
//   - [ICPXSymbolicHotKeyRegistrar.UnregisterHotKeyConnectionHotKeyID]
//   - [ICPXSymbolicHotKeyRegistrar.DebugDescription]
//   - [ICPXSymbolicHotKeyRegistrar.Description]
//   - [ICPXSymbolicHotKeyRegistrar.Hash]
//   - [ICPXSymbolicHotKeyRegistrar.Superclass]
type ICPXSymbolicHotKeyRegistrar interface {
	objectivec.IObject

	// Topic: Methods

	GetSymbolicHotKeyValueOutTriggerOutKeyCharOutVirtualKeyOutModifiers(value uint32, trigger *uint32, char *uint16, key *uint16, modifiers *uint32) int32
	RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFunc(connection *CGXConnection, id uint64, key uint32, option uint32, func_ VoidHandler) int32
	UnregisterHotKeyConnectionHotKeyID(connection *CGXConnection, id uint64) int32
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CPXSymbolicHotKeyRegistrar) Init() CPXSymbolicHotKeyRegistrar {
	rv := objc.SendIfResponds[CPXSymbolicHotKeyRegistrar](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXSymbolicHotKeyRegistrar) Autorelease() CPXSymbolicHotKeyRegistrar {
	rv := objc.SendIfResponds[CPXSymbolicHotKeyRegistrar](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXSymbolicHotKeyRegistrar creates a new CPXSymbolicHotKeyRegistrar instance.
func NewCPXSymbolicHotKeyRegistrar() CPXSymbolicHotKeyRegistrar {
	class := getCPXSymbolicHotKeyRegistrarClass()
	rv := objc.SendIfResponds[CPXSymbolicHotKeyRegistrar](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (c CPXSymbolicHotKeyRegistrar) GetSymbolicHotKeyValueOutTriggerOutKeyCharOutVirtualKeyOutModifiers(value uint32, trigger *uint32, char *uint16, key *uint16, modifiers *uint32) int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("getSymbolicHotKeyValue:outTrigger:outKeyChar:outVirtualKey:outModifiers:"), value, unsafe.Pointer(trigger), unsafe.Pointer(char), unsafe.Pointer(key), unsafe.Pointer(modifiers))
	return rv
}
func (c CPXSymbolicHotKeyRegistrar) RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFunc(connection *CGXConnection, id uint64, key uint32, option uint32, func_ VoidHandler) int32 {
	_block4, _cleanup4 := NewVoidBlock(func_)
	defer _cleanup4()
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("registerSymbolicHotKeyConnection:hotKeyID:symbolicHotKey:option:callbackFunc:"), connection, id, key, option, _block4)
	return rv
}
func (c CPXSymbolicHotKeyRegistrar) UnregisterHotKeyConnectionHotKeyID(connection *CGXConnection, id uint64) int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("unregisterHotKeyConnection:hotKeyID:"), unsafe.Pointer(connection), id)
	return rv
}

func (c CPXSymbolicHotKeyRegistrar) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXSymbolicHotKeyRegistrar) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXSymbolicHotKeyRegistrar) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CPXSymbolicHotKeyRegistrar) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}

// RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFuncSync is a synchronous wrapper around [CPXSymbolicHotKeyRegistrar.RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFunc].
// It blocks until the completion handler fires or the context is cancelled.
func (c CPXSymbolicHotKeyRegistrar) RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFuncSync(ctx context.Context, connection *CGXConnection, id uint64, key uint32, option uint32) error {
	done := objcresult.New(func(*struct{}) {})
	c.RegisterSymbolicHotKeyConnectionHotKeyIDSymbolicHotKeyOptionCallbackFunc(connection, id, key, option, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
