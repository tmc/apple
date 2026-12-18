// Code generated from Apple documentation for Network. DO NOT EDIT.

package network

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NWBrowseDescriptor] class.
var (
	_NWBrowseDescriptorClass     NWBrowseDescriptorClass
	_NWBrowseDescriptorClassOnce sync.Once
)

func getNWBrowseDescriptorClass() NWBrowseDescriptorClass {
	_NWBrowseDescriptorClassOnce.Do(func() {
		_NWBrowseDescriptorClass = NWBrowseDescriptorClass{class: objc.GetClass("NWBrowseDescriptor")}
	})
	return _NWBrowseDescriptorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetNWBrowseDescriptorClass returns the class object for NWBrowseDescriptor.
func GetNWBrowseDescriptorClass() NWBrowseDescriptorClass {
	return getNWBrowseDescriptorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type NWBrowseDescriptorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (nc NWBrowseDescriptorClass) Class() objc.Class {
	return nc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (nc NWBrowseDescriptorClass) Alloc() NWBrowseDescriptor {
	rv := objc.SendIfResponds[NWBrowseDescriptor](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [NWBrowseDescriptor.BonjourServiceDomain]
//   - [NWBrowseDescriptor.BonjourServiceType]
//   - [NWBrowseDescriptor.BrowseWithCompletionHandler]
//   - [NWBrowseDescriptor.CreateProtocolBufferObject]
//   - [NWBrowseDescriptor.DescriptionWithIndentShowFullContent]
//   - [NWBrowseDescriptor.EncodedData]
//   - [NWBrowseDescriptor.InternalDescriptor]
//   - [NWBrowseDescriptor.SetInternalDescriptor]
//   - [NWBrowseDescriptor.PrivateDescription]
//   - [NWBrowseDescriptor.InitWithDescriptor]
//   - [NWBrowseDescriptor.InitWithEncodedData]
type NWBrowseDescriptor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWBrowseDescriptorFromID constructs a [NWBrowseDescriptor] from an objc.ID.
func NWBrowseDescriptorFromID(id objc.ID) NWBrowseDescriptor {
	return NWBrowseDescriptor{objectivec.Object{ID: id}}
}

// Ensure NWBrowseDescriptor implements INWBrowseDescriptor.
var _ INWBrowseDescriptor = NWBrowseDescriptor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [NWBrowseDescriptor] class.
//
// # Methods
//
//   - [INWBrowseDescriptor.BonjourServiceDomain]
//   - [INWBrowseDescriptor.BonjourServiceType]
//   - [INWBrowseDescriptor.BrowseWithCompletionHandler]
//   - [INWBrowseDescriptor.CreateProtocolBufferObject]
//   - [INWBrowseDescriptor.DescriptionWithIndentShowFullContent]
//   - [INWBrowseDescriptor.EncodedData]
//   - [INWBrowseDescriptor.InternalDescriptor]
//   - [INWBrowseDescriptor.SetInternalDescriptor]
//   - [INWBrowseDescriptor.PrivateDescription]
//   - [INWBrowseDescriptor.InitWithDescriptor]
//   - [INWBrowseDescriptor.InitWithEncodedData]
type INWBrowseDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	BonjourServiceDomain() string
	BonjourServiceType() string
	BrowseWithCompletionHandler(handler ErrorHandler)
	CreateProtocolBufferObject() objectivec.IObject
	DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject
	EncodedData() objectivec.IObject
	InternalDescriptor() objectivec.Object
	SetInternalDescriptor(value objectivec.Object)
	PrivateDescription() string
	InitWithDescriptor(descriptor objectivec.IObject) NWBrowseDescriptor
	InitWithEncodedData(data objectivec.IObject) NWBrowseDescriptor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (n NWBrowseDescriptor) Init() NWBrowseDescriptor {
	rv := objc.SendIfResponds[NWBrowseDescriptor](n.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (n NWBrowseDescriptor) Autorelease() NWBrowseDescriptor {
	rv := objc.SendIfResponds[NWBrowseDescriptor](n.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewNWBrowseDescriptor creates a new NWBrowseDescriptor instance.
func NewNWBrowseDescriptor() NWBrowseDescriptor {
	class := getNWBrowseDescriptorClass()
	rv := objc.SendIfResponds[NWBrowseDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWBrowseDescriptorWithDescriptor(descriptor objectivec.IObject) NWBrowseDescriptor {
	instance := getNWBrowseDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWBrowseDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescriptor:"), descriptor)
	return NWBrowseDescriptorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWBrowseDescriptorWithEncodedData(data objectivec.IObject) NWBrowseDescriptor {
	instance := getNWBrowseDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEncodedData:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWBrowseDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEncodedData:"), data)
	return NWBrowseDescriptorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) BrowseWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("browseWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) CreateProtocolBufferObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("createProtocolBufferObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) DescriptionWithIndentShowFullContent(indent int32, content bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("descriptionWithIndent:showFullContent:"), indent, content)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) EncodedData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("encodedData"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) InitWithDescriptor(descriptor objectivec.IObject) NWBrowseDescriptor {
	rv := objc.SendIfResponds[NWBrowseDescriptor](n.ID, objc.Sel("initWithDescriptor:"), descriptor)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) InitWithEncodedData(data objectivec.IObject) NWBrowseDescriptor {
	rv := objc.SendIfResponds[NWBrowseDescriptor](n.ID, objc.Sel("initWithEncodedData:"), data)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWBrowseDescriptorClass NWBrowseDescriptorClass) CopyClassForDescriptorType(type_ int32) objc.Class {
	rv := objc.SendIfResponds[objc.Class](objc.ID(_NWBrowseDescriptorClass.class), objc.Sel("copyClassForDescriptorType:"), type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWBrowseDescriptorClass NWBrowseDescriptorClass) DescriptorType() uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_NWBrowseDescriptorClass.class), objc.Sel("descriptorType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWBrowseDescriptorClass NWBrowseDescriptorClass) DescriptorWithInternalDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWBrowseDescriptorClass.class), objc.Sel("descriptorWithInternalDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWBrowseDescriptorClass NWBrowseDescriptorClass) DescriptorWithProtocolBufferData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_NWBrowseDescriptorClass.class), objc.Sel("descriptorWithProtocolBufferData:"), data)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWBrowseDescriptorClass NWBrowseDescriptorClass) SupportsBrowseCallback() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_NWBrowseDescriptorClass.class), objc.Sel("supportsBrowseCallback"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) BonjourServiceDomain() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("bonjourServiceDomain"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) BonjourServiceType() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("bonjourServiceType"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) InternalDescriptor() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalDescriptor"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) SetInternalDescriptor(value objectivec.Object) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalDescriptor:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowseDescriptor) PrivateDescription() string {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("privateDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Browse is a synchronous wrapper around [NWBrowseDescriptor.BrowseWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (n NWBrowseDescriptor) Browse(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	n.BrowseWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
