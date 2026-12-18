// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTRejectedConnectionReport] class.
var (
	_GTRejectedConnectionReportClass     GTRejectedConnectionReportClass
	_GTRejectedConnectionReportClassOnce sync.Once
)

func getGTRejectedConnectionReportClass() GTRejectedConnectionReportClass {
	_GTRejectedConnectionReportClassOnce.Do(func() {
		_GTRejectedConnectionReportClass = GTRejectedConnectionReportClass{class: objc.GetClass("GTRejectedConnectionReport")}
	})
	return _GTRejectedConnectionReportClass
}

// GetGTRejectedConnectionReportClass returns the class object for GTRejectedConnectionReport.
func GetGTRejectedConnectionReportClass() GTRejectedConnectionReportClass {
	return getGTRejectedConnectionReportClass()
}

type GTRejectedConnectionReportClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTRejectedConnectionReportClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTRejectedConnectionReportClass) Alloc() GTRejectedConnectionReport {
	rv := objc.SendIfResponds[GTRejectedConnectionReport](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTRejectedConnectionReport.EncodeWithCoder]
//   - [GTRejectedConnectionReport.Name]
//   - [GTRejectedConnectionReport.SetName]
//   - [GTRejectedConnectionReport.Pid]
//   - [GTRejectedConnectionReport.SetPid]
//   - [GTRejectedConnectionReport.Timestamp]
//   - [GTRejectedConnectionReport.SetTimestamp]
//   - [GTRejectedConnectionReport.InitWithCoder]
type GTRejectedConnectionReport struct {
	objectivec.Object
}

// GTRejectedConnectionReportFromID constructs a [GTRejectedConnectionReport] from an objc.ID.
func GTRejectedConnectionReportFromID(id objc.ID) GTRejectedConnectionReport {
	return GTRejectedConnectionReport{objectivec.Object{ID: id}}
}

// Ensure GTRejectedConnectionReport implements IGTRejectedConnectionReport.
var _ IGTRejectedConnectionReport = GTRejectedConnectionReport{}

// An interface definition for the [GTRejectedConnectionReport] class.
//
// # Methods
//
//   - [IGTRejectedConnectionReport.EncodeWithCoder]
//   - [IGTRejectedConnectionReport.Name]
//   - [IGTRejectedConnectionReport.SetName]
//   - [IGTRejectedConnectionReport.Pid]
//   - [IGTRejectedConnectionReport.SetPid]
//   - [IGTRejectedConnectionReport.Timestamp]
//   - [IGTRejectedConnectionReport.SetTimestamp]
//   - [IGTRejectedConnectionReport.InitWithCoder]
type IGTRejectedConnectionReport interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Name() string
	SetName(value string)
	Pid() uint64
	SetPid(value uint64)
	Timestamp() foundation.NSDate
	SetTimestamp(value foundation.NSDate)
	InitWithCoder(coder foundation.INSCoder) GTRejectedConnectionReport
}

// Init initializes the instance.
func (g GTRejectedConnectionReport) Init() GTRejectedConnectionReport {
	rv := objc.SendIfResponds[GTRejectedConnectionReport](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTRejectedConnectionReport) Autorelease() GTRejectedConnectionReport {
	rv := objc.SendIfResponds[GTRejectedConnectionReport](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTRejectedConnectionReport creates a new GTRejectedConnectionReport instance.
func NewGTRejectedConnectionReport() GTRejectedConnectionReport {
	class := getGTRejectedConnectionReportClass()
	rv := objc.SendIfResponds[GTRejectedConnectionReport](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTRejectedConnectionReportWithCoder(coder objectivec.IObject) GTRejectedConnectionReport {
	instance := getGTRejectedConnectionReportClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTRejectedConnectionReport{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTRejectedConnectionReportFromID(rv)
}

func (g GTRejectedConnectionReport) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTRejectedConnectionReport) InitWithCoder(coder foundation.INSCoder) GTRejectedConnectionReport {
	rv := objc.SendIfResponds[GTRejectedConnectionReport](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTRejectedConnectionReportClass GTRejectedConnectionReportClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTRejectedConnectionReportClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTRejectedConnectionReport) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTRejectedConnectionReport) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTRejectedConnectionReport) Pid() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("pid"))
	return rv
}
func (g GTRejectedConnectionReport) SetPid(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPid:"), value)
}
func (g GTRejectedConnectionReport) Timestamp() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("timestamp"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (g GTRejectedConnectionReport) SetTimestamp(value foundation.NSDate) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTimestamp:"), value)
}
