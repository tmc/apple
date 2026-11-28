// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLBufferResource] class.
var (
	_GTMTLBufferResourceClass     GTMTLBufferResourceClass
	_GTMTLBufferResourceClassOnce sync.Once
)

func getGTMTLBufferResourceClass() GTMTLBufferResourceClass {
	_GTMTLBufferResourceClassOnce.Do(func() {
		_GTMTLBufferResourceClass = GTMTLBufferResourceClass{class: objc.GetClass("GTMTLBufferResource")}
	})
	return _GTMTLBufferResourceClass
}

// GetGTMTLBufferResourceClass returns the class object for GTMTLBufferResource.
func GetGTMTLBufferResourceClass() GTMTLBufferResourceClass {
	return getGTMTLBufferResourceClass()
}

type GTMTLBufferResourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLBufferResourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLBufferResourceClass) Alloc() GTMTLBufferResource {
	rv := objc.SendIfResponds[GTMTLBufferResource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLBufferResource.InUse]
//   - [GTMTLBufferResource.SetInUse]
//   - [GTMTLBufferResource.GetObject]
//   - [GTMTLBufferResource.SetGetObject]
type GTMTLBufferResource struct {
	objectivec.Object
}

// GTMTLBufferResourceFromID constructs a [GTMTLBufferResource] from an objc.ID.
func GTMTLBufferResourceFromID(id objc.ID) GTMTLBufferResource {
	return GTMTLBufferResource{objectivec.Object{ID: id}}
}

// Ensure GTMTLBufferResource implements IGTMTLBufferResource.
var _ IGTMTLBufferResource = GTMTLBufferResource{}

// An interface definition for the [GTMTLBufferResource] class.
//
// # Methods
//
//   - [IGTMTLBufferResource.InUse]
//   - [IGTMTLBufferResource.SetInUse]
//   - [IGTMTLBufferResource.GetObject]
//   - [IGTMTLBufferResource.SetGetObject]
type IGTMTLBufferResource interface {
	objectivec.IObject

	// Topic: Methods

	InUse() bool
	SetInUse(value bool)
	GetObject() unsafe.Pointer
	SetGetObject(value unsafe.Pointer)
}

// Init initializes the instance.
func (g GTMTLBufferResource) Init() GTMTLBufferResource {
	rv := objc.SendIfResponds[GTMTLBufferResource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLBufferResource) Autorelease() GTMTLBufferResource {
	rv := objc.SendIfResponds[GTMTLBufferResource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLBufferResource creates a new GTMTLBufferResource instance.
func NewGTMTLBufferResource() GTMTLBufferResource {
	class := getGTMTLBufferResourceClass()
	rv := objc.SendIfResponds[GTMTLBufferResource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMTLBufferResource) InUse() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("inUse"))
	return rv
}
func (g GTMTLBufferResource) SetInUse(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInUse:"), value)
}
func (g GTMTLBufferResource) GetObject() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("object"))
	return rv
}
func (g GTMTLBufferResource) SetGetObject(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObject:"), value)
}
