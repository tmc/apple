// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayUpdateResult] class.
var (
	_GTReplayUpdateResultClass     GTReplayUpdateResultClass
	_GTReplayUpdateResultClassOnce sync.Once
)

func getGTReplayUpdateResultClass() GTReplayUpdateResultClass {
	_GTReplayUpdateResultClassOnce.Do(func() {
		_GTReplayUpdateResultClass = GTReplayUpdateResultClass{class: objc.GetClass("GTReplayUpdateResult")}
	})
	return _GTReplayUpdateResultClass
}

// GetGTReplayUpdateResultClass returns the class object for GTReplayUpdateResult.
func GetGTReplayUpdateResultClass() GTReplayUpdateResultClass {
	return getGTReplayUpdateResultClass()
}

type GTReplayUpdateResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayUpdateResultClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayUpdateResultClass) Alloc() GTReplayUpdateResult {
	rv := objc.SendIfResponds[GTReplayUpdateResult](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayUpdateResult.DispatchUID]
//   - [GTReplayUpdateResult.SetDispatchUID]
//   - [GTReplayUpdateResult.StreamRef]
//   - [GTReplayUpdateResult.SetStreamRef]
//   - [GTReplayUpdateResult.UpdatePipelines]
//   - [GTReplayUpdateResult.SetUpdatePipelines]
//   - [GTReplayUpdateResult.Error]
//   - [GTReplayUpdateResult.SetError]
type GTReplayUpdateResult struct {
	GTReplayRequest
}

// GTReplayUpdateResultFromID constructs a [GTReplayUpdateResult] from an objc.ID.
func GTReplayUpdateResultFromID(id objc.ID) GTReplayUpdateResult {
	return GTReplayUpdateResult{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayUpdateResult implements IGTReplayUpdateResult.
var _ IGTReplayUpdateResult = GTReplayUpdateResult{}

// An interface definition for the [GTReplayUpdateResult] class.
//
// # Methods
//
//   - [IGTReplayUpdateResult.DispatchUID]
//   - [IGTReplayUpdateResult.SetDispatchUID]
//   - [IGTReplayUpdateResult.StreamRef]
//   - [IGTReplayUpdateResult.SetStreamRef]
//   - [IGTReplayUpdateResult.UpdatePipelines]
//   - [IGTReplayUpdateResult.SetUpdatePipelines]
//   - [IGTReplayUpdateResult.Error]
//   - [IGTReplayUpdateResult.SetError]
type IGTReplayUpdateResult interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	StreamRef() uint64
	SetStreamRef(value uint64)
	UpdatePipelines() foundation.INSDictionary
	SetUpdatePipelines(value foundation.INSDictionary)
	Error() foundation.NSError
	SetError(value foundation.NSError)
}

// Init initializes the instance.
func (g GTReplayUpdateResult) Init() GTReplayUpdateResult {
	rv := objc.SendIfResponds[GTReplayUpdateResult](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayUpdateResult) Autorelease() GTReplayUpdateResult {
	rv := objc.SendIfResponds[GTReplayUpdateResult](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayUpdateResult creates a new GTReplayUpdateResult instance.
func NewGTReplayUpdateResult() GTReplayUpdateResult {
	class := getGTReplayUpdateResultClass()
	rv := objc.SendIfResponds[GTReplayUpdateResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayUpdateResultNoRequestID() GTReplayUpdateResult {
	instance := getGTReplayUpdateResultClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayUpdateResultFromID(rv)
}

func NewGTReplayUpdateResultWithCoder(coder objectivec.IObject) GTReplayUpdateResult {
	instance := getGTReplayUpdateResultClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayUpdateResultFromID(rv)
}

func (g GTReplayUpdateResult) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayUpdateResult) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayUpdateResult) StreamRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("streamRef"))
	return rv
}
func (g GTReplayUpdateResult) SetStreamRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStreamRef:"), value)
}
func (g GTReplayUpdateResult) UpdatePipelines() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("updatePipelines"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTReplayUpdateResult) SetUpdatePipelines(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUpdatePipelines:"), value)
}
func (g GTReplayUpdateResult) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTReplayUpdateResult) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
