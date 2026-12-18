// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUDomtreeName] class.
var (
	_VMUDomtreeNameClass     VMUDomtreeNameClass
	_VMUDomtreeNameClassOnce sync.Once
)

func getVMUDomtreeNameClass() VMUDomtreeNameClass {
	_VMUDomtreeNameClassOnce.Do(func() {
		_VMUDomtreeNameClass = VMUDomtreeNameClass{class: objc.GetClass("VMUDomtreeName")}
	})
	return _VMUDomtreeNameClass
}

// GetVMUDomtreeNameClass returns the class object for VMUDomtreeName.
func GetVMUDomtreeNameClass() VMUDomtreeNameClass {
	return getVMUDomtreeNameClass()
}

type VMUDomtreeNameClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUDomtreeNameClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUDomtreeNameClass) Alloc() VMUDomtreeName {
	rv := objc.SendIfResponds[VMUDomtreeName](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUDomtreeName.AsArray]
//   - [VMUDomtreeName.InitWithArray]
//   - [VMUDomtreeName.InitWithDict]
type VMUDomtreeName struct {
	objectivec.Object
}

// VMUDomtreeNameFromID constructs a [VMUDomtreeName] from an objc.ID.
func VMUDomtreeNameFromID(id objc.ID) VMUDomtreeName {
	return VMUDomtreeName{objectivec.Object{ID: id}}
}

// Ensure VMUDomtreeName implements IVMUDomtreeName.
var _ IVMUDomtreeName = VMUDomtreeName{}

// An interface definition for the [VMUDomtreeName] class.
//
// # Methods
//
//   - [IVMUDomtreeName.AsArray]
//   - [IVMUDomtreeName.InitWithArray]
//   - [IVMUDomtreeName.InitWithDict]
type IVMUDomtreeName interface {
	objectivec.IObject

	// Topic: Methods

	AsArray() objectivec.IObject
	InitWithArray(array objectivec.IObject) VMUDomtreeName
	InitWithDict(dict objectivec.IObject) VMUDomtreeName
}

// Init initializes the instance.
func (v VMUDomtreeName) Init() VMUDomtreeName {
	rv := objc.SendIfResponds[VMUDomtreeName](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUDomtreeName) Autorelease() VMUDomtreeName {
	rv := objc.SendIfResponds[VMUDomtreeName](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUDomtreeName creates a new VMUDomtreeName instance.
func NewVMUDomtreeName() VMUDomtreeName {
	class := getVMUDomtreeNameClass()
	rv := objc.SendIfResponds[VMUDomtreeName](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUDomtreeNameWithArray(array objectivec.IObject) VMUDomtreeName {
	instance := getVMUDomtreeNameClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDomtreeName{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithArray:"), array)
	return VMUDomtreeNameFromID(rv)
}

func NewVMUDomtreeNameWithDict(dict objectivec.IObject) VMUDomtreeName {
	instance := getVMUDomtreeNameClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDict:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUDomtreeName{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDict:"), dict)
	return VMUDomtreeNameFromID(rv)
}

func (v VMUDomtreeName) AsArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("asArray"))
	return objectivec.Object{ID: rv}
}
func (v VMUDomtreeName) InitWithArray(array objectivec.IObject) VMUDomtreeName {
	rv := objc.SendIfResponds[VMUDomtreeName](v.ID, objc.Sel("initWithArray:"), array)
	return rv
}
func (v VMUDomtreeName) InitWithDict(dict objectivec.IObject) VMUDomtreeName {
	rv := objc.SendIfResponds[VMUDomtreeName](v.ID, objc.Sel("initWithDict:"), dict)
	return rv
}
