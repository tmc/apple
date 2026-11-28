// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [C6C2F55459FAFDAA8325AccessibilityElementGroup] class.
var (
	_C6C2F55459FAFDAA8325AccessibilityElementGroupClass     C6C2F55459FAFDAA8325AccessibilityElementGroupClass
	_C6C2F55459FAFDAA8325AccessibilityElementGroupClassOnce sync.Once
)

func getC6C2F55459FAFDAA8325AccessibilityElementGroupClass() C6C2F55459FAFDAA8325AccessibilityElementGroupClass {
	_C6C2F55459FAFDAA8325AccessibilityElementGroupClassOnce.Do(func() {
		_C6C2F55459FAFDAA8325AccessibilityElementGroupClass = C6C2F55459FAFDAA8325AccessibilityElementGroupClass{class: objc.GetClass("_TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8325AccessibilityElementGroup")}
	})
	return _C6C2F55459FAFDAA8325AccessibilityElementGroupClass
}

// GetC6C2F55459FAFDAA8325AccessibilityElementGroupClass returns the class object for _TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8325AccessibilityElementGroup.
func GetC6C2F55459FAFDAA8325AccessibilityElementGroupClass() C6C2F55459FAFDAA8325AccessibilityElementGroupClass {
	return getC6C2F55459FAFDAA8325AccessibilityElementGroupClass()
}

type C6C2F55459FAFDAA8325AccessibilityElementGroupClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc C6C2F55459FAFDAA8325AccessibilityElementGroupClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc C6C2F55459FAFDAA8325AccessibilityElementGroupClass) Alloc() C6C2F55459FAFDAA8325AccessibilityElementGroup {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementGroup](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type C6C2F55459FAFDAA8325AccessibilityElementGroup struct {
	GanacheGanachePlatformAccessibilityElement
}

// C6C2F55459FAFDAA8325AccessibilityElementGroupFromID constructs a [C6C2F55459FAFDAA8325AccessibilityElementGroup] from an objc.ID.
func C6C2F55459FAFDAA8325AccessibilityElementGroupFromID(id objc.ID) C6C2F55459FAFDAA8325AccessibilityElementGroup {
	return C6C2F55459FAFDAA8325AccessibilityElementGroup{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure C6C2F55459FAFDAA8325AccessibilityElementGroup implements IC6C2F55459FAFDAA8325AccessibilityElementGroup.
var _ IC6C2F55459FAFDAA8325AccessibilityElementGroup = C6C2F55459FAFDAA8325AccessibilityElementGroup{}

// An interface definition for the [C6C2F55459FAFDAA8325AccessibilityElementGroup] class.
type IC6C2F55459FAFDAA8325AccessibilityElementGroup interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (c C6C2F55459FAFDAA8325AccessibilityElementGroup) Init() C6C2F55459FAFDAA8325AccessibilityElementGroup {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementGroup](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c C6C2F55459FAFDAA8325AccessibilityElementGroup) Autorelease() C6C2F55459FAFDAA8325AccessibilityElementGroup {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementGroup](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewC6C2F55459FAFDAA8325AccessibilityElementGroup creates a new C6C2F55459FAFDAA8325AccessibilityElementGroup instance.
func NewC6C2F55459FAFDAA8325AccessibilityElementGroup() C6C2F55459FAFDAA8325AccessibilityElementGroup {
	class := getC6C2F55459FAFDAA8325AccessibilityElementGroupClass()
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementGroup](objc.ID(class.class), objc.Sel("new"))
	return rv
}
