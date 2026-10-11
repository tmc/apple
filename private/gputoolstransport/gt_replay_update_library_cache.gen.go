// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayUpdateLibraryCache] class.
var (
	_GTReplayUpdateLibraryCacheClass     GTReplayUpdateLibraryCacheClass
	_GTReplayUpdateLibraryCacheClassOnce sync.Once
)

func getGTReplayUpdateLibraryCacheClass() GTReplayUpdateLibraryCacheClass {
	_GTReplayUpdateLibraryCacheClassOnce.Do(func() {
		_GTReplayUpdateLibraryCacheClass = GTReplayUpdateLibraryCacheClass{class: objc.GetClass("GTReplayUpdateLibraryCache")}
	})
	return _GTReplayUpdateLibraryCacheClass
}

// GetGTReplayUpdateLibraryCacheClass returns the class object for GTReplayUpdateLibraryCache.
func GetGTReplayUpdateLibraryCacheClass() GTReplayUpdateLibraryCacheClass {
	return getGTReplayUpdateLibraryCacheClass()
}

type GTReplayUpdateLibraryCacheClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayUpdateLibraryCacheClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayUpdateLibraryCacheClass) Alloc() GTReplayUpdateLibraryCache {
	rv := objc.SendIfResponds[GTReplayUpdateLibraryCache](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayUpdateLibraryCache.Uuid]
//   - [GTReplayUpdateLibraryCache.SetUuid]
//   - [GTReplayUpdateLibraryCache.Data]
//   - [GTReplayUpdateLibraryCache.SetData]
type GTReplayUpdateLibraryCache struct {
	GTReplayRequest
}

// GTReplayUpdateLibraryCacheFromID constructs a [GTReplayUpdateLibraryCache] from an objc.ID.
func GTReplayUpdateLibraryCacheFromID(id objc.ID) GTReplayUpdateLibraryCache {
	return GTReplayUpdateLibraryCache{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayUpdateLibraryCache implements IGTReplayUpdateLibraryCache.
var _ IGTReplayUpdateLibraryCache = GTReplayUpdateLibraryCache{}

// An interface definition for the [GTReplayUpdateLibraryCache] class.
//
// # Methods
//
//   - [IGTReplayUpdateLibraryCache.Uuid]
//   - [IGTReplayUpdateLibraryCache.SetUuid]
//   - [IGTReplayUpdateLibraryCache.Data]
//   - [IGTReplayUpdateLibraryCache.SetData]
type IGTReplayUpdateLibraryCache interface {
	IGTReplayRequest

	// Topic: Methods

	Uuid() string
	SetUuid(value string)
	Data() foundation.NSData
	SetData(value foundation.NSData)
}

// Init initializes the instance.
func (g GTReplayUpdateLibraryCache) Init() GTReplayUpdateLibraryCache {
	rv := objc.SendIfResponds[GTReplayUpdateLibraryCache](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayUpdateLibraryCache) Autorelease() GTReplayUpdateLibraryCache {
	rv := objc.SendIfResponds[GTReplayUpdateLibraryCache](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayUpdateLibraryCache creates a new GTReplayUpdateLibraryCache instance.
func NewGTReplayUpdateLibraryCache() GTReplayUpdateLibraryCache {
	class := getGTReplayUpdateLibraryCacheClass()
	rv := objc.SendIfResponds[GTReplayUpdateLibraryCache](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayUpdateLibraryCacheNoRequestID() GTReplayUpdateLibraryCache {
	instance := getGTReplayUpdateLibraryCacheClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayUpdateLibraryCacheFromID(rv)
}

func NewGTReplayUpdateLibraryCacheWithCoder(coder objectivec.IObject) GTReplayUpdateLibraryCache {
	instance := getGTReplayUpdateLibraryCacheClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayUpdateLibraryCacheFromID(rv)
}

func (g GTReplayUpdateLibraryCache) Uuid() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("uuid"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayUpdateLibraryCache) SetUuid(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUuid:"), objc.String(value))
}
func (g GTReplayUpdateLibraryCache) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTReplayUpdateLibraryCache) SetData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setData:"), value)
}
