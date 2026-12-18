// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTVMBufferSubRegionReplayer] class.
var (
	_GTVMBufferSubRegionReplayerClass     GTVMBufferSubRegionReplayerClass
	_GTVMBufferSubRegionReplayerClassOnce sync.Once
)

func getGTVMBufferSubRegionReplayerClass() GTVMBufferSubRegionReplayerClass {
	_GTVMBufferSubRegionReplayerClassOnce.Do(func() {
		_GTVMBufferSubRegionReplayerClass = GTVMBufferSubRegionReplayerClass{class: objc.GetClass("GTVMBufferSubRegion_replayer")}
	})
	return _GTVMBufferSubRegionReplayerClass
}

// GetGTVMBufferSubRegionReplayerClass returns the class object for GTVMBufferSubRegion_replayer.
func GetGTVMBufferSubRegionReplayerClass() GTVMBufferSubRegionReplayerClass {
	return getGTVMBufferSubRegionReplayerClass()
}

type GTVMBufferSubRegionReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTVMBufferSubRegionReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTVMBufferSubRegionReplayerClass) Alloc() GTVMBufferSubRegionReplayer {
	rv := objc.SendIfResponds[GTVMBufferSubRegionReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTVMBufferSubRegionReplayer.GTGPUToolsData]
//   - [GTVMBufferSubRegionReplayer.Bytes]
//   - [GTVMBufferSubRegionReplayer.Length]
//   - [GTVMBufferSubRegionReplayer.SubdataWithRange]
//   - [GTVMBufferSubRegionReplayer.InitWithGTVMBufferRange]
//   - [GTVMBufferSubRegionReplayer.DebugDescription]
//   - [GTVMBufferSubRegionReplayer.Description]
//   - [GTVMBufferSubRegionReplayer.Hash]
//   - [GTVMBufferSubRegionReplayer.Superclass]
type GTVMBufferSubRegionReplayer struct {
	objectivec.Object
}

// GTVMBufferSubRegionReplayerFromID constructs a [GTVMBufferSubRegionReplayer] from an objc.ID.
func GTVMBufferSubRegionReplayerFromID(id objc.ID) GTVMBufferSubRegionReplayer {
	return GTVMBufferSubRegionReplayer{objectivec.Object{ID: id}}
}

// GTVMBufferSubRegion_replayerFromID is an alias for [GTVMBufferSubRegionReplayerFromID] for cross-framework compatibility.
func GTVMBufferSubRegion_replayerFromID(id objc.ID) GTVMBufferSubRegionReplayer {
	return GTVMBufferSubRegionReplayerFromID(id)
}

// Ensure GTVMBufferSubRegionReplayer implements IGTVMBufferSubRegionReplayer.
var _ IGTVMBufferSubRegionReplayer = GTVMBufferSubRegionReplayer{}

// An interface definition for the [GTVMBufferSubRegionReplayer] class.
//
// # Methods
//
//   - [IGTVMBufferSubRegionReplayer.GTGPUToolsData]
//   - [IGTVMBufferSubRegionReplayer.Bytes]
//   - [IGTVMBufferSubRegionReplayer.Length]
//   - [IGTVMBufferSubRegionReplayer.SubdataWithRange]
//   - [IGTVMBufferSubRegionReplayer.InitWithGTVMBufferRange]
//   - [IGTVMBufferSubRegionReplayer.DebugDescription]
//   - [IGTVMBufferSubRegionReplayer.Description]
//   - [IGTVMBufferSubRegionReplayer.Hash]
//   - [IGTVMBufferSubRegionReplayer.Superclass]
type IGTVMBufferSubRegionReplayer interface {
	objectivec.IObject

	// Topic: Methods

	GTGPUToolsData() objectivec.IObject
	Bytes() unsafe.Pointer
	Length() uint64
	SubdataWithRange(range_ foundation.NSRange) objectivec.IObject
	InitWithGTVMBufferRange(gTVMBuffer objectivec.IObject, range_ foundation.NSRange) GTVMBufferSubRegionReplayer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTVMBufferSubRegionReplayer) Init() GTVMBufferSubRegionReplayer {
	rv := objc.SendIfResponds[GTVMBufferSubRegionReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTVMBufferSubRegionReplayer) Autorelease() GTVMBufferSubRegionReplayer {
	rv := objc.SendIfResponds[GTVMBufferSubRegionReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTVMBufferSubRegionReplayer creates a new GTVMBufferSubRegionReplayer instance.
func NewGTVMBufferSubRegionReplayer() GTVMBufferSubRegionReplayer {
	class := getGTVMBufferSubRegionReplayerClass()
	rv := objc.SendIfResponds[GTVMBufferSubRegionReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTVMBufferSubRegionReplayerWithGTVMBufferRange(gTVMBuffer objectivec.IObject, range_ foundation.NSRange) GTVMBufferSubRegionReplayer {
	instance := getGTVMBufferSubRegionReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithGTVMBuffer:range:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferSubRegionReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithGTVMBuffer:range:"), gTVMBuffer, range_)
	return GTVMBufferSubRegionReplayerFromID(rv)
}

func (g GTVMBufferSubRegionReplayer) GTGPUToolsData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("GTGPUToolsData"))
	return objectivec.Object{ID: rv}
}
func (g GTVMBufferSubRegionReplayer) Bytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bytes"))
	return rv
}
func (g GTVMBufferSubRegionReplayer) Length() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("length"))
	return rv
}
func (g GTVMBufferSubRegionReplayer) SubdataWithRange(range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subdataWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (g GTVMBufferSubRegionReplayer) InitWithGTVMBufferRange(gTVMBuffer objectivec.IObject, range_ foundation.NSRange) GTVMBufferSubRegionReplayer {
	rv := objc.SendIfResponds[GTVMBufferSubRegionReplayer](g.ID, objc.Sel("initWithGTVMBuffer:range:"), gTVMBuffer, range_)
	return rv
}

func (g GTVMBufferSubRegionReplayer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferSubRegionReplayer) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferSubRegionReplayer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTVMBufferSubRegionReplayer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
