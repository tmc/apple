// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTStashItem] class.
var (
	_GTStashItemClass     GTStashItemClass
	_GTStashItemClassOnce sync.Once
)

func getGTStashItemClass() GTStashItemClass {
	_GTStashItemClassOnce.Do(func() {
		_GTStashItemClass = GTStashItemClass{class: objc.GetClass("GTStashItem")}
	})
	return _GTStashItemClass
}

// GetGTStashItemClass returns the class object for GTStashItem.
func GetGTStashItemClass() GTStashItemClass {
	return getGTStashItemClass()
}

type GTStashItemClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTStashItemClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTStashItemClass) Alloc() GTStashItem {
	rv := objc.SendIfResponds[GTStashItem](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTStashItem.EncodeWithCoder]
//   - [GTStashItem.ItemId]
//   - [GTStashItem.SetItemId]
//   - [GTStashItem.SessionId]
//   - [GTStashItem.SetSessionId]
//   - [GTStashItem.InitWithCoder]
type GTStashItem struct {
	objectivec.Object
}

// GTStashItemFromID constructs a [GTStashItem] from an objc.ID.
func GTStashItemFromID(id objc.ID) GTStashItem {
	return GTStashItem{objectivec.Object{ID: id}}
}

// Ensure GTStashItem implements IGTStashItem.
var _ IGTStashItem = GTStashItem{}

// An interface definition for the [GTStashItem] class.
//
// # Methods
//
//   - [IGTStashItem.EncodeWithCoder]
//   - [IGTStashItem.ItemId]
//   - [IGTStashItem.SetItemId]
//   - [IGTStashItem.SessionId]
//   - [IGTStashItem.SetSessionId]
//   - [IGTStashItem.InitWithCoder]
type IGTStashItem interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	ItemId() uint64
	SetItemId(value uint64)
	SessionId() uint64
	SetSessionId(value uint64)
	InitWithCoder(coder foundation.INSCoder) GTStashItem
}

// Init initializes the instance.
func (g GTStashItem) Init() GTStashItem {
	rv := objc.SendIfResponds[GTStashItem](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTStashItem) Autorelease() GTStashItem {
	rv := objc.SendIfResponds[GTStashItem](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTStashItem creates a new GTStashItem instance.
func NewGTStashItem() GTStashItem {
	class := getGTStashItemClass()
	rv := objc.SendIfResponds[GTStashItem](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTStashItemWithCoder(coder objectivec.IObject) GTStashItem {
	instance := getGTStashItemClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTStashItem{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTStashItemFromID(rv)
}

func (g GTStashItem) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTStashItem) InitWithCoder(coder foundation.INSCoder) GTStashItem {
	rv := objc.SendIfResponds[GTStashItem](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTStashItemClass GTStashItemClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTStashItemClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTStashItemClass GTStashItemClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTStashItemClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTStashItem) ItemId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("itemId"))
	return rv
}
func (g GTStashItem) SetItemId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setItemId:"), value)
}
func (g GTStashItem) SessionId() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionId"))
	return rv
}
func (g GTStashItem) SetSessionId(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionId:"), value)
}
