// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTSysmonTapConfig] class.
var (
	_DTSysmonTapConfigClass     DTSysmonTapConfigClass
	_DTSysmonTapConfigClassOnce sync.Once
)

func getDTSysmonTapConfigClass() DTSysmonTapConfigClass {
	_DTSysmonTapConfigClassOnce.Do(func() {
		_DTSysmonTapConfigClass = DTSysmonTapConfigClass{class: objc.GetClass("DTSysmonTapConfig")}
	})
	return _DTSysmonTapConfigClass
}

// GetDTSysmonTapConfigClass returns the class object for DTSysmonTapConfig.
func GetDTSysmonTapConfigClass() DTSysmonTapConfigClass {
	return getDTSysmonTapConfigClass()
}

type DTSysmonTapConfigClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTSysmonTapConfigClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTSysmonTapConfigClass) Alloc() DTSysmonTapConfig {
	rv := objc.SendIfResponds[DTSysmonTapConfig](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTSysmonTapConfig.AddPid]
//   - [DTSysmonTapConfig.CoalitionAttributes]
//   - [DTSysmonTapConfig.SetCoalitionAttributes]
//   - [DTSysmonTapConfig.Pids]
//   - [DTSysmonTapConfig.ProcessAttributes]
//   - [DTSysmonTapConfig.SetProcessAttributes]
//   - [DTSysmonTapConfig.SampleCPUUsage]
//   - [DTSysmonTapConfig.SetSampleCPUUsage]
//   - [DTSysmonTapConfig.SampleInterval]
//   - [DTSysmonTapConfig.SetSampleInterval]
//   - [DTSysmonTapConfig.SetPids]
//   - [DTSysmonTapConfig.SetSessionHandler]
//   - [DTSysmonTapConfig.SystemAttributes]
//   - [DTSysmonTapConfig.SetSystemAttributes]
type DTSysmonTapConfig struct {
	DTTapConfig
}

// DTSysmonTapConfigFromID constructs a [DTSysmonTapConfig] from an objc.ID.
func DTSysmonTapConfigFromID(id objc.ID) DTSysmonTapConfig {
	return DTSysmonTapConfig{DTTapConfig: DTTapConfigFromID(id)}
}

// Ensure DTSysmonTapConfig implements IDTSysmonTapConfig.
var _ IDTSysmonTapConfig = DTSysmonTapConfig{}

// An interface definition for the [DTSysmonTapConfig] class.
//
// # Methods
//
//   - [IDTSysmonTapConfig.AddPid]
//   - [IDTSysmonTapConfig.CoalitionAttributes]
//   - [IDTSysmonTapConfig.SetCoalitionAttributes]
//   - [IDTSysmonTapConfig.Pids]
//   - [IDTSysmonTapConfig.ProcessAttributes]
//   - [IDTSysmonTapConfig.SetProcessAttributes]
//   - [IDTSysmonTapConfig.SampleCPUUsage]
//   - [IDTSysmonTapConfig.SetSampleCPUUsage]
//   - [IDTSysmonTapConfig.SampleInterval]
//   - [IDTSysmonTapConfig.SetSampleInterval]
//   - [IDTSysmonTapConfig.SetPids]
//   - [IDTSysmonTapConfig.SetSessionHandler]
//   - [IDTSysmonTapConfig.SystemAttributes]
//   - [IDTSysmonTapConfig.SetSystemAttributes]
type IDTSysmonTapConfig interface {
	IDTTapConfig

	// Topic: Methods

	AddPid(pid int32)
	CoalitionAttributes() foundation.INSArray
	SetCoalitionAttributes(value foundation.INSArray)
	Pids() objectivec.IObject
	ProcessAttributes() foundation.INSArray
	SetProcessAttributes(value foundation.INSArray)
	SampleCPUUsage() bool
	SetSampleCPUUsage(value bool)
	SampleInterval() uint64
	SetSampleInterval(value uint64)
	SetPids(pids objectivec.IObject)
	SetSessionHandler(handler VoidHandler)
	SystemAttributes() foundation.INSArray
	SetSystemAttributes(value foundation.INSArray)
}

// Init initializes the instance.
func (d DTSysmonTapConfig) Init() DTSysmonTapConfig {
	rv := objc.SendIfResponds[DTSysmonTapConfig](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTSysmonTapConfig) Autorelease() DTSysmonTapConfig {
	rv := objc.SendIfResponds[DTSysmonTapConfig](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTSysmonTapConfig creates a new DTSysmonTapConfig instance.
func NewDTSysmonTapConfig() DTSysmonTapConfig {
	class := getDTSysmonTapConfigClass()
	rv := objc.SendIfResponds[DTSysmonTapConfig](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTSysmonTapConfigWithPlist(plist objectivec.IObject) DTSysmonTapConfig {
	instance := getDTSysmonTapConfigClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPlist:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTSysmonTapConfig{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPlist:"), plist)
	return DTSysmonTapConfigFromID(rv)
}

func (d DTSysmonTapConfig) AddPid(pid int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addPid:"), pid)
}
func (d DTSysmonTapConfig) Pids() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("pids"))
	return objectivec.Object{ID: rv}
}
func (d DTSysmonTapConfig) SetPids(pids objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPids:"), pids)
}
func (d DTSysmonTapConfig) SetSessionHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSessionHandler:"), _block0)
}

func (d DTSysmonTapConfig) CoalitionAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("coalitionAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonTapConfig) SetCoalitionAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCoalitionAttributes:"), value)
}
func (d DTSysmonTapConfig) ProcessAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("processAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonTapConfig) SetProcessAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProcessAttributes:"), value)
}
func (d DTSysmonTapConfig) SampleCPUUsage() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("sampleCPUUsage"))
	return rv
}
func (d DTSysmonTapConfig) SetSampleCPUUsage(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSampleCPUUsage:"), value)
}
func (d DTSysmonTapConfig) SampleInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("sampleInterval"))
	return rv
}
func (d DTSysmonTapConfig) SetSampleInterval(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSampleInterval:"), value)
}
func (d DTSysmonTapConfig) SystemAttributes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("systemAttributes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTSysmonTapConfig) SetSystemAttributes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSystemAttributes:"), value)
}

// SetSessionHandlerSync is a synchronous wrapper around [DTSysmonTapConfig.SetSessionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTSysmonTapConfig) SetSessionHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetSessionHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
