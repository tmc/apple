// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [AccessibilityBusyIndicator] class.
var (
	_AccessibilityBusyIndicatorClass     AccessibilityBusyIndicatorClass
	_AccessibilityBusyIndicatorClassOnce sync.Once
)

func getAccessibilityBusyIndicatorClass() AccessibilityBusyIndicatorClass {
	_AccessibilityBusyIndicatorClassOnce.Do(func() {
		_AccessibilityBusyIndicatorClass = AccessibilityBusyIndicatorClass{class: objc.GetClass("_TtCC7Ganache21GanacheSpinnerElementP33_996CB2CB3C4CA1A33CA1619E79D9FC8526AccessibilityBusyIndicator")}
	})
	return _AccessibilityBusyIndicatorClass
}

// GetAccessibilityBusyIndicatorClass returns the class object for _TtCC7Ganache21GanacheSpinnerElementP33_996CB2CB3C4CA1A33CA1619E79D9FC8526AccessibilityBusyIndicator.
func GetAccessibilityBusyIndicatorClass() AccessibilityBusyIndicatorClass {
	return getAccessibilityBusyIndicatorClass()
}

type AccessibilityBusyIndicatorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AccessibilityBusyIndicatorClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AccessibilityBusyIndicatorClass) Alloc() AccessibilityBusyIndicator {
	rv := objc.SendIfResponds[AccessibilityBusyIndicator](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

type AccessibilityBusyIndicator struct {
	GanacheGanachePlatformAccessibilityElement
}

// AccessibilityBusyIndicatorFromID constructs a [AccessibilityBusyIndicator] from an objc.ID.
func AccessibilityBusyIndicatorFromID(id objc.ID) AccessibilityBusyIndicator {
	return AccessibilityBusyIndicator{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure AccessibilityBusyIndicator implements IAccessibilityBusyIndicator.
var _ IAccessibilityBusyIndicator = AccessibilityBusyIndicator{}

// An interface definition for the [AccessibilityBusyIndicator] class.
type IAccessibilityBusyIndicator interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (a AccessibilityBusyIndicator) Init() AccessibilityBusyIndicator {
	rv := objc.SendIfResponds[AccessibilityBusyIndicator](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AccessibilityBusyIndicator) Autorelease() AccessibilityBusyIndicator {
	rv := objc.SendIfResponds[AccessibilityBusyIndicator](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAccessibilityBusyIndicator creates a new AccessibilityBusyIndicator instance.
func NewAccessibilityBusyIndicator() AccessibilityBusyIndicator {
	class := getAccessibilityBusyIndicatorClass()
	rv := objc.SendIfResponds[AccessibilityBusyIndicator](objc.ID(class.class), objc.Sel("new"))
	return rv
}
