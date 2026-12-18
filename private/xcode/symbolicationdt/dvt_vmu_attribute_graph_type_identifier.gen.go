// Code generated from Apple documentation for symbolicationdt. DO NOT EDIT.

package symbolicationdt

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DvtVMUAttributeGraphTypeIdentifier] class.
var (
	_DvtVMUAttributeGraphTypeIdentifierClass     DvtVMUAttributeGraphTypeIdentifierClass
	_DvtVMUAttributeGraphTypeIdentifierClassOnce sync.Once
)

func getDvtVMUAttributeGraphTypeIdentifierClass() DvtVMUAttributeGraphTypeIdentifierClass {
	_DvtVMUAttributeGraphTypeIdentifierClassOnce.Do(func() {
		_DvtVMUAttributeGraphTypeIdentifierClass = DvtVMUAttributeGraphTypeIdentifierClass{class: objc.GetClass("DVT_VMUAttributeGraphTypeIdentifier")}
	})
	return _DvtVMUAttributeGraphTypeIdentifierClass
}

// GetDvtVMUAttributeGraphTypeIdentifierClass returns the class object for DVT_VMUAttributeGraphTypeIdentifier.
func GetDvtVMUAttributeGraphTypeIdentifierClass() DvtVMUAttributeGraphTypeIdentifierClass {
	return getDvtVMUAttributeGraphTypeIdentifierClass()
}

type DvtVMUAttributeGraphTypeIdentifierClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DvtVMUAttributeGraphTypeIdentifierClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DvtVMUAttributeGraphTypeIdentifierClass) Alloc() DvtVMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphTypeIdentifier](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DvtVMUAttributeGraphTypeIdentifier.ClassInfoForAttributeGraphValueWithMetadata]
//   - [DvtVMUAttributeGraphTypeIdentifier.MetadataPointerForAllocation]
//   - [DvtVMUAttributeGraphTypeIdentifier.InitWithObjectIdentifier]
type DvtVMUAttributeGraphTypeIdentifier struct {
	objectivec.Object
}

// DvtVMUAttributeGraphTypeIdentifierFromID constructs a [DvtVMUAttributeGraphTypeIdentifier] from an objc.ID.
func DvtVMUAttributeGraphTypeIdentifierFromID(id objc.ID) DvtVMUAttributeGraphTypeIdentifier {
	return DvtVMUAttributeGraphTypeIdentifier{objectivec.Object{ID: id}}
}

// DVT_VMUAttributeGraphTypeIdentifierFromID is an alias for [DvtVMUAttributeGraphTypeIdentifierFromID] for cross-framework compatibility.
func DVT_VMUAttributeGraphTypeIdentifierFromID(id objc.ID) DvtVMUAttributeGraphTypeIdentifier {
	return DvtVMUAttributeGraphTypeIdentifierFromID(id)
}

// Ensure DvtVMUAttributeGraphTypeIdentifier implements IDvtVMUAttributeGraphTypeIdentifier.
var _ IDvtVMUAttributeGraphTypeIdentifier = DvtVMUAttributeGraphTypeIdentifier{}

// An interface definition for the [DvtVMUAttributeGraphTypeIdentifier] class.
//
// # Methods
//
//   - [IDvtVMUAttributeGraphTypeIdentifier.ClassInfoForAttributeGraphValueWithMetadata]
//   - [IDvtVMUAttributeGraphTypeIdentifier.MetadataPointerForAllocation]
//   - [IDvtVMUAttributeGraphTypeIdentifier.InitWithObjectIdentifier]
type IDvtVMUAttributeGraphTypeIdentifier interface {
	objectivec.IObject

	// Topic: Methods

	ClassInfoForAttributeGraphValueWithMetadata(metadata uint64) objectivec.IObject
	MetadataPointerForAllocation(allocation uint64) uint64
	InitWithObjectIdentifier(identifier objectivec.IObject) DvtVMUAttributeGraphTypeIdentifier
}

// Init initializes the instance.
func (d DvtVMUAttributeGraphTypeIdentifier) Init() DvtVMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphTypeIdentifier](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DvtVMUAttributeGraphTypeIdentifier) Autorelease() DvtVMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphTypeIdentifier](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDvtVMUAttributeGraphTypeIdentifier creates a new DvtVMUAttributeGraphTypeIdentifier instance.
func NewDvtVMUAttributeGraphTypeIdentifier() DvtVMUAttributeGraphTypeIdentifier {
	class := getDvtVMUAttributeGraphTypeIdentifierClass()
	rv := objc.SendIfResponds[DvtVMUAttributeGraphTypeIdentifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDvtVMUAttributeGraphTypeIdentifierWithObjectIdentifier(identifier objectivec.IObject) DvtVMUAttributeGraphTypeIdentifier {
	instance := getDvtVMUAttributeGraphTypeIdentifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithObjectIdentifier:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DvtVMUAttributeGraphTypeIdentifier{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return DvtVMUAttributeGraphTypeIdentifierFromID(rv)
}

func (d DvtVMUAttributeGraphTypeIdentifier) ClassInfoForAttributeGraphValueWithMetadata(metadata uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("classInfoForAttributeGraphValueWithMetadata:"), metadata)
	return objectivec.Object{ID: rv}
}
func (d DvtVMUAttributeGraphTypeIdentifier) MetadataPointerForAllocation(allocation uint64) uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("metadataPointerForAllocation:"), allocation)
	return rv
}
func (d DvtVMUAttributeGraphTypeIdentifier) InitWithObjectIdentifier(identifier objectivec.IObject) DvtVMUAttributeGraphTypeIdentifier {
	rv := objc.SendIfResponds[DvtVMUAttributeGraphTypeIdentifier](d.ID, objc.Sel("initWithObjectIdentifier:"), identifier)
	return rv
}
