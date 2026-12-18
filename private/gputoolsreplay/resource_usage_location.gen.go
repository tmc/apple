// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ResourceUsageLocation] class.
var (
	_ResourceUsageLocationClass     ResourceUsageLocationClass
	_ResourceUsageLocationClassOnce sync.Once
)

func getResourceUsageLocationClass() ResourceUsageLocationClass {
	_ResourceUsageLocationClassOnce.Do(func() {
		_ResourceUsageLocationClass = ResourceUsageLocationClass{class: objc.GetClass("ResourceUsageLocation")}
	})
	return _ResourceUsageLocationClass
}

// GetResourceUsageLocationClass returns the class object for ResourceUsageLocation.
func GetResourceUsageLocationClass() ResourceUsageLocationClass {
	return getResourceUsageLocationClass()
}

type ResourceUsageLocationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc ResourceUsageLocationClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc ResourceUsageLocationClass) Alloc() ResourceUsageLocation {
	rv := objc.SendIfResponds[ResourceUsageLocation](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [ResourceUsageLocation.EncodeWithCoder]
//   - [ResourceUsageLocation.FunctionIndex]
//   - [ResourceUsageLocation.SetFunctionIndex]
//   - [ResourceUsageLocation.SubCommandIndex]
//   - [ResourceUsageLocation.SetSubCommandIndex]
//   - [ResourceUsageLocation.InitWithCoder]
type ResourceUsageLocation struct {
	objectivec.Object
}

// ResourceUsageLocationFromID constructs a [ResourceUsageLocation] from an objc.ID.
func ResourceUsageLocationFromID(id objc.ID) ResourceUsageLocation {
	return ResourceUsageLocation{objectivec.Object{ID: id}}
}

// Ensure ResourceUsageLocation implements IResourceUsageLocation.
var _ IResourceUsageLocation = ResourceUsageLocation{}

// An interface definition for the [ResourceUsageLocation] class.
//
// # Methods
//
//   - [IResourceUsageLocation.EncodeWithCoder]
//   - [IResourceUsageLocation.FunctionIndex]
//   - [IResourceUsageLocation.SetFunctionIndex]
//   - [IResourceUsageLocation.SubCommandIndex]
//   - [IResourceUsageLocation.SetSubCommandIndex]
//   - [IResourceUsageLocation.InitWithCoder]
type IResourceUsageLocation interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	FunctionIndex() uint64
	SetFunctionIndex(value uint64)
	SubCommandIndex() int64
	SetSubCommandIndex(value int64)
	InitWithCoder(coder foundation.INSCoder) ResourceUsageLocation
}

// Init initializes the instance.
func (r ResourceUsageLocation) Init() ResourceUsageLocation {
	rv := objc.SendIfResponds[ResourceUsageLocation](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r ResourceUsageLocation) Autorelease() ResourceUsageLocation {
	rv := objc.SendIfResponds[ResourceUsageLocation](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewResourceUsageLocation creates a new ResourceUsageLocation instance.
func NewResourceUsageLocation() ResourceUsageLocation {
	class := getResourceUsageLocationClass()
	rv := objc.SendIfResponds[ResourceUsageLocation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewResourceUsageLocationWithCoder(coder objectivec.IObject) ResourceUsageLocation {
	instance := getResourceUsageLocationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return ResourceUsageLocation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return ResourceUsageLocationFromID(rv)
}

func (r ResourceUsageLocation) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](r.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (r ResourceUsageLocation) InitWithCoder(coder foundation.INSCoder) ResourceUsageLocation {
	rv := objc.SendIfResponds[ResourceUsageLocation](r.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_ResourceUsageLocationClass ResourceUsageLocationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_ResourceUsageLocationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (r ResourceUsageLocation) FunctionIndex() uint64 {
	rv := objc.SendIfResponds[uint64](r.ID, objc.Sel("functionIndex"))
	return rv
}
func (r ResourceUsageLocation) SetFunctionIndex(value uint64) {
	objc.SendIfResponds[struct{}](r.ID, objc.Sel("setFunctionIndex:"), value)
}
func (r ResourceUsageLocation) SubCommandIndex() int64 {
	rv := objc.SendIfResponds[int64](r.ID, objc.Sel("subCommandIndex"))
	return rv
}
func (r ResourceUsageLocation) SetSubCommandIndex(value int64) {
	objc.SendIfResponds[struct{}](r.ID, objc.Sel("setSubCommandIndex:"), value)
}
