// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceReporter] class.
var (
	_KtraceReporterClass     KtraceReporterClass
	_KtraceReporterClassOnce sync.Once
)

func getKtraceReporterClass() KtraceReporterClass {
	_KtraceReporterClassOnce.Do(func() {
		_KtraceReporterClass = KtraceReporterClass{class: objc.GetClass("ktrace.Reporter")}
	})
	return _KtraceReporterClass
}

// GetKtraceReporterClass returns the class object for ktrace.Reporter.
func GetKtraceReporterClass() KtraceReporterClass {
	return getKtraceReporterClass()
}

type KtraceReporterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceReporterClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceReporterClass) Alloc() KtraceReporter {
	rv := objc.SendIfResponds[KtraceReporter](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [KtraceReporter.FailWithReason]
//   - [KtraceReporter.InformWithMessage]
//   - [KtraceReporter.WarnWithMessage]
type KtraceReporter struct {
	objectivec.Object
}

// KtraceReporterFromID constructs a [KtraceReporter] from an objc.ID.
func KtraceReporterFromID(id objc.ID) KtraceReporter {
	return KtraceReporter{objectivec.Object{ID: id}}
}

// Ensure KtraceReporter implements IKtraceReporter.
var _ IKtraceReporter = KtraceReporter{}

// An interface definition for the [KtraceReporter] class.
//
// # Methods
//
//   - [IKtraceReporter.FailWithReason]
//   - [IKtraceReporter.InformWithMessage]
//   - [IKtraceReporter.WarnWithMessage]
type IKtraceReporter interface {
	objectivec.IObject

	// Topic: Methods

	FailWithReason(reason objectivec.IObject)
	InformWithMessage(message objectivec.IObject)
	WarnWithMessage(message objectivec.IObject)
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceReporter) Autorelease() KtraceReporter {
	rv := objc.SendIfResponds[KtraceReporter](k.ID, objc.Sel("autorelease"))
	return rv
}

func (k KtraceReporter) FailWithReason(reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("failWithReason:"), reason)
}
func (k KtraceReporter) InformWithMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("informWithMessage:"), message)
}
func (k KtraceReporter) WarnWithMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](k.ID, objc.Sel("warnWithMessage:"), message)
}
