// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSScreenshot] class.
var (
	_SLSScreenshotClass     SLSScreenshotClass
	_SLSScreenshotClassOnce sync.Once
)

func getSLSScreenshotClass() SLSScreenshotClass {
	_SLSScreenshotClassOnce.Do(func() {
		_SLSScreenshotClass = SLSScreenshotClass{class: objc.GetClass("SLSScreenshot")}
	})
	return _SLSScreenshotClass
}

// GetSLSScreenshotClass returns the class object for SLSScreenshot.
func GetSLSScreenshotClass() SLSScreenshotClass {
	return getSLSScreenshotClass()
}

type SLSScreenshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSScreenshotClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSScreenshotClass) Alloc() SLSScreenshot {
	rv := objc.SendIfResponds[SLSScreenshot](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSScreenshot.Filter]
//   - [SLSScreenshot.SetFilter]
//   - [SLSScreenshot.Properties]
//   - [SLSScreenshot.SetProperties]
//   - [SLSScreenshot.Queue]
//   - [SLSScreenshot.SetQueue]
//   - [SLSScreenshot.SetHandler]
type SLSScreenshot struct {
	objectivec.Object
}

// SLSScreenshotFromID constructs a [SLSScreenshot] from an objc.ID.
func SLSScreenshotFromID(id objc.ID) SLSScreenshot {
	return SLSScreenshot{objectivec.Object{ID: id}}
}

// Ensure SLSScreenshot implements ISLSScreenshot.
var _ ISLSScreenshot = SLSScreenshot{}

// An interface definition for the [SLSScreenshot] class.
//
// # Methods
//
//   - [ISLSScreenshot.Filter]
//   - [ISLSScreenshot.SetFilter]
//   - [ISLSScreenshot.Properties]
//   - [ISLSScreenshot.SetProperties]
//   - [ISLSScreenshot.Queue]
//   - [ISLSScreenshot.SetQueue]
//   - [ISLSScreenshot.SetHandler]
type ISLSScreenshot interface {
	objectivec.IObject

	// Topic: Methods

	Filter() ISLContentFilter
	SetFilter(value ISLContentFilter)
	Properties() foundation.INSDictionary
	SetProperties(value foundation.INSDictionary)
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	SetHandler(handler VoidHandler)
}

// Init initializes the instance.
func (s SLSScreenshot) Init() SLSScreenshot {
	rv := objc.SendIfResponds[SLSScreenshot](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSScreenshot) Autorelease() SLSScreenshot {
	rv := objc.SendIfResponds[SLSScreenshot](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSScreenshot creates a new SLSScreenshot instance.
func NewSLSScreenshot() SLSScreenshot {
	class := getSLSScreenshotClass()
	rv := objc.SendIfResponds[SLSScreenshot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SLSScreenshot) SetHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setHandler:"), _block0)
}

func (_SLSScreenshotClass SLSScreenshotClass) ConvertContentStreamPropertiesToScreenshot(screenshot objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SLSScreenshotClass.class), objc.Sel("convertContentStreamPropertiesToScreenshot:"), screenshot)
	return objectivec.Object{ID: rv}
}
func (_SLSScreenshotClass SLSScreenshotClass) CreateScreenshotPropertiesQueueHandlerError(screenshot objectivec.IObject, properties objectivec.IObject, queue objectivec.IObject, handler func()) (bool, error) {
	_block3, _cleanup3 := NewVoidBlock(handler)
	defer _cleanup3()
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_SLSScreenshotClass.class), objc.Sel("createScreenshot:properties:queue:handler:error:"), screenshot, properties, queue, _block3, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("createScreenshot:properties:queue:handler:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (_SLSScreenshotClass SLSScreenshotClass) ReplaceColorSpaceInDictionaryWithProfileIDForKey(id objectivec.IObject, key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SLSScreenshotClass.class), objc.Sel("replaceColorSpaceInDictionaryWithProfileID:forKey:"), id, key)
	return rv
}

func (s SLSScreenshot) Filter() ISLContentFilter {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filter"))
	return SLContentFilterFromID(objc.ID(rv))
}
func (s SLSScreenshot) SetFilter(value ISLContentFilter) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFilter:"), value)
}
func (s SLSScreenshot) Properties() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("properties"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SLSScreenshot) SetProperties(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setProperties:"), value)
}
func (s SLSScreenshot) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (s SLSScreenshot) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setQueue:"), value)
}

// SetHandlerSync is a synchronous wrapper around [SLSScreenshot.SetHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSScreenshot) SetHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
