// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTPassiveTraceArchiveHandle] class.
var (
	_PTPassiveTraceArchiveHandleClass     PTPassiveTraceArchiveHandleClass
	_PTPassiveTraceArchiveHandleClassOnce sync.Once
)

func getPTPassiveTraceArchiveHandleClass() PTPassiveTraceArchiveHandleClass {
	_PTPassiveTraceArchiveHandleClassOnce.Do(func() {
		_PTPassiveTraceArchiveHandleClass = PTPassiveTraceArchiveHandleClass{class: objc.GetClass("PTPassiveTraceArchiveHandle")}
	})
	return _PTPassiveTraceArchiveHandleClass
}

// GetPTPassiveTraceArchiveHandleClass returns the class object for PTPassiveTraceArchiveHandle.
func GetPTPassiveTraceArchiveHandleClass() PTPassiveTraceArchiveHandleClass {
	return getPTPassiveTraceArchiveHandleClass()
}

type PTPassiveTraceArchiveHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTPassiveTraceArchiveHandleClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTPassiveTraceArchiveHandleClass) Alloc() PTPassiveTraceArchiveHandle {
	rv := objc.SendIfResponds[PTPassiveTraceArchiveHandle](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTPassiveTraceArchiveHandle.SandboxToken]
//   - [PTPassiveTraceArchiveHandle.AarPath]
type PTPassiveTraceArchiveHandle struct {
	objectivec.Object
}

// PTPassiveTraceArchiveHandleFromID constructs a [PTPassiveTraceArchiveHandle] from an objc.ID.
func PTPassiveTraceArchiveHandleFromID(id objc.ID) PTPassiveTraceArchiveHandle {
	return PTPassiveTraceArchiveHandle{objectivec.Object{ID: id}}
}

// Ensure PTPassiveTraceArchiveHandle implements IPTPassiveTraceArchiveHandle.
var _ IPTPassiveTraceArchiveHandle = PTPassiveTraceArchiveHandle{}

// An interface definition for the [PTPassiveTraceArchiveHandle] class.
//
// # Methods
//
//   - [IPTPassiveTraceArchiveHandle.SandboxToken]
//   - [IPTPassiveTraceArchiveHandle.AarPath]
type IPTPassiveTraceArchiveHandle interface {
	objectivec.IObject

	// Topic: Methods

	SandboxToken() int64
	AarPath() string
}

// Init initializes the instance.
func (p PTPassiveTraceArchiveHandle) Init() PTPassiveTraceArchiveHandle {
	rv := objc.SendIfResponds[PTPassiveTraceArchiveHandle](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTPassiveTraceArchiveHandle) Autorelease() PTPassiveTraceArchiveHandle {
	rv := objc.SendIfResponds[PTPassiveTraceArchiveHandle](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTPassiveTraceArchiveHandle creates a new PTPassiveTraceArchiveHandle instance.
func NewPTPassiveTraceArchiveHandle() PTPassiveTraceArchiveHandle {
	class := getPTPassiveTraceArchiveHandleClass()
	rv := objc.SendIfResponds[PTPassiveTraceArchiveHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PTPassiveTraceArchiveHandle) SandboxToken() int64 {
	rv := objc.SendIfResponds[int64](p.ID, objc.Sel("sandboxToken"))
	return rv
}
func (p PTPassiveTraceArchiveHandle) AarPath() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("aarPath"))
	return foundation.NSStringFromID(rv).String()
}
