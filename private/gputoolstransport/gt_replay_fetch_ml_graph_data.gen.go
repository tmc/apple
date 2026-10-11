// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayFetchMLGraphData] class.
var (
	_GTReplayFetchMLGraphDataClass     GTReplayFetchMLGraphDataClass
	_GTReplayFetchMLGraphDataClassOnce sync.Once
)

func getGTReplayFetchMLGraphDataClass() GTReplayFetchMLGraphDataClass {
	_GTReplayFetchMLGraphDataClassOnce.Do(func() {
		_GTReplayFetchMLGraphDataClass = GTReplayFetchMLGraphDataClass{class: objc.GetClass("GTReplayFetchMLGraphData")}
	})
	return _GTReplayFetchMLGraphDataClass
}

// GetGTReplayFetchMLGraphDataClass returns the class object for GTReplayFetchMLGraphData.
func GetGTReplayFetchMLGraphDataClass() GTReplayFetchMLGraphDataClass {
	return getGTReplayFetchMLGraphDataClass()
}

type GTReplayFetchMLGraphDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayFetchMLGraphDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayFetchMLGraphDataClass) Alloc() GTReplayFetchMLGraphData {
	rv := objc.SendIfResponds[GTReplayFetchMLGraphData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayFetchMLGraphData.DispatchUID]
//   - [GTReplayFetchMLGraphData.SetDispatchUID]
//   - [GTReplayFetchMLGraphData.PipelineRef]
//   - [GTReplayFetchMLGraphData.SetPipelineRef]
//   - [GTReplayFetchMLGraphData.MlModuleKey]
//   - [GTReplayFetchMLGraphData.SetMlModuleKey]
//   - [GTReplayFetchMLGraphData.MlResourceKey]
//   - [GTReplayFetchMLGraphData.SetMlResourceKey]
type GTReplayFetchMLGraphData struct {
	GTReplayRequest
}

// GTReplayFetchMLGraphDataFromID constructs a [GTReplayFetchMLGraphData] from an objc.ID.
func GTReplayFetchMLGraphDataFromID(id objc.ID) GTReplayFetchMLGraphData {
	return GTReplayFetchMLGraphData{GTReplayRequest: GTReplayRequestFromID(id)}
}

// Ensure GTReplayFetchMLGraphData implements IGTReplayFetchMLGraphData.
var _ IGTReplayFetchMLGraphData = GTReplayFetchMLGraphData{}

// An interface definition for the [GTReplayFetchMLGraphData] class.
//
// # Methods
//
//   - [IGTReplayFetchMLGraphData.DispatchUID]
//   - [IGTReplayFetchMLGraphData.SetDispatchUID]
//   - [IGTReplayFetchMLGraphData.PipelineRef]
//   - [IGTReplayFetchMLGraphData.SetPipelineRef]
//   - [IGTReplayFetchMLGraphData.MlModuleKey]
//   - [IGTReplayFetchMLGraphData.SetMlModuleKey]
//   - [IGTReplayFetchMLGraphData.MlResourceKey]
//   - [IGTReplayFetchMLGraphData.SetMlResourceKey]
type IGTReplayFetchMLGraphData interface {
	IGTReplayRequest

	// Topic: Methods

	DispatchUID() unsafe.Pointer
	SetDispatchUID(value unsafe.Pointer)
	PipelineRef() uint64
	SetPipelineRef(value uint64)
	MlModuleKey() string
	SetMlModuleKey(value string)
	MlResourceKey() string
	SetMlResourceKey(value string)
}

// Init initializes the instance.
func (g GTReplayFetchMLGraphData) Init() GTReplayFetchMLGraphData {
	rv := objc.SendIfResponds[GTReplayFetchMLGraphData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayFetchMLGraphData) Autorelease() GTReplayFetchMLGraphData {
	rv := objc.SendIfResponds[GTReplayFetchMLGraphData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayFetchMLGraphData creates a new GTReplayFetchMLGraphData instance.
func NewGTReplayFetchMLGraphData() GTReplayFetchMLGraphData {
	class := getGTReplayFetchMLGraphDataClass()
	rv := objc.SendIfResponds[GTReplayFetchMLGraphData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayFetchMLGraphDataNoRequestID() GTReplayFetchMLGraphData {
	instance := getGTReplayFetchMLGraphDataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initNoRequestID"))
	return GTReplayFetchMLGraphDataFromID(rv)
}

func NewGTReplayFetchMLGraphDataWithCoder(coder objectivec.IObject) GTReplayFetchMLGraphData {
	instance := getGTReplayFetchMLGraphDataClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayFetchMLGraphDataFromID(rv)
}

func (g GTReplayFetchMLGraphData) DispatchUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("dispatchUID"))
	return rv
}
func (g GTReplayFetchMLGraphData) SetDispatchUID(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDispatchUID:"), value)
}
func (g GTReplayFetchMLGraphData) PipelineRef() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pipelineRef"))
	return rv
}
func (g GTReplayFetchMLGraphData) SetPipelineRef(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPipelineRef:"), value)
}
func (g GTReplayFetchMLGraphData) MlModuleKey() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mlModuleKey"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayFetchMLGraphData) SetMlModuleKey(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMlModuleKey:"), objc.String(value))
}
func (g GTReplayFetchMLGraphData) MlResourceKey() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mlResourceKey"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTReplayFetchMLGraphData) SetMlResourceKey(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMlResourceKey:"), objc.String(value))
}
