// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUDomtreeName] class.
var (
	_DvtVMUDomtreeNameClass     DvtVMUDomtreeNameClass
	_DvtVMUDomtreeNameClassOnce sync.Once
)

func getDvtVMUDomtreeNameClass() DvtVMUDomtreeNameClass {
	_DvtVMUDomtreeNameClassOnce.Do(func() {
		_DvtVMUDomtreeNameClass = DvtVMUDomtreeNameClass{class: objc.GetClass("DVT_VMUDomtreeName")}
	})
	return _DvtVMUDomtreeNameClass
}

// GetDvtVMUDomtreeNameClass returns the class object for DVT_VMUDomtreeName.
func GetDvtVMUDomtreeNameClass() DvtVMUDomtreeNameClass {
	return getDvtVMUDomtreeNameClass()
}

type DvtVMUDomtreeNameClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUDomtreeNameClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUDomtreeNameClass) Alloc() DvtVMUDomtreeName {
	rv := objc.SendIfResponds[DvtVMUDomtreeName](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUDomtreeName.AsArray]
//   - [DvtVMUDomtreeName.InitWithArray]
//   - [DvtVMUDomtreeName.InitWithDict]
type DvtVMUDomtreeName struct {
	objectivec.Object
}

// DvtVMUDomtreeNameFromID constructs a [DvtVMUDomtreeName] from an objc.ID.
func DvtVMUDomtreeNameFromID(id objc.ID) DvtVMUDomtreeName {
	return DvtVMUDomtreeName{objectivec.Object{ID: id}}
}

// DVT_VMUDomtreeNameFromID is an alias for [DvtVMUDomtreeNameFromID] for cross-framework compatibility.
func DVT_VMUDomtreeNameFromID(id objc.ID) DvtVMUDomtreeName { return DvtVMUDomtreeNameFromID(id) }

// Ensure DvtVMUDomtreeName implements IDvtVMUDomtreeName.
var _ IDvtVMUDomtreeName = DvtVMUDomtreeName{}

// An interface definition for the [DvtVMUDomtreeName] class.
//
// # Methods
//
//   - [IDvtVMUDomtreeName.AsArray]
//   - [IDvtVMUDomtreeName.InitWithArray]
//   - [IDvtVMUDomtreeName.InitWithDict]
type IDvtVMUDomtreeName interface {
	objectivec.IObject

	// Topic: Methods

	AsArray() objectivec.IObject
	InitWithArray(array objectivec.IObject) DvtVMUDomtreeName
	InitWithDict(dict objectivec.IObject) DvtVMUDomtreeName
}

// Init initializes the instance.
func (d DvtVMUDomtreeName) Init() DvtVMUDomtreeName {
	rv := objc.SendIfResponds[DvtVMUDomtreeName](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUDomtreeName) Autorelease() DvtVMUDomtreeName {
	rv := objc.SendIfResponds[DvtVMUDomtreeName](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUDomtreeName creates a new DvtVMUDomtreeName instance.
func NewDvtVMUDomtreeName() DvtVMUDomtreeName {
	class := getDvtVMUDomtreeNameClass()
	rv := objc.SendIfResponds[DvtVMUDomtreeName](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUDomtreeNameWithArray(array objectivec.IObject) DvtVMUDomtreeName {
	instance := getDvtVMUDomtreeNameClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDomtreeName{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArray:"), array)
	return DvtVMUDomtreeNameFromID(rv)
}

func NewDvtVMUDomtreeNameWithDict(dict objectivec.IObject) DvtVMUDomtreeName {
	instance := getDvtVMUDomtreeNameClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDict:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUDomtreeName{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDict:"), dict)
	return DvtVMUDomtreeNameFromID(rv)
}

func (d DvtVMUDomtreeName) AsArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("asArray"))
	return objectivec.Object{ID: rv}
}
func (d DvtVMUDomtreeName) InitWithArray(array objectivec.IObject) DvtVMUDomtreeName {
	rv := objc.SendIfResponds[DvtVMUDomtreeName](d.ID, objc.Sel("initWithArray:"), array)
	return rv
}
func (d DvtVMUDomtreeName) InitWithDict(dict objectivec.IObject) DvtVMUDomtreeName {
	rv := objc.SendIfResponds[DvtVMUDomtreeName](d.ID, objc.Sel("initWithDict:"), dict)
	return rv
}
