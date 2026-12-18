// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXKeyboardEventProcessingExtras] class.
var (
	_CPXKeyboardEventProcessingExtrasClass     CPXKeyboardEventProcessingExtrasClass
	_CPXKeyboardEventProcessingExtrasClassOnce sync.Once
)

func getCPXKeyboardEventProcessingExtrasClass() CPXKeyboardEventProcessingExtrasClass {
	_CPXKeyboardEventProcessingExtrasClassOnce.Do(func() {
		_CPXKeyboardEventProcessingExtrasClass = CPXKeyboardEventProcessingExtrasClass{class: objc.GetClass("CPXKeyboardEventProcessingExtras")}
	})
	return _CPXKeyboardEventProcessingExtrasClass
}

// GetCPXKeyboardEventProcessingExtrasClass returns the class object for CPXKeyboardEventProcessingExtras.
func GetCPXKeyboardEventProcessingExtrasClass() CPXKeyboardEventProcessingExtrasClass {
	return getCPXKeyboardEventProcessingExtrasClass()
}

type CPXKeyboardEventProcessingExtrasClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXKeyboardEventProcessingExtrasClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXKeyboardEventProcessingExtrasClass) Alloc() CPXKeyboardEventProcessingExtras {
	rv := objc.SendIfResponds[CPXKeyboardEventProcessingExtras](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXKeyboardEventProcessingExtras.AppendDescriptionToStream]
//   - [CPXKeyboardEventProcessingExtras.ApplyToEvent]
//   - [CPXKeyboardEventProcessingExtras.MainDisplayHeight]
//   - [CPXKeyboardEventProcessingExtras.Window]
//   - [CPXKeyboardEventProcessingExtras.WindowHeight]
//   - [CPXKeyboardEventProcessingExtras.InitWithWindowWindowHeightMainDisplayHeight]
//   - [CPXKeyboardEventProcessingExtras.DebugDescription]
//   - [CPXKeyboardEventProcessingExtras.Description]
//   - [CPXKeyboardEventProcessingExtras.Hash]
//   - [CPXKeyboardEventProcessingExtras.Superclass]
type CPXKeyboardEventProcessingExtras struct {
	objectivec.Object
}

// CPXKeyboardEventProcessingExtrasFromID constructs a [CPXKeyboardEventProcessingExtras] from an objc.ID.
func CPXKeyboardEventProcessingExtrasFromID(id objc.ID) CPXKeyboardEventProcessingExtras {
	return CPXKeyboardEventProcessingExtras{objectivec.Object{ID: id}}
}

// Ensure CPXKeyboardEventProcessingExtras implements ICPXKeyboardEventProcessingExtras.
var _ ICPXKeyboardEventProcessingExtras = CPXKeyboardEventProcessingExtras{}

// An interface definition for the [CPXKeyboardEventProcessingExtras] class.
//
// # Methods
//
//   - [ICPXKeyboardEventProcessingExtras.AppendDescriptionToStream]
//   - [ICPXKeyboardEventProcessingExtras.ApplyToEvent]
//   - [ICPXKeyboardEventProcessingExtras.MainDisplayHeight]
//   - [ICPXKeyboardEventProcessingExtras.Window]
//   - [ICPXKeyboardEventProcessingExtras.WindowHeight]
//   - [ICPXKeyboardEventProcessingExtras.InitWithWindowWindowHeightMainDisplayHeight]
//   - [ICPXKeyboardEventProcessingExtras.DebugDescription]
//   - [ICPXKeyboardEventProcessingExtras.Description]
//   - [ICPXKeyboardEventProcessingExtras.Hash]
//   - [ICPXKeyboardEventProcessingExtras.Superclass]
type ICPXKeyboardEventProcessingExtras interface {
	objectivec.IObject

	// Topic: Methods

	AppendDescriptionToStream(stream objectivec.IObject)
	ApplyToEvent(event *SLSEventRecord)
	MainDisplayHeight() uint16
	Window() uint32
	WindowHeight() uint16
	InitWithWindowWindowHeightMainDisplayHeight(window uint32, height uint16, height2 uint16) CPXKeyboardEventProcessingExtras
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CPXKeyboardEventProcessingExtras) Init() CPXKeyboardEventProcessingExtras {
	rv := objc.SendIfResponds[CPXKeyboardEventProcessingExtras](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXKeyboardEventProcessingExtras) Autorelease() CPXKeyboardEventProcessingExtras {
	rv := objc.SendIfResponds[CPXKeyboardEventProcessingExtras](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXKeyboardEventProcessingExtras creates a new CPXKeyboardEventProcessingExtras instance.
func NewCPXKeyboardEventProcessingExtras() CPXKeyboardEventProcessingExtras {
	class := getCPXKeyboardEventProcessingExtrasClass()
	rv := objc.SendIfResponds[CPXKeyboardEventProcessingExtras](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXKeyboardEventProcessingExtrasWithWindowWindowHeightMainDisplayHeight(window uint32, height uint16, height2 uint16) CPXKeyboardEventProcessingExtras {
	instance := getCPXKeyboardEventProcessingExtrasClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithWindow:windowHeight:mainDisplayHeight:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXKeyboardEventProcessingExtras{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWindow:windowHeight:mainDisplayHeight:"), window, height, height2)
	return CPXKeyboardEventProcessingExtrasFromID(rv)
}

func (c CPXKeyboardEventProcessingExtras) AppendDescriptionToStream(stream objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("appendDescriptionToStream:"), stream)
}
func (c CPXKeyboardEventProcessingExtras) ApplyToEvent(event *SLSEventRecord) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("applyToEvent:"), unsafe.Pointer(event))
}
func (c CPXKeyboardEventProcessingExtras) InitWithWindowWindowHeightMainDisplayHeight(window uint32, height uint16, height2 uint16) CPXKeyboardEventProcessingExtras {
	rv := objc.SendIfResponds[CPXKeyboardEventProcessingExtras](c.ID, objc.Sel("initWithWindow:windowHeight:mainDisplayHeight:"), window, height, height2)
	return rv
}

func (c CPXKeyboardEventProcessingExtras) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXKeyboardEventProcessingExtras) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXKeyboardEventProcessingExtras) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CPXKeyboardEventProcessingExtras) MainDisplayHeight() uint16 {
	rv := objc.SendIfResponds[uint16](c.ID, objc.Sel("mainDisplayHeight"))
	return rv
}
func (c CPXKeyboardEventProcessingExtras) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CPXKeyboardEventProcessingExtras) Window() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("window"))
	return rv
}
func (c CPXKeyboardEventProcessingExtras) WindowHeight() uint16 {
	rv := objc.SendIfResponds[uint16](c.ID, objc.Sel("windowHeight"))
	return rv
}
