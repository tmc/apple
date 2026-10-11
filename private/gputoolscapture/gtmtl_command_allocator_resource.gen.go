// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCommandAllocatorResource] class.
var (
	_GTMTLCommandAllocatorResourceClass     GTMTLCommandAllocatorResourceClass
	_GTMTLCommandAllocatorResourceClassOnce sync.Once
)

func getGTMTLCommandAllocatorResourceClass() GTMTLCommandAllocatorResourceClass {
	_GTMTLCommandAllocatorResourceClassOnce.Do(func() {
		_GTMTLCommandAllocatorResourceClass = GTMTLCommandAllocatorResourceClass{class: objc.GetClass("GTMTLCommandAllocatorResource")}
	})
	return _GTMTLCommandAllocatorResourceClass
}

// GetGTMTLCommandAllocatorResourceClass returns the class object for GTMTLCommandAllocatorResource.
func GetGTMTLCommandAllocatorResourceClass() GTMTLCommandAllocatorResourceClass {
	return getGTMTLCommandAllocatorResourceClass()
}

type GTMTLCommandAllocatorResourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCommandAllocatorResourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCommandAllocatorResourceClass) Alloc() GTMTLCommandAllocatorResource {
	rv := objc.SendIfResponds[GTMTLCommandAllocatorResource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLCommandAllocatorResource.GetObject]
//   - [GTMTLCommandAllocatorResource.SetGetObject]
//   - [GTMTLCommandAllocatorResource.InUse]
//   - [GTMTLCommandAllocatorResource.SetInUse]
type GTMTLCommandAllocatorResource struct {
	objectivec.Object
}

// GTMTLCommandAllocatorResourceFromID constructs a [GTMTLCommandAllocatorResource] from an objc.ID.
func GTMTLCommandAllocatorResourceFromID(id objc.ID) GTMTLCommandAllocatorResource {
	return GTMTLCommandAllocatorResource{objectivec.Object{ID: id}}
}

// Ensure GTMTLCommandAllocatorResource implements IGTMTLCommandAllocatorResource.
var _ IGTMTLCommandAllocatorResource = GTMTLCommandAllocatorResource{}

// An interface definition for the [GTMTLCommandAllocatorResource] class.
//
// # Methods
//
//   - [IGTMTLCommandAllocatorResource.GetObject]
//   - [IGTMTLCommandAllocatorResource.SetGetObject]
//   - [IGTMTLCommandAllocatorResource.InUse]
//   - [IGTMTLCommandAllocatorResource.SetInUse]
type IGTMTLCommandAllocatorResource interface {
	objectivec.IObject

	// Topic: Methods

	GetObject() objectivec.IObject
	SetGetObject(value objectivec.IObject)
	InUse() bool
	SetInUse(value bool)
}

// Init initializes the instance.
func (g GTMTLCommandAllocatorResource) Init() GTMTLCommandAllocatorResource {
	rv := objc.SendIfResponds[GTMTLCommandAllocatorResource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCommandAllocatorResource) Autorelease() GTMTLCommandAllocatorResource {
	rv := objc.SendIfResponds[GTMTLCommandAllocatorResource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCommandAllocatorResource creates a new GTMTLCommandAllocatorResource instance.
func NewGTMTLCommandAllocatorResource() GTMTLCommandAllocatorResource {
	class := getGTMTLCommandAllocatorResourceClass()
	rv := objc.SendIfResponds[GTMTLCommandAllocatorResource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMTLCommandAllocatorResource) GetObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("object"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLCommandAllocatorResource) SetGetObject(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObject:"), value)
}
func (g GTMTLCommandAllocatorResource) InUse() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("inUse"))
	return rv
}
func (g GTMTLCommandAllocatorResource) SetInUse(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInUse:"), value)
}
