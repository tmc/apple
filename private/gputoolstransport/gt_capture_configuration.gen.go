// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTCaptureConfiguration] class.
var (
	_GTCaptureConfigurationClass     GTCaptureConfigurationClass
	_GTCaptureConfigurationClassOnce sync.Once
)

func getGTCaptureConfigurationClass() GTCaptureConfigurationClass {
	_GTCaptureConfigurationClassOnce.Do(func() {
		_GTCaptureConfigurationClass = GTCaptureConfigurationClass{class: objc.GetClass("GTCaptureConfiguration")}
	})
	return _GTCaptureConfigurationClass
}

// GetGTCaptureConfigurationClass returns the class object for GTCaptureConfiguration.
func GetGTCaptureConfigurationClass() GTCaptureConfigurationClass {
	return getGTCaptureConfigurationClass()
}

type GTCaptureConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTCaptureConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTCaptureConfigurationClass) Alloc() GTCaptureConfiguration {
	rv := objc.SendIfResponds[GTCaptureConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTCaptureConfiguration.DisableHashResources]
//   - [GTCaptureConfiguration.SetDisableHashResources]
//   - [GTCaptureConfiguration.EnableLogErrors]
//   - [GTCaptureConfiguration.SetEnableLogErrors]
//   - [GTCaptureConfiguration.EnablePresentDownload]
//   - [GTCaptureConfiguration.SetEnablePresentDownload]
//   - [GTCaptureConfiguration.EncodeWithCoder]
//   - [GTCaptureConfiguration.MaxDownloadCommandBuffers]
//   - [GTCaptureConfiguration.SetMaxDownloadCommandBuffers]
//   - [GTCaptureConfiguration.MemWatchMode]
//   - [GTCaptureConfiguration.SetMemWatchMode]
//   - [GTCaptureConfiguration.PresentDownloadSize]
//   - [GTCaptureConfiguration.SetPresentDownloadSize]
//   - [GTCaptureConfiguration.WaitEventTimeout]
//   - [GTCaptureConfiguration.SetWaitEventTimeout]
//   - [GTCaptureConfiguration.InitWithCoder]
type GTCaptureConfiguration struct {
	objectivec.Object
}

// GTCaptureConfigurationFromID constructs a [GTCaptureConfiguration] from an objc.ID.
func GTCaptureConfigurationFromID(id objc.ID) GTCaptureConfiguration {
	return GTCaptureConfiguration{objectivec.Object{ID: id}}
}

// Ensure GTCaptureConfiguration implements IGTCaptureConfiguration.
var _ IGTCaptureConfiguration = GTCaptureConfiguration{}

// An interface definition for the [GTCaptureConfiguration] class.
//
// # Methods
//
//   - [IGTCaptureConfiguration.DisableHashResources]
//   - [IGTCaptureConfiguration.SetDisableHashResources]
//   - [IGTCaptureConfiguration.EnableLogErrors]
//   - [IGTCaptureConfiguration.SetEnableLogErrors]
//   - [IGTCaptureConfiguration.EnablePresentDownload]
//   - [IGTCaptureConfiguration.SetEnablePresentDownload]
//   - [IGTCaptureConfiguration.EncodeWithCoder]
//   - [IGTCaptureConfiguration.MaxDownloadCommandBuffers]
//   - [IGTCaptureConfiguration.SetMaxDownloadCommandBuffers]
//   - [IGTCaptureConfiguration.MemWatchMode]
//   - [IGTCaptureConfiguration.SetMemWatchMode]
//   - [IGTCaptureConfiguration.PresentDownloadSize]
//   - [IGTCaptureConfiguration.SetPresentDownloadSize]
//   - [IGTCaptureConfiguration.WaitEventTimeout]
//   - [IGTCaptureConfiguration.SetWaitEventTimeout]
//   - [IGTCaptureConfiguration.InitWithCoder]
type IGTCaptureConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	DisableHashResources() bool
	SetDisableHashResources(value bool)
	EnableLogErrors() bool
	SetEnableLogErrors(value bool)
	EnablePresentDownload() bool
	SetEnablePresentDownload(value bool)
	EncodeWithCoder(coder foundation.INSCoder)
	MaxDownloadCommandBuffers() uint32
	SetMaxDownloadCommandBuffers(value uint32)
	MemWatchMode() uint32
	SetMemWatchMode(value uint32)
	PresentDownloadSize() uint32
	SetPresentDownloadSize(value uint32)
	WaitEventTimeout() uint32
	SetWaitEventTimeout(value uint32)
	InitWithCoder(coder foundation.INSCoder) GTCaptureConfiguration
}

// Init initializes the instance.
func (g GTCaptureConfiguration) Init() GTCaptureConfiguration {
	rv := objc.SendIfResponds[GTCaptureConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTCaptureConfiguration) Autorelease() GTCaptureConfiguration {
	rv := objc.SendIfResponds[GTCaptureConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTCaptureConfiguration creates a new GTCaptureConfiguration instance.
func NewGTCaptureConfiguration() GTCaptureConfiguration {
	class := getGTCaptureConfigurationClass()
	rv := objc.SendIfResponds[GTCaptureConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTCaptureConfigurationWithCoder(coder objectivec.IObject) GTCaptureConfiguration {
	instance := getGTCaptureConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTCaptureConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTCaptureConfigurationFromID(rv)
}

func (g GTCaptureConfiguration) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTCaptureConfiguration) InitWithCoder(coder foundation.INSCoder) GTCaptureConfiguration {
	rv := objc.SendIfResponds[GTCaptureConfiguration](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTCaptureConfigurationClass GTCaptureConfigurationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTCaptureConfigurationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTCaptureConfiguration) DisableHashResources() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("disableHashResources"))
	return rv
}
func (g GTCaptureConfiguration) SetDisableHashResources(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisableHashResources:"), value)
}
func (g GTCaptureConfiguration) EnableLogErrors() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableLogErrors"))
	return rv
}
func (g GTCaptureConfiguration) SetEnableLogErrors(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableLogErrors:"), value)
}
func (g GTCaptureConfiguration) EnablePresentDownload() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enablePresentDownload"))
	return rv
}
func (g GTCaptureConfiguration) SetEnablePresentDownload(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnablePresentDownload:"), value)
}
func (g GTCaptureConfiguration) MaxDownloadCommandBuffers() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("maxDownloadCommandBuffers"))
	return rv
}
func (g GTCaptureConfiguration) SetMaxDownloadCommandBuffers(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMaxDownloadCommandBuffers:"), value)
}
func (g GTCaptureConfiguration) MemWatchMode() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("memWatchMode"))
	return rv
}
func (g GTCaptureConfiguration) SetMemWatchMode(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMemWatchMode:"), value)
}
func (g GTCaptureConfiguration) PresentDownloadSize() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("presentDownloadSize"))
	return rv
}
func (g GTCaptureConfiguration) SetPresentDownloadSize(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPresentDownloadSize:"), value)
}
func (g GTCaptureConfiguration) WaitEventTimeout() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("waitEventTimeout"))
	return rv
}
func (g GTCaptureConfiguration) SetWaitEventTimeout(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWaitEventTimeout:"), value)
}
