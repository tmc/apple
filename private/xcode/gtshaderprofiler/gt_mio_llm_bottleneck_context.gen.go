// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMioLLMBottleneckContext] class.
var (
	_GTMioLLMBottleneckContextClass     GTMioLLMBottleneckContextClass
	_GTMioLLMBottleneckContextClassOnce sync.Once
)

func getGTMioLLMBottleneckContextClass() GTMioLLMBottleneckContextClass {
	_GTMioLLMBottleneckContextClassOnce.Do(func() {
		_GTMioLLMBottleneckContextClass = GTMioLLMBottleneckContextClass{class: objc.GetClass("GTMioLLMBottleneckContext")}
	})
	return _GTMioLLMBottleneckContextClass
}

// GetGTMioLLMBottleneckContextClass returns the class object for GTMioLLMBottleneckContext.
func GetGTMioLLMBottleneckContextClass() GTMioLLMBottleneckContextClass {
	return getGTMioLLMBottleneckContextClass()
}

type GTMioLLMBottleneckContextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMioLLMBottleneckContextClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMioLLMBottleneckContextClass) Alloc() GTMioLLMBottleneckContext {
	rv := objc.SendIfResponds[GTMioLLMBottleneckContext](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMioLLMBottleneckContext.Analyzer]
//   - [GTMioLLMBottleneckContext.BottleneckingBlockName]
//   - [GTMioLLMBottleneckContext.EnumerateCounterNamesAndValues]
//   - [GTMioLLMBottleneckContext.FullContext]
//   - [GTMioLLMBottleneckContext.Score]
//   - [GTMioLLMBottleneckContext.TimeRanges]
//   - [GTMioLLMBottleneckContext.Tldr]
//   - [GTMioLLMBottleneckContext.TopCounterName]
//   - [GTMioLLMBottleneckContext.TopCounterValue]
type GTMioLLMBottleneckContext struct {
	objectivec.Object
}

// GTMioLLMBottleneckContextFromID constructs a [GTMioLLMBottleneckContext] from an objc.ID.
func GTMioLLMBottleneckContextFromID(id objc.ID) GTMioLLMBottleneckContext {
	return GTMioLLMBottleneckContext{objectivec.Object{ID: id}}
}

// Ensure GTMioLLMBottleneckContext implements IGTMioLLMBottleneckContext.
var _ IGTMioLLMBottleneckContext = GTMioLLMBottleneckContext{}

// An interface definition for the [GTMioLLMBottleneckContext] class.
//
// # Methods
//
//   - [IGTMioLLMBottleneckContext.Analyzer]
//   - [IGTMioLLMBottleneckContext.BottleneckingBlockName]
//   - [IGTMioLLMBottleneckContext.EnumerateCounterNamesAndValues]
//   - [IGTMioLLMBottleneckContext.FullContext]
//   - [IGTMioLLMBottleneckContext.Score]
//   - [IGTMioLLMBottleneckContext.TimeRanges]
//   - [IGTMioLLMBottleneckContext.Tldr]
//   - [IGTMioLLMBottleneckContext.TopCounterName]
//   - [IGTMioLLMBottleneckContext.TopCounterValue]
type IGTMioLLMBottleneckContext interface {
	objectivec.IObject

	// Topic: Methods

	Analyzer() IGTMioLLMBottleneckAnalysis
	BottleneckingBlockName() string
	EnumerateCounterNamesAndValues(values VoidHandler)
	FullContext() string
	Score() float64
	TimeRanges() foundation.INSArray
	Tldr() string
	TopCounterName() string
	TopCounterValue() float64
}

// Init initializes the instance.
func (g GTMioLLMBottleneckContext) Init() GTMioLLMBottleneckContext {
	rv := objc.SendIfResponds[GTMioLLMBottleneckContext](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMioLLMBottleneckContext) Autorelease() GTMioLLMBottleneckContext {
	rv := objc.SendIfResponds[GTMioLLMBottleneckContext](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMioLLMBottleneckContext creates a new GTMioLLMBottleneckContext instance.
func NewGTMioLLMBottleneckContext() GTMioLLMBottleneckContext {
	class := getGTMioLLMBottleneckContextClass()
	rv := objc.SendIfResponds[GTMioLLMBottleneckContext](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMioLLMBottleneckContext) EnumerateCounterNamesAndValues(values VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(values)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enumerateCounterNamesAndValues:"), _block0)
}

func (g GTMioLLMBottleneckContext) Analyzer() IGTMioLLMBottleneckAnalysis {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("analyzer"))
	return GTMioLLMBottleneckAnalysisFromID(objc.ID(rv))
}
func (g GTMioLLMBottleneckContext) BottleneckingBlockName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bottleneckingBlockName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMioLLMBottleneckContext) FullContext() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("fullContext"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMioLLMBottleneckContext) Score() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("score"))
	return rv
}
func (g GTMioLLMBottleneckContext) TimeRanges() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("timeRanges"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMioLLMBottleneckContext) Tldr() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("tldr"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMioLLMBottleneckContext) TopCounterName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("topCounterName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMioLLMBottleneckContext) TopCounterValue() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("topCounterValue"))
	return rv
}

// EnumerateCounterNamesAndValuesSync is a synchronous wrapper around [GTMioLLMBottleneckContext.EnumerateCounterNamesAndValues].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMioLLMBottleneckContext) EnumerateCounterNamesAndValuesSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.EnumerateCounterNamesAndValues(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
