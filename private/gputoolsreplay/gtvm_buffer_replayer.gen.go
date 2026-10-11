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
//   - [GTVMBufferReplayer.SubdataWithRange]
//   - [GTVMBufferReplayer.SetLength]
//   - [GTVMBufferReplayer.Length]
//   - [GTVMBufferReplayer.Bytes]
//   - [GTVMBufferReplayer.Dealloc]
//   - [GTVMBufferReplayer.MutableBytes]
//   - [GTVMBufferReplayer.InitWithLength]
//   - [GTVMBufferReplayer.InitWithCapacity]
//   - [GTVMBufferReplayer.InitWithVMBuffer]
//   - [GTVMBufferReplayer.VmBuffer]
//   - [GTVMBufferReplayer.Hash]
//   - [GTVMBufferReplayer.Superclass]
//   - [GTVMBufferReplayer.Description]
//   - [GTVMBufferReplayer.DebugDescription]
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
//   - [IGTVMBufferReplayer.SubdataWithRange]
//   - [IGTVMBufferReplayer.SetLength]
//   - [IGTVMBufferReplayer.Length]
//   - [IGTVMBufferReplayer.Bytes]
//   - [IGTVMBufferReplayer.Dealloc]
//   - [IGTVMBufferReplayer.MutableBytes]
//   - [IGTVMBufferReplayer.InitWithLength]
//   - [IGTVMBufferReplayer.InitWithCapacity]
//   - [IGTVMBufferReplayer.InitWithVMBuffer]
//   - [IGTVMBufferReplayer.VmBuffer]
//   - [IGTVMBufferReplayer.Hash]
//   - [IGTVMBufferReplayer.Superclass]
//   - [IGTVMBufferReplayer.Description]
//   - [IGTVMBufferReplayer.DebugDescription]
type IGTVMBufferReplayer interface {
	objectivec.IObject

	// Topic: Methods

	SubdataWithRange(range_ unsafe.Pointer) objectivec.IObject
	SetLength(length uint64)
	Length() uint64
	Bytes() unsafe.Pointer
	Dealloc()
	MutableBytes() unsafe.Pointer
	InitWithLength(length uint64) GTVMBufferReplayer
	InitWithCapacity(capacity uint64) GTVMBufferReplayer
	InitWithVMBuffer(vmbuffer *uintptr) GTVMBufferReplayer
	VmBuffer() unsafe.Pointer
	Hash() uint64
	Superclass() objectivec.Class
	Description() string
	DebugDescription() string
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

func NewGTVMBuffer_replayerWithCapacity(capacity uint64) GTVMBufferReplayer {
	instance := getGTVMBufferReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return GTVMBufferReplayerFromID(rv)
}

func NewGTVMBuffer_replayerWithLength(length uint64) GTVMBufferReplayer {
	instance := getGTVMBufferReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLength:"), length)
	return GTVMBufferReplayerFromID(rv)
}

func NewGTVMBuffer_replayerWithVMBuffer(vmbuffer *uintptr) GTVMBufferReplayer {
	instance := getGTVMBufferReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVMBuffer:"), vmbuffer)
	return GTVMBufferReplayerFromID(rv)
}

func (g GTVMBufferReplayer) SubdataWithRange(range_ unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("subdataWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
func (g GTVMBufferReplayer) SetLength(length uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setLength:"), length)
}
func (g GTVMBufferReplayer) Length() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("length"))
	return rv
}
func (g GTVMBufferReplayer) Bytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("bytes"))
	return rv
}
func (g GTVMBufferReplayer) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
func (g GTVMBufferReplayer) MutableBytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("mutableBytes"))
	return rv
}
func (g GTVMBufferReplayer) InitWithLength(length uint64) GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("initWithLength:"), length)
	return rv
}
func (g GTVMBufferReplayer) InitWithCapacity(capacity uint64) GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("initWithCapacity:"), capacity)
	return rv
}
func (g GTVMBufferReplayer) InitWithVMBuffer(vmbuffer *uintptr) GTVMBufferReplayer {
	rv := objc.SendIfResponds[GTVMBufferReplayer](g.ID, objc.Sel("initWithVMBuffer:"), vmbuffer)
	return rv
}

func (g GTVMBufferReplayer) VmBuffer() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("vmBuffer"))
	return rv
}
func (g GTVMBufferReplayer) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTVMBufferReplayer) Superclass() objectivec.Class {
	rv := objc.SendIfResponds[objectivec.Class](g.ID, objc.Sel("superclass"))
	return objectivec.Class(rv)
}
func (g GTVMBufferReplayer) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTVMBufferReplayer) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
