// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUAttributeGraphRegionIdentifier] class.
var (
	_VMUAttributeGraphRegionIdentifierClass     VMUAttributeGraphRegionIdentifierClass
	_VMUAttributeGraphRegionIdentifierClassOnce sync.Once
)

func getVMUAttributeGraphRegionIdentifierClass() VMUAttributeGraphRegionIdentifierClass {
	_VMUAttributeGraphRegionIdentifierClassOnce.Do(func() {
		_VMUAttributeGraphRegionIdentifierClass = VMUAttributeGraphRegionIdentifierClass{class: objc.GetClass("VMUAttributeGraphRegionIdentifier")}
	})
	return _VMUAttributeGraphRegionIdentifierClass
}

// GetVMUAttributeGraphRegionIdentifierClass returns the class object for VMUAttributeGraphRegionIdentifier.
func GetVMUAttributeGraphRegionIdentifierClass() VMUAttributeGraphRegionIdentifierClass {
	return getVMUAttributeGraphRegionIdentifierClass()
}

type VMUAttributeGraphRegionIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUAttributeGraphRegionIdentifierClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUAttributeGraphRegionIdentifierClass) Alloc() VMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphRegionIdentifier](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUAttributeGraphRegionIdentifier.RegionIsOldAttributeGraphVMRegionMapping]
//   - [VMUAttributeGraphRegionIdentifier.InitWithTaskIdentifyOldRegions]
//   - [VMUAttributeGraphRegionIdentifier.AttributeGraphVMRegionBaseAddress]
type VMUAttributeGraphRegionIdentifier struct {
	objectivec.Object
}

// VMUAttributeGraphRegionIdentifierFromID constructs a [VMUAttributeGraphRegionIdentifier] from an objc.ID.
func VMUAttributeGraphRegionIdentifierFromID(id objc.ID) VMUAttributeGraphRegionIdentifier {
	return VMUAttributeGraphRegionIdentifier{objectivec.Object{ID: id}}
}

// Ensure VMUAttributeGraphRegionIdentifier implements IVMUAttributeGraphRegionIdentifier.
var _ IVMUAttributeGraphRegionIdentifier = VMUAttributeGraphRegionIdentifier{}

// An interface definition for the [VMUAttributeGraphRegionIdentifier] class.
//
// # Methods
//
//   - [IVMUAttributeGraphRegionIdentifier.RegionIsOldAttributeGraphVMRegionMapping]
//   - [IVMUAttributeGraphRegionIdentifier.InitWithTaskIdentifyOldRegions]
//   - [IVMUAttributeGraphRegionIdentifier.AttributeGraphVMRegionBaseAddress]
type IVMUAttributeGraphRegionIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	RegionIsOldAttributeGraphVMRegionMapping(mapping uint64) bool
	InitWithTaskIdentifyOldRegions(task objectivec.IObject, regions bool) VMUAttributeGraphRegionIdentifier
	AttributeGraphVMRegionBaseAddress() uint64
}

// Init initializes the instance.
func (v VMUAttributeGraphRegionIdentifier) Init() VMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphRegionIdentifier](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUAttributeGraphRegionIdentifier) Autorelease() VMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphRegionIdentifier](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUAttributeGraphRegionIdentifier creates a new VMUAttributeGraphRegionIdentifier instance.
func NewVMUAttributeGraphRegionIdentifier() VMUAttributeGraphRegionIdentifier {
	class := getVMUAttributeGraphRegionIdentifierClass()
	rv := objc.SendIfResponds[VMUAttributeGraphRegionIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUAttributeGraphRegionIdentifierWithTaskIdentifyOldRegions(task objectivec.IObject, regions bool) VMUAttributeGraphRegionIdentifier {
	instance := getVMUAttributeGraphRegionIdentifierClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:identifyOldRegions:"), task, regions)
	return VMUAttributeGraphRegionIdentifierFromID(rv)
}

func (v VMUAttributeGraphRegionIdentifier) RegionIsOldAttributeGraphVMRegionMapping(mapping uint64) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("regionIsOldAttributeGraphVMRegionMapping:"), mapping)
	return rv
}
func (v VMUAttributeGraphRegionIdentifier) InitWithTaskIdentifyOldRegions(task objectivec.IObject, regions bool) VMUAttributeGraphRegionIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphRegionIdentifier](v.ID, objc.Sel("initWithTask:identifyOldRegions:"), task, regions)
	return rv
}

func (v VMUAttributeGraphRegionIdentifier) AttributeGraphVMRegionBaseAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("attributeGraphVMRegionBaseAddress"))
	return rv
}
