// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DisplayLinkCallbackTarget] class.
var (
	_DisplayLinkCallbackTargetClass     DisplayLinkCallbackTargetClass
	_DisplayLinkCallbackTargetClassOnce sync.Once
)

func getDisplayLinkCallbackTargetClass() DisplayLinkCallbackTargetClass {
	_DisplayLinkCallbackTargetClassOnce.Do(func() {
		_DisplayLinkCallbackTargetClass = DisplayLinkCallbackTargetClass{class: objc.GetClass("_TtCFC7Ganache20GanacheCADisplayLinkP33_35CF63DEF466FDAFAED6CAB4FDC3F8DA31resetCurrentDisplayLinkIfNeededFT_T_L_25DisplayLinkCallbackTarget")}
	})
	return _DisplayLinkCallbackTargetClass
}

// GetDisplayLinkCallbackTargetClass returns the class object for _TtCFC7Ganache20GanacheCADisplayLinkP33_35CF63DEF466FDAFAED6CAB4FDC3F8DA31resetCurrentDisplayLinkIfNeededFT_T_L_25DisplayLinkCallbackTarget.
func GetDisplayLinkCallbackTargetClass() DisplayLinkCallbackTargetClass {
	return getDisplayLinkCallbackTargetClass()
}

type DisplayLinkCallbackTargetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DisplayLinkCallbackTargetClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DisplayLinkCallbackTargetClass) Alloc() DisplayLinkCallbackTarget {
	rv := objc.SendIfResponds[DisplayLinkCallbackTarget](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DisplayLinkCallbackTarget.DisplayLinkCallbackWithDisplayLink]
type DisplayLinkCallbackTarget struct {
	objectivec.Object
}

// DisplayLinkCallbackTargetFromID constructs a [DisplayLinkCallbackTarget] from an objc.ID.
func DisplayLinkCallbackTargetFromID(id objc.ID) DisplayLinkCallbackTarget {
	return DisplayLinkCallbackTarget{objectivec.Object{ID: id}}
}

// Ensure DisplayLinkCallbackTarget implements IDisplayLinkCallbackTarget.
var _ IDisplayLinkCallbackTarget = DisplayLinkCallbackTarget{}

// An interface definition for the [DisplayLinkCallbackTarget] class.
//
// # Methods
//
//   - [IDisplayLinkCallbackTarget.DisplayLinkCallbackWithDisplayLink]
type IDisplayLinkCallbackTarget interface {
	objectivec.IObject

	// Topic: Methods

	DisplayLinkCallbackWithDisplayLink(link objectivec.IObject)
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DisplayLinkCallbackTarget) Autorelease() DisplayLinkCallbackTarget {
	rv := objc.SendIfResponds[DisplayLinkCallbackTarget](d.ID, objc.Sel("autorelease"))
	return rv
}

func (d DisplayLinkCallbackTarget) DisplayLinkCallbackWithDisplayLink(link objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("displayLinkCallbackWithDisplayLink:"), link)
}
