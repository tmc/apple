// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderProfilerShaderInfo] class.
var (
	_DYShaderProfilerShaderInfoClass     DYShaderProfilerShaderInfoClass
	_DYShaderProfilerShaderInfoClassOnce sync.Once
)

func getDYShaderProfilerShaderInfoClass() DYShaderProfilerShaderInfoClass {
	_DYShaderProfilerShaderInfoClassOnce.Do(func() {
		_DYShaderProfilerShaderInfoClass = DYShaderProfilerShaderInfoClass{class: objc.GetClass("DYShaderProfilerShaderInfo")}
	})
	return _DYShaderProfilerShaderInfoClass
}

// GetDYShaderProfilerShaderInfoClass returns the class object for DYShaderProfilerShaderInfo.
func GetDYShaderProfilerShaderInfoClass() DYShaderProfilerShaderInfoClass {
	return getDYShaderProfilerShaderInfoClass()
}

type DYShaderProfilerShaderInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderProfilerShaderInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderProfilerShaderInfoClass) Alloc() DYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderProfilerShaderInfo.EncodeWithCoder]
//   - [DYShaderProfilerShaderInfo.Name]
//   - [DYShaderProfilerShaderInfo.SetName]
//   - [DYShaderProfilerShaderInfo.Source]
//   - [DYShaderProfilerShaderInfo.SetSource]
//   - [DYShaderProfilerShaderInfo.Timing]
//   - [DYShaderProfilerShaderInfo.SetTiming]
//   - [DYShaderProfilerShaderInfo.InitWithCoder]
type DYShaderProfilerShaderInfo struct {
	objectivec.Object
}

// DYShaderProfilerShaderInfoFromID constructs a [DYShaderProfilerShaderInfo] from an objc.ID.
func DYShaderProfilerShaderInfoFromID(id objc.ID) DYShaderProfilerShaderInfo {
	return DYShaderProfilerShaderInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfilerShaderInfo implements IDYShaderProfilerShaderInfo.
var _ IDYShaderProfilerShaderInfo = DYShaderProfilerShaderInfo{}

// An interface definition for the [DYShaderProfilerShaderInfo] class.
//
// # Methods
//
//   - [IDYShaderProfilerShaderInfo.EncodeWithCoder]
//   - [IDYShaderProfilerShaderInfo.Name]
//   - [IDYShaderProfilerShaderInfo.SetName]
//   - [IDYShaderProfilerShaderInfo.Source]
//   - [IDYShaderProfilerShaderInfo.SetSource]
//   - [IDYShaderProfilerShaderInfo.Timing]
//   - [IDYShaderProfilerShaderInfo.SetTiming]
//   - [IDYShaderProfilerShaderInfo.InitWithCoder]
type IDYShaderProfilerShaderInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Name() string
	SetName(value string)
	Source() string
	SetSource(value string)
	Timing() DYShaderProfilerTiming
	SetTiming(value DYShaderProfilerTiming)
	InitWithCoder(coder foundation.INSCoder) DYShaderProfilerShaderInfo
}

// Init initializes the instance.
func (d DYShaderProfilerShaderInfo) Init() DYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderProfilerShaderInfo) Autorelease() DYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderProfilerShaderInfo creates a new DYShaderProfilerShaderInfo instance.
func NewDYShaderProfilerShaderInfo() DYShaderProfilerShaderInfo {
	class := getDYShaderProfilerShaderInfoClass()
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderProfilerShaderInfoWithCoder(coder objectivec.IObject) DYShaderProfilerShaderInfo {
	instance := getDYShaderProfilerShaderInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderProfilerShaderInfoFromID(rv)
}

func (d DYShaderProfilerShaderInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderProfilerShaderInfo) InitWithCoder(coder foundation.INSCoder) DYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYShaderProfilerShaderInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderProfilerShaderInfoClass DYShaderProfilerShaderInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerShaderInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderProfilerShaderInfo) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderProfilerShaderInfo) SetName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}
func (d DYShaderProfilerShaderInfo) Source() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("source"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYShaderProfilerShaderInfo) SetSource(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSource:"), objc.String(value))
}
func (d DYShaderProfilerShaderInfo) Timing() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("timing"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerShaderInfo) SetTiming(value DYShaderProfilerTiming) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTiming:"), value)
}
