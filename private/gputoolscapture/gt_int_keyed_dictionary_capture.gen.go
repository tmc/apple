// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTIntKeyedDictionaryCapture] class.
var (
	_GTIntKeyedDictionaryCaptureClass     GTIntKeyedDictionaryCaptureClass
	_GTIntKeyedDictionaryCaptureClassOnce sync.Once
)

func getGTIntKeyedDictionaryCaptureClass() GTIntKeyedDictionaryCaptureClass {
	_GTIntKeyedDictionaryCaptureClassOnce.Do(func() {
		_GTIntKeyedDictionaryCaptureClass = GTIntKeyedDictionaryCaptureClass{class: objc.GetClass("GTIntKeyedDictionary_capture")}
	})
	return _GTIntKeyedDictionaryCaptureClass
}

// GetGTIntKeyedDictionaryCaptureClass returns the class object for GTIntKeyedDictionary_capture.
func GetGTIntKeyedDictionaryCaptureClass() GTIntKeyedDictionaryCaptureClass {
	return getGTIntKeyedDictionaryCaptureClass()
}

type GTIntKeyedDictionaryCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTIntKeyedDictionaryCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTIntKeyedDictionaryCaptureClass) Alloc() GTIntKeyedDictionaryCapture {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTIntKeyedDictionaryCapture.AllKeys]
//   - [GTIntKeyedDictionaryCapture.Count]
//   - [GTIntKeyedDictionaryCapture.EncodeWithCoder]
//   - [GTIntKeyedDictionaryCapture.EnumerateKeysAndObjectsUsingBlock]
//   - [GTIntKeyedDictionaryCapture.ObjectForIntKey]
//   - [GTIntKeyedDictionaryCapture.ObjectForKey]
//   - [GTIntKeyedDictionaryCapture.RemoveAllObjects]
//   - [GTIntKeyedDictionaryCapture.RemoveObjectForIntKey]
//   - [GTIntKeyedDictionaryCapture.RemoveObjectForKey]
//   - [GTIntKeyedDictionaryCapture.SetObjectForIntKey]
//   - [GTIntKeyedDictionaryCapture.SetObjectForKey]
//   - [GTIntKeyedDictionaryCapture.InitWithCapacity]
//   - [GTIntKeyedDictionaryCapture.InitWithCoder]
//   - [GTIntKeyedDictionaryCapture.InitWithIntKeyedDictionary]
type GTIntKeyedDictionaryCapture struct {
	objectivec.Object
}

// GTIntKeyedDictionaryCaptureFromID constructs a [GTIntKeyedDictionaryCapture] from an objc.ID.
func GTIntKeyedDictionaryCaptureFromID(id objc.ID) GTIntKeyedDictionaryCapture {
	return GTIntKeyedDictionaryCapture{objectivec.Object{ID: id}}
}

// GTIntKeyedDictionary_captureFromID is an alias for [GTIntKeyedDictionaryCaptureFromID] for cross-framework compatibility.
func GTIntKeyedDictionary_captureFromID(id objc.ID) GTIntKeyedDictionaryCapture {
	return GTIntKeyedDictionaryCaptureFromID(id)
}

// Ensure GTIntKeyedDictionaryCapture implements IGTIntKeyedDictionaryCapture.
var _ IGTIntKeyedDictionaryCapture = GTIntKeyedDictionaryCapture{}

// An interface definition for the [GTIntKeyedDictionaryCapture] class.
//
// # Methods
//
//   - [IGTIntKeyedDictionaryCapture.AllKeys]
//   - [IGTIntKeyedDictionaryCapture.Count]
//   - [IGTIntKeyedDictionaryCapture.EncodeWithCoder]
//   - [IGTIntKeyedDictionaryCapture.EnumerateKeysAndObjectsUsingBlock]
//   - [IGTIntKeyedDictionaryCapture.ObjectForIntKey]
//   - [IGTIntKeyedDictionaryCapture.ObjectForKey]
//   - [IGTIntKeyedDictionaryCapture.RemoveAllObjects]
//   - [IGTIntKeyedDictionaryCapture.RemoveObjectForIntKey]
//   - [IGTIntKeyedDictionaryCapture.RemoveObjectForKey]
//   - [IGTIntKeyedDictionaryCapture.SetObjectForIntKey]
//   - [IGTIntKeyedDictionaryCapture.SetObjectForKey]
//   - [IGTIntKeyedDictionaryCapture.InitWithCapacity]
//   - [IGTIntKeyedDictionaryCapture.InitWithCoder]
//   - [IGTIntKeyedDictionaryCapture.InitWithIntKeyedDictionary]
type IGTIntKeyedDictionaryCapture interface {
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
	InitWithCapacity(capacity uint64) GTIntKeyedDictionaryCapture
	InitWithCoder(coder foundation.INSCoder) GTIntKeyedDictionaryCapture
	InitWithIntKeyedDictionary(dictionary objectivec.IObject) GTIntKeyedDictionaryCapture
}

// Init initializes the instance.
func (g GTIntKeyedDictionaryCapture) Init() GTIntKeyedDictionaryCapture {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTIntKeyedDictionaryCapture) Autorelease() GTIntKeyedDictionaryCapture {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTIntKeyedDictionaryCapture creates a new GTIntKeyedDictionaryCapture instance.
func NewGTIntKeyedDictionaryCapture() GTIntKeyedDictionaryCapture {
	class := getGTIntKeyedDictionaryCaptureClass()
	rv := objc.SendIfResponds[GTIntKeyedDictionaryCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTIntKeyedDictionaryCaptureWithCapacity(capacity uint64) GTIntKeyedDictionaryCapture {
	instance := getGTIntKeyedDictionaryCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCapacity:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTIntKeyedDictionaryCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCapacity:"), capacity)
	return GTIntKeyedDictionaryCaptureFromID(rv)
}

func NewGTIntKeyedDictionaryCaptureWithCoder(coder objectivec.IObject) GTIntKeyedDictionaryCapture {
	instance := getGTIntKeyedDictionaryCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTIntKeyedDictionaryCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTIntKeyedDictionaryCaptureFromID(rv)
}

func NewGTIntKeyedDictionaryCaptureWithIntKeyedDictionary(dictionary objectivec.IObject) GTIntKeyedDictionaryCapture {
	instance := getGTIntKeyedDictionaryCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithIntKeyedDictionary:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTIntKeyedDictionaryCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithIntKeyedDictionary:"), dictionary)
	return GTIntKeyedDictionaryCaptureFromID(rv)
}

func (g GTIntKeyedDictionaryCapture) AllKeys() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("allKeys"))
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryCapture) Count() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("count"))
	return rv
}
func (g GTIntKeyedDictionaryCapture) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTIntKeyedDictionaryCapture) EnumerateKeysAndObjectsUsingBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateKeysAndObjectsUsingBlock:"), _block0)
}
func (g GTIntKeyedDictionaryCapture) ObjectForIntKey(key int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectForIntKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryCapture) ObjectForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("objectForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (g GTIntKeyedDictionaryCapture) RemoveAllObjects() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeAllObjects"))
}
func (g GTIntKeyedDictionaryCapture) RemoveObjectForIntKey(key int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeObjectForIntKey:"), key)
}
func (g GTIntKeyedDictionaryCapture) RemoveObjectForKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("removeObjectForKey:"), key)
}
func (g GTIntKeyedDictionaryCapture) SetObjectForIntKey(object objectivec.IObject, key int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObject:forIntKey:"), object, key)
}
func (g GTIntKeyedDictionaryCapture) SetObjectForKey(object objectivec.IObject, key objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setObject:forKey:"), object, key)
}
func (g GTIntKeyedDictionaryCapture) InitWithCapacity(capacity uint64) GTIntKeyedDictionaryCapture {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryCapture](g.ID, objc.Sel("initWithCapacity:"), capacity)
	return rv
}
func (g GTIntKeyedDictionaryCapture) InitWithCoder(coder foundation.INSCoder) GTIntKeyedDictionaryCapture {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryCapture](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTIntKeyedDictionaryCapture) InitWithIntKeyedDictionary(dictionary objectivec.IObject) GTIntKeyedDictionaryCapture {
	rv := objc.SendIfResponds[GTIntKeyedDictionaryCapture](g.ID, objc.Sel("initWithIntKeyedDictionary:"), dictionary)
	return rv
}

func (_GTIntKeyedDictionaryCaptureClass GTIntKeyedDictionaryCaptureClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTIntKeyedDictionaryCaptureClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// EnumerateKeysAndObjectsUsingBlockSync is a synchronous wrapper around [GTIntKeyedDictionaryCapture.EnumerateKeysAndObjectsUsingBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTIntKeyedDictionaryCapture) EnumerateKeysAndObjectsUsingBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateKeysAndObjectsUsingBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
