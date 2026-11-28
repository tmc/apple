// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"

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
	foundation.Operation
}

// GTReplayerOperationFromID constructs a [GTReplayerOperation] from an objc.ID.
func GTReplayerOperationFromID(id objc.ID) GTReplayerOperation {
	return GTReplayerOperation{Operation: foundation.OperationFromID(id)}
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
	foundation.IOperation

	// Topic: Methods

	InitWithBatchWithBlock(batch objectivec.IObject, block VoidHandler) GTReplayerOperation
	InitWithRequestIDWithBlock(id uint64, block VoidHandler) GTReplayerOperation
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

func (g GTReplayerOperation) InitWithBatchWithBlock(batch objectivec.IObject, block VoidHandler) GTReplayerOperation {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[GTReplayerOperation](g.ID, objc.Sel("initWithBatch:withBlock:"), batch, _block1)
	return rv
}
func (g GTReplayerOperation) InitWithRequestIDWithBlock(id uint64, block VoidHandler) GTReplayerOperation {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[GTReplayerOperation](g.ID, objc.Sel("initWithRequestID:withBlock:"), id, _block1)
	return rv
}

// InitWithBatchWithBlockSync is a synchronous wrapper around [GTReplayerOperation.InitWithBatchWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTReplayerOperation) InitWithBatchWithBlockSync(ctx context.Context, batch objectivec.IObject) error {
	done := make(chan struct{}, 1)
	g.InitWithBatchWithBlock(batch, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// InitWithRequestIDWithBlockSync is a synchronous wrapper around [GTReplayerOperation.InitWithRequestIDWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTReplayerOperation) InitWithRequestIDWithBlockSync(ctx context.Context, id uint64) error {
	done := make(chan struct{}, 1)
	g.InitWithRequestIDWithBlock(id, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
