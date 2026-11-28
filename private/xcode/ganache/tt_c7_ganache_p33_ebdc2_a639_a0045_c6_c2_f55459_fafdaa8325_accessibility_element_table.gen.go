// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [C6C2F55459FAFDAA8325AccessibilityElementTable] class.
var (
	_C6C2F55459FAFDAA8325AccessibilityElementTableClass     C6C2F55459FAFDAA8325AccessibilityElementTableClass
	_C6C2F55459FAFDAA8325AccessibilityElementTableClassOnce sync.Once
)

func getC6C2F55459FAFDAA8325AccessibilityElementTableClass() C6C2F55459FAFDAA8325AccessibilityElementTableClass {
	_C6C2F55459FAFDAA8325AccessibilityElementTableClassOnce.Do(func() {
		_C6C2F55459FAFDAA8325AccessibilityElementTableClass = C6C2F55459FAFDAA8325AccessibilityElementTableClass{class: objc.GetClass("_TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8325AccessibilityElementTable")}
	})
	return _C6C2F55459FAFDAA8325AccessibilityElementTableClass
}

// GetC6C2F55459FAFDAA8325AccessibilityElementTableClass returns the class object for _TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8325AccessibilityElementTable.
func GetC6C2F55459FAFDAA8325AccessibilityElementTableClass() C6C2F55459FAFDAA8325AccessibilityElementTableClass {
	return getC6C2F55459FAFDAA8325AccessibilityElementTableClass()
}

type C6C2F55459FAFDAA8325AccessibilityElementTableClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc C6C2F55459FAFDAA8325AccessibilityElementTableClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc C6C2F55459FAFDAA8325AccessibilityElementTableClass) Alloc() C6C2F55459FAFDAA8325AccessibilityElementTable {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementTable](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type C6C2F55459FAFDAA8325AccessibilityElementTable struct {
	GanacheGanachePlatformAccessibilityElement
}

// C6C2F55459FAFDAA8325AccessibilityElementTableFromID constructs a [C6C2F55459FAFDAA8325AccessibilityElementTable] from an objc.ID.
func C6C2F55459FAFDAA8325AccessibilityElementTableFromID(id objc.ID) C6C2F55459FAFDAA8325AccessibilityElementTable {
	return C6C2F55459FAFDAA8325AccessibilityElementTable{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure C6C2F55459FAFDAA8325AccessibilityElementTable implements IC6C2F55459FAFDAA8325AccessibilityElementTable.
var _ IC6C2F55459FAFDAA8325AccessibilityElementTable = C6C2F55459FAFDAA8325AccessibilityElementTable{}

// An interface definition for the [C6C2F55459FAFDAA8325AccessibilityElementTable] class.
type IC6C2F55459FAFDAA8325AccessibilityElementTable interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (c C6C2F55459FAFDAA8325AccessibilityElementTable) Init() C6C2F55459FAFDAA8325AccessibilityElementTable {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementTable](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c C6C2F55459FAFDAA8325AccessibilityElementTable) Autorelease() C6C2F55459FAFDAA8325AccessibilityElementTable {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementTable](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewC6C2F55459FAFDAA8325AccessibilityElementTable creates a new C6C2F55459FAFDAA8325AccessibilityElementTable instance.
func NewC6C2F55459FAFDAA8325AccessibilityElementTable() C6C2F55459FAFDAA8325AccessibilityElementTable {
	class := getC6C2F55459FAFDAA8325AccessibilityElementTableClass()
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325AccessibilityElementTable](objc.ID(class.class), objc.Sel("new"))
	return rv
}
