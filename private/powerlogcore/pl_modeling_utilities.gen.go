// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLModelingUtilities] class.
var (
	_PLModelingUtilitiesClass     PLModelingUtilitiesClass
	_PLModelingUtilitiesClassOnce sync.Once
)

func getPLModelingUtilitiesClass() PLModelingUtilitiesClass {
	_PLModelingUtilitiesClassOnce.Do(func() {
		_PLModelingUtilitiesClass = PLModelingUtilitiesClass{class: objc.GetClass("PLModelingUtilities")}
	})
	return _PLModelingUtilitiesClass
}

// GetPLModelingUtilitiesClass returns the class object for PLModelingUtilities.
func GetPLModelingUtilitiesClass() PLModelingUtilitiesClass {
	return getPLModelingUtilitiesClass()
}

type PLModelingUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLModelingUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLModelingUtilitiesClass) Alloc() PLModelingUtilities {
	rv := objc.SendIfResponds[PLModelingUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLModelingUtilities struct {
	objectivec.Object
}

// PLModelingUtilitiesFromID constructs a [PLModelingUtilities] from an objc.ID.
func PLModelingUtilitiesFromID(id objc.ID) PLModelingUtilities {
	return PLModelingUtilities{objectivec.Object{ID: id}}
}

// Ensure PLModelingUtilities implements IPLModelingUtilities.
var _ IPLModelingUtilities = PLModelingUtilities{}

// An interface definition for the [PLModelingUtilities] class.
type IPLModelingUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLModelingUtilities) Init() PLModelingUtilities {
	rv := objc.SendIfResponds[PLModelingUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLModelingUtilities) Autorelease() PLModelingUtilities {
	rv := objc.SendIfResponds[PLModelingUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLModelingUtilities creates a new PLModelingUtilities instance.
func NewPLModelingUtilities() PLModelingUtilities {
	class := getPLModelingUtilitiesClass()
	rv := objc.SendIfResponds[PLModelingUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) CarrierBuild() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("carrierBuild"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) CriticalBatteryLevel() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("criticalBatteryLevel"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) DefaultBatteryEnergyCapacity() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("defaultBatteryEnergyCapacity"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) DuetDiscretionaryBudget() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("duetDiscretionaryBudget"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) FallbackDefaultBatteryEnergyCapacity() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("fallbackDefaultBatteryEnergyCapacity"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) InternalBuild() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("internalBuild"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsARMMac() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isARMMac"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsAppleTV() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isAppleTV"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsAppleVision() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isAppleVision"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsHeySiriAlwaysOn() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isHeySiriAlwaysOn"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsHomePod() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isHomePod"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsLowPowerModeSupported() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isLowPowerModeSupported"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsMac() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isMac"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsNarrowScreen() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isNarrowScreen"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsPercentageSupported() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isPercentageSupported"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsTVOS() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isTVOS"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsWatch() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isWatch"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsiPad() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isiPad"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsiPhone() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isiPhone"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) IsiPod() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("isiPod"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) NetworkingEnergyWithBytesWithDuration(bytes int32, duration float64) float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("networkingEnergyWithBytes:withDuration:"), bytes, duration)
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) ShouldShowBatteryGraphs() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("shouldShowBatteryGraphs"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) SupportsPhysicalSim() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("supportsPhysicalSim"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) SupportsSlowCharging() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("supportsSlowCharging"))
	return rv
}
func (_PLModelingUtilitiesClass PLModelingUtilitiesClass) ValueForMobileGestaltCapability(capability objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLModelingUtilitiesClass.class), objc.Sel("valueForMobileGestaltCapability:"), capability)
	return objectivec.Object{ID: rv}
}
