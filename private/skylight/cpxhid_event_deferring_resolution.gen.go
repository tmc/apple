// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXHIDEventDeferringResolution] class.
var (
	_CPXHIDEventDeferringResolutionClass     CPXHIDEventDeferringResolutionClass
	_CPXHIDEventDeferringResolutionClassOnce sync.Once
)

func getCPXHIDEventDeferringResolutionClass() CPXHIDEventDeferringResolutionClass {
	_CPXHIDEventDeferringResolutionClassOnce.Do(func() {
		_CPXHIDEventDeferringResolutionClass = CPXHIDEventDeferringResolutionClass{class: objc.GetClass("CPXHIDEventDeferringResolution")}
	})
	return _CPXHIDEventDeferringResolutionClass
}

// GetCPXHIDEventDeferringResolutionClass returns the class object for CPXHIDEventDeferringResolution.
func GetCPXHIDEventDeferringResolutionClass() CPXHIDEventDeferringResolutionClass {
	return getCPXHIDEventDeferringResolutionClass()
}

type CPXHIDEventDeferringResolutionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXHIDEventDeferringResolutionClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXHIDEventDeferringResolutionClass) Alloc() CPXHIDEventDeferringResolution {
	rv := objc.SendIfResponds[CPXHIDEventDeferringResolution](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXHIDEventDeferringResolution.ConnectionID]
//   - [CPXHIDEventDeferringResolution.Environment]
//   - [CPXHIDEventDeferringResolution.Pid]
//   - [CPXHIDEventDeferringResolution.ProcessRecord]
//   - [CPXHIDEventDeferringResolution.Token]
//   - [CPXHIDEventDeferringResolution.InitWithProcess]
//   - [CPXHIDEventDeferringResolution.InitWithProcessConnectionID]
//   - [CPXHIDEventDeferringResolution.DebugDescription]
//   - [CPXHIDEventDeferringResolution.Description]
//   - [CPXHIDEventDeferringResolution.Hash]
//   - [CPXHIDEventDeferringResolution.Superclass]
type CPXHIDEventDeferringResolution struct {
	objectivec.Object
}

// CPXHIDEventDeferringResolutionFromID constructs a [CPXHIDEventDeferringResolution] from an objc.ID.
func CPXHIDEventDeferringResolutionFromID(id objc.ID) CPXHIDEventDeferringResolution {
	return CPXHIDEventDeferringResolution{objectivec.Object{ID: id}}
}

// Ensure CPXHIDEventDeferringResolution implements ICPXHIDEventDeferringResolution.
var _ ICPXHIDEventDeferringResolution = CPXHIDEventDeferringResolution{}

// An interface definition for the [CPXHIDEventDeferringResolution] class.
//
// # Methods
//
//   - [ICPXHIDEventDeferringResolution.ConnectionID]
//   - [ICPXHIDEventDeferringResolution.Environment]
//   - [ICPXHIDEventDeferringResolution.Pid]
//   - [ICPXHIDEventDeferringResolution.ProcessRecord]
//   - [ICPXHIDEventDeferringResolution.Token]
//   - [ICPXHIDEventDeferringResolution.InitWithProcess]
//   - [ICPXHIDEventDeferringResolution.InitWithProcessConnectionID]
//   - [ICPXHIDEventDeferringResolution.DebugDescription]
//   - [ICPXHIDEventDeferringResolution.Description]
//   - [ICPXHIDEventDeferringResolution.Hash]
//   - [ICPXHIDEventDeferringResolution.Superclass]
type ICPXHIDEventDeferringResolution interface {
	objectivec.IObject

	// Topic: Methods

	ConnectionID() uint32
	Environment() unsafe.Pointer
	Pid() int32
	ProcessRecord() *CPSProcessRec
	Token() unsafe.Pointer
	InitWithProcess(process *CPSProcessRec) CPXHIDEventDeferringResolution
	InitWithProcessConnectionID(process *CPSProcessRec, id uint32) CPXHIDEventDeferringResolution
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (c CPXHIDEventDeferringResolution) Init() CPXHIDEventDeferringResolution {
	rv := objc.SendIfResponds[CPXHIDEventDeferringResolution](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXHIDEventDeferringResolution) Autorelease() CPXHIDEventDeferringResolution {
	rv := objc.SendIfResponds[CPXHIDEventDeferringResolution](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXHIDEventDeferringResolution creates a new CPXHIDEventDeferringResolution instance.
func NewCPXHIDEventDeferringResolution() CPXHIDEventDeferringResolution {
	class := getCPXHIDEventDeferringResolutionClass()
	rv := objc.SendIfResponds[CPXHIDEventDeferringResolution](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXHIDEventDeferringResolutionWithProcess(process *CPSProcessRec) CPXHIDEventDeferringResolution {
	instance := getCPXHIDEventDeferringResolutionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProcess:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXHIDEventDeferringResolution{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProcess:"), unsafe.Pointer(process))
	return CPXHIDEventDeferringResolutionFromID(rv)
}

func NewCPXHIDEventDeferringResolutionWithProcessConnectionID(process *CPSProcessRec, id uint32) CPXHIDEventDeferringResolution {
	instance := getCPXHIDEventDeferringResolutionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProcess:connectionID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXHIDEventDeferringResolution{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProcess:connectionID:"), unsafe.Pointer(process), id)
	return CPXHIDEventDeferringResolutionFromID(rv)
}

func (c CPXHIDEventDeferringResolution) InitWithProcess(process *CPSProcessRec) CPXHIDEventDeferringResolution {
	rv := objc.SendIfResponds[CPXHIDEventDeferringResolution](c.ID, objc.Sel("initWithProcess:"), unsafe.Pointer(process))
	return rv
}
func (c CPXHIDEventDeferringResolution) InitWithProcessConnectionID(process *CPSProcessRec, id uint32) CPXHIDEventDeferringResolution {
	rv := objc.SendIfResponds[CPXHIDEventDeferringResolution](c.ID, objc.Sel("initWithProcess:connectionID:"), unsafe.Pointer(process), id)
	return rv
}

func (c CPXHIDEventDeferringResolution) ConnectionID() uint32 {
	rv := objc.SendIfResponds[uint32](c.ID, objc.Sel("connectionID"))
	return rv
}
func (c CPXHIDEventDeferringResolution) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXHIDEventDeferringResolution) Description() string {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (c CPXHIDEventDeferringResolution) Environment() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("environment"))
	return rv
}
func (c CPXHIDEventDeferringResolution) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("hash"))
	return rv
}
func (c CPXHIDEventDeferringResolution) Pid() int32 {
	rv := objc.SendIfResponds[int32](c.ID, objc.Sel("pid"))
	return rv
}
func (c CPXHIDEventDeferringResolution) ProcessRecord() *CPSProcessRec {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("processRecord"))
	return (*CPSProcessRec)(rv)
}
func (c CPXHIDEventDeferringResolution) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](c.ID, objc.Sel("superclass"))
	return rv
}
func (c CPXHIDEventDeferringResolution) Token() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](c.ID, objc.Sel("token"))
	return rv
}
