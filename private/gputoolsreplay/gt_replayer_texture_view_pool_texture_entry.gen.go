// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayerTextureViewPoolTextureEntry] class.
var (
	_GTReplayerTextureViewPoolTextureEntryClass     GTReplayerTextureViewPoolTextureEntryClass
	_GTReplayerTextureViewPoolTextureEntryClassOnce sync.Once
)

func getGTReplayerTextureViewPoolTextureEntryClass() GTReplayerTextureViewPoolTextureEntryClass {
	_GTReplayerTextureViewPoolTextureEntryClassOnce.Do(func() {
		_GTReplayerTextureViewPoolTextureEntryClass = GTReplayerTextureViewPoolTextureEntryClass{class: objc.GetClass("GTReplayerTextureViewPoolTextureEntry")}
	})
	return _GTReplayerTextureViewPoolTextureEntryClass
}

// GetGTReplayerTextureViewPoolTextureEntryClass returns the class object for GTReplayerTextureViewPoolTextureEntry.
func GetGTReplayerTextureViewPoolTextureEntryClass() GTReplayerTextureViewPoolTextureEntryClass {
	return getGTReplayerTextureViewPoolTextureEntryClass()
}

type GTReplayerTextureViewPoolTextureEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayerTextureViewPoolTextureEntryClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayerTextureViewPoolTextureEntryClass) Alloc() GTReplayerTextureViewPoolTextureEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolTextureEntry](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayerTextureViewPoolTextureEntry.MaterializeTextureView]
//   - [GTReplayerTextureViewPoolTextureEntry.InitWithTextureDescriptor]
type GTReplayerTextureViewPoolTextureEntry struct {
	objectivec.Object
}

// GTReplayerTextureViewPoolTextureEntryFromID constructs a [GTReplayerTextureViewPoolTextureEntry] from an objc.ID.
func GTReplayerTextureViewPoolTextureEntryFromID(id objc.ID) GTReplayerTextureViewPoolTextureEntry {
	return GTReplayerTextureViewPoolTextureEntry{objectivec.Object{ID: id}}
}

// Ensure GTReplayerTextureViewPoolTextureEntry implements IGTReplayerTextureViewPoolTextureEntry.
var _ IGTReplayerTextureViewPoolTextureEntry = GTReplayerTextureViewPoolTextureEntry{}

// An interface definition for the [GTReplayerTextureViewPoolTextureEntry] class.
//
// # Methods
//
//   - [IGTReplayerTextureViewPoolTextureEntry.MaterializeTextureView]
//   - [IGTReplayerTextureViewPoolTextureEntry.InitWithTextureDescriptor]
type IGTReplayerTextureViewPoolTextureEntry interface {
	objectivec.IObject

	// Topic: Methods

	MaterializeTextureView() objectivec.IObject
	InitWithTextureDescriptor(texture objectivec.IObject, descriptor objectivec.IObject) GTReplayerTextureViewPoolTextureEntry
}

// Init initializes the instance.
func (g GTReplayerTextureViewPoolTextureEntry) Init() GTReplayerTextureViewPoolTextureEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolTextureEntry](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayerTextureViewPoolTextureEntry) Autorelease() GTReplayerTextureViewPoolTextureEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolTextureEntry](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayerTextureViewPoolTextureEntry creates a new GTReplayerTextureViewPoolTextureEntry instance.
func NewGTReplayerTextureViewPoolTextureEntry() GTReplayerTextureViewPoolTextureEntry {
	class := getGTReplayerTextureViewPoolTextureEntryClass()
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolTextureEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayerTextureViewPoolTextureEntryWithTextureDescriptor(texture objectivec.IObject, descriptor objectivec.IObject) GTReplayerTextureViewPoolTextureEntry {
	instance := getGTReplayerTextureViewPoolTextureEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTexture:descriptor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayerTextureViewPoolTextureEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTexture:descriptor:"), texture, descriptor)
	return GTReplayerTextureViewPoolTextureEntryFromID(rv)
}

func (g GTReplayerTextureViewPoolTextureEntry) MaterializeTextureView() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("materializeTextureView"))
	return objectivec.Object{ID: rv}
}
func (g GTReplayerTextureViewPoolTextureEntry) InitWithTextureDescriptor(texture objectivec.IObject, descriptor objectivec.IObject) GTReplayerTextureViewPoolTextureEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolTextureEntry](g.ID, objc.Sel("initWithTexture:descriptor:"), texture, descriptor)
	return rv
}

func (_GTReplayerTextureViewPoolTextureEntryClass GTReplayerTextureViewPoolTextureEntryClass) EntryWithTextureDescriptor(texture objectivec.IObject, descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayerTextureViewPoolTextureEntryClass.class), objc.Sel("entryWithTexture:descriptor:"), texture, descriptor)
	return objectivec.Object{ID: rv}
}
