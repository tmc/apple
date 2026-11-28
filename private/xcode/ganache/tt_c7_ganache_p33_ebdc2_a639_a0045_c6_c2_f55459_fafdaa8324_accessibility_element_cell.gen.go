// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [AccessibilityElementCell] class.
var (
	_AccessibilityElementCellClass     AccessibilityElementCellClass
	_AccessibilityElementCellClassOnce sync.Once
)

func getAccessibilityElementCellClass() AccessibilityElementCellClass {
	_AccessibilityElementCellClassOnce.Do(func() {
		_AccessibilityElementCellClass = AccessibilityElementCellClass{class: objc.GetClass("_TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8324AccessibilityElementCell")}
	})
	return _AccessibilityElementCellClass
}

// GetAccessibilityElementCellClass returns the class object for _TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8324AccessibilityElementCell.
func GetAccessibilityElementCellClass() AccessibilityElementCellClass {
	return getAccessibilityElementCellClass()
}

type AccessibilityElementCellClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AccessibilityElementCellClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AccessibilityElementCellClass) Alloc() AccessibilityElementCell {
	rv := objc.SendIfResponds[AccessibilityElementCell](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

type AccessibilityElementCell struct {
	GanacheGanachePlatformAccessibilityElement
}

// AccessibilityElementCellFromID constructs a [AccessibilityElementCell] from an objc.ID.
func AccessibilityElementCellFromID(id objc.ID) AccessibilityElementCell {
	return AccessibilityElementCell{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure AccessibilityElementCell implements IAccessibilityElementCell.
var _ IAccessibilityElementCell = AccessibilityElementCell{}

// An interface definition for the [AccessibilityElementCell] class.
type IAccessibilityElementCell interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (a AccessibilityElementCell) Init() AccessibilityElementCell {
	rv := objc.SendIfResponds[AccessibilityElementCell](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AccessibilityElementCell) Autorelease() AccessibilityElementCell {
	rv := objc.SendIfResponds[AccessibilityElementCell](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAccessibilityElementCell creates a new AccessibilityElementCell instance.
func NewAccessibilityElementCell() AccessibilityElementCell {
	class := getAccessibilityElementCellClass()
	rv := objc.SendIfResponds[AccessibilityElementCell](objc.ID(class.class), objc.Sel("new"))
	return rv
}
