// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayerOperation] class.
var (
	_GTReplayerOperationClass     GTReplayerOperationClass
	_GTReplayerOperationClassOnce sync.Once
)

func getGTReplayerOperationClass() GTReplayerOperationClass {
	_GTReplayerOperationClassOnce.Do(func() {
		_GTReplayerOperationClass = GTReplayerOperationClass{class: objc.GetClass("GTReplayerOperation")}
	})
	return _GTReplayerOperationClass
}

// GetGTReplayerOperationClass returns the class object for GTReplayerOperation.
func GetGTReplayerOperationClass() GTReplayerOperationClass {
	return getGTReplayerOperationClass()
}

type GTReplayerOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayerOperationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayerOperationClass) Alloc() GTReplayerOperation {
	rv := objc.SendIfResponds[GTReplayerOperation](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayerOperation.InitWithBatchWithBlock]
//   - [GTReplayerOperation.InitWithRequestIDWithBlock]
type GTReplayerOperation struct {
	foundation.NSOperation
}

// GTReplayerOperationFromID constructs a [GTReplayerOperation] from an objc.ID.
func GTReplayerOperationFromID(id objc.ID) GTReplayerOperation {
	return GTReplayerOperation{NSOperation: foundation.NSOperationFromID(id)}
}

// Ensure GTReplayerOperation implements IGTReplayerOperation.
var _ IGTReplayerOperation = GTReplayerOperation{}

// An interface definition for the [GTReplayerOperation] class.
//
// # Methods
//
//   - [IGTReplayerOperation.InitWithBatchWithBlock]
//   - [IGTReplayerOperation.InitWithRequestIDWithBlock]
type IGTReplayerOperation interface {
	foundation.INSOperation

	// Topic: Methods

	InitWithBatchWithBlock(batch objectivec.IObject, block unsafe.Pointer) GTReplayerOperation
	InitWithRequestIDWithBlock(id uint64, block unsafe.Pointer) GTReplayerOperation
}

// Init initializes the instance.
func (g GTReplayerOperation) Init() GTReplayerOperation {
	rv := objc.SendIfResponds[GTReplayerOperation](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayerOperation) Autorelease() GTReplayerOperation {
	rv := objc.SendIfResponds[GTReplayerOperation](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayerOperation creates a new GTReplayerOperation instance.
func NewGTReplayerOperation() GTReplayerOperation {
	class := getGTReplayerOperationClass()
	rv := objc.SendIfResponds[GTReplayerOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayerOperationWithBatchWithBlock(batch objectivec.IObject, block unsafe.Pointer) GTReplayerOperation {
	instance := getGTReplayerOperationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBatch:withBlock:"), batch, block)
	return GTReplayerOperationFromID(rv)
}

func NewGTReplayerOperationWithRequestIDWithBlock(id uint64, block unsafe.Pointer) GTReplayerOperation {
	instance := getGTReplayerOperationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRequestID:withBlock:"), id, block)
	return GTReplayerOperationFromID(rv)
}

func (g GTReplayerOperation) InitWithBatchWithBlock(batch objectivec.IObject, block unsafe.Pointer) GTReplayerOperation {
	rv := objc.SendIfResponds[GTReplayerOperation](g.ID, objc.Sel("initWithBatch:withBlock:"), batch, block)
	return rv
}
func (g GTReplayerOperation) InitWithRequestIDWithBlock(id uint64, block unsafe.Pointer) GTReplayerOperation {
	rv := objc.SendIfResponds[GTReplayerOperation](g.ID, objc.Sel("initWithRequestID:withBlock:"), id, block)
	return rv
}
