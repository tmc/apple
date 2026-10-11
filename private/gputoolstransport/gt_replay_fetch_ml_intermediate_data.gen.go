// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchMLIntermediateData] class.
var (
	_GTReplayFetchMLIntermediateDataClass     GTReplayFetchMLIntermediateDataClass
	_GTReplayFetchMLIntermediateDataClassOnce sync.Once
)

func getGTReplayFetchMLIntermediateDataClass() GTReplayFetchMLIntermediateDataClass {
	_GTReplayFetchMLIntermediateDataClassOnce.Do(func() {
		_GTReplayFetchMLIntermediateDataClass = GTReplayFetchMLIntermediateDataClass{class: objc.GetClass("GTReplayFetchMLIntermediateData")}
	})
	return _GTReplayFetchMLIntermediateDataClass
}

// GetGTReplayFetchMLIntermediateDataClass returns the class object for GTReplayFetchMLIntermediateData.
func GetGTReplayFetchMLIntermediateDataClass() GTReplayFetchMLIntermediateDataClass {
	return getGTReplayFetchMLIntermediateDataClass()
}

type GTReplayFetchMLIntermediateDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchMLIntermediateDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchMLIntermediateDataClass) Alloc() GTReplayFetchMLIntermediateData {
	rv := objc.SendIfResponds[GTReplayFetchMLIntermediateData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchMLIntermediateData.DispatchUID]
//   - [GTReplayFetchMLIntermediateData.SetDispatchUID]
//   - [GTReplayFetchMLIntermediateData.PipelineRef]
//   - [GTReplayFetchMLIntermediateData.SetPipelineRef]
//   - [GTReplayFetchMLIntermediateData.IntermediateOps]
//   - [GTReplayFetchMLIntermediateData.SetIntermediateOps]
type GTReplayFetchMLIntermediateData struct {
	GTReplayRequest
}

// GTReplayFetchMLIntermediateDataFromID constructs a [GTReplayFetchMLIntermediateData] from an objc.ID.
func GTReplayFetchMLIntermediateDataFromID(id objc.ID) GTReplayFetchMLIntermediateData {
	return GTReplayFetchMLIntermediateData{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchMLIntermediateData implements IGTReplayFetchMLIntermediateData.
var _ IGTReplayFetchMLIntermediateData = GTReplayFetchMLIntermediateData{}

// An interface definition for the [GTReplayFetchMLIntermediateData] class.
//
// # Methods
//
//   - [IGTReplayFetchMLIntermediateData.DispatchUID]
//   - [IGTReplayFetchMLIntermediateData.SetDispatchUID]
//   - [IGTReplayFetchMLIntermediateData.PipelineRef]
//   - [IGTReplayFetchMLIntermediateData.SetPipelineRef]
//   - [IGTReplayFetchMLIntermediateData.IntermediateOps]
//   - [IGTReplayFetchMLIntermediateData.SetIntermediateOps]
type IGTReplayFetchMLIntermediateData interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	PipelineRef() uint64
	SetPipelineRef(value uint64)
	IntermediateOps() foundation.INSArray
	SetIntermediateOps(value foundation.INSArray)
}

// Init initializes the instance.
func (g GTReplayFetchMLIntermediateData) Init() GTReplayFetchMLIntermediateData {
	rv := objc.SendIfResponds[GTReplayFetchMLIntermediateData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchMLIntermediateData) Autorelease() GTReplayFetchMLIntermediateData {
	rv := objc.SendIfResponds[GTReplayFetchMLIntermediateData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchMLIntermediateData creates a new GTReplayFetchMLIntermediateData instance.
func NewGTReplayFetchMLIntermediateData() GTReplayFetchMLIntermediateData {
	class := getGTReplayFetchMLIntermediateDataClass()
	rv := objc.SendIfResponds[GTReplayFetchMLIntermediateData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchMLIntermediateDataNoRequestID() GTReplayFetchMLIntermediateData {
	instance := getGTReplayFetchMLIntermediateDataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchMLIntermediateDataFromID(rv)
}

func NewGTReplayFetchMLIntermediateDataWithCoder(coder objectivec.IObject) GTReplayFetchMLIntermediateData {
	instance := getGTReplayFetchMLIntermediateDataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchMLIntermediateDataFromID(rv)
}

func (g GTReplayFetchMLIntermediateData) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchMLIntermediateData) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchMLIntermediateData) PipelineRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pipelineRef"))
	return rv
}
func (g GTReplayFetchMLIntermediateData) SetPipelineRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPipelineRef:"), value)
}
func (g GTReplayFetchMLIntermediateData) IntermediateOps() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("intermediateOps"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTReplayFetchMLIntermediateData) SetIntermediateOps(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIntermediateOps:"), value)
}
