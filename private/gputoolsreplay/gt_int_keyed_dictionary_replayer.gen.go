// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTIntKeyedDictionaryReplayer] class.
var (
	_GTIntKeyedDictionaryReplayerClass     GTIntKeyedDictionaryReplayerClass
	_GTIntKeyedDictionaryReplayerClassOnce sync.Once
)

func getGTIntKeyedDictionaryReplayerClass() GTIntKeyedDictionaryReplayerClass {
	_GTIntKeyedDictionaryReplayerClassOnce.Do(func() {
		_GTIntKeyedDictionaryReplayerClass = GTIntKeyedDictionaryReplayerClass{class: objc.GetClass("GTIntKeyedDictionary_replayer")}
	})
	return _GTIntKeyedDictionaryReplayerClass
}

// GetGTIntKeyedDictionaryReplayerClass returns the class object for GTIntKeyedDictionary_replayer.
func GetGTIntKeyedDictionaryReplayerClass() GTIntKeyedDictionaryReplayerClass {
	return getGTIntKeyedDictionaryReplayerClass()
}

type GTIntKeyedDictionaryReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTIntKeyedDictionaryReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTIntKeyedDictionaryReplayerClass) Alloc() GTIntKeyedDictionaryReplayer {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTIntKeyedDictionaryReplayer.EnumerateKeysAndObjectsUsingBlock]
//   - [GTIntKeyedDictionaryReplayer.RemoveAllObjects]
//   - [GTIntKeyedDictionaryReplayer.RemoveObjectForKey]
//   - [GTIntKeyedDictionaryReplayer.SetObjectForKey]
//   - [GTIntKeyedDictionaryReplayer.EncodeWithCoder]
//   - [GTIntKeyedDictionaryReplayer.AllKeys]
//   - [GTIntKeyedDictionaryReplayer.Count]
//   - [GTIntKeyedDictionaryReplayer.Dealloc]
//   - [GTIntKeyedDictionaryReplayer.ObjectForKey]
//   - [GTIntKeyedDictionaryReplayer.ObjectForIntKey]
//   - [GTIntKeyedDictionaryReplayer.RemoveObjectForIntKey]
//   - [GTIntKeyedDictionaryReplayer.SetObjectForIntKey]
//   - [GTIntKeyedDictionaryReplayer.InitWithCapacity]
//   - [GTIntKeyedDictionaryReplayer.InitWithCoder]
//   - [GTIntKeyedDictionaryReplayer.InitWithIntKeyedDictionary]
type GTIntKeyedDictionaryReplayer struct {
	objectivec.Object
}

// GTIntKeyedDictionaryReplayerFromID constructs a [GTIntKeyedDictionaryReplayer] from an objc.ID.
func GTIntKeyedDictionaryReplayerFromID(id objc.ID) GTIntKeyedDictionaryReplayer {
	return GTIntKeyedDictionaryReplayer{objectivec.Object{ID: id}}
}

// GTIntKeyedDictionary_replayerFromID is an alias for [GTIntKeyedDictionaryReplayerFromID] for cross-framework compatibility.
func GTIntKeyedDictionary_replayerFromID(id objc.ID) GTIntKeyedDictionaryReplayer {
	return GTIntKeyedDictionaryReplayerFromID(id)
}

// Ensure GTIntKeyedDictionaryReplayer implements IGTIntKeyedDictionaryReplayer.
var _ IGTIntKeyedDictionaryReplayer = GTIntKeyedDictionaryReplayer{}

// An interface definition for the [GTIntKeyedDictionaryReplayer] class.
//
// # Methods
//
//   - [IGTIntKeyedDictionaryReplayer.EnumerateKeysAndObjectsUsingBlock]
//   - [IGTIntKeyedDictionaryReplayer.RemoveAllObjects]
//   - [IGTIntKeyedDictionaryReplayer.RemoveObjectForKey]
//   - [IGTIntKeyedDictionaryReplayer.SetObjectForKey]
//   - [IGTIntKeyedDictionaryReplayer.EncodeWithCoder]
//   - [IGTIntKeyedDictionaryReplayer.AllKeys]
//   - [IGTIntKeyedDictionaryReplayer.Count]
//   - [IGTIntKeyedDictionaryReplayer.Dealloc]
//   - [IGTIntKeyedDictionaryReplayer.ObjectForKey]
//   - [IGTIntKeyedDictionaryReplayer.ObjectForIntKey]
//   - [IGTIntKeyedDictionaryReplayer.RemoveObjectForIntKey]
//   - [IGTIntKeyedDictionaryReplayer.SetObjectForIntKey]
//   - [IGTIntKeyedDictionaryReplayer.InitWithCapacity]
//   - [IGTIntKeyedDictionaryReplayer.InitWithCoder]
//   - [IGTIntKeyedDictionaryReplayer.InitWithIntKeyedDictionary]
type IGTIntKeyedDictionaryReplayer interface {
	objectivec.IObject

	// Topic: Methods

	EnumerateKeysAndObjectsUsingBlock(block unsafe.Pointer)
	RemoveAllObjects()
	RemoveObjectForKey(key objectivec.IObject)
	SetObjectForKey(object objectivec.IObject, key objectivec.IObject)
	EncodeWithCoder(coder foundation.INSCoder)
	AllKeys() objectivec.IObject
	Count() uint64
	Dealloc()
	ObjectForKey(key objectivec.IObject) objectivec.IObject
	ObjectForIntKey(key int64) objectivec.IObject
	RemoveObjectForIntKey(key int64)
	SetObjectForIntKey(object objectivec.IObject, key int64)
	InitWithCapacity(capacity uint64) GTIntKeyedDictionaryReplayer
	InitWithCoder(coder foundation.INSCoder) GTIntKeyedDictionaryReplayer
	InitWithIntKeyedDictionary(dictionary objectivec.IObject) GTIntKeyedDictionaryReplayer
}

// Init initializes the instance.
func (g GTIntKeyedDictionaryReplayer) Init() GTIntKeyedDictionaryReplayer {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTIntKeyedDictionaryReplayer) Autorelease() GTIntKeyedDictionaryReplayer {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTIntKeyedDictionaryReplayer creates a new GTIntKeyedDictionaryReplayer instance.
func NewGTIntKeyedDictionaryReplayer() GTIntKeyedDictionaryReplayer {
	class := getGTIntKeyedDictionaryReplayerClass()
	rv := objc.SendIfResponds[GTIntKeyedDictionaryReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTIntKeyedDictionary_replayerWithCapacity(capacity uint64) GTIntKeyedDictionaryReplayer {
	instance := getGTIntKeyedDictionaryReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return GTIntKeyedDictionaryReplayerFromID(rv)
}

func NewGTIntKeyedDictionary_replayerWithCoder(coder objectivec.IObject) GTIntKeyedDictionaryReplayer {
	instance := getGTIntKeyedDictionaryReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTIntKeyedDictionaryReplayerFromID(rv)
}

func NewGTIntKeyedDictionary_replayerWithIntKeyedDictionary(dictionary objectivec.IObject) GTIntKeyedDictionaryReplayer {
	instance := getGTIntKeyedDictionaryReplayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIntKeyedDictionary:"), dictionary)
	return GTIntKeyedDictionaryReplayerFromID(rv)
}

func (g GTIntKeyedDictionaryReplayer) EnumerateKeysAndObjectsUsingBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("enumerateKeysAndObjectsUsingBlock:"), block)
}
func (g GTIntKeyedDictionaryReplayer) RemoveAllObjects() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("removeAllObjects"))
}
func (g GTIntKeyedDictionaryReplayer) RemoveObjectForKey(key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("removeObjectForKey:"), key)
}
func (g GTIntKeyedDictionaryReplayer) SetObjectForKey(object objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setObject:forKey:"), object, key)
}
func (g GTIntKeyedDictionaryReplayer) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTIntKeyedDictionaryReplayer) AllKeys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allKeys"))
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryReplayer) Count() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("count"))
	return rv
}
func (g GTIntKeyedDictionaryReplayer) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
func (g GTIntKeyedDictionaryReplayer) ObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryReplayer) ObjectForIntKey(key int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectForIntKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryReplayer) RemoveObjectForIntKey(key int64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("removeObjectForIntKey:"), key)
}
func (g GTIntKeyedDictionaryReplayer) SetObjectForIntKey(object objectivec.IObject, key int64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setObject:forIntKey:"), object, key)
}
func (g GTIntKeyedDictionaryReplayer) InitWithCapacity(capacity uint64) GTIntKeyedDictionaryReplayer {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryReplayer](g.ID, objc.Sel("initWithCapacity:"), capacity)
	return rv
}
func (g GTIntKeyedDictionaryReplayer) InitWithCoder(coder foundation.INSCoder) GTIntKeyedDictionaryReplayer {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryReplayer](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTIntKeyedDictionaryReplayer) InitWithIntKeyedDictionary(dictionary objectivec.IObject) GTIntKeyedDictionaryReplayer {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryReplayer](g.ID, objc.Sel("initWithIntKeyedDictionary:"), dictionary)
	return rv
}

func (_GTIntKeyedDictionaryReplayerClass GTIntKeyedDictionaryReplayerClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTIntKeyedDictionaryReplayerClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
