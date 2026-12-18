// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTAccelerationStructureServerSession] class.
var (
	_GTAccelerationStructureServerSessionClass     GTAccelerationStructureServerSessionClass
	_GTAccelerationStructureServerSessionClassOnce sync.Once
)

func getGTAccelerationStructureServerSessionClass() GTAccelerationStructureServerSessionClass {
	_GTAccelerationStructureServerSessionClassOnce.Do(func() {
		_GTAccelerationStructureServerSessionClass = GTAccelerationStructureServerSessionClass{class: objc.GetClass("GTAccelerationStructureServerSession")}
	})
	return _GTAccelerationStructureServerSessionClass
}

// GetGTAccelerationStructureServerSessionClass returns the class object for GTAccelerationStructureServerSession.
func GetGTAccelerationStructureServerSessionClass() GTAccelerationStructureServerSessionClass {
	return getGTAccelerationStructureServerSessionClass()
}

type GTAccelerationStructureServerSessionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTAccelerationStructureServerSessionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTAccelerationStructureServerSessionClass) Alloc() GTAccelerationStructureServerSession {
	rv := objc.SendIfResponds[GTAccelerationStructureServerSession](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTAccelerationStructureServerSession.NextSample]
//   - [GTAccelerationStructureServerSession.ReceiveData]
//   - [GTAccelerationStructureServerSession.RequestID]
//   - [GTAccelerationStructureServerSession.SetRequestID]
//   - [GTAccelerationStructureServerSession.SessionID]
//   - [GTAccelerationStructureServerSession.SetSessionID]
type GTAccelerationStructureServerSession struct {
	objectivec.Object
}

// GTAccelerationStructureServerSessionFromID constructs a [GTAccelerationStructureServerSession] from an objc.ID.
func GTAccelerationStructureServerSessionFromID(id objc.ID) GTAccelerationStructureServerSession {
	return GTAccelerationStructureServerSession{objectivec.Object{ID: id}}
}

// Ensure GTAccelerationStructureServerSession implements IGTAccelerationStructureServerSession.
var _ IGTAccelerationStructureServerSession = GTAccelerationStructureServerSession{}

// An interface definition for the [GTAccelerationStructureServerSession] class.
//
// # Methods
//
//   - [IGTAccelerationStructureServerSession.NextSample]
//   - [IGTAccelerationStructureServerSession.ReceiveData]
//   - [IGTAccelerationStructureServerSession.RequestID]
//   - [IGTAccelerationStructureServerSession.SetRequestID]
//   - [IGTAccelerationStructureServerSession.SessionID]
//   - [IGTAccelerationStructureServerSession.SetSessionID]
type IGTAccelerationStructureServerSession interface {
	objectivec.IObject

	// Topic: Methods

	NextSample(sample uint64)
	ReceiveData(data objectivec.IObject)
	RequestID() uint64
	SetRequestID(value uint64)
	SessionID() uint64
	SetSessionID(value uint64)
}

// Init initializes the instance.
func (g GTAccelerationStructureServerSession) Init() GTAccelerationStructureServerSession {
	rv := objc.SendIfResponds[GTAccelerationStructureServerSession](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTAccelerationStructureServerSession) Autorelease() GTAccelerationStructureServerSession {
	rv := objc.SendIfResponds[GTAccelerationStructureServerSession](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTAccelerationStructureServerSession creates a new GTAccelerationStructureServerSession instance.
func NewGTAccelerationStructureServerSession() GTAccelerationStructureServerSession {
	class := getGTAccelerationStructureServerSessionClass()
	rv := objc.SendIfResponds[GTAccelerationStructureServerSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTAccelerationStructureServerSession) NextSample(sample uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("nextSample:"), sample)
}
func (g GTAccelerationStructureServerSession) ReceiveData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("receiveData:"), data)
}

func (_GTAccelerationStructureServerSessionClass GTAccelerationStructureServerSessionClass) SessionWithReplayClientFunctionIndexRequestIDTransportDataHandlerAccelerationStructureKeyCompletionHandler(client *GTMTLReplayClient, index uint64, id objectivec.IObject, transport objectivec.IObject, handler ErrorHandler, key uint64, handler2 ErrorHandler) {
	_block4, _cleanup4 := NewErrorBlock(handler)
	defer _cleanup4()
	_block6, _cleanup6 := NewErrorBlock(handler2)
	defer _cleanup6()
	objc.SendIfResponds[struct{}](objc.ID(_GTAccelerationStructureServerSessionClass.class), objc.Sel("sessionWithReplayClient:functionIndex:requestID:transport:dataHandler:accelerationStructureKey:completionHandler:"), client, index, id, transport, _block4, key, _block6)
}

func (g GTAccelerationStructureServerSession) RequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("requestID"))
	return rv
}
func (g GTAccelerationStructureServerSession) SetRequestID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequestID:"), value)
}
func (g GTAccelerationStructureServerSession) SessionID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("sessionID"))
	return rv
}
func (g GTAccelerationStructureServerSession) SetSessionID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSessionID:"), value)
}

// SessionWithReplayClientFunctionIndexRequestIDTransportDataHandlerAccelerationStructureKey is a synchronous wrapper around [GTAccelerationStructureServerSession.SessionWithReplayClientFunctionIndexRequestIDTransportDataHandlerAccelerationStructureKeyCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (gc GTAccelerationStructureServerSessionClass) SessionWithReplayClientFunctionIndexRequestIDTransportDataHandlerAccelerationStructureKey(ctx context.Context, client *GTMTLReplayClient, index uint64, id objectivec.IObject, transport objectivec.IObject, handler ErrorHandler, key uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	gc.SessionWithReplayClientFunctionIndexRequestIDTransportDataHandlerAccelerationStructureKeyCompletionHandler(client, index, id, transport, handler, key, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
