// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTReplayConfiguration] class.
var (
	_GTReplayConfigurationClass     GTReplayConfigurationClass
	_GTReplayConfigurationClassOnce sync.Once
)

func getGTReplayConfigurationClass() GTReplayConfigurationClass {
	_GTReplayConfigurationClassOnce.Do(func() {
		_GTReplayConfigurationClass = GTReplayConfigurationClass{class: objc.GetClass("GTReplayConfiguration")}
	})
	return _GTReplayConfigurationClass
}

// GetGTReplayConfigurationClass returns the class object for GTReplayConfiguration.
func GetGTReplayConfigurationClass() GTReplayConfigurationClass {
	return getGTReplayConfigurationClass()
}

type GTReplayConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTReplayConfigurationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTReplayConfigurationClass) Alloc() GTReplayConfiguration {
	rv := objc.SendIfResponds[GTReplayConfiguration](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTReplayConfiguration.DisableHeapTextureCompression]
//   - [GTReplayConfiguration.SetDisableHeapTextureCompression]
//   - [GTReplayConfiguration.DisableOptimizeRestores]
//   - [GTReplayConfiguration.SetDisableOptimizeRestores]
//   - [GTReplayConfiguration.EnableCapture]
//   - [GTReplayConfiguration.SetEnableCapture]
//   - [GTReplayConfiguration.EnableDisplayOnDevice]
//   - [GTReplayConfiguration.SetEnableDisplayOnDevice]
//   - [GTReplayConfiguration.EnableHUD]
//   - [GTReplayConfiguration.SetEnableHUD]
//   - [GTReplayConfiguration.EnableLiveICBs]
//   - [GTReplayConfiguration.SetEnableLiveICBs]
//   - [GTReplayConfiguration.EnableReplayFromOtherPlatforms]
//   - [GTReplayConfiguration.SetEnableReplayFromOtherPlatforms]
//   - [GTReplayConfiguration.EnableStopOnError]
//   - [GTReplayConfiguration.SetEnableStopOnError]
//   - [GTReplayConfiguration.EnableValidation]
//   - [GTReplayConfiguration.SetEnableValidation]
//   - [GTReplayConfiguration.EncodeWithCoder]
//   - [GTReplayConfiguration.ForceLoadActionClear]
//   - [GTReplayConfiguration.SetForceLoadActionClear]
//   - [GTReplayConfiguration.ForceLoadUnusedResources]
//   - [GTReplayConfiguration.SetForceLoadUnusedResources]
//   - [GTReplayConfiguration.ForceResourcesResident]
//   - [GTReplayConfiguration.SetForceResourcesResident]
//   - [GTReplayConfiguration.ForceWaitUntilCompleted]
//   - [GTReplayConfiguration.SetForceWaitUntilCompleted]
//   - [GTReplayConfiguration.InitWithCoder]
type GTReplayConfiguration struct {
	objectivec.Object
}

// GTReplayConfigurationFromID constructs a [GTReplayConfiguration] from an objc.ID.
func GTReplayConfigurationFromID(id objc.ID) GTReplayConfiguration {
	return GTReplayConfiguration{objectivec.Object{ID: id}}
}

// Ensure GTReplayConfiguration implements IGTReplayConfiguration.
var _ IGTReplayConfiguration = GTReplayConfiguration{}

// An interface definition for the [GTReplayConfiguration] class.
//
// # Methods
//
//   - [IGTReplayConfiguration.DisableHeapTextureCompression]
//   - [IGTReplayConfiguration.SetDisableHeapTextureCompression]
//   - [IGTReplayConfiguration.DisableOptimizeRestores]
//   - [IGTReplayConfiguration.SetDisableOptimizeRestores]
//   - [IGTReplayConfiguration.EnableCapture]
//   - [IGTReplayConfiguration.SetEnableCapture]
//   - [IGTReplayConfiguration.EnableDisplayOnDevice]
//   - [IGTReplayConfiguration.SetEnableDisplayOnDevice]
//   - [IGTReplayConfiguration.EnableHUD]
//   - [IGTReplayConfiguration.SetEnableHUD]
//   - [IGTReplayConfiguration.EnableLiveICBs]
//   - [IGTReplayConfiguration.SetEnableLiveICBs]
//   - [IGTReplayConfiguration.EnableReplayFromOtherPlatforms]
//   - [IGTReplayConfiguration.SetEnableReplayFromOtherPlatforms]
//   - [IGTReplayConfiguration.EnableStopOnError]
//   - [IGTReplayConfiguration.SetEnableStopOnError]
//   - [IGTReplayConfiguration.EnableValidation]
//   - [IGTReplayConfiguration.SetEnableValidation]
//   - [IGTReplayConfiguration.EncodeWithCoder]
//   - [IGTReplayConfiguration.ForceLoadActionClear]
//   - [IGTReplayConfiguration.SetForceLoadActionClear]
//   - [IGTReplayConfiguration.ForceLoadUnusedResources]
//   - [IGTReplayConfiguration.SetForceLoadUnusedResources]
//   - [IGTReplayConfiguration.ForceResourcesResident]
//   - [IGTReplayConfiguration.SetForceResourcesResident]
//   - [IGTReplayConfiguration.ForceWaitUntilCompleted]
//   - [IGTReplayConfiguration.SetForceWaitUntilCompleted]
//   - [IGTReplayConfiguration.InitWithCoder]
type IGTReplayConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	DisableHeapTextureCompression() bool
	SetDisableHeapTextureCompression(value bool)
	DisableOptimizeRestores() bool
	SetDisableOptimizeRestores(value bool)
	EnableCapture() bool
	SetEnableCapture(value bool)
	EnableDisplayOnDevice() bool
	SetEnableDisplayOnDevice(value bool)
	EnableHUD() bool
	SetEnableHUD(value bool)
	EnableLiveICBs() bool
	SetEnableLiveICBs(value bool)
	EnableReplayFromOtherPlatforms() bool
	SetEnableReplayFromOtherPlatforms(value bool)
	EnableStopOnError() bool
	SetEnableStopOnError(value bool)
	EnableValidation() bool
	SetEnableValidation(value bool)
	EncodeWithCoder(coder foundation.INSCoder)
	ForceLoadActionClear() bool
	SetForceLoadActionClear(value bool)
	ForceLoadUnusedResources() bool
	SetForceLoadUnusedResources(value bool)
	ForceResourcesResident() bool
	SetForceResourcesResident(value bool)
	ForceWaitUntilCompleted() bool
	SetForceWaitUntilCompleted(value bool)
	InitWithCoder(coder foundation.INSCoder) GTReplayConfiguration
}

// Init initializes the instance.
func (g GTReplayConfiguration) Init() GTReplayConfiguration {
	rv := objc.SendIfResponds[GTReplayConfiguration](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTReplayConfiguration) Autorelease() GTReplayConfiguration {
	rv := objc.SendIfResponds[GTReplayConfiguration](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTReplayConfiguration creates a new GTReplayConfiguration instance.
func NewGTReplayConfiguration() GTReplayConfiguration {
	class := getGTReplayConfigurationClass()
	rv := objc.SendIfResponds[GTReplayConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTReplayConfigurationWithCoder(coder objectivec.IObject) GTReplayConfiguration {
	instance := getGTReplayConfigurationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTReplayConfiguration{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTReplayConfigurationFromID(rv)
}

func (g GTReplayConfiguration) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTReplayConfiguration) InitWithCoder(coder foundation.INSCoder) GTReplayConfiguration {
	rv := objc.SendIfResponds[GTReplayConfiguration](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTReplayConfigurationClass GTReplayConfigurationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTReplayConfigurationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTReplayConfiguration) DisableHeapTextureCompression() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("disableHeapTextureCompression"))
	return rv
}
func (g GTReplayConfiguration) SetDisableHeapTextureCompression(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisableHeapTextureCompression:"), value)
}
func (g GTReplayConfiguration) DisableOptimizeRestores() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("disableOptimizeRestores"))
	return rv
}
func (g GTReplayConfiguration) SetDisableOptimizeRestores(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisableOptimizeRestores:"), value)
}
func (g GTReplayConfiguration) EnableCapture() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableCapture"))
	return rv
}
func (g GTReplayConfiguration) SetEnableCapture(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableCapture:"), value)
}
func (g GTReplayConfiguration) EnableDisplayOnDevice() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableDisplayOnDevice"))
	return rv
}
func (g GTReplayConfiguration) SetEnableDisplayOnDevice(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableDisplayOnDevice:"), value)
}
func (g GTReplayConfiguration) EnableHUD() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableHUD"))
	return rv
}
func (g GTReplayConfiguration) SetEnableHUD(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableHUD:"), value)
}
func (g GTReplayConfiguration) EnableLiveICBs() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableLiveICBs"))
	return rv
}
func (g GTReplayConfiguration) SetEnableLiveICBs(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableLiveICBs:"), value)
}
func (g GTReplayConfiguration) EnableReplayFromOtherPlatforms() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableReplayFromOtherPlatforms"))
	return rv
}
func (g GTReplayConfiguration) SetEnableReplayFromOtherPlatforms(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableReplayFromOtherPlatforms:"), value)
}
func (g GTReplayConfiguration) EnableStopOnError() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableStopOnError"))
	return rv
}
func (g GTReplayConfiguration) SetEnableStopOnError(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableStopOnError:"), value)
}
func (g GTReplayConfiguration) EnableValidation() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("enableValidation"))
	return rv
}
func (g GTReplayConfiguration) SetEnableValidation(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnableValidation:"), value)
}
func (g GTReplayConfiguration) ForceLoadActionClear() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("forceLoadActionClear"))
	return rv
}
func (g GTReplayConfiguration) SetForceLoadActionClear(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setForceLoadActionClear:"), value)
}
func (g GTReplayConfiguration) ForceLoadUnusedResources() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("forceLoadUnusedResources"))
	return rv
}
func (g GTReplayConfiguration) SetForceLoadUnusedResources(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setForceLoadUnusedResources:"), value)
}
func (g GTReplayConfiguration) ForceResourcesResident() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("forceResourcesResident"))
	return rv
}
func (g GTReplayConfiguration) SetForceResourcesResident(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setForceResourcesResident:"), value)
}
func (g GTReplayConfiguration) ForceWaitUntilCompleted() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("forceWaitUntilCompleted"))
	return rv
}
func (g GTReplayConfiguration) SetForceWaitUntilCompleted(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setForceWaitUntilCompleted:"), value)
}
