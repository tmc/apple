// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [AVVCMicUsageReporter] class.
var (
	_AVVCMicUsageReporterClass     AVVCMicUsageReporterClass
	_AVVCMicUsageReporterClassOnce sync.Once
)

func getAVVCMicUsageReporterClass() AVVCMicUsageReporterClass {
	_AVVCMicUsageReporterClassOnce.Do(func() {
		_AVVCMicUsageReporterClass = AVVCMicUsageReporterClass{class: objc.GetClass("AVVCMicUsageReporter")}
	})
	return _AVVCMicUsageReporterClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAVVCMicUsageReporterClass returns the class object for AVVCMicUsageReporter.
func GetAVVCMicUsageReporterClass() AVVCMicUsageReporterClass {
	return getAVVCMicUsageReporterClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type AVVCMicUsageReporterClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (ac AVVCMicUsageReporterClass) Class() objc.Class {
	return ac.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (ac AVVCMicUsageReporterClass) Alloc() AVVCMicUsageReporter {
	rv := objc.SendIfResponds[AVVCMicUsageReporter](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [AVVCMicUsageReporter._getAuditToken]
//   - [AVVCMicUsageReporter.ReportMicUsage]
type AVVCMicUsageReporter struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AVVCMicUsageReporterFromID constructs a [AVVCMicUsageReporter] from an objc.ID.
func AVVCMicUsageReporterFromID(id objc.ID) AVVCMicUsageReporter {
	return AVVCMicUsageReporter{objectivec.Object{ID: id}}
}

// Ensure AVVCMicUsageReporter implements IAVVCMicUsageReporter.
var _ IAVVCMicUsageReporter = AVVCMicUsageReporter{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [AVVCMicUsageReporter] class.
//
// # Methods
//
//   - [IAVVCMicUsageReporter._getAuditToken]
//   - [IAVVCMicUsageReporter.ReportMicUsage]
type IAVVCMicUsageReporter interface {
	objectivec.IObject

	// Topic: Methods

	_getAuditToken(token unsafe.Pointer) bool
	ReportMicUsage(usage bool)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (a AVVCMicUsageReporter) Init() AVVCMicUsageReporter {
	rv := objc.SendIfResponds[AVVCMicUsageReporter](a.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (a AVVCMicUsageReporter) Autorelease() AVVCMicUsageReporter {
	rv := objc.SendIfResponds[AVVCMicUsageReporter](a.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewAVVCMicUsageReporter creates a new AVVCMicUsageReporter instance.
func NewAVVCMicUsageReporter() AVVCMicUsageReporter {
	class := getAVVCMicUsageReporterClass()
	rv := objc.SendIfResponds[AVVCMicUsageReporter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (a AVVCMicUsageReporter) _getAuditToken(token unsafe.Pointer) bool {
	rv := objc.SendIfResponds[bool](a.ID, objc.Sel("_getAuditToken:"), token)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetAuditToken is an exported wrapper for the private method _getAuditToken.
func (a AVVCMicUsageReporter) GetAuditToken(token unsafe.Pointer) (bool, error) {
	if !objc.RespondsToSelector(a.ID, objc.Sel("_getAuditToken:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getAuditToken:"}
		return false, err
	}
	return a._getAuditToken(token), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGetAuditToken reports whether the receiver responds to the private selector _getAuditToken:.
func (a AVVCMicUsageReporter) CanGetAuditToken() bool {
	return objc.RespondsToSelector(a.ID, objc.Sel("_getAuditToken:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (a AVVCMicUsageReporter) ReportMicUsage(usage bool) {
	objc.SendIfResponds[struct{}](a.ID, objc.Sel("reportMicUsage:"), usage)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_AVVCMicUsageReporterClass AVVCMicUsageReporterClass) SharedInstance() AVVCMicUsageReporter {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_AVVCMicUsageReporterClass.class), objc.Sel("sharedInstance"))
	return AVVCMicUsageReporterFromID(rv)
}
