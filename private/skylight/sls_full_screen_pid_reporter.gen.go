// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSFullScreenPidReporter] class.
var (
	_SLSFullScreenPidReporterClass     SLSFullScreenPidReporterClass
	_SLSFullScreenPidReporterClassOnce sync.Once
)

func getSLSFullScreenPidReporterClass() SLSFullScreenPidReporterClass {
	_SLSFullScreenPidReporterClassOnce.Do(func() {
		_SLSFullScreenPidReporterClass = SLSFullScreenPidReporterClass{class: objc.GetClass("SLSFullScreenPidReporter")}
	})
	return _SLSFullScreenPidReporterClass
}

// GetSLSFullScreenPidReporterClass returns the class object for SLSFullScreenPidReporter.
func GetSLSFullScreenPidReporterClass() SLSFullScreenPidReporterClass {
	return getSLSFullScreenPidReporterClass()
}

type SLSFullScreenPidReporterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSFullScreenPidReporterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSFullScreenPidReporterClass) Alloc() SLSFullScreenPidReporter {
	rv := objc.SendIfResponds[SLSFullScreenPidReporter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSFullScreenPidReporter.EqualCurrentSeed]
//   - [SLSFullScreenPidReporter.HandleConnectionInterrupt]
//   - [SLSFullScreenPidReporter.IncrementSeed]
//   - [SLSFullScreenPidReporter.ReceiveMessages]
//   - [SLSFullScreenPidReporter.ReportFullScreenStatusWithFilterAndHandler]
//   - [SLSFullScreenPidReporter.SetDisconnectHandler]
type SLSFullScreenPidReporter struct {
	objectivec.Object
}

// SLSFullScreenPidReporterFromID constructs a [SLSFullScreenPidReporter] from an objc.ID.
func SLSFullScreenPidReporterFromID(id objc.ID) SLSFullScreenPidReporter {
	return SLSFullScreenPidReporter{objectivec.Object{ID: id}}
}

// Ensure SLSFullScreenPidReporter implements ISLSFullScreenPidReporter.
var _ ISLSFullScreenPidReporter = SLSFullScreenPidReporter{}

// An interface definition for the [SLSFullScreenPidReporter] class.
//
// # Methods
//
//   - [ISLSFullScreenPidReporter.EqualCurrentSeed]
//   - [ISLSFullScreenPidReporter.HandleConnectionInterrupt]
//   - [ISLSFullScreenPidReporter.IncrementSeed]
//   - [ISLSFullScreenPidReporter.ReceiveMessages]
//   - [ISLSFullScreenPidReporter.ReportFullScreenStatusWithFilterAndHandler]
//   - [ISLSFullScreenPidReporter.SetDisconnectHandler]
type ISLSFullScreenPidReporter interface {
	objectivec.IObject

	// Topic: Methods

	EqualCurrentSeed(seed uint64) bool
	HandleConnectionInterrupt()
	IncrementSeed() uint64
	ReceiveMessages(messages objectivec.IObject)
	ReportFullScreenStatusWithFilterAndHandler(filter objectivec.IObject, handler VoidHandler)
	SetDisconnectHandler(handler VoidHandler)
}

// Init initializes the instance.
func (s SLSFullScreenPidReporter) Init() SLSFullScreenPidReporter {
	rv := objc.SendIfResponds[SLSFullScreenPidReporter](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSFullScreenPidReporter) Autorelease() SLSFullScreenPidReporter {
	rv := objc.SendIfResponds[SLSFullScreenPidReporter](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSFullScreenPidReporter creates a new SLSFullScreenPidReporter instance.
func NewSLSFullScreenPidReporter() SLSFullScreenPidReporter {
	class := getSLSFullScreenPidReporterClass()
	rv := objc.SendIfResponds[SLSFullScreenPidReporter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SLSFullScreenPidReporter) EqualCurrentSeed(seed uint64) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("equalCurrentSeed:"), seed)
	return rv
}
func (s SLSFullScreenPidReporter) HandleConnectionInterrupt() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("handleConnectionInterrupt"))
}
func (s SLSFullScreenPidReporter) IncrementSeed() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("incrementSeed"))
	return rv
}
func (s SLSFullScreenPidReporter) ReceiveMessages(messages objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("receiveMessages:"), messages)
}
func (s SLSFullScreenPidReporter) ReportFullScreenStatusWithFilterAndHandler(filter objectivec.IObject, handler VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("reportFullScreenStatusWithFilter:andHandler:"), filter, _block1)
}
func (s SLSFullScreenPidReporter) SetDisconnectHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisconnectHandler:"), _block0)
}

func (_SLSFullScreenPidReporterClass SLSFullScreenPidReporterClass) SharedReporter() SLSFullScreenPidReporter {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_SLSFullScreenPidReporterClass.class), objc.Sel("sharedReporter"))
	return SLSFullScreenPidReporterFromID(rv)
}

// ReportFullScreenStatusWithFilterAndHandlerSync is a synchronous wrapper around [SLSFullScreenPidReporter.ReportFullScreenStatusWithFilterAndHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSFullScreenPidReporter) ReportFullScreenStatusWithFilterAndHandlerSync(ctx context.Context, filter objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	s.ReportFullScreenStatusWithFilterAndHandler(filter, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetDisconnectHandlerSync is a synchronous wrapper around [SLSFullScreenPidReporter.SetDisconnectHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSFullScreenPidReporter) SetDisconnectHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s.SetDisconnectHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
