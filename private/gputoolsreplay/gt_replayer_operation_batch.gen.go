// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayerOperationBatch] class.
var (
	_GTReplayerOperationBatchClass     GTReplayerOperationBatchClass
	_GTReplayerOperationBatchClassOnce sync.Once
)

func getGTReplayerOperationBatchClass() GTReplayerOperationBatchClass {
	_GTReplayerOperationBatchClassOnce.Do(func() {
		_GTReplayerOperationBatchClass = GTReplayerOperationBatchClass{class: objc.GetClass("GTReplayerOperationBatch")}
	})
	return _GTReplayerOperationBatchClass
}

// GetGTReplayerOperationBatchClass returns the class object for GTReplayerOperationBatch.
func GetGTReplayerOperationBatchClass() GTReplayerOperationBatchClass {
	return getGTReplayerOperationBatchClass()
}

type GTReplayerOperationBatchClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayerOperationBatchClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayerOperationBatchClass) Alloc() GTReplayerOperationBatch {
	rv := objc.SendIfResponds[GTReplayerOperationBatch](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayerOperationBatch.AddOperation]
//   - [GTReplayerOperationBatch.Finish]
//   - [GTReplayerOperationBatch.Flush]
//   - [GTReplayerOperationBatch.Uuid]
//   - [GTReplayerOperationBatch.InitWithRequestID]
type GTReplayerOperationBatch struct {
	objectivec.Object
}

// GTReplayerOperationBatchFromID constructs a [GTReplayerOperationBatch] from an objc.ID.
func GTReplayerOperationBatchFromID(id objc.ID) GTReplayerOperationBatch {
	return GTReplayerOperationBatch{objectivec.Object{ID: id}}
}

// Ensure GTReplayerOperationBatch implements IGTReplayerOperationBatch.
var _ IGTReplayerOperationBatch = GTReplayerOperationBatch{}

// An interface definition for the [GTReplayerOperationBatch] class.
//
// # Methods
//
//   - [IGTReplayerOperationBatch.AddOperation]
//   - [IGTReplayerOperationBatch.Finish]
//   - [IGTReplayerOperationBatch.Flush]
//   - [IGTReplayerOperationBatch.Uuid]
//   - [IGTReplayerOperationBatch.InitWithRequestID]
type IGTReplayerOperationBatch interface {
	objectivec.IObject

	// Topic: Methods

	AddOperation(operation objectivec.IObject)
	Finish(finish objectivec.IObject)
	Flush(flush objectivec.IObject)
	Uuid() uint64
	InitWithRequestID(id uint64) GTReplayerOperationBatch
}

// Init initializes the instance.
func (g GTReplayerOperationBatch) Init() GTReplayerOperationBatch {
	rv := objc.SendIfResponds[GTReplayerOperationBatch](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayerOperationBatch) Autorelease() GTReplayerOperationBatch {
	rv := objc.SendIfResponds[GTReplayerOperationBatch](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayerOperationBatch creates a new GTReplayerOperationBatch instance.
func NewGTReplayerOperationBatch() GTReplayerOperationBatch {
	class := getGTReplayerOperationBatchClass()
	rv := objc.SendIfResponds[GTReplayerOperationBatch](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayerOperationBatchWithRequestID(id uint64) GTReplayerOperationBatch {
	instance := getGTReplayerOperationBatchClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRequestID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayerOperationBatch{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:"), id)
	return GTReplayerOperationBatchFromID(rv)
}

func (g GTReplayerOperationBatch) AddOperation(operation objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addOperation:"), operation)
}
func (g GTReplayerOperationBatch) Finish(finish objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("finish:"), finish)
}
func (g GTReplayerOperationBatch) Flush(flush objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("flush:"), flush)
}
func (g GTReplayerOperationBatch) InitWithRequestID(id uint64) GTReplayerOperationBatch {
	rv := objc.SendIfResponds[GTReplayerOperationBatch](g.ID, objc.Sel("initWithRequestID:"), id)
	return rv
}

func (g GTReplayerOperationBatch) Uuid() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("uuid"))
	return rv
}
