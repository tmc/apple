// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTContinuationCapture] class.
var (
	_GTContinuationCaptureClass     GTContinuationCaptureClass
	_GTContinuationCaptureClassOnce sync.Once
)

func getGTContinuationCaptureClass() GTContinuationCaptureClass {
	_GTContinuationCaptureClassOnce.Do(func() {
		_GTContinuationCaptureClass = GTContinuationCaptureClass{class: objc.GetClass("GTContinuation_capture")}
	})
	return _GTContinuationCaptureClass
}

// GetGTContinuationCaptureClass returns the class object for GTContinuation_capture.
func GetGTContinuationCaptureClass() GTContinuationCaptureClass {
	return getGTContinuationCaptureClass()
}

type GTContinuationCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTContinuationCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTContinuationCaptureClass) Alloc() GTContinuationCapture {
	rv := objc.SendIfResponds[GTContinuationCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTContinuationCapture.Dispatch]
//   - [GTContinuationCapture.InitWithQueueBlock]
type GTContinuationCapture struct {
	objectivec.Object
}

// GTContinuationCaptureFromID constructs a [GTContinuationCapture] from an objc.ID.
func GTContinuationCaptureFromID(id objc.ID) GTContinuationCapture {
	return GTContinuationCapture{objectivec.Object{ID: id}}
}

// GTContinuation_captureFromID is an alias for [GTContinuationCaptureFromID] for cross-framework compatibility.
func GTContinuation_captureFromID(id objc.ID) GTContinuationCapture {
	return GTContinuationCaptureFromID(id)
}

// Ensure GTContinuationCapture implements IGTContinuationCapture.
var _ IGTContinuationCapture = GTContinuationCapture{}

// An interface definition for the [GTContinuationCapture] class.
//
// # Methods
//
//   - [IGTContinuationCapture.Dispatch]
//   - [IGTContinuationCapture.InitWithQueueBlock]
type IGTContinuationCapture interface {
	objectivec.IObject

	// Topic: Methods

	Dispatch()
	InitWithQueueBlock(queue objectivec.IObject, block VoidHandler) GTContinuationCapture
}

// Init initializes the instance.
func (g GTContinuationCapture) Init() GTContinuationCapture {
	rv := objc.SendIfResponds[GTContinuationCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTContinuationCapture) Autorelease() GTContinuationCapture {
	rv := objc.SendIfResponds[GTContinuationCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTContinuationCapture creates a new GTContinuationCapture instance.
func NewGTContinuationCapture() GTContinuationCapture {
	class := getGTContinuationCaptureClass()
	rv := objc.SendIfResponds[GTContinuationCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTContinuationCapture) Dispatch() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("dispatch"))
}
func (g GTContinuationCapture) InitWithQueueBlock(queue objectivec.IObject, block VoidHandler) GTContinuationCapture {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[GTContinuationCapture](g.ID, objc.Sel("initWithQueue:block:"), queue, _block1)
	return rv
}

// InitWithQueueBlockSync is a synchronous wrapper around [GTContinuationCapture.InitWithQueueBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTContinuationCapture) InitWithQueueBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	g.InitWithQueueBlock(queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
