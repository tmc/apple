// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [AccessibilityElementRow] class.
var (
	_AccessibilityElementRowClass     AccessibilityElementRowClass
	_AccessibilityElementRowClassOnce sync.Once
)

func getAccessibilityElementRowClass() AccessibilityElementRowClass {
	_AccessibilityElementRowClassOnce.Do(func() {
		_AccessibilityElementRowClass = AccessibilityElementRowClass{class: objc.GetClass("_TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8323AccessibilityElementRow")}
	})
	return _AccessibilityElementRowClass
}

// GetAccessibilityElementRowClass returns the class object for _TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8323AccessibilityElementRow.
func GetAccessibilityElementRowClass() AccessibilityElementRowClass {
	return getAccessibilityElementRowClass()
}

type AccessibilityElementRowClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AccessibilityElementRowClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AccessibilityElementRowClass) Alloc() AccessibilityElementRow {
	rv := objc.SendIfResponds[AccessibilityElementRow](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

type AccessibilityElementRow struct {
	GanacheGanachePlatformAccessibilityElement
}

// AccessibilityElementRowFromID constructs a [AccessibilityElementRow] from an objc.ID.
func AccessibilityElementRowFromID(id objc.ID) AccessibilityElementRow {
	return AccessibilityElementRow{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure AccessibilityElementRow implements IAccessibilityElementRow.
var _ IAccessibilityElementRow = AccessibilityElementRow{}

// An interface definition for the [AccessibilityElementRow] class.
type IAccessibilityElementRow interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (a AccessibilityElementRow) Init() AccessibilityElementRow {
	rv := objc.SendIfResponds[AccessibilityElementRow](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AccessibilityElementRow) Autorelease() AccessibilityElementRow {
	rv := objc.SendIfResponds[AccessibilityElementRow](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAccessibilityElementRow creates a new AccessibilityElementRow instance.
func NewAccessibilityElementRow() AccessibilityElementRow {
	class := getAccessibilityElementRowClass()
	rv := objc.SendIfResponds[AccessibilityElementRow](objc.ID(class.class), objc.Sel("new"))
	return rv
}
