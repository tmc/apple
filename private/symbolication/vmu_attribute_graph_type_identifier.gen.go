// Code generated from Apple documentation for symbolication. DO NOT EDIT.

package symbolication

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VMUAttributeGraphTypeIdentifier] class.
var (
	_VMUAttributeGraphTypeIdentifierClass     VMUAttributeGraphTypeIdentifierClass
	_VMUAttributeGraphTypeIdentifierClassOnce sync.Once
)

func getVMUAttributeGraphTypeIdentifierClass() VMUAttributeGraphTypeIdentifierClass {
	_VMUAttributeGraphTypeIdentifierClassOnce.Do(func() {
		_VMUAttributeGraphTypeIdentifierClass = VMUAttributeGraphTypeIdentifierClass{class: objc.GetClass("VMUAttributeGraphTypeIdentifier")}
	})
	return _VMUAttributeGraphTypeIdentifierClass
}

// GetVMUAttributeGraphTypeIdentifierClass returns the class object for VMUAttributeGraphTypeIdentifier.
func GetVMUAttributeGraphTypeIdentifierClass() VMUAttributeGraphTypeIdentifierClass {
	return getVMUAttributeGraphTypeIdentifierClass()
}

type VMUAttributeGraphTypeIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VMUAttributeGraphTypeIdentifierClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VMUAttributeGraphTypeIdentifierClass) Alloc() VMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphTypeIdentifier](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [VMUAttributeGraphTypeIdentifier.ClassInfoForAttributeGraphValueWithMetadata]
//   - [VMUAttributeGraphTypeIdentifier.MetadataPointerForAllocation]
//   - [VMUAttributeGraphTypeIdentifier.InitWithObjectIdentifier]
type VMUAttributeGraphTypeIdentifier struct {
	objectivec.Object
}

// VMUAttributeGraphTypeIdentifierFromID constructs a [VMUAttributeGraphTypeIdentifier] from an objc.ID.
func VMUAttributeGraphTypeIdentifierFromID(id objc.ID) VMUAttributeGraphTypeIdentifier {
	return VMUAttributeGraphTypeIdentifier{objectivec.Object{ID: id}}
}

// Ensure VMUAttributeGraphTypeIdentifier implements IVMUAttributeGraphTypeIdentifier.
var _ IVMUAttributeGraphTypeIdentifier = VMUAttributeGraphTypeIdentifier{}

// An interface definition for the [VMUAttributeGraphTypeIdentifier] class.
//
// # Methods
//
//   - [IVMUAttributeGraphTypeIdentifier.ClassInfoForAttributeGraphValueWithMetadata]
//   - [IVMUAttributeGraphTypeIdentifier.MetadataPointerForAllocation]
//   - [IVMUAttributeGraphTypeIdentifier.InitWithObjectIdentifier]
type IVMUAttributeGraphTypeIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	ClassInfoForAttributeGraphValueWithMetadata(metadata uint64) objectivec.IObject
	MetadataPointerForAllocation(allocation uint64) uint64
	InitWithObjectIdentifier(identifier objectivec.IObject) VMUAttributeGraphTypeIdentifier
}

// Init initializes the instance.
func (v VMUAttributeGraphTypeIdentifier) Init() VMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphTypeIdentifier](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VMUAttributeGraphTypeIdentifier) Autorelease() VMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphTypeIdentifier](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVMUAttributeGraphTypeIdentifier creates a new VMUAttributeGraphTypeIdentifier instance.
func NewVMUAttributeGraphTypeIdentifier() VMUAttributeGraphTypeIdentifier {
	class := getVMUAttributeGraphTypeIdentifierClass()
	rv := objc.SendIfResponds[VMUAttributeGraphTypeIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewVMUAttributeGraphTypeIdentifierWithObjectIdentifier(identifier objectivec.IObject) VMUAttributeGraphTypeIdentifier {
	instance := getVMUAttributeGraphTypeIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VMUAttributeGraphTypeIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return VMUAttributeGraphTypeIdentifierFromID(rv)
}

func (v VMUAttributeGraphTypeIdentifier) ClassInfoForAttributeGraphValueWithMetadata(metadata uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("classInfoForAttributeGraphValueWithMetadata:"), metadata)
	return objectivec.Object{ID: rv}
}
func (v VMUAttributeGraphTypeIdentifier) MetadataPointerForAllocation(allocation uint64) uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("metadataPointerForAllocation:"), allocation)
	return rv
}
func (v VMUAttributeGraphTypeIdentifier) InitWithObjectIdentifier(identifier objectivec.IObject) VMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[VMUAttributeGraphTypeIdentifier](v.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return rv
}
