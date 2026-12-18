// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/iokit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLIOHIDOperatorComposition] class.
var (
	_PLIOHIDOperatorCompositionClass     PLIOHIDOperatorCompositionClass
	_PLIOHIDOperatorCompositionClassOnce sync.Once
)

func getPLIOHIDOperatorCompositionClass() PLIOHIDOperatorCompositionClass {
	_PLIOHIDOperatorCompositionClassOnce.Do(func() {
		_PLIOHIDOperatorCompositionClass = PLIOHIDOperatorCompositionClass{class: objc.GetClass("PLIOHIDOperatorComposition")}
	})
	return _PLIOHIDOperatorCompositionClass
}

// GetPLIOHIDOperatorCompositionClass returns the class object for PLIOHIDOperatorComposition.
func GetPLIOHIDOperatorCompositionClass() PLIOHIDOperatorCompositionClass {
	return getPLIOHIDOperatorCompositionClass()
}

type PLIOHIDOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLIOHIDOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLIOHIDOperatorCompositionClass) Alloc() PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLIOHIDOperatorComposition.DictionaryForKey]
//   - [PLIOHIDOperatorComposition.DoubleForKey]
//   - [PLIOHIDOperatorComposition.EventSystemClient]
//   - [PLIOHIDOperatorComposition.SetEventSystemClient]
//   - [PLIOHIDOperatorComposition.Operator]
//   - [PLIOHIDOperatorComposition.SetOperator]
//   - [PLIOHIDOperatorComposition.ServiceClients]
//   - [PLIOHIDOperatorComposition.SetServiceClients]
//   - [PLIOHIDOperatorComposition.ServiceName]
//   - [PLIOHIDOperatorComposition.SetServiceName]
//   - [PLIOHIDOperatorComposition.SetOperatorBlock]
//   - [PLIOHIDOperatorComposition.InitWithOperatorForService]
//   - [PLIOHIDOperatorComposition.InitWithOperatorForServiceWithBlock]
type PLIOHIDOperatorComposition struct {
	objectivec.Object
}

// PLIOHIDOperatorCompositionFromID constructs a [PLIOHIDOperatorComposition] from an objc.ID.
func PLIOHIDOperatorCompositionFromID(id objc.ID) PLIOHIDOperatorComposition {
	return PLIOHIDOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLIOHIDOperatorComposition implements IPLIOHIDOperatorComposition.
var _ IPLIOHIDOperatorComposition = PLIOHIDOperatorComposition{}

// An interface definition for the [PLIOHIDOperatorComposition] class.
//
// # Methods
//
//   - [IPLIOHIDOperatorComposition.DictionaryForKey]
//   - [IPLIOHIDOperatorComposition.DoubleForKey]
//   - [IPLIOHIDOperatorComposition.EventSystemClient]
//   - [IPLIOHIDOperatorComposition.SetEventSystemClient]
//   - [IPLIOHIDOperatorComposition.Operator]
//   - [IPLIOHIDOperatorComposition.SetOperator]
//   - [IPLIOHIDOperatorComposition.ServiceClients]
//   - [IPLIOHIDOperatorComposition.SetServiceClients]
//   - [IPLIOHIDOperatorComposition.ServiceName]
//   - [IPLIOHIDOperatorComposition.SetServiceName]
//   - [IPLIOHIDOperatorComposition.SetOperatorBlock]
//   - [IPLIOHIDOperatorComposition.InitWithOperatorForService]
//   - [IPLIOHIDOperatorComposition.InitWithOperatorForServiceWithBlock]
type IPLIOHIDOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	DictionaryForKey(key objectivec.IObject) objectivec.IObject
	DoubleForKey(key objectivec.IObject) float64
	EventSystemClient() iokit.IOHIDEventSystemClientRef
	SetEventSystemClient(value iokit.IOHIDEventSystemClientRef)
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	ServiceClients() foundation.INSArray
	SetServiceClients(value foundation.INSArray)
	ServiceName() string
	SetServiceName(value string)
	SetOperatorBlock(block VoidHandler)
	InitWithOperatorForService(operator objectivec.IObject, service objectivec.IObject) PLIOHIDOperatorComposition
	InitWithOperatorForServiceWithBlock(operator objectivec.IObject, service objectivec.IObject, block VoidHandler) PLIOHIDOperatorComposition
}

// Init initializes the instance.
func (p PLIOHIDOperatorComposition) Init() PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLIOHIDOperatorComposition) Autorelease() PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLIOHIDOperatorComposition creates a new PLIOHIDOperatorComposition instance.
func NewPLIOHIDOperatorComposition() PLIOHIDOperatorComposition {
	class := getPLIOHIDOperatorCompositionClass()
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLIOHIDOperatorCompositionWithOperatorForService(operator objectivec.IObject, service objectivec.IObject) PLIOHIDOperatorComposition {
	instance := getPLIOHIDOperatorCompositionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOperator:forService:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLIOHIDOperatorComposition{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOperator:forService:"), operator, service)
	return PLIOHIDOperatorCompositionFromID(rv)
}

func (p PLIOHIDOperatorComposition) DictionaryForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("dictionaryForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (p PLIOHIDOperatorComposition) DoubleForKey(key objectivec.IObject) float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("doubleForKey:"), key)
	return rv
}

var _pliohidoperatorcomposition_setoperatorblock_p0_key byte

func (p PLIOHIDOperatorComposition) SetOperatorBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), _block0)
}
func (p PLIOHIDOperatorComposition) InitWithOperatorForService(operator objectivec.IObject, service objectivec.IObject) PLIOHIDOperatorComposition {
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:"), operator, service)
	return rv
}
func (p PLIOHIDOperatorComposition) InitWithOperatorForServiceWithBlock(operator objectivec.IObject, service objectivec.IObject, block VoidHandler) PLIOHIDOperatorComposition {
	_block2, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLIOHIDOperatorComposition](p.ID, objc.Sel("initWithOperator:forService:withBlock:"), operator, service, _block2)
	return rv
}

func (p PLIOHIDOperatorComposition) EventSystemClient() iokit.IOHIDEventSystemClientRef {
	rv := objc.SendIfResponds[iokit.IOHIDEventSystemClientRef](p.ID, objc.Sel("eventSystemClient"))
	return iokit.IOHIDEventSystemClientRef(rv)
}
func (p PLIOHIDOperatorComposition) SetEventSystemClient(value iokit.IOHIDEventSystemClientRef) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEventSystemClient:"), value)
}
func (p PLIOHIDOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLIOHIDOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}
func (p PLIOHIDOperatorComposition) ServiceClients() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceClients"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (p PLIOHIDOperatorComposition) SetServiceClients(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceClients:"), value)
}
func (p PLIOHIDOperatorComposition) ServiceName() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("serviceName"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLIOHIDOperatorComposition) SetServiceName(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServiceName:"), objc.String(value))
}

// SetOperatorBlockSync is a synchronous wrapper around [PLIOHIDOperatorComposition.SetOperatorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLIOHIDOperatorComposition) SetOperatorBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	p.SetOperatorBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithOperatorForServiceWithBlockSync is a synchronous wrapper around [PLIOHIDOperatorComposition.InitWithOperatorForServiceWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLIOHIDOperatorComposition) InitWithOperatorForServiceWithBlockSync(ctx context.Context, operator objectivec.IObject, service objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorForServiceWithBlock(operator, service, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
