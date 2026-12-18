// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUGroupType] class.
var (
	_DvtVMUGroupTypeClass     DvtVMUGroupTypeClass
	_DvtVMUGroupTypeClassOnce sync.Once
)

func getDvtVMUGroupTypeClass() DvtVMUGroupTypeClass {
	_DvtVMUGroupTypeClassOnce.Do(func() {
		_DvtVMUGroupTypeClass = DvtVMUGroupTypeClass{class: objc.GetClass("DVT_VMUGroupType")}
	})
	return _DvtVMUGroupTypeClass
}

// GetDvtVMUGroupTypeClass returns the class object for DVT_VMUGroupType.
func GetDvtVMUGroupTypeClass() DvtVMUGroupTypeClass {
	return getDvtVMUGroupTypeClass()
}

type DvtVMUGroupTypeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUGroupTypeClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUGroupTypeClass) Alloc() DvtVMUGroupType {
	rv := objc.SendIfResponds[DvtVMUGroupType](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DvtVMUGroupType struct {
	DvtVMUGroupBy
}

// DvtVMUGroupTypeFromID constructs a [DvtVMUGroupType] from an objc.ID.
func DvtVMUGroupTypeFromID(id objc.ID) DvtVMUGroupType {
	return DvtVMUGroupType{DvtVMUGroupBy: DvtVMUGroupByFromID(id)}
}

// DVT_VMUGroupTypeFromID is an alias for [DvtVMUGroupTypeFromID] for cross-framework compatibility.
func DVT_VMUGroupTypeFromID(id objc.ID) DvtVMUGroupType { return DvtVMUGroupTypeFromID(id) }

// Ensure DvtVMUGroupType implements IDvtVMUGroupType.
var _ IDvtVMUGroupType = DvtVMUGroupType{}

// An interface definition for the [DvtVMUGroupType] class.
type IDvtVMUGroupType interface {
	IDvtVMUGroupBy
}

// Init initializes the instance.
func (d DvtVMUGroupType) Init() DvtVMUGroupType {
	rv := objc.SendIfResponds[DvtVMUGroupType](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUGroupType) Autorelease() DvtVMUGroupType {
	rv := objc.SendIfResponds[DvtVMUGroupType](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUGroupType creates a new DvtVMUGroupType instance.
func NewDvtVMUGroupType() DvtVMUGroupType {
	class := getDvtVMUGroupTypeClass()
	rv := objc.SendIfResponds[DvtVMUGroupType](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUGroupTypeWithGraph(graph objectivec.IObject) DvtVMUGroupType {
	instance := getDvtVMUGroupTypeClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGraph:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUGroupType{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGraph:"), graph)
	return DvtVMUGroupTypeFromID(rv)
}
