// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplaySessionInfo] class.
var (
	_GTReplaySessionInfoClass     GTReplaySessionInfoClass
	_GTReplaySessionInfoClassOnce sync.Once
)

func getGTReplaySessionInfoClass() GTReplaySessionInfoClass {
	_GTReplaySessionInfoClassOnce.Do(func() {
		_GTReplaySessionInfoClass = GTReplaySessionInfoClass{class: objc.GetClass("GTReplaySessionInfo")}
	})
	return _GTReplaySessionInfoClass
}

// GetGTReplaySessionInfoClass returns the class object for GTReplaySessionInfo.
func GetGTReplaySessionInfoClass() GTReplaySessionInfoClass {
	return getGTReplaySessionInfoClass()
}

type GTReplaySessionInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplaySessionInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplaySessionInfoClass) Alloc() GTReplaySessionInfo {
	rv := objc.SendIfResponds[GTReplaySessionInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplaySessionInfo.AccelerationViewerVersion]
//   - [GTReplaySessionInfo.SetAccelerationViewerVersion]
//   - [GTReplaySessionInfo.EncodeWithCoder]
//   - [GTReplaySessionInfo.GputraceURL]
//   - [GTReplaySessionInfo.SetGputraceURL]
//   - [GTReplaySessionInfo.ShaderDebuggerVersion]
//   - [GTReplaySessionInfo.SetShaderDebuggerVersion]
//   - [GTReplaySessionInfo.ShaderProfilerVersion]
//   - [GTReplaySessionInfo.SetShaderProfilerVersion]
//   - [GTReplaySessionInfo.SupportsMTL4ShaderDebugger]
//   - [GTReplaySessionInfo.SetSupportsMTL4ShaderDebugger]
//   - [GTReplaySessionInfo.SupportsMTL4ShaderReload]
//   - [GTReplaySessionInfo.SetSupportsMTL4ShaderReload]
//   - [GTReplaySessionInfo.InitWithCoder]
type GTReplaySessionInfo struct {
	objectivec.Object
}

// GTReplaySessionInfoFromID constructs a [GTReplaySessionInfo] from an objc.ID.
func GTReplaySessionInfoFromID(id objc.ID) GTReplaySessionInfo {
	return GTReplaySessionInfo{objectivec.Object{ID: id}}
}

// Ensure GTReplaySessionInfo implements IGTReplaySessionInfo.
var _ IGTReplaySessionInfo = GTReplaySessionInfo{}

// An interface definition for the [GTReplaySessionInfo] class.
//
// # Methods
//
//   - [IGTReplaySessionInfo.AccelerationViewerVersion]
//   - [IGTReplaySessionInfo.SetAccelerationViewerVersion]
//   - [IGTReplaySessionInfo.EncodeWithCoder]
//   - [IGTReplaySessionInfo.GputraceURL]
//   - [IGTReplaySessionInfo.SetGputraceURL]
//   - [IGTReplaySessionInfo.ShaderDebuggerVersion]
//   - [IGTReplaySessionInfo.SetShaderDebuggerVersion]
//   - [IGTReplaySessionInfo.ShaderProfilerVersion]
//   - [IGTReplaySessionInfo.SetShaderProfilerVersion]
//   - [IGTReplaySessionInfo.SupportsMTL4ShaderDebugger]
//   - [IGTReplaySessionInfo.SetSupportsMTL4ShaderDebugger]
//   - [IGTReplaySessionInfo.SupportsMTL4ShaderReload]
//   - [IGTReplaySessionInfo.SetSupportsMTL4ShaderReload]
//   - [IGTReplaySessionInfo.InitWithCoder]
type IGTReplaySessionInfo interface {
	objectivec.IObject

	// Topic: Methods

	AccelerationViewerVersion() uint64
	SetAccelerationViewerVersion(value uint64)
	EncodeWithCoder(coder foundation.INSCoder)
	GputraceURL() foundation.NSURL
	SetGputraceURL(value foundation.NSURL)
	ShaderDebuggerVersion() uint64
	SetShaderDebuggerVersion(value uint64)
	ShaderProfilerVersion() uint64
	SetShaderProfilerVersion(value uint64)
	SupportsMTL4ShaderDebugger() bool
	SetSupportsMTL4ShaderDebugger(value bool)
	SupportsMTL4ShaderReload() bool
	SetSupportsMTL4ShaderReload(value bool)
	InitWithCoder(coder foundation.INSCoder) GTReplaySessionInfo
}

// Init initializes the instance.
func (g GTReplaySessionInfo) Init() GTReplaySessionInfo {
	rv := objc.SendIfResponds[GTReplaySessionInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplaySessionInfo) Autorelease() GTReplaySessionInfo {
	rv := objc.SendIfResponds[GTReplaySessionInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplaySessionInfo creates a new GTReplaySessionInfo instance.
func NewGTReplaySessionInfo() GTReplaySessionInfo {
	class := getGTReplaySessionInfoClass()
	rv := objc.SendIfResponds[GTReplaySessionInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplaySessionInfoWithCoder(coder objectivec.IObject) GTReplaySessionInfo {
	instance := getGTReplaySessionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplaySessionInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplaySessionInfoFromID(rv)
}

func (g GTReplaySessionInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTReplaySessionInfo) InitWithCoder(coder foundation.INSCoder) GTReplaySessionInfo {
	rv := objc.SendIfResponds[GTReplaySessionInfo](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTReplaySessionInfoClass GTReplaySessionInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTReplaySessionInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTReplaySessionInfo) AccelerationViewerVersion() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("accelerationViewerVersion"))
	return rv
}
func (g GTReplaySessionInfo) SetAccelerationViewerVersion(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAccelerationViewerVersion:"), value)
}
func (g GTReplaySessionInfo) GputraceURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("gputraceURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
func (g GTReplaySessionInfo) SetGputraceURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setGputraceURL:"), value)
}
func (g GTReplaySessionInfo) ShaderDebuggerVersion() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("shaderDebuggerVersion"))
	return rv
}
func (g GTReplaySessionInfo) SetShaderDebuggerVersion(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShaderDebuggerVersion:"), value)
}
func (g GTReplaySessionInfo) ShaderProfilerVersion() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("shaderProfilerVersion"))
	return rv
}
func (g GTReplaySessionInfo) SetShaderProfilerVersion(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setShaderProfilerVersion:"), value)
}
func (g GTReplaySessionInfo) SupportsMTL4ShaderDebugger() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("supportsMTL4ShaderDebugger"))
	return rv
}
func (g GTReplaySessionInfo) SetSupportsMTL4ShaderDebugger(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSupportsMTL4ShaderDebugger:"), value)
}
func (g GTReplaySessionInfo) SupportsMTL4ShaderReload() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("supportsMTL4ShaderReload"))
	return rv
}
func (g GTReplaySessionInfo) SetSupportsMTL4ShaderReload(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSupportsMTL4ShaderReload:"), value)
}
