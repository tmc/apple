// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/iokit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLHIDEventOperatorComposition] class.
var (
	_PLHIDEventOperatorCompositionClass     PLHIDEventOperatorCompositionClass
	_PLHIDEventOperatorCompositionClassOnce sync.Once
)

func getPLHIDEventOperatorCompositionClass() PLHIDEventOperatorCompositionClass {
	_PLHIDEventOperatorCompositionClassOnce.Do(func() {
		_PLHIDEventOperatorCompositionClass = PLHIDEventOperatorCompositionClass{class: objc.GetClass("PLHIDEventOperatorComposition")}
	})
	return _PLHIDEventOperatorCompositionClass
}

// GetPLHIDEventOperatorCompositionClass returns the class object for PLHIDEventOperatorComposition.
func GetPLHIDEventOperatorCompositionClass() PLHIDEventOperatorCompositionClass {
	return getPLHIDEventOperatorCompositionClass()
}

type PLHIDEventOperatorCompositionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLHIDEventOperatorCompositionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLHIDEventOperatorCompositionClass) Alloc() PLHIDEventOperatorComposition {
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLHIDEventOperatorComposition.EventSystemClient]
//   - [PLHIDEventOperatorComposition.SetEventSystemClient]
//   - [PLHIDEventOperatorComposition.HandleEvent]
//   - [PLHIDEventOperatorComposition.Operator]
//   - [PLHIDEventOperatorComposition.SetOperator]
//   - [PLHIDEventOperatorComposition.SetOperatorBlock]
//   - [PLHIDEventOperatorComposition.InitWithOperatorForUsagePageAndUsageWithBlock]
type PLHIDEventOperatorComposition struct {
	objectivec.Object
}

// PLHIDEventOperatorCompositionFromID constructs a [PLHIDEventOperatorComposition] from an objc.ID.
func PLHIDEventOperatorCompositionFromID(id objc.ID) PLHIDEventOperatorComposition {
	return PLHIDEventOperatorComposition{objectivec.Object{ID: id}}
}

// Ensure PLHIDEventOperatorComposition implements IPLHIDEventOperatorComposition.
var _ IPLHIDEventOperatorComposition = PLHIDEventOperatorComposition{}

// An interface definition for the [PLHIDEventOperatorComposition] class.
//
// # Methods
//
//   - [IPLHIDEventOperatorComposition.EventSystemClient]
//   - [IPLHIDEventOperatorComposition.SetEventSystemClient]
//   - [IPLHIDEventOperatorComposition.HandleEvent]
//   - [IPLHIDEventOperatorComposition.Operator]
//   - [IPLHIDEventOperatorComposition.SetOperator]
//   - [IPLHIDEventOperatorComposition.SetOperatorBlock]
//   - [IPLHIDEventOperatorComposition.InitWithOperatorForUsagePageAndUsageWithBlock]
type IPLHIDEventOperatorComposition interface {
	objectivec.IObject

	// Topic: Methods

	EventSystemClient() iokit.IOHIDEventSystemClientRef
	SetEventSystemClient(value iokit.IOHIDEventSystemClientRef)
	HandleEvent(event uintptr)
	Operator() IPLOperator
	SetOperator(value IPLOperator)
	SetOperatorBlock(block VoidHandler)
	InitWithOperatorForUsagePageAndUsageWithBlock(operator objectivec.IObject, page uint64, usage uint64, block VoidHandler) PLHIDEventOperatorComposition
}

// Init initializes the instance.
func (p PLHIDEventOperatorComposition) Init() PLHIDEventOperatorComposition {
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLHIDEventOperatorComposition) Autorelease() PLHIDEventOperatorComposition {
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLHIDEventOperatorComposition creates a new PLHIDEventOperatorComposition instance.
func NewPLHIDEventOperatorComposition() PLHIDEventOperatorComposition {
	class := getPLHIDEventOperatorCompositionClass()
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLHIDEventOperatorComposition) HandleEvent(event uintptr) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleEvent:"), event)
}

var _plhideventoperatorcomposition_setoperatorblock_p0_key byte

func (p PLHIDEventOperatorComposition) SetOperatorBlock(block VoidHandler) {
	_block0, _ := NewVoidBlock(block)
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperatorBlock:"), _block0)
}
func (p PLHIDEventOperatorComposition) InitWithOperatorForUsagePageAndUsageWithBlock(operator objectivec.IObject, page uint64, usage uint64, block VoidHandler) PLHIDEventOperatorComposition {
	_block3, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PLHIDEventOperatorComposition](p.ID, objc.Sel("initWithOperator:forUsagePage:andUsage:withBlock:"), operator, page, usage, _block3)
	return rv
}

func (p PLHIDEventOperatorComposition) EventSystemClient() iokit.IOHIDEventSystemClientRef {
	rv := objc.SendIfResponds[iokit.IOHIDEventSystemClientRef](p.ID, objc.Sel("eventSystemClient"))
	return iokit.IOHIDEventSystemClientRef(rv)
}
func (p PLHIDEventOperatorComposition) SetEventSystemClient(value iokit.IOHIDEventSystemClientRef) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setEventSystemClient:"), value)
}
func (p PLHIDEventOperatorComposition) Operator() IPLOperator {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("operator"))
	return PLOperatorFromID(objc.ID(rv))
}
func (p PLHIDEventOperatorComposition) SetOperator(value IPLOperator) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setOperator:"), value)
}

// SetOperatorBlockSync is a synchronous wrapper around [PLHIDEventOperatorComposition.SetOperatorBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLHIDEventOperatorComposition) SetOperatorBlockSync(ctx context.Context) error {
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

// InitWithOperatorForUsagePageAndUsageWithBlockSync is a synchronous wrapper around [PLHIDEventOperatorComposition.InitWithOperatorForUsagePageAndUsageWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLHIDEventOperatorComposition) InitWithOperatorForUsagePageAndUsageWithBlockSync(ctx context.Context, operator objectivec.IObject, page uint64, usage uint64) error {
	done := make(chan struct{}, 1)
	p.InitWithOperatorForUsagePageAndUsageWithBlock(operator, page, usage, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
