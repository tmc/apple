// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLResourceUsageItem] class.
var (
	_GTMTLResourceUsageItemClass     GTMTLResourceUsageItemClass
	_GTMTLResourceUsageItemClassOnce sync.Once
)

func getGTMTLResourceUsageItemClass() GTMTLResourceUsageItemClass {
	_GTMTLResourceUsageItemClassOnce.Do(func() {
		_GTMTLResourceUsageItemClass = GTMTLResourceUsageItemClass{class: objc.GetClass("GTMTLResourceUsageItem")}
	})
	return _GTMTLResourceUsageItemClass
}

// GetGTMTLResourceUsageItemClass returns the class object for GTMTLResourceUsageItem.
func GetGTMTLResourceUsageItemClass() GTMTLResourceUsageItemClass {
	return getGTMTLResourceUsageItemClass()
}

type GTMTLResourceUsageItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLResourceUsageItemClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLResourceUsageItemClass) Alloc() GTMTLResourceUsageItem {
	rv := objc.SendIfResponds[GTMTLResourceUsageItem](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLResourceUsageItem.EncodeWithCoder]
//   - [GTMTLResourceUsageItem.Kind]
//   - [GTMTLResourceUsageItem.SetKind]
//   - [GTMTLResourceUsageItem.ResourceID]
//   - [GTMTLResourceUsageItem.SetResourceID]
//   - [GTMTLResourceUsageItem.Stage]
//   - [GTMTLResourceUsageItem.SetStage]
//   - [GTMTLResourceUsageItem.Usage]
//   - [GTMTLResourceUsageItem.SetUsage]
//   - [GTMTLResourceUsageItem.InitWithCoder]
type GTMTLResourceUsageItem struct {
	objectivec.Object
}

// GTMTLResourceUsageItemFromID constructs a [GTMTLResourceUsageItem] from an objc.ID.
func GTMTLResourceUsageItemFromID(id objc.ID) GTMTLResourceUsageItem {
	return GTMTLResourceUsageItem{objectivec.Object{ID: id}}
}

// Ensure GTMTLResourceUsageItem implements IGTMTLResourceUsageItem.
var _ IGTMTLResourceUsageItem = GTMTLResourceUsageItem{}

// An interface definition for the [GTMTLResourceUsageItem] class.
//
// # Methods
//
//   - [IGTMTLResourceUsageItem.EncodeWithCoder]
//   - [IGTMTLResourceUsageItem.Kind]
//   - [IGTMTLResourceUsageItem.SetKind]
//   - [IGTMTLResourceUsageItem.ResourceID]
//   - [IGTMTLResourceUsageItem.SetResourceID]
//   - [IGTMTLResourceUsageItem.Stage]
//   - [IGTMTLResourceUsageItem.SetStage]
//   - [IGTMTLResourceUsageItem.Usage]
//   - [IGTMTLResourceUsageItem.SetUsage]
//   - [IGTMTLResourceUsageItem.InitWithCoder]
type IGTMTLResourceUsageItem interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Kind() uint64
	SetKind(value uint64)
	ResourceID() uint64
	SetResourceID(value uint64)
	Stage() byte
	SetStage(value byte)
	Usage() byte
	SetUsage(value byte)
	InitWithCoder(coder foundation.INSCoder) GTMTLResourceUsageItem
}

// Init initializes the instance.
func (g GTMTLResourceUsageItem) Init() GTMTLResourceUsageItem {
	rv := objc.SendIfResponds[GTMTLResourceUsageItem](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLResourceUsageItem) Autorelease() GTMTLResourceUsageItem {
	rv := objc.SendIfResponds[GTMTLResourceUsageItem](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLResourceUsageItem creates a new GTMTLResourceUsageItem instance.
func NewGTMTLResourceUsageItem() GTMTLResourceUsageItem {
	class := getGTMTLResourceUsageItemClass()
	rv := objc.SendIfResponds[GTMTLResourceUsageItem](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMTLResourceUsageItemWithCoder(coder objectivec.IObject) GTMTLResourceUsageItem {
	instance := getGTMTLResourceUsageItemClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMTLResourceUsageItem{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMTLResourceUsageItemFromID(rv)
}

func (g GTMTLResourceUsageItem) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMTLResourceUsageItem) InitWithCoder(coder foundation.INSCoder) GTMTLResourceUsageItem {
	rv := objc.SendIfResponds[GTMTLResourceUsageItem](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMTLResourceUsageItemClass GTMTLResourceUsageItemClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMTLResourceUsageItemClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTMTLResourceUsageItem) Kind() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("kind"))
	return rv
}
func (g GTMTLResourceUsageItem) SetKind(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setKind:"), value)
}
func (g GTMTLResourceUsageItem) ResourceID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("resourceID"))
	return rv
}
func (g GTMTLResourceUsageItem) SetResourceID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setResourceID:"), value)
}
func (g GTMTLResourceUsageItem) Stage() byte {
	rv := objc.SendIfResponds[byte](g.ID, objc.Sel("stage"))
	return rv
}
func (g GTMTLResourceUsageItem) SetStage(value byte) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStage:"), value)
}
func (g GTMTLResourceUsageItem) Usage() byte {
	rv := objc.SendIfResponds[byte](g.ID, objc.Sel("usage"))
	return rv
}
func (g GTMTLResourceUsageItem) SetUsage(value byte) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUsage:"), value)
}
