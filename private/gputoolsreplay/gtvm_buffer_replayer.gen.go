// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTVMBufferReplayer] class.
var (
	_GTVMBufferReplayerClass     GTVMBufferReplayerClass
	_GTVMBufferReplayerClassOnce sync.Once
)

func getGTVMBufferReplayerClass() GTVMBufferReplayerClass {
	_GTVMBufferReplayerClassOnce.Do(func() {
		_GTVMBufferReplayerClass = GTVMBufferReplayerClass{class: objc.GetClass("GTVMBuffer_replayer")}
	})
	return _GTVMBufferReplayerClass
}

// GetGTVMBufferReplayerClass returns the class object for GTVMBuffer_replayer.
func GetGTVMBufferReplayerClass() GTVMBufferReplayerClass {
	return getGTVMBufferReplayerClass()
}

type GTVMBufferReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTVMBufferReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTVMBufferReplayerClass) Alloc() GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTVMBufferReplayer.Bytes]
//   - [GTVMBufferReplayer.Length]
//   - [GTVMBufferReplayer.MutableBytes]
//   - [GTVMBufferReplayer.SetLength]
//   - [GTVMBufferReplayer.SubdataWithRange]
//   - [GTVMBufferReplayer.VmBuffer]
//   - [GTVMBufferReplayer.InitWithCapacity]
//   - [GTVMBufferReplayer.InitWithLength]
//   - [GTVMBufferReplayer.InitWithVMBuffer]
//   - [GTVMBufferReplayer.DebugDescription]
//   - [GTVMBufferReplayer.Description]
//   - [GTVMBufferReplayer.Hash]
//   - [GTVMBufferReplayer.Superclass]
type GTVMBufferReplayer struct {
	objectivec.Object
}

// GTVMBufferReplayerFromID constructs a [GTVMBufferReplayer] from an objc.ID.
func GTVMBufferReplayerFromID(id objc.ID) GTVMBufferReplayer {
	return GTVMBufferReplayer{objectivec.Object{ID: id}}
}

// GTVMBuffer_replayerFromID is an alias for [GTVMBufferReplayerFromID] for cross-framework compatibility.
func GTVMBuffer_replayerFromID(id objc.ID) GTVMBufferReplayer { return GTVMBufferReplayerFromID(id) }

// Ensure GTVMBufferReplayer implements IGTVMBufferReplayer.
var _ IGTVMBufferReplayer = GTVMBufferReplayer{}

// An interface definition for the [GTVMBufferReplayer] class.
//
// # Methods
//
//   - [IGTVMBufferReplayer.Bytes]
//   - [IGTVMBufferReplayer.Length]
//   - [IGTVMBufferReplayer.MutableBytes]
//   - [IGTVMBufferReplayer.SetLength]
//   - [IGTVMBufferReplayer.SubdataWithRange]
//   - [IGTVMBufferReplayer.VmBuffer]
//   - [IGTVMBufferReplayer.InitWithCapacity]
//   - [IGTVMBufferReplayer.InitWithLength]
//   - [IGTVMBufferReplayer.InitWithVMBuffer]
//   - [IGTVMBufferReplayer.DebugDescription]
//   - [IGTVMBufferReplayer.Description]
//   - [IGTVMBufferReplayer.Hash]
//   - [IGTVMBufferReplayer.Superclass]
type IGTVMBufferReplayer interface {
	objectivec.IObject

	// Topic: Methods

	Bytes() unsafe.Pointer
	Length() uint64
	MutableBytes() unsafe.Pointer
	SetLength(length uint64)
	SubdataWithRange(range_ foundation.NSRange) objectivec.IObject
	VmBuffer() *VMBuffer
	InitWithCapacity(capacity uint64) GTVMBufferReplayer
	InitWithLength(length uint64) GTVMBufferReplayer
	InitWithVMBuffer(vMBuffer *VMBuffer) GTVMBufferReplayer
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTVMBufferReplayer) Init() GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTVMBufferReplayer) Autorelease() GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTVMBufferReplayer creates a new GTVMBufferReplayer instance.
func NewGTVMBufferReplayer() GTVMBufferReplayer {
	class := getGTVMBufferReplayerClass()
	rv := objc.SendIfResponds[GTVMBufferReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTVMBufferReplayerWithCapacity(capacity uint64) GTVMBufferReplayer {
	instance := getGTVMBufferReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return GTVMBufferReplayerFromID(rv)
}

func NewGTVMBufferReplayerWithLength(length uint64) GTVMBufferReplayer {
	instance := getGTVMBufferReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLength:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLength:"), length)
	return GTVMBufferReplayerFromID(rv)
}

func NewGTVMBufferReplayerWithVMBuffer(vMBuffer *VMBuffer) GTVMBufferReplayer {
	instance := getGTVMBufferReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVMBuffer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTVMBufferReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMBuffer:"), unsafe.Pointer(vMBuffer))
	return GTVMBufferReplayerFromID(rv)
}

func (g GTVMBufferReplayer) Bytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bytes"))
	return rv
}
func (g GTVMBufferReplayer) Length() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("length"))
	return rv
}
func (g GTVMBufferReplayer) MutableBytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("mutableBytes"))
	return rv
}
func (g GTVMBufferReplayer) SetLength(length uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLength:"), length)
}
func (g GTVMBufferReplayer) SubdataWithRange(range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subdataWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (g GTVMBufferReplayer) InitWithCapacity(capacity uint64) GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("initWithCapacity:"), capacity)
	return rv
}
func (g GTVMBufferReplayer) InitWithLength(length uint64) GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("initWithLength:"), length)
	return rv
}
func (g GTVMBufferReplayer) InitWithVMBuffer(vMBuffer *VMBuffer) GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("initWithVMBuffer:"), unsafe.Pointer(vMBuffer))
	return rv
}

func (g GTVMBufferReplayer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferReplayer) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferReplayer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTVMBufferReplayer) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
func (g GTVMBufferReplayer) VmBuffer() *VMBuffer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("vmBuffer"))
	return (*VMBuffer)(rv)
}
