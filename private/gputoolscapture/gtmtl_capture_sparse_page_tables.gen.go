// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCaptureSparsePageTables] class.
var (
	_GTMTLCaptureSparsePageTablesClass     GTMTLCaptureSparsePageTablesClass
	_GTMTLCaptureSparsePageTablesClassOnce sync.Once
)

func getGTMTLCaptureSparsePageTablesClass() GTMTLCaptureSparsePageTablesClass {
	_GTMTLCaptureSparsePageTablesClassOnce.Do(func() {
		_GTMTLCaptureSparsePageTablesClass = GTMTLCaptureSparsePageTablesClass{class: objc.GetClass("GTMTLCaptureSparsePageTables")}
	})
	return _GTMTLCaptureSparsePageTablesClass
}

// GetGTMTLCaptureSparsePageTablesClass returns the class object for GTMTLCaptureSparsePageTables.
func GetGTMTLCaptureSparsePageTablesClass() GTMTLCaptureSparsePageTablesClass {
	return getGTMTLCaptureSparsePageTablesClass()
}

type GTMTLCaptureSparsePageTablesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCaptureSparsePageTablesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCaptureSparsePageTablesClass) Alloc() GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLCaptureSparsePageTables.RegisterTextureDescriptor]
//   - [GTMTLCaptureSparsePageTables.UnregisterTexture]
//   - [GTMTLCaptureSparsePageTables.Purge]
//   - [GTMTLCaptureSparsePageTables.Heaps]
//   - [GTMTLCaptureSparsePageTables.InitWithDevice]
type GTMTLCaptureSparsePageTables struct {
	objectivec.Object
}

// GTMTLCaptureSparsePageTablesFromID constructs a [GTMTLCaptureSparsePageTables] from an objc.ID.
func GTMTLCaptureSparsePageTablesFromID(id objc.ID) GTMTLCaptureSparsePageTables {
	return GTMTLCaptureSparsePageTables{objectivec.Object{ID: id}}
}

// Ensure GTMTLCaptureSparsePageTables implements IGTMTLCaptureSparsePageTables.
var _ IGTMTLCaptureSparsePageTables = GTMTLCaptureSparsePageTables{}

// An interface definition for the [GTMTLCaptureSparsePageTables] class.
//
// # Methods
//
//   - [IGTMTLCaptureSparsePageTables.RegisterTextureDescriptor]
//   - [IGTMTLCaptureSparsePageTables.UnregisterTexture]
//   - [IGTMTLCaptureSparsePageTables.Purge]
//   - [IGTMTLCaptureSparsePageTables.Heaps]
//   - [IGTMTLCaptureSparsePageTables.InitWithDevice]
type IGTMTLCaptureSparsePageTables interface {
	objectivec.IObject

	// Topic: Methods

	RegisterTextureDescriptor(texture uint64, descriptor objectivec.IObject)
	UnregisterTexture(texture uint64)
	Purge()
	Heaps() objectivec.IObject
	InitWithDevice(device objectivec.IObject) GTMTLCaptureSparsePageTables
}

// Init initializes the instance.
func (g GTMTLCaptureSparsePageTables) Init() GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCaptureSparsePageTables) Autorelease() GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCaptureSparsePageTables creates a new GTMTLCaptureSparsePageTables instance.
func NewGTMTLCaptureSparsePageTables() GTMTLCaptureSparsePageTables {
	class := getGTMTLCaptureSparsePageTablesClass()
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLCaptureSparsePageTablesWithDevice(device objectivec.IObject) GTMTLCaptureSparsePageTables {
	instance := getGTMTLCaptureSparsePageTablesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return GTMTLCaptureSparsePageTablesFromID(rv)
}

func (g GTMTLCaptureSparsePageTables) RegisterTextureDescriptor(texture uint64, descriptor objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("registerTexture:descriptor:"), texture, descriptor)
}
func (g GTMTLCaptureSparsePageTables) UnregisterTexture(texture uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("unregisterTexture:"), texture)
}
func (g GTMTLCaptureSparsePageTables) Purge() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("purge"))
}
func (g GTMTLCaptureSparsePageTables) Heaps() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("heaps"))
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureSparsePageTables) InitWithDevice(device objectivec.IObject) GTMTLCaptureSparsePageTables {
	rv := objc.SendIfResponds[GTMTLCaptureSparsePageTables](g.ID, objc.Sel("initWithDevice:"), device)
	return rv
}
