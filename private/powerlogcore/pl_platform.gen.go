// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLPlatform] class.
var (
	_PLPlatformClass     PLPlatformClass
	_PLPlatformClassOnce sync.Once
)

func getPLPlatformClass() PLPlatformClass {
	_PLPlatformClassOnce.Do(func() {
		_PLPlatformClass = PLPlatformClass{class: objc.GetClass("PLPlatform")}
	})
	return _PLPlatformClass
}

// GetPLPlatformClass returns the class object for PLPlatform.
func GetPLPlatformClass() PLPlatformClass {
	return getPLPlatformClass()
}

type PLPlatformClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLPlatformClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLPlatformClass) Alloc() PLPlatform {
	rv := objc.SendIfResponds[PLPlatform](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLPlatform struct {
	objectivec.Object
}

// PLPlatformFromID constructs a [PLPlatform] from an objc.ID.
func PLPlatformFromID(id objc.ID) PLPlatform {
	return PLPlatform{objectivec.Object{ID: id}}
}

// Ensure PLPlatform implements IPLPlatform.
var _ IPLPlatform = PLPlatform{}

// An interface definition for the [PLPlatform] class.
type IPLPlatform interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLPlatform) Init() PLPlatform {
	rv := objc.SendIfResponds[PLPlatform](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLPlatform) Autorelease() PLPlatform {
	rv := objc.SendIfResponds[PLPlatform](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLPlatform creates a new PLPlatform instance.
func NewPLPlatform() PLPlatform {
	class := getPLPlatformClass()
	rv := objc.SendIfResponds[PLPlatform](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLPlatformClass PLPlatformClass) CarrierBuild() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("carrierBuild"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasANE() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasANE"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasAOD() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasAOD"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasAOP() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasAOP"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasAOP2() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasAOP2"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasAOT() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasAOT"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasBaseband() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasBaseband"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasCapability(capability int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasCapability:"), capability)
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasDCP() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasDCP"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasGenerativeModelSystems() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasGenerativeModelSystems"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasLPEM() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasLPEM"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasNFC() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasNFC"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasOLED() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasOLED"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasOrb() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasOrb"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasProximitySensor() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasProximitySensor"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) HasSleepMedia() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("hasSleepMedia"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) InternalBuild() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("internalBuild"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) Is64Bit() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("is64Bit"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsARMMac() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isARMMac"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsAppleTV() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isAppleTV"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsAppleVision() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isAppleVision"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsArchARM() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isArchARM"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsAudioClass(class int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isAudioClass:"), class)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandClass(class int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandClass:"), class)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandDSDS() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandDSDS"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandDale() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandDale"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandIBIS() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandIBIS"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandIce() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandIce"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandMav() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandMav"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandMavLeg() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandMavLeg"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandMavToAllowSysdiagnoseTrigger() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandMavToAllowSysdiagnoseTrigger"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsBasebandProto() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isBasebandProto"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsCameraClass(class int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isCameraClass:"), class)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsDeviceClass(class int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isDeviceClass:"), class)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsDeviceClassName(name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isDeviceClassName:"), name)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsDisplayClass(class int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isDisplayClass:"), class)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsGPSClass(gPSClass int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isGPSClass:"), gPSClass)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsHomePod() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isHomePod"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsMac() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isMac"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsSoCClass(cClass int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isSoCClass:"), cClass)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsTVOS() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isTVOS"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsTorchClass(class int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isTorchClass:"), class)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsUsingAnOlderWifiChip() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isUsingAnOlderWifiChip"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsWatch() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isWatch"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsWiFiClass(class int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isWiFiClass:"), class)
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsiOS() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isiOS"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsiPad() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isiPad"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsiPhone() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isiPhone"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) IsiPod() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("isiPod"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLAudioClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLAudioClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLAudioClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLAudioClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLBasebandClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLBasebandClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLBasebandClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLBasebandClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLCameraClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLCameraClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLCameraClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLCameraClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLDeviceClass() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLDeviceClass"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLDeviceClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLDeviceClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLDeviceClassName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLPlatformClass.class), objc.Sel("kPLDeviceClassName"))
	return objectivec.Object{ID: rv}
}
func (_PLPlatformClass PLPlatformClass) KPLDeviceMap() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLPlatformClass.class), objc.Sel("kPLDeviceMap"))
	return objectivec.Object{ID: rv}
}
func (_PLPlatformClass PLPlatformClass) KPLDisplayClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLDisplayClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLDisplayClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLDisplayClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLGPSClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLGPSClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLGPSClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLGPSClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLPlatformAttributes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLPlatformClass.class), objc.Sel("kPLPlatformAttributes"))
	return objectivec.Object{ID: rv}
}
func (_PLPlatformClass PLPlatformClass) KPLSoCClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLSoCClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLSoCClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLSoCClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLTorchClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLTorchClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLTorchClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLTorchClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLWiFiClassIsOneOf(of int32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLWiFiClassIsOneOf:"), of)
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLWiFiClassOfDevice() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLPlatformClass.class), objc.Sel("kPLWiFiClassOfDevice"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) KPLXIsOneOfFirstArgRestOfArgs(of int32, arg int32, args string) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("kPLXIsOneOf:firstArg:restOfArgs:"), of, arg, unsafe.Pointer(unsafe.StringData(args+"\x00")))
	return rv
}
func (_PLPlatformClass PLPlatformClass) NonUIBuild() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("nonUIBuild"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) SeedBuild() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLPlatformClass.class), objc.Sel("seedBuild"))
	return rv
}
func (_PLPlatformClass PLPlatformClass) WrapDeviceArgumentsInArray(array int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLPlatformClass.class), objc.Sel("wrapDeviceArgumentsInArray:"), array)
	return objectivec.Object{ID: rv}
}
