// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Reporter] class.
var (
	_ReporterClass     ReporterClass
	_ReporterClassOnce sync.Once
)

func getReporterClass() ReporterClass {
	_ReporterClassOnce.Do(func() {
		_ReporterClass = ReporterClass{class: objc.GetClass("_TtC6ktrace8Reporter")}
	})
	return _ReporterClass
}

// GetReporterClass returns the class object for _TtC6ktrace8Reporter.
func GetReporterClass() ReporterClass {
	return getReporterClass()
}

type ReporterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc ReporterClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc ReporterClass) Alloc() Reporter {
	rv := objc.SendIfResponds[Reporter](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [Reporter.FailWithReason]
//   - [Reporter.InformWithMessage]
//   - [Reporter.WarnWithMessage]
type Reporter struct {
	objectivec.Object
}

// ReporterFromID constructs a [Reporter] from an objc.ID.
func ReporterFromID(id objc.ID) Reporter {
	return Reporter{objectivec.Object{ID: id}}
}

// NOTE: Reporter struct embeds objectivec.Object (parent type unavailable) but
// IReporter embeds the parent interface; skip compile-time assertion.

// An interface definition for the [Reporter] class.
//
// # Methods
//
//   - [IReporter.FailWithReason]
//   - [IReporter.InformWithMessage]
//   - [IReporter.WarnWithMessage]
type IReporter interface {
	objectivec.IObject

	// Topic: Methods

	FailWithReason(reason objectivec.IObject)
	InformWithMessage(message objectivec.IObject)
	WarnWithMessage(message objectivec.IObject)
}

// Init initializes the instance.
func (r Reporter) Init() Reporter {
	rv := objc.SendIfResponds[Reporter](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r Reporter) Autorelease() Reporter {
	rv := objc.SendIfResponds[Reporter](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewReporter creates a new Reporter instance.
func NewReporter() Reporter {
	class := getReporterClass()
	rv := objc.SendIfResponds[Reporter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (r Reporter) FailWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[objc.ID](r.ID, objc.Sel("failWithReason:"), reason)
}
func (r Reporter) InformWithMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](r.ID, objc.Sel("informWithMessage:"), message)
}
func (r Reporter) WarnWithMessage(message objectivec.IObject) {
	objc.SendIfResponds[objc.ID](r.ID, objc.Sel("warnWithMessage:"), message)
}
