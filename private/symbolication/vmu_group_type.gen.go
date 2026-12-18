// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUGroupType] class.
var (
	_VMUGroupTypeClass     VMUGroupTypeClass
	_VMUGroupTypeClassOnce sync.Once
)

func getVMUGroupTypeClass() VMUGroupTypeClass {
	_VMUGroupTypeClassOnce.Do(func() {
		_VMUGroupTypeClass = VMUGroupTypeClass{class: objc.GetClass("VMUGroupType")}
	})
	return _VMUGroupTypeClass
}

// GetVMUGroupTypeClass returns the class object for VMUGroupType.
func GetVMUGroupTypeClass() VMUGroupTypeClass {
	return getVMUGroupTypeClass()
}

type VMUGroupTypeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUGroupTypeClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUGroupTypeClass) Alloc() VMUGroupType {
	rv := objc.SendIfResponds[VMUGroupType](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VMUGroupType struct {
	VMUGroupBy
}

// VMUGroupTypeFromID constructs a [VMUGroupType] from an objc.ID.
func VMUGroupTypeFromID(id objc.ID) VMUGroupType {
	return VMUGroupType{VMUGroupBy: VMUGroupByFromID(id)}
}

// Ensure VMUGroupType implements IVMUGroupType.
var _ IVMUGroupType = VMUGroupType{}

// An interface definition for the [VMUGroupType] class.
type IVMUGroupType interface {
	IVMUGroupBy
}

// Init initializes the instance.
func (v VMUGroupType) Init() VMUGroupType {
	rv := objc.SendIfResponds[VMUGroupType](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUGroupType) Autorelease() VMUGroupType {
	rv := objc.SendIfResponds[VMUGroupType](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUGroupType creates a new VMUGroupType instance.
func NewVMUGroupType() VMUGroupType {
	class := getVMUGroupTypeClass()
	rv := objc.SendIfResponds[VMUGroupType](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUGroupTypeWithGraph(graph objectivec.IObject) VMUGroupType {
	instance := getVMUGroupTypeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUGroupType{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return VMUGroupTypeFromID(rv)
}
