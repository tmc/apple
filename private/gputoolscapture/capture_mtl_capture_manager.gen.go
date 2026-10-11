// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMTLCaptureManager] class.
var (
	_CaptureMTLCaptureManagerClass     CaptureMTLCaptureManagerClass
	_CaptureMTLCaptureManagerClassOnce sync.Once
)

func getCaptureMTLCaptureManagerClass() CaptureMTLCaptureManagerClass {
	_CaptureMTLCaptureManagerClassOnce.Do(func() {
		_CaptureMTLCaptureManagerClass = CaptureMTLCaptureManagerClass{class: objc.GetClass("CaptureMTLCaptureManager")}
	})
	return _CaptureMTLCaptureManagerClass
}

// GetCaptureMTLCaptureManagerClass returns the class object for CaptureMTLCaptureManager.
func GetCaptureMTLCaptureManagerClass() CaptureMTLCaptureManagerClass {
	return getCaptureMTLCaptureManagerClass()
}

type CaptureMTLCaptureManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMTLCaptureManagerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMTLCaptureManagerClass) Alloc() CaptureMTLCaptureManager {
	rv := objc.SendIfResponds[CaptureMTLCaptureManager](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMTLCaptureManager.InitWithCaptureContextAndIsToolsManager]
type CaptureMTLCaptureManager struct {
	metal.MTLCaptureManager
}

// CaptureMTLCaptureManagerFromID constructs a [CaptureMTLCaptureManager] from an objc.ID.
func CaptureMTLCaptureManagerFromID(id objc.ID) CaptureMTLCaptureManager {
	return CaptureMTLCaptureManager{MTLCaptureManager: metal.MTLCaptureManagerFromID(id)}
}

// Ensure CaptureMTLCaptureManager implements ICaptureMTLCaptureManager.
var _ ICaptureMTLCaptureManager = CaptureMTLCaptureManager{}

// An interface definition for the [CaptureMTLCaptureManager] class.
//
// # Methods
//
//   - [ICaptureMTLCaptureManager.InitWithCaptureContextAndIsToolsManager]
type ICaptureMTLCaptureManager interface {
	metal.IMTLCaptureManager

	// Topic: Methods

	InitWithCaptureContextAndIsToolsManager(context *uintptr, manager bool) CaptureMTLCaptureManager
}

// Init initializes the instance.
func (c CaptureMTLCaptureManager) Init() CaptureMTLCaptureManager {
	rv := objc.SendIfResponds[CaptureMTLCaptureManager](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMTLCaptureManager) Autorelease() CaptureMTLCaptureManager {
	rv := objc.SendIfResponds[CaptureMTLCaptureManager](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMTLCaptureManager creates a new CaptureMTLCaptureManager instance.
func NewCaptureMTLCaptureManager() CaptureMTLCaptureManager {
	class := getCaptureMTLCaptureManagerClass()
	rv := objc.SendIfResponds[CaptureMTLCaptureManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMTLCaptureManagerWithCaptureContextAndIsToolsManager(context *uintptr, manager bool) CaptureMTLCaptureManager {
	instance := getCaptureMTLCaptureManagerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCaptureContext:andIsToolsManager:"), context, manager)
	return CaptureMTLCaptureManagerFromID(rv)
}

func (c CaptureMTLCaptureManager) InitWithCaptureContextAndIsToolsManager(context *uintptr, manager bool) CaptureMTLCaptureManager {
	rv := objc.SendIfResponds[CaptureMTLCaptureManager](c.ID, objc.Sel("initWithCaptureContext:andIsToolsManager:"), context, manager)
	return rv
}

func (_CaptureMTLCaptureManagerClass CaptureMTLCaptureManagerClass) ToolsCaptureManager() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CaptureMTLCaptureManagerClass.class), objc.Sel("toolsCaptureManager"))
	return objectivec.Object{ID: rv}
}
