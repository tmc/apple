// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZDiskImageDescriptor] class.
var (
	_VZDiskImageDescriptorClass     VZDiskImageDescriptorClass
	_VZDiskImageDescriptorClassOnce sync.Once
)

func getVZDiskImageDescriptorClass() VZDiskImageDescriptorClass {
	_VZDiskImageDescriptorClassOnce.Do(func() {
		_VZDiskImageDescriptorClass = VZDiskImageDescriptorClass{class: objc.GetClass("_VZDiskImageDescriptor")}
	})
	return _VZDiskImageDescriptorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZDiskImageDescriptorClass returns the class object for _VZDiskImageDescriptor.
func GetVZDiskImageDescriptorClass() VZDiskImageDescriptorClass {
	return getVZDiskImageDescriptorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZDiskImageDescriptorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZDiskImageDescriptorClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZDiskImageDescriptorClass) Alloc() VZDiskImageDescriptor {
	rv := objc.SendIfResponds[VZDiskImageDescriptor](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZDiskImageDescriptor.URL]
//   - [VZDiskImageDescriptor.SetURL]
//   - [VZDiskImageDescriptor.BackendType]
//   - [VZDiskImageDescriptor.CachingMode]
//   - [VZDiskImageDescriptor.SetCachingMode]
//   - [VZDiskImageDescriptor.SetBackendType]
//   - [VZDiskImageDescriptor.SynchronizationMode]
//   - [VZDiskImageDescriptor.SetSynchronizationMode]
//   - [VZDiskImageDescriptor.InitWithURL]
//   - [VZDiskImageDescriptor.IsReadOnly]
//   - [VZDiskImageDescriptor.SetReadOnly]
type VZDiskImageDescriptor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDiskImageDescriptorFromID constructs a [VZDiskImageDescriptor] from an objc.ID.
func VZDiskImageDescriptorFromID(id objc.ID) VZDiskImageDescriptor {
	return VZDiskImageDescriptor{objectivec.Object{ID: id}}
}

// Ensure VZDiskImageDescriptor implements IVZDiskImageDescriptor.
var _ IVZDiskImageDescriptor = VZDiskImageDescriptor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZDiskImageDescriptor] class.
//
// # Methods
//
//   - [IVZDiskImageDescriptor.URL]
//   - [IVZDiskImageDescriptor.SetURL]
//   - [IVZDiskImageDescriptor.BackendType]
//   - [IVZDiskImageDescriptor.CachingMode]
//   - [IVZDiskImageDescriptor.SetCachingMode]
//   - [IVZDiskImageDescriptor.SetBackendType]
//   - [IVZDiskImageDescriptor.SynchronizationMode]
//   - [IVZDiskImageDescriptor.SetSynchronizationMode]
//   - [IVZDiskImageDescriptor.InitWithURL]
//   - [IVZDiskImageDescriptor.IsReadOnly]
//   - [IVZDiskImageDescriptor.SetReadOnly]
type IVZDiskImageDescriptor interface {
	objectivec.IObject

	// Topic: Methods

	URL() foundation.NSURL
	SetURL(value foundation.NSURL)
	BackendType() int64
	CachingMode() int64
	SetCachingMode(value int64)
	SetBackendType(type_ int64)
	SynchronizationMode() int64
	SetSynchronizationMode(value int64)
	InitWithURL(url foundation.NSURL) VZDiskImageDescriptor
	IsReadOnly() bool
	SetReadOnly(value bool)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZDiskImageDescriptor) Init() VZDiskImageDescriptor {
	rv := objc.SendIfResponds[VZDiskImageDescriptor](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZDiskImageDescriptor) Autorelease() VZDiskImageDescriptor {
	rv := objc.SendIfResponds[VZDiskImageDescriptor](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZDiskImageDescriptor creates a new VZDiskImageDescriptor instance.
func NewVZDiskImageDescriptor() VZDiskImageDescriptor {
	class := getVZDiskImageDescriptorClass()
	rv := objc.SendIfResponds[VZDiskImageDescriptor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZDiskImageDescriptorWithURL(url foundation.NSURL) VZDiskImageDescriptor {
	instance := getVZDiskImageDescriptorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZDiskImageDescriptor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:"), url)
	return VZDiskImageDescriptorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) BackendType() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("backendType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) SetBackendType(type_ int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setBackendType:"), type_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) InitWithURL(url foundation.NSURL) VZDiskImageDescriptor {
	rv := objc.SendIfResponds[VZDiskImageDescriptor](v.ID, objc.Sel("initWithURL:"), url)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) URL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("URL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) SetURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) CachingMode() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("cachingMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) SetCachingMode(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setCachingMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) IsReadOnly() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("isReadOnly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) SetReadOnly(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setReadOnly:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) SynchronizationMode() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("synchronizationMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZDiskImageDescriptor) SetSynchronizationMode(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setSynchronizationMode:"), value)
}
