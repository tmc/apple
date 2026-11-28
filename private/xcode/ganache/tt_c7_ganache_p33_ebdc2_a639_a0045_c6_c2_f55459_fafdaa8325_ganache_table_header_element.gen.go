// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [C6C2F55459FAFDAA8325GanacheTableHeaderElement] class.
var (
	_C6C2F55459FAFDAA8325GanacheTableHeaderElementClass     C6C2F55459FAFDAA8325GanacheTableHeaderElementClass
	_C6C2F55459FAFDAA8325GanacheTableHeaderElementClassOnce sync.Once
)

func getC6C2F55459FAFDAA8325GanacheTableHeaderElementClass() C6C2F55459FAFDAA8325GanacheTableHeaderElementClass {
	_C6C2F55459FAFDAA8325GanacheTableHeaderElementClassOnce.Do(func() {
		_C6C2F55459FAFDAA8325GanacheTableHeaderElementClass = C6C2F55459FAFDAA8325GanacheTableHeaderElementClass{class: objc.GetClass("_TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8325GanacheTableHeaderElement")}
	})
	return _C6C2F55459FAFDAA8325GanacheTableHeaderElementClass
}

// GetC6C2F55459FAFDAA8325GanacheTableHeaderElementClass returns the class object for _TtC7GanacheP33_EBDC2A639A0045C6C2F55459FAFDAA8325GanacheTableHeaderElement.
func GetC6C2F55459FAFDAA8325GanacheTableHeaderElementClass() C6C2F55459FAFDAA8325GanacheTableHeaderElementClass {
	return getC6C2F55459FAFDAA8325GanacheTableHeaderElementClass()
}

type C6C2F55459FAFDAA8325GanacheTableHeaderElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc C6C2F55459FAFDAA8325GanacheTableHeaderElementClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc C6C2F55459FAFDAA8325GanacheTableHeaderElementClass) Alloc() C6C2F55459FAFDAA8325GanacheTableHeaderElement {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325GanacheTableHeaderElement](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [C6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnFilterWithNotification]
//   - [C6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnHideOthersWithMenuItem]
//   - [C6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnPinnedWithMenuItem]
//   - [C6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnResetWithMenuItem]
//   - [C6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnVisibleWithMenuItem]
type C6C2F55459FAFDAA8325GanacheTableHeaderElement struct {
	GanacheGanacheElement
}

// C6C2F55459FAFDAA8325GanacheTableHeaderElementFromID constructs a [C6C2F55459FAFDAA8325GanacheTableHeaderElement] from an objc.ID.
func C6C2F55459FAFDAA8325GanacheTableHeaderElementFromID(id objc.ID) C6C2F55459FAFDAA8325GanacheTableHeaderElement {
	return C6C2F55459FAFDAA8325GanacheTableHeaderElement{GanacheGanacheElement: GanacheGanacheElementFromID(id)}
}

// Ensure C6C2F55459FAFDAA8325GanacheTableHeaderElement implements IC6C2F55459FAFDAA8325GanacheTableHeaderElement.
var _ IC6C2F55459FAFDAA8325GanacheTableHeaderElement = C6C2F55459FAFDAA8325GanacheTableHeaderElement{}

// An interface definition for the [C6C2F55459FAFDAA8325GanacheTableHeaderElement] class.
//
// # Methods
//
//   - [IC6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnFilterWithNotification]
//   - [IC6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnHideOthersWithMenuItem]
//   - [IC6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnPinnedWithMenuItem]
//   - [IC6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnResetWithMenuItem]
//   - [IC6C2F55459FAFDAA8325GanacheTableHeaderElement.HandleColumnVisibleWithMenuItem]
type IC6C2F55459FAFDAA8325GanacheTableHeaderElement interface {
	IGanacheGanacheElement

	// Topic: Methods

	HandleColumnFilterWithNotification(notification objectivec.IObject)
	HandleColumnHideOthersWithMenuItem(item objectivec.IObject)
	HandleColumnPinnedWithMenuItem(item objectivec.IObject)
	HandleColumnResetWithMenuItem(item objectivec.IObject)
	HandleColumnVisibleWithMenuItem(item objectivec.IObject)
}

// Autorelease adds the receiver to the current autorelease pool.
func (c C6C2F55459FAFDAA8325GanacheTableHeaderElement) Autorelease() C6C2F55459FAFDAA8325GanacheTableHeaderElement {
	rv := objc.SendIfResponds[C6C2F55459FAFDAA8325GanacheTableHeaderElement](c.ID, objc.Sel("autorelease"))
	return rv
}

func (c C6C2F55459FAFDAA8325GanacheTableHeaderElement) HandleColumnFilterWithNotification(notification objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("handleColumnFilterWithNotification:"), notification)
}
func (c C6C2F55459FAFDAA8325GanacheTableHeaderElement) HandleColumnHideOthersWithMenuItem(item objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("handleColumnHideOthersWithMenuItem:"), item)
}
func (c C6C2F55459FAFDAA8325GanacheTableHeaderElement) HandleColumnPinnedWithMenuItem(item objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("handleColumnPinnedWithMenuItem:"), item)
}
func (c C6C2F55459FAFDAA8325GanacheTableHeaderElement) HandleColumnResetWithMenuItem(item objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("handleColumnResetWithMenuItem:"), item)
}
func (c C6C2F55459FAFDAA8325GanacheTableHeaderElement) HandleColumnVisibleWithMenuItem(item objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("handleColumnVisibleWithMenuItem:"), item)
}
