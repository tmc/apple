// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [AccessibilityElementColumn] class.
var (
	_AccessibilityElementColumnClass     AccessibilityElementColumnClass
	_AccessibilityElementColumnClassOnce sync.Once
)

func getAccessibilityElementColumnClass() AccessibilityElementColumnClass {
	_AccessibilityElementColumnClassOnce.Do(func() {
		_AccessibilityElementColumnClass = AccessibilityElementColumnClass{class: objc.GetClass("_TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8326AccessibilityElementColumn")}
	})
	return _AccessibilityElementColumnClass
}

// GetAccessibilityElementColumnClass returns the class object for _TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8326AccessibilityElementColumn.
func GetAccessibilityElementColumnClass() AccessibilityElementColumnClass {
	return getAccessibilityElementColumnClass()
}

type AccessibilityElementColumnClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AccessibilityElementColumnClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AccessibilityElementColumnClass) Alloc() AccessibilityElementColumn {
	rv := objc.SendIfResponds[AccessibilityElementColumn](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

type AccessibilityElementColumn struct {
	GanacheGanachePlatformAccessibilityElement
}

// AccessibilityElementColumnFromID constructs a [AccessibilityElementColumn] from an objc.ID.
func AccessibilityElementColumnFromID(id objc.ID) AccessibilityElementColumn {
	return AccessibilityElementColumn{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure AccessibilityElementColumn implements IAccessibilityElementColumn.
var _ IAccessibilityElementColumn = AccessibilityElementColumn{}

// An interface definition for the [AccessibilityElementColumn] class.
type IAccessibilityElementColumn interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (a AccessibilityElementColumn) Init() AccessibilityElementColumn {
	rv := objc.SendIfResponds[AccessibilityElementColumn](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AccessibilityElementColumn) Autorelease() AccessibilityElementColumn {
	rv := objc.SendIfResponds[AccessibilityElementColumn](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAccessibilityElementColumn creates a new AccessibilityElementColumn instance.
func NewAccessibilityElementColumn() AccessibilityElementColumn {
	class := getAccessibilityElementColumnClass()
	rv := objc.SendIfResponds[AccessibilityElementColumn](objc.ID(class.class), objc.Sel("new"))
	return rv
}
