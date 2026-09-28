// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSInputManager] class.
var (
	_NSInputManagerClass     NSInputManagerClass
	_NSInputManagerClassOnce sync.Once
)

func getNSInputManagerClass() NSInputManagerClass {
	_NSInputManagerClassOnce.Do(func() {
		_NSInputManagerClass = NSInputManagerClass{class: objc.GetClass("NSInputManager")}
	})
	return _NSInputManagerClass
}

// GetNSInputManagerClass returns the class object for NSInputManager.
func GetNSInputManagerClass() NSInputManagerClass {
	return getNSInputManagerClass()
}

type NSInputManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSInputManagerClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSInputManagerClass) Alloc() NSInputManager {
	rv := objc.Send[NSInputManager](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// See: https://developer.apple.com/documentation/AppKit/NSInputManager
type NSInputManager struct {
	objectivec.Object
}

// NSInputManagerFromID constructs a [NSInputManager] from an objc.ID.
func NSInputManagerFromID(id objc.ID) NSInputManager {
	return NSInputManager{objectivec.Object{ID: id}}
}

// NOTE: NSInputManager adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSInputManager] class.
//
// See: https://developer.apple.com/documentation/AppKit/NSInputManager
type INSInputManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (i NSInputManager) Init() NSInputManager {
	rv := objc.Send[NSInputManager](i.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (i NSInputManager) Autorelease() NSInputManager {
	rv := objc.Send[NSInputManager](i.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSInputManager creates a new NSInputManager instance.
func NewNSInputManager() NSInputManager {
	class := getNSInputManagerClass()
	rv := objc.Send[NSInputManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSInputManager] instead.
//
//go:fix inline
func NewInputManager() NSInputManager {
	return NewNSInputManager()
}

// See: https://developer.apple.com/documentation/AppKit/NSInputManager/initWithName:host:
func NewNSInputManagerWithNameHost(inputServerName string, hostName string) NSInputManager {
	instance := getNSInputManagerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithName:host:"), objc.String(inputServerName), objc.String(hostName))
	return NSInputManagerFromID(rv)
}

// Deprecated: Use [NewNSInputManagerWithNameHost] instead.
//
//go:fix inline
func NewInputManagerWithNameHost(inputServerName string, hostName string) NSInputManager {
	return NewNSInputManagerWithNameHost(inputServerName, hostName)
}

// Protocol methods for NSTextInput
