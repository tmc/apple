// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayerTextureViewPoolBufferEntry] class.
var (
	_GTReplayerTextureViewPoolBufferEntryClass     GTReplayerTextureViewPoolBufferEntryClass
	_GTReplayerTextureViewPoolBufferEntryClassOnce sync.Once
)

func getGTReplayerTextureViewPoolBufferEntryClass() GTReplayerTextureViewPoolBufferEntryClass {
	_GTReplayerTextureViewPoolBufferEntryClassOnce.Do(func() {
		_GTReplayerTextureViewPoolBufferEntryClass = GTReplayerTextureViewPoolBufferEntryClass{class: objc.GetClass("GTReplayerTextureViewPoolBufferEntry")}
	})
	return _GTReplayerTextureViewPoolBufferEntryClass
}

// GetGTReplayerTextureViewPoolBufferEntryClass returns the class object for GTReplayerTextureViewPoolBufferEntry.
func GetGTReplayerTextureViewPoolBufferEntryClass() GTReplayerTextureViewPoolBufferEntryClass {
	return getGTReplayerTextureViewPoolBufferEntryClass()
}

type GTReplayerTextureViewPoolBufferEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayerTextureViewPoolBufferEntryClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayerTextureViewPoolBufferEntryClass) Alloc() GTReplayerTextureViewPoolBufferEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolBufferEntry](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayerTextureViewPoolBufferEntry.MaterializeTextureView]
//   - [GTReplayerTextureViewPoolBufferEntry.InitWithBufferDescriptorOffsetBytesPerRow]
type GTReplayerTextureViewPoolBufferEntry struct {
	objectivec.Object
}

// GTReplayerTextureViewPoolBufferEntryFromID constructs a [GTReplayerTextureViewPoolBufferEntry] from an objc.ID.
func GTReplayerTextureViewPoolBufferEntryFromID(id objc.ID) GTReplayerTextureViewPoolBufferEntry {
	return GTReplayerTextureViewPoolBufferEntry{objectivec.Object{ID: id}}
}

// Ensure GTReplayerTextureViewPoolBufferEntry implements IGTReplayerTextureViewPoolBufferEntry.
var _ IGTReplayerTextureViewPoolBufferEntry = GTReplayerTextureViewPoolBufferEntry{}

// An interface definition for the [GTReplayerTextureViewPoolBufferEntry] class.
//
// # Methods
//
//   - [IGTReplayerTextureViewPoolBufferEntry.MaterializeTextureView]
//   - [IGTReplayerTextureViewPoolBufferEntry.InitWithBufferDescriptorOffsetBytesPerRow]
type IGTReplayerTextureViewPoolBufferEntry interface {
	objectivec.IObject

	// Topic: Methods

	MaterializeTextureView() objectivec.IObject
	InitWithBufferDescriptorOffsetBytesPerRow(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64) GTReplayerTextureViewPoolBufferEntry
}

// Init initializes the instance.
func (g GTReplayerTextureViewPoolBufferEntry) Init() GTReplayerTextureViewPoolBufferEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolBufferEntry](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayerTextureViewPoolBufferEntry) Autorelease() GTReplayerTextureViewPoolBufferEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolBufferEntry](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayerTextureViewPoolBufferEntry creates a new GTReplayerTextureViewPoolBufferEntry instance.
func NewGTReplayerTextureViewPoolBufferEntry() GTReplayerTextureViewPoolBufferEntry {
	class := getGTReplayerTextureViewPoolBufferEntryClass()
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolBufferEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayerTextureViewPoolBufferEntryWithBufferDescriptorOffsetBytesPerRow(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64) GTReplayerTextureViewPoolBufferEntry {
	instance := getGTReplayerTextureViewPoolBufferEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBuffer:descriptor:offset:bytesPerRow:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayerTextureViewPoolBufferEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBuffer:descriptor:offset:bytesPerRow:"), buffer, descriptor, offset, row)
	return GTReplayerTextureViewPoolBufferEntryFromID(rv)
}

func (g GTReplayerTextureViewPoolBufferEntry) MaterializeTextureView() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("materializeTextureView"))
	return objectivec.Object{ID: rv}
}
func (g GTReplayerTextureViewPoolBufferEntry) InitWithBufferDescriptorOffsetBytesPerRow(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64) GTReplayerTextureViewPoolBufferEntry {
	rv := objc.SendIfResponds[GTReplayerTextureViewPoolBufferEntry](g.ID, objc.Sel("initWithBuffer:descriptor:offset:bytesPerRow:"), buffer, descriptor, offset, row)
	return rv
}

func (_GTReplayerTextureViewPoolBufferEntryClass GTReplayerTextureViewPoolBufferEntryClass) EntryWithBufferDescriptorOffsetBytesPerRow(buffer objectivec.IObject, descriptor objectivec.IObject, offset uint64, row uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTReplayerTextureViewPoolBufferEntryClass.class), objc.Sel("entryWithBuffer:descriptor:offset:bytesPerRow:"), buffer, descriptor, offset, row)
	return objectivec.Object{ID: rv}
}
