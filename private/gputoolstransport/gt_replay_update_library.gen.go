// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayUpdateLibrary] class.
var (
	_GTReplayUpdateLibraryClass     GTReplayUpdateLibraryClass
	_GTReplayUpdateLibraryClassOnce sync.Once
)

func getGTReplayUpdateLibraryClass() GTReplayUpdateLibraryClass {
	_GTReplayUpdateLibraryClassOnce.Do(func() {
		_GTReplayUpdateLibraryClass = GTReplayUpdateLibraryClass{class: objc.GetClass("GTReplayUpdateLibrary")}
	})
	return _GTReplayUpdateLibraryClass
}

// GetGTReplayUpdateLibraryClass returns the class object for GTReplayUpdateLibrary.
func GetGTReplayUpdateLibraryClass() GTReplayUpdateLibraryClass {
	return getGTReplayUpdateLibraryClass()
}

type GTReplayUpdateLibraryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayUpdateLibraryClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayUpdateLibraryClass) Alloc() GTReplayUpdateLibrary {
	rv := objc.SendIfResponds[GTReplayUpdateLibrary](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayUpdateLibrary.DispatchUID]
//   - [GTReplayUpdateLibrary.SetDispatchUID]
//   - [GTReplayUpdateLibrary.StreamRef]
//   - [GTReplayUpdateLibrary.SetStreamRef]
//   - [GTReplayUpdateLibrary.ShaderURL]
//   - [GTReplayUpdateLibrary.SetShaderURL]
//   - [GTReplayUpdateLibrary.ShaderIR]
//   - [GTReplayUpdateLibrary.SetShaderIR]
//   - [GTReplayUpdateLibrary.ShaderSource]
//   - [GTReplayUpdateLibrary.SetShaderSource]
type GTReplayUpdateLibrary struct {
	GTReplayRequest
}

// GTReplayUpdateLibraryFromID constructs a [GTReplayUpdateLibrary] from an objc.ID.
func GTReplayUpdateLibraryFromID(id objc.ID) GTReplayUpdateLibrary {
	return GTReplayUpdateLibrary{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayUpdateLibrary implements IGTReplayUpdateLibrary.
var _ IGTReplayUpdateLibrary = GTReplayUpdateLibrary{}

// An interface definition for the [GTReplayUpdateLibrary] class.
//
// # Methods
//
//   - [IGTReplayUpdateLibrary.DispatchUID]
//   - [IGTReplayUpdateLibrary.SetDispatchUID]
//   - [IGTReplayUpdateLibrary.StreamRef]
//   - [IGTReplayUpdateLibrary.SetStreamRef]
//   - [IGTReplayUpdateLibrary.ShaderURL]
//   - [IGTReplayUpdateLibrary.SetShaderURL]
//   - [IGTReplayUpdateLibrary.ShaderIR]
//   - [IGTReplayUpdateLibrary.SetShaderIR]
//   - [IGTReplayUpdateLibrary.ShaderSource]
//   - [IGTReplayUpdateLibrary.SetShaderSource]
type IGTReplayUpdateLibrary interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
	ShaderURL() foundation.NSURL
	SetShaderURL(value foundation.NSURL)
	ShaderIR() foundation.NSData
	SetShaderIR(value foundation.NSData)
	ShaderSource() string
	SetShaderSource(value string)
}

// Init initializes the instance.
func (g GTReplayUpdateLibrary) Init() GTReplayUpdateLibrary {
	rv := objc.SendIfResponds[GTReplayUpdateLibrary](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayUpdateLibrary) Autorelease() GTReplayUpdateLibrary {
	rv := objc.SendIfResponds[GTReplayUpdateLibrary](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayUpdateLibrary creates a new GTReplayUpdateLibrary instance.
func NewGTReplayUpdateLibrary() GTReplayUpdateLibrary {
	class := getGTReplayUpdateLibraryClass()
	rv := objc.SendIfResponds[GTReplayUpdateLibrary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayUpdateLibraryNoRequestID() GTReplayUpdateLibrary {
	instance := getGTReplayUpdateLibraryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayUpdateLibraryFromID(rv)
}

func NewGTReplayUpdateLibraryWithCoder(coder objectivec.IObject) GTReplayUpdateLibrary {
	instance := getGTReplayUpdateLibraryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayUpdateLibraryFromID(rv)
}

func (g GTReplayUpdateLibrary) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayUpdateLibrary) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayUpdateLibrary) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayUpdateLibrary) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTReplayUpdateLibrary) ShaderURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("shaderURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTReplayUpdateLibrary) SetShaderURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShaderURL:"), value)
}
func (g GTReplayUpdateLibrary) ShaderIR() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("shaderIR"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTReplayUpdateLibrary) SetShaderIR(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShaderIR:"), value)
}
func (g GTReplayUpdateLibrary) ShaderSource() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("shaderSource"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayUpdateLibrary) SetShaderSource(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShaderSource:"), objc.String(value))
}
