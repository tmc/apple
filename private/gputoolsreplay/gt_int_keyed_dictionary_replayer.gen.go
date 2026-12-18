// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [GTIntKeyedDictionaryReplayer.AllKeys]
//   - [GTIntKeyedDictionaryReplayer.Count]
//   - [GTIntKeyedDictionaryReplayer.EncodeWithCoder]
//   - [GTIntKeyedDictionaryReplayer.EnumerateKeysAndObjectsUsingBlock]
//   - [GTIntKeyedDictionaryReplayer.ObjectForIntKey]
//   - [GTIntKeyedDictionaryReplayer.ObjectForKey]
//   - [GTIntKeyedDictionaryReplayer.RemoveAllObjects]
//   - [GTIntKeyedDictionaryReplayer.RemoveObjectForIntKey]
//   - [GTIntKeyedDictionaryReplayer.RemoveObjectForKey]
//   - [GTIntKeyedDictionaryReplayer.SetObjectForIntKey]
//   - [GTIntKeyedDictionaryReplayer.SetObjectForKey]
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
//   - [IGTIntKeyedDictionaryReplayer.AllKeys]
//   - [IGTIntKeyedDictionaryReplayer.Count]
//   - [IGTIntKeyedDictionaryReplayer.EncodeWithCoder]
//   - [IGTIntKeyedDictionaryReplayer.EnumerateKeysAndObjectsUsingBlock]
//   - [IGTIntKeyedDictionaryReplayer.ObjectForIntKey]
//   - [IGTIntKeyedDictionaryReplayer.ObjectForKey]
//   - [IGTIntKeyedDictionaryReplayer.RemoveAllObjects]
//   - [IGTIntKeyedDictionaryReplayer.RemoveObjectForIntKey]
//   - [IGTIntKeyedDictionaryReplayer.RemoveObjectForKey]
//   - [IGTIntKeyedDictionaryReplayer.SetObjectForIntKey]
//   - [IGTIntKeyedDictionaryReplayer.SetObjectForKey]
//   - [IGTIntKeyedDictionaryReplayer.InitWithCapacity]
//   - [IGTIntKeyedDictionaryReplayer.InitWithCoder]
//   - [IGTIntKeyedDictionaryReplayer.InitWithIntKeyedDictionary]
type IGTIntKeyedDictionaryReplayer interface {
	objectivec.IObject

	// Topic: Methods

	AllKeys() objectivec.IObject
	Count() uint64
	EncodeWithCoder(coder foundation.INSCoder)
	EnumerateKeysAndObjectsUsingBlock(block VoidHandler)
	ObjectForIntKey(key int64) objectivec.IObject
	ObjectForKey(key objectivec.IObject) objectivec.IObject
	RemoveAllObjects()
	RemoveObjectForIntKey(key int64)
	RemoveObjectForKey(key objectivec.IObject)
	SetObjectForIntKey(object objectivec.IObject, key int64)
	SetObjectForKey(object objectivec.IObject, key objectivec.IObject)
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

func NewGTIntKeyedDictionaryReplayerWithCapacity(capacity uint64) GTIntKeyedDictionaryReplayer {
	instance := getGTIntKeyedDictionaryReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTIntKeyedDictionaryReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return GTIntKeyedDictionaryReplayerFromID(rv)
}

func NewGTIntKeyedDictionaryReplayerWithCoder(coder objectivec.IObject) GTIntKeyedDictionaryReplayer {
	instance := getGTIntKeyedDictionaryReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTIntKeyedDictionaryReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTIntKeyedDictionaryReplayerFromID(rv)
}

func NewGTIntKeyedDictionaryReplayerWithIntKeyedDictionary(dictionary objectivec.IObject) GTIntKeyedDictionaryReplayer {
	instance := getGTIntKeyedDictionaryReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIntKeyedDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTIntKeyedDictionaryReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIntKeyedDictionary:"), dictionary)
	return GTIntKeyedDictionaryReplayerFromID(rv)
}

func (g GTIntKeyedDictionaryReplayer) AllKeys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allKeys"))
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryReplayer) Count() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("count"))
	return rv
}
func (g GTIntKeyedDictionaryReplayer) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTIntKeyedDictionaryReplayer) EnumerateKeysAndObjectsUsingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKeysAndObjectsUsingBlock:"), _block0)
}
func (g GTIntKeyedDictionaryReplayer) ObjectForIntKey(key int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectForIntKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryReplayer) ObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryReplayer) RemoveAllObjects() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeAllObjects"))
}
func (g GTIntKeyedDictionaryReplayer) RemoveObjectForIntKey(key int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeObjectForIntKey:"), key)
}
func (g GTIntKeyedDictionaryReplayer) RemoveObjectForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeObjectForKey:"), key)
}
func (g GTIntKeyedDictionaryReplayer) SetObjectForIntKey(object objectivec.IObject, key int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObject:forIntKey:"), object, key)
}
func (g GTIntKeyedDictionaryReplayer) SetObjectForKey(object objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObject:forKey:"), object, key)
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

// EnumerateKeysAndObjectsUsingBlockSync is a synchronous wrapper around [GTIntKeyedDictionaryReplayer.EnumerateKeysAndObjectsUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTIntKeyedDictionaryReplayer) EnumerateKeysAndObjectsUsingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKeysAndObjectsUsingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
