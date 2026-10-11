// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUAttributeGraphRegionIdentifier] class.
var (
	_DvtVMUAttributeGraphRegionIdentifierClass     DvtVMUAttributeGraphRegionIdentifierClass
	_DvtVMUAttributeGraphRegionIdentifierClassOnce sync.Once
)

func getDvtVMUAttributeGraphRegionIdentifierClass() DvtVMUAttributeGraphRegionIdentifierClass {
	_DvtVMUAttributeGraphRegionIdentifierClassOnce.Do(func() {
		_DvtVMUAttributeGraphRegionIdentifierClass = DvtVMUAttributeGraphRegionIdentifierClass{class: objc.GetClass("DVT_VMUAttributeGraphRegionIdentifier")}
	})
	return _DvtVMUAttributeGraphRegionIdentifierClass
}

// GetDvtVMUAttributeGraphRegionIdentifierClass returns the class object for DVT_VMUAttributeGraphRegionIdentifier.
func GetDvtVMUAttributeGraphRegionIdentifierClass() DvtVMUAttributeGraphRegionIdentifierClass {
	return getDvtVMUAttributeGraphRegionIdentifierClass()
}

type DvtVMUAttributeGraphRegionIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUAttributeGraphRegionIdentifierClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUAttributeGraphRegionIdentifierClass) Alloc() DvtVMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphRegionIdentifier](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUAttributeGraphRegionIdentifier.RegionIsOldAttributeGraphVMRegionMapping]
//   - [DvtVMUAttributeGraphRegionIdentifier.InitWithTaskIdentifyOldRegions]
//   - [DvtVMUAttributeGraphRegionIdentifier.AttributeGraphVMRegionBaseAddress]
type DvtVMUAttributeGraphRegionIdentifier struct {
	objectivec.Object
}

// DvtVMUAttributeGraphRegionIdentifierFromID constructs a [DvtVMUAttributeGraphRegionIdentifier] from an objc.ID.
func DvtVMUAttributeGraphRegionIdentifierFromID(id objc.ID) DvtVMUAttributeGraphRegionIdentifier {
	return DvtVMUAttributeGraphRegionIdentifier{objectivec.Object{ID: id}}
}

// DVT_VMUAttributeGraphRegionIdentifierFromID is an alias for [DvtVMUAttributeGraphRegionIdentifierFromID] for cross-framework compatibility.
func DVT_VMUAttributeGraphRegionIdentifierFromID(id objc.ID) DvtVMUAttributeGraphRegionIdentifier {
	return DvtVMUAttributeGraphRegionIdentifierFromID(id)
}

// Ensure DvtVMUAttributeGraphRegionIdentifier implements IDvtVMUAttributeGraphRegionIdentifier.
var _ IDvtVMUAttributeGraphRegionIdentifier = DvtVMUAttributeGraphRegionIdentifier{}

// An interface definition for the [DvtVMUAttributeGraphRegionIdentifier] class.
//
// # Methods
//
//   - [IDvtVMUAttributeGraphRegionIdentifier.RegionIsOldAttributeGraphVMRegionMapping]
//   - [IDvtVMUAttributeGraphRegionIdentifier.InitWithTaskIdentifyOldRegions]
//   - [IDvtVMUAttributeGraphRegionIdentifier.AttributeGraphVMRegionBaseAddress]
type IDvtVMUAttributeGraphRegionIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	RegionIsOldAttributeGraphVMRegionMapping(mapping uint64) bool
	InitWithTaskIdentifyOldRegions(task objectivec.IObject, regions bool) DvtVMUAttributeGraphRegionIdentifier
	AttributeGraphVMRegionBaseAddress() uint64
}

// Init initializes the instance.
func (d DvtVMUAttributeGraphRegionIdentifier) Init() DvtVMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphRegionIdentifier](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUAttributeGraphRegionIdentifier) Autorelease() DvtVMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphRegionIdentifier](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUAttributeGraphRegionIdentifier creates a new DvtVMUAttributeGraphRegionIdentifier instance.
func NewDvtVMUAttributeGraphRegionIdentifier() DvtVMUAttributeGraphRegionIdentifier {
	class := getDvtVMUAttributeGraphRegionIdentifierClass()
	rv := objc.SendIfResponds[DvtVMUAttributeGraphRegionIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVT_VMUAttributeGraphRegionIdentifierWithTaskIdentifyOldRegions(task objectivec.IObject, regions bool) DvtVMUAttributeGraphRegionIdentifier {
	instance := getDvtVMUAttributeGraphRegionIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:identifyOldRegions:"), task, regions)
	return DvtVMUAttributeGraphRegionIdentifierFromID(rv)
}

func (d DvtVMUAttributeGraphRegionIdentifier) RegionIsOldAttributeGraphVMRegionMapping(mapping uint64) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("regionIsOldAttributeGraphVMRegionMapping:"), mapping)
	return rv
}
func (d DvtVMUAttributeGraphRegionIdentifier) InitWithTaskIdentifyOldRegions(task objectivec.IObject, regions bool) DvtVMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphRegionIdentifier](d.ID, objc.Sel("initWithTask:identifyOldRegions:"), task, regions)
	return rv
}

func (d DvtVMUAttributeGraphRegionIdentifier) AttributeGraphVMRegionBaseAddress() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("attributeGraphVMRegionBaseAddress"))
	return rv
}
