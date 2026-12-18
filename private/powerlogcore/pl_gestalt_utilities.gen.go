// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLGestaltUtilities] class.
var (
	_PLGestaltUtilitiesClass     PLGestaltUtilitiesClass
	_PLGestaltUtilitiesClassOnce sync.Once
)

func getPLGestaltUtilitiesClass() PLGestaltUtilitiesClass {
	_PLGestaltUtilitiesClassOnce.Do(func() {
		_PLGestaltUtilitiesClass = PLGestaltUtilitiesClass{class: objc.GetClass("PLGestaltUtilities")}
	})
	return _PLGestaltUtilitiesClass
}

// GetPLGestaltUtilitiesClass returns the class object for PLGestaltUtilities.
func GetPLGestaltUtilitiesClass() PLGestaltUtilitiesClass {
	return getPLGestaltUtilitiesClass()
}

type PLGestaltUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLGestaltUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLGestaltUtilitiesClass) Alloc() PLGestaltUtilities {
	rv := objc.SendIfResponds[PLGestaltUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLGestaltUtilities struct {
	objectivec.Object
}

// PLGestaltUtilitiesFromID constructs a [PLGestaltUtilities] from an objc.ID.
func PLGestaltUtilitiesFromID(id objc.ID) PLGestaltUtilities {
	return PLGestaltUtilities{objectivec.Object{ID: id}}
}

// Ensure PLGestaltUtilities implements IPLGestaltUtilities.
var _ IPLGestaltUtilities = PLGestaltUtilities{}

// An interface definition for the [PLGestaltUtilities] class.
type IPLGestaltUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLGestaltUtilities) Init() PLGestaltUtilities {
	rv := objc.SendIfResponds[PLGestaltUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLGestaltUtilities) Autorelease() PLGestaltUtilities {
	rv := objc.SendIfResponds[PLGestaltUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLGestaltUtilities creates a new PLGestaltUtilities instance.
func NewPLGestaltUtilities() PLGestaltUtilities {
	class := getPLGestaltUtilitiesClass()
	rv := objc.SendIfResponds[PLGestaltUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetBasebandChipset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getBasebandChipset"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetBasebandFirmwareVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getBasebandFirmwareVersion"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetBuildVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getBuildVersion"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetDeviceClass() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getDeviceClass"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetHardwareModel() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getHardwareModel"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetHardwarePlatform() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getHardwarePlatform"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetInverseDeviceID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getInverseDeviceID"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetNumberOfDCPEXT() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getNumberOfDCPEXT"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetProductType() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getProductType"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetProductTypeCode() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getProductTypeCode"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetUserAssignedDeviceName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getUserAssignedDeviceName"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) GetWifiChipset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("getWifiChipset"))
	return objectivec.Object{ID: rv}
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) Has5G() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("has5G"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasAAPC() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasAAPC"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasANE() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasANE"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasAOP() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasAOP"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasAOP2() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasAOP2"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasAOT() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasAOT"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasAlwaysListening() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasAlwaysListening"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasBaseband() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasBaseband"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasBattery() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasBattery"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasBatteryModuleAuth() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasBatteryModuleAuth"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasDCP() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasDCP"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasDynamicChargingLimit() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasDynamicChargingLimit"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasFixedChargingLimit() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasFixedChargingLimit"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasGasGauge() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasGasGauge"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasInductiveCharging() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasInductiveCharging"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasLPEM() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasLPEM"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasLPM() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasLPM"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasLPW() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasLPW"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasMesa() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasMesa"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasMessageOnDevice() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasMessageOnDevice"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasNFC() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasNFC"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasOrb() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasOrb"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasPearl() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasPearl"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasPencil() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasPencil"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasPerseus() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasPerseus"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasPlatinum() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasPlatinum"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasRearALS() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasRearALS"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasSleepMedia() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasSleepMedia"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasWirelessCharger() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasWirelessCharger"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) HasWristTemperature() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("hasWristTemperature"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) Is64Bit() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("is64Bit"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsAppleTV() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isAppleTV"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsAppleVision() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isAppleVision"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsComputeModule() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isComputeModule"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsDevBoard() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isDevBoard"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsHomePod() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isHomePod"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsMac() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isMac"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsVirtualDevice() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isVirtualDevice"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsWatch() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isWatch"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsiPad() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isiPad"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsiPhone() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isiPhone"))
	return rv
}
func (_PLGestaltUtilitiesClass PLGestaltUtilitiesClass) IsiPod() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLGestaltUtilitiesClass.class), objc.Sel("isiPod"))
	return rv
}
