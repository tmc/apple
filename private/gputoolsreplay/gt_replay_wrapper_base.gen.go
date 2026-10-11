// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayWrapperBase] class.
var (
	_GTReplayWrapperBaseClass     GTReplayWrapperBaseClass
	_GTReplayWrapperBaseClassOnce sync.Once
)

func getGTReplayWrapperBaseClass() GTReplayWrapperBaseClass {
	_GTReplayWrapperBaseClassOnce.Do(func() {
		_GTReplayWrapperBaseClass = GTReplayWrapperBaseClass{class: objc.GetClass("GTReplayWrapperBase")}
	})
	return _GTReplayWrapperBaseClass
}

// GetGTReplayWrapperBaseClass returns the class object for GTReplayWrapperBase.
func GetGTReplayWrapperBaseClass() GTReplayWrapperBaseClass {
	return getGTReplayWrapperBaseClass()
}

type GTReplayWrapperBaseClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayWrapperBaseClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayWrapperBaseClass) Alloc() GTReplayWrapperBase {
	rv := objc.SendIfResponds[GTReplayWrapperBase](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayWrapperBase.ForwardingTargetForSelector]
//   - [GTReplayWrapperBase.ExecutionMode]
//   - [GTReplayWrapperBase.SetExecutionMode]
//   - [GTReplayWrapperBase.TracingDelegate]
//   - [GTReplayWrapperBase.SetTracingDelegate]
//   - [GTReplayWrapperBase.EffectID]
type GTReplayWrapperBase struct {
	objectivec.Object
}

// GTReplayWrapperBaseFromID constructs a [GTReplayWrapperBase] from an objc.ID.
func GTReplayWrapperBaseFromID(id objc.ID) GTReplayWrapperBase {
	return GTReplayWrapperBase{objectivec.Object{ID: id}}
}

// Ensure GTReplayWrapperBase implements IGTReplayWrapperBase.
var _ IGTReplayWrapperBase = GTReplayWrapperBase{}

// An interface definition for the [GTReplayWrapperBase] class.
//
// # Methods
//
//   - [IGTReplayWrapperBase.ForwardingTargetForSelector]
//   - [IGTReplayWrapperBase.ExecutionMode]
//   - [IGTReplayWrapperBase.SetExecutionMode]
//   - [IGTReplayWrapperBase.TracingDelegate]
//   - [IGTReplayWrapperBase.SetTracingDelegate]
//   - [IGTReplayWrapperBase.EffectID]
type IGTReplayWrapperBase interface {
	objectivec.IObject

	// Topic: Methods

	ForwardingTargetForSelector(selector objc.SEL) objectivec.IObject
	ExecutionMode() uint64
	SetExecutionMode(mode byte)
	TracingDelegate() unsafe.Pointer
	SetTracingDelegate(value unsafe.Pointer)
	EffectID() uint64
}

// Init initializes the instance.
func (g GTReplayWrapperBase) Init() GTReplayWrapperBase {
	rv := objc.SendIfResponds[GTReplayWrapperBase](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayWrapperBase) Autorelease() GTReplayWrapperBase {
	rv := objc.SendIfResponds[GTReplayWrapperBase](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayWrapperBase creates a new GTReplayWrapperBase instance.
func NewGTReplayWrapperBase() GTReplayWrapperBase {
	class := getGTReplayWrapperBaseClass()
	rv := objc.SendIfResponds[GTReplayWrapperBase](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTReplayWrapperBase) ForwardingTargetForSelector(selector objc.SEL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("forwardingTargetForSelector:"), selector)
	return objectivec.Object{ID: rv}
}
func (g GTReplayWrapperBase) ExecutionMode() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("executionMode"))
	return rv
}
func (g GTReplayWrapperBase) SetExecutionMode(mode byte) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setExecutionMode:"), mode)
}

func (g GTReplayWrapperBase) TracingDelegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("tracingDelegate"))
	return rv
}
func (g GTReplayWrapperBase) SetTracingDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTracingDelegate:"), value)
}
func (g GTReplayWrapperBase) EffectID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("effectID"))
	return rv
}
