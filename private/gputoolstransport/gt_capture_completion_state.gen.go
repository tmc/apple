// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureCompletionState] class.
var (
	_GTCaptureCompletionStateClass     GTCaptureCompletionStateClass
	_GTCaptureCompletionStateClassOnce sync.Once
)

func getGTCaptureCompletionStateClass() GTCaptureCompletionStateClass {
	_GTCaptureCompletionStateClassOnce.Do(func() {
		_GTCaptureCompletionStateClass = GTCaptureCompletionStateClass{class: objc.GetClass("GTCaptureCompletionState")}
	})
	return _GTCaptureCompletionStateClass
}

// GetGTCaptureCompletionStateClass returns the class object for GTCaptureCompletionState.
func GetGTCaptureCompletionStateClass() GTCaptureCompletionStateClass {
	return getGTCaptureCompletionStateClass()
}

type GTCaptureCompletionStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureCompletionStateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureCompletionStateClass) Alloc() GTCaptureCompletionState {
	rv := objc.SendIfResponds[GTCaptureCompletionState](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureCompletionState.ArchiveURL]
//   - [GTCaptureCompletionState.SetArchiveURL]
//   - [GTCaptureCompletionState.Error]
//   - [GTCaptureCompletionState.SetError]
type GTCaptureCompletionState struct {
	objectivec.Object
}

// GTCaptureCompletionStateFromID constructs a [GTCaptureCompletionState] from an objc.ID.
func GTCaptureCompletionStateFromID(id objc.ID) GTCaptureCompletionState {
	return GTCaptureCompletionState{objectivec.Object{ID: id}}
}

// Ensure GTCaptureCompletionState implements IGTCaptureCompletionState.
var _ IGTCaptureCompletionState = GTCaptureCompletionState{}

// An interface definition for the [GTCaptureCompletionState] class.
//
// # Methods
//
//   - [IGTCaptureCompletionState.ArchiveURL]
//   - [IGTCaptureCompletionState.SetArchiveURL]
//   - [IGTCaptureCompletionState.Error]
//   - [IGTCaptureCompletionState.SetError]
type IGTCaptureCompletionState interface {
	objectivec.IObject

	// Topic: Methods

	ArchiveURL() foundation.NSURL
	SetArchiveURL(value foundation.NSURL)
	Error() foundation.NSError
	SetError(value foundation.NSError)
}

// Init initializes the instance.
func (g GTCaptureCompletionState) Init() GTCaptureCompletionState {
	rv := objc.SendIfResponds[GTCaptureCompletionState](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureCompletionState) Autorelease() GTCaptureCompletionState {
	rv := objc.SendIfResponds[GTCaptureCompletionState](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureCompletionState creates a new GTCaptureCompletionState instance.
func NewGTCaptureCompletionState() GTCaptureCompletionState {
	class := getGTCaptureCompletionStateClass()
	rv := objc.SendIfResponds[GTCaptureCompletionState](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTCaptureCompletionState) ArchiveURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("archiveURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTCaptureCompletionState) SetArchiveURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setArchiveURL:"), value)
}
func (g GTCaptureCompletionState) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTCaptureCompletionState) SetError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setError:"), value)
}
