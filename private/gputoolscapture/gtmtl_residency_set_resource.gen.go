// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLResidencySetResource] class.
var (
	_GTMTLResidencySetResourceClass     GTMTLResidencySetResourceClass
	_GTMTLResidencySetResourceClassOnce sync.Once
)

func getGTMTLResidencySetResourceClass() GTMTLResidencySetResourceClass {
	_GTMTLResidencySetResourceClassOnce.Do(func() {
		_GTMTLResidencySetResourceClass = GTMTLResidencySetResourceClass{class: objc.GetClass("GTMTLResidencySetResource")}
	})
	return _GTMTLResidencySetResourceClass
}

// GetGTMTLResidencySetResourceClass returns the class object for GTMTLResidencySetResource.
func GetGTMTLResidencySetResourceClass() GTMTLResidencySetResourceClass {
	return getGTMTLResidencySetResourceClass()
}

type GTMTLResidencySetResourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLResidencySetResourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLResidencySetResourceClass) Alloc() GTMTLResidencySetResource {
	rv := objc.SendIfResponds[GTMTLResidencySetResource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLResidencySetResource.InUse]
//   - [GTMTLResidencySetResource.SetInUse]
//   - [GTMTLResidencySetResource.GetObject]
//   - [GTMTLResidencySetResource.SetGetObject]
type GTMTLResidencySetResource struct {
	objectivec.Object
}

// GTMTLResidencySetResourceFromID constructs a [GTMTLResidencySetResource] from an objc.ID.
func GTMTLResidencySetResourceFromID(id objc.ID) GTMTLResidencySetResource {
	return GTMTLResidencySetResource{objectivec.Object{ID: id}}
}

// Ensure GTMTLResidencySetResource implements IGTMTLResidencySetResource.
var _ IGTMTLResidencySetResource = GTMTLResidencySetResource{}

// An interface definition for the [GTMTLResidencySetResource] class.
//
// # Methods
//
//   - [IGTMTLResidencySetResource.InUse]
//   - [IGTMTLResidencySetResource.SetInUse]
//   - [IGTMTLResidencySetResource.GetObject]
//   - [IGTMTLResidencySetResource.SetGetObject]
type IGTMTLResidencySetResource interface {
	objectivec.IObject

	// Topic: Methods

	InUse() bool
	SetInUse(value bool)
	GetObject() unsafe.Pointer
	SetGetObject(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTMTLResidencySetResource) Init() GTMTLResidencySetResource {
	rv := objc.SendIfResponds[GTMTLResidencySetResource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLResidencySetResource) Autorelease() GTMTLResidencySetResource {
	rv := objc.SendIfResponds[GTMTLResidencySetResource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLResidencySetResource creates a new GTMTLResidencySetResource instance.
func NewGTMTLResidencySetResource() GTMTLResidencySetResource {
	class := getGTMTLResidencySetResourceClass()
	rv := objc.SendIfResponds[GTMTLResidencySetResource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMTLResidencySetResource) InUse() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("inUse"))
	return rv
}
func (g GTMTLResidencySetResource) SetInUse(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInUse:"), value)
}
func (g GTMTLResidencySetResource) GetObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("object"))
	return rv
}
func (g GTMTLResidencySetResource) SetGetObject(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObject:"), value)
}
