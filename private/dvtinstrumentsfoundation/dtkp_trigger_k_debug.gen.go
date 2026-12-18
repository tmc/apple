// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPTriggerKDebug] class.
var (
	_DTKPTriggerKDebugClass     DTKPTriggerKDebugClass
	_DTKPTriggerKDebugClassOnce sync.Once
)

func getDTKPTriggerKDebugClass() DTKPTriggerKDebugClass {
	_DTKPTriggerKDebugClassOnce.Do(func() {
		_DTKPTriggerKDebugClass = DTKPTriggerKDebugClass{class: objc.GetClass("DTKPTriggerKDebug")}
	})
	return _DTKPTriggerKDebugClass
}

// GetDTKPTriggerKDebugClass returns the class object for DTKPTriggerKDebug.
func GetDTKPTriggerKDebugClass() DTKPTriggerKDebugClass {
	return getDTKPTriggerKDebugClass()
}

type DTKPTriggerKDebugClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPTriggerKDebugClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPTriggerKDebugClass) Alloc() DTKPTriggerKDebug {
	rv := objc.SendIfResponds[DTKPTriggerKDebug](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPTriggerKDebug.AddCodeSet]
//   - [DTKPTriggerKDebug.ClearCodeSet]
//   - [DTKPTriggerKDebug.CodeSet]
//   - [DTKPTriggerKDebug.EnableClass]
//   - [DTKPTriggerKDebug.EnableClassSubclass]
//   - [DTKPTriggerKDebug.EnableClassSubclassCode]
//   - [DTKPTriggerKDebug.EnableDebugID]
//   - [DTKPTriggerKDebug.FilterMode]
//   - [DTKPTriggerKDebug.SetFilterMode]
type DTKPTriggerKDebug struct {
	DTKPTrigger
}

// DTKPTriggerKDebugFromID constructs a [DTKPTriggerKDebug] from an objc.ID.
func DTKPTriggerKDebugFromID(id objc.ID) DTKPTriggerKDebug {
	return DTKPTriggerKDebug{DTKPTrigger: DTKPTriggerFromID(id)}
}

// Ensure DTKPTriggerKDebug implements IDTKPTriggerKDebug.
var _ IDTKPTriggerKDebug = DTKPTriggerKDebug{}

// An interface definition for the [DTKPTriggerKDebug] class.
//
// # Methods
//
//   - [IDTKPTriggerKDebug.AddCodeSet]
//   - [IDTKPTriggerKDebug.ClearCodeSet]
//   - [IDTKPTriggerKDebug.CodeSet]
//   - [IDTKPTriggerKDebug.EnableClass]
//   - [IDTKPTriggerKDebug.EnableClassSubclass]
//   - [IDTKPTriggerKDebug.EnableClassSubclassCode]
//   - [IDTKPTriggerKDebug.EnableDebugID]
//   - [IDTKPTriggerKDebug.FilterMode]
//   - [IDTKPTriggerKDebug.SetFilterMode]
type IDTKPTriggerKDebug interface {
	IDTKPTrigger

	// Topic: Methods

	AddCodeSet(set objectivec.IObject)
	ClearCodeSet()
	CodeSet() IDTKPKDebugCodeSet
	EnableClass(class byte)
	EnableClassSubclass(class byte, subclass byte)
	EnableClassSubclassCode(class byte, subclass byte, code uint32)
	EnableDebugID(id uint32)
	FilterMode() int32
	SetFilterMode(value int32)
}

// Init initializes the instance.
func (d DTKPTriggerKDebug) Init() DTKPTriggerKDebug {
	rv := objc.SendIfResponds[DTKPTriggerKDebug](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPTriggerKDebug) Autorelease() DTKPTriggerKDebug {
	rv := objc.SendIfResponds[DTKPTriggerKDebug](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPTriggerKDebug creates a new DTKPTriggerKDebug instance.
func NewDTKPTriggerKDebug() DTKPTriggerKDebug {
	class := getDTKPTriggerKDebugClass()
	rv := objc.SendIfResponds[DTKPTriggerKDebug](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTKPTriggerKDebugWithCounterAllocatorProviderRecountConfiguration(provider objectivec.IObject, configuration objectivec.IObject) DTKPTriggerKDebug {
	instance := getDTKPTriggerKDebugClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTKPTriggerKDebug{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCounterAllocatorProvider:recountConfiguration:"), provider, configuration)
	return DTKPTriggerKDebugFromID(rv)
}

func (d DTKPTriggerKDebug) AddCodeSet(set objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addCodeSet:"), set)
}
func (d DTKPTriggerKDebug) ClearCodeSet() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("clearCodeSet"))
}
func (d DTKPTriggerKDebug) EnableClass(class byte) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableClass:"), class)
}
func (d DTKPTriggerKDebug) EnableClassSubclass(class byte, subclass byte) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableClass:subclass:"), class, subclass)
}
func (d DTKPTriggerKDebug) EnableClassSubclassCode(class byte, subclass byte, code uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableClass:subclass:code:"), class, subclass, code)
}
func (d DTKPTriggerKDebug) EnableDebugID(id uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("enableDebugID:"), id)
}

func (d DTKPTriggerKDebug) CodeSet() IDTKPKDebugCodeSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("codeSet"))
	return DTKPKDebugCodeSetFromID(objc.ID(rv))
}
func (d DTKPTriggerKDebug) FilterMode() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("filterMode"))
	return rv
}
func (d DTKPTriggerKDebug) SetFilterMode(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFilterMode:"), value)
}
