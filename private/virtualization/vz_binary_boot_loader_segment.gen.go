// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZBinaryBootLoaderSegment] class.
var (
	_VZBinaryBootLoaderSegmentClass     VZBinaryBootLoaderSegmentClass
	_VZBinaryBootLoaderSegmentClassOnce sync.Once
)

func getVZBinaryBootLoaderSegmentClass() VZBinaryBootLoaderSegmentClass {
	_VZBinaryBootLoaderSegmentClassOnce.Do(func() {
		_VZBinaryBootLoaderSegmentClass = VZBinaryBootLoaderSegmentClass{class: objc.GetClass("_VZBinaryBootLoaderSegment")}
	})
	return _VZBinaryBootLoaderSegmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZBinaryBootLoaderSegmentClass returns the class object for _VZBinaryBootLoaderSegment.
func GetVZBinaryBootLoaderSegmentClass() VZBinaryBootLoaderSegmentClass {
	return getVZBinaryBootLoaderSegmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZBinaryBootLoaderSegmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZBinaryBootLoaderSegmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZBinaryBootLoaderSegmentClass) Alloc() VZBinaryBootLoaderSegment {
	rv := objc.SendIfResponds[VZBinaryBootLoaderSegment](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZBinaryBootLoaderSegment.BinaryURL]
//   - [VZBinaryBootLoaderSegment.LoadAddress]
//   - [VZBinaryBootLoaderSegment.InitWithBinaryURLLoadAddress]
type VZBinaryBootLoaderSegment struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZBinaryBootLoaderSegmentFromID constructs a [VZBinaryBootLoaderSegment] from an objc.ID.
func VZBinaryBootLoaderSegmentFromID(id objc.ID) VZBinaryBootLoaderSegment {
	return VZBinaryBootLoaderSegment{objectivec.Object{ID: id}}
}

// Ensure VZBinaryBootLoaderSegment implements IVZBinaryBootLoaderSegment.
var _ IVZBinaryBootLoaderSegment = VZBinaryBootLoaderSegment{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZBinaryBootLoaderSegment] class.
//
// # Methods
//
//   - [IVZBinaryBootLoaderSegment.BinaryURL]
//   - [IVZBinaryBootLoaderSegment.LoadAddress]
//   - [IVZBinaryBootLoaderSegment.InitWithBinaryURLLoadAddress]
type IVZBinaryBootLoaderSegment interface {
	objectivec.IObject

	// Topic: Methods

	BinaryURL() foundation.NSURL
	LoadAddress() uint64
	InitWithBinaryURLLoadAddress(url foundation.NSURL, address uint64) VZBinaryBootLoaderSegment
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZBinaryBootLoaderSegment) Init() VZBinaryBootLoaderSegment {
	rv := objc.SendIfResponds[VZBinaryBootLoaderSegment](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZBinaryBootLoaderSegment) Autorelease() VZBinaryBootLoaderSegment {
	rv := objc.SendIfResponds[VZBinaryBootLoaderSegment](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZBinaryBootLoaderSegment creates a new VZBinaryBootLoaderSegment instance.
func NewVZBinaryBootLoaderSegment() VZBinaryBootLoaderSegment {
	class := getVZBinaryBootLoaderSegmentClass()
	rv := objc.SendIfResponds[VZBinaryBootLoaderSegment](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZBinaryBootLoaderSegmentWithBinaryURLLoadAddress(url foundation.NSURL, address uint64) VZBinaryBootLoaderSegment {
	instance := getVZBinaryBootLoaderSegmentClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBinaryURL:loadAddress:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZBinaryBootLoaderSegment{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBinaryURL:loadAddress:"), url, address)
	return VZBinaryBootLoaderSegmentFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBinaryBootLoaderSegment) InitWithBinaryURLLoadAddress(url foundation.NSURL, address uint64) VZBinaryBootLoaderSegment {
	rv := objc.SendIfResponds[VZBinaryBootLoaderSegment](v.ID, objc.Sel("initWithBinaryURL:loadAddress:"), url, address)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBinaryBootLoaderSegment) BinaryURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("binaryURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBinaryBootLoaderSegment) LoadAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("loadAddress"))
	return rv
}
