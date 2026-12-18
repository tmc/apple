// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDeviceProperties] class.
var (
	_GTDevicePropertiesClass     GTDevicePropertiesClass
	_GTDevicePropertiesClassOnce sync.Once
)

func getGTDevicePropertiesClass() GTDevicePropertiesClass {
	_GTDevicePropertiesClassOnce.Do(func() {
		_GTDevicePropertiesClass = GTDevicePropertiesClass{class: objc.GetClass("GTDeviceProperties")}
	})
	return _GTDevicePropertiesClass
}

// GetGTDevicePropertiesClass returns the class object for GTDeviceProperties.
func GetGTDevicePropertiesClass() GTDevicePropertiesClass {
	return getGTDevicePropertiesClass()
}

type GTDevicePropertiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDevicePropertiesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDevicePropertiesClass) Alloc() GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDeviceProperties.AppleInternal]
//   - [GTDeviceProperties.SetAppleInternal]
//   - [GTDeviceProperties.BuildVersion]
//   - [GTDeviceProperties.SetBuildVersion]
//   - [GTDeviceProperties.CpuArchitecture]
//   - [GTDeviceProperties.SetCpuArchitecture]
//   - [GTDeviceProperties.DeviceClass]
//   - [GTDeviceProperties.SetDeviceClass]
//   - [GTDeviceProperties.DeviceSupportsLockdown]
//   - [GTDeviceProperties.SetDeviceSupportsLockdown]
//   - [GTDeviceProperties.EffectiveProductionStatusAp]
//   - [GTDeviceProperties.SetEffectiveProductionStatusAp]
//   - [GTDeviceProperties.EncodeWithCoder]
//   - [GTDeviceProperties.HardwareModel]
//   - [GTDeviceProperties.SetHardwareModel]
//   - [GTDeviceProperties.IsUIBuild]
//   - [GTDeviceProperties.SetIsUIBuild]
//   - [GTDeviceProperties.LocationID]
//   - [GTDeviceProperties.SetLocationID]
//   - [GTDeviceProperties.MarketingName]
//   - [GTDeviceProperties.SetMarketingName]
//   - [GTDeviceProperties.MobileDeviceMinimumVersion]
//   - [GTDeviceProperties.SetMobileDeviceMinimumVersion]
//   - [GTDeviceProperties.OsInstallEnvironment]
//   - [GTDeviceProperties.SetOsInstallEnvironment]
//   - [GTDeviceProperties.OsVersion]
//   - [GTDeviceProperties.SetOsVersion]
//   - [GTDeviceProperties.ProductName]
//   - [GTDeviceProperties.SetProductName]
//   - [GTDeviceProperties.ProductType]
//   - [GTDeviceProperties.SetProductType]
//   - [GTDeviceProperties.Reality]
//   - [GTDeviceProperties.SetReality]
//   - [GTDeviceProperties.ReleaseType]
//   - [GTDeviceProperties.SetReleaseType]
//   - [GTDeviceProperties.RemoteXPCVersionFlags]
//   - [GTDeviceProperties.SetRemoteXPCVersionFlags]
//   - [GTDeviceProperties.StoreDemoMode]
//   - [GTDeviceProperties.SetStoreDemoMode]
//   - [GTDeviceProperties.UniqueDeviceID]
//   - [GTDeviceProperties.SetUniqueDeviceID]
//   - [GTDeviceProperties.InitForEmbeddedSystem]
//   - [GTDeviceProperties.InitWithCoder]
//   - [GTDeviceProperties.InitWithXPCObject]
type GTDeviceProperties struct {
	objectivec.Object
}

// GTDevicePropertiesFromID constructs a [GTDeviceProperties] from an objc.ID.
func GTDevicePropertiesFromID(id objc.ID) GTDeviceProperties {
	return GTDeviceProperties{objectivec.Object{ID: id}}
}

// Ensure GTDeviceProperties implements IGTDeviceProperties.
var _ IGTDeviceProperties = GTDeviceProperties{}

// An interface definition for the [GTDeviceProperties] class.
//
// # Methods
//
//   - [IGTDeviceProperties.AppleInternal]
//   - [IGTDeviceProperties.SetAppleInternal]
//   - [IGTDeviceProperties.BuildVersion]
//   - [IGTDeviceProperties.SetBuildVersion]
//   - [IGTDeviceProperties.CpuArchitecture]
//   - [IGTDeviceProperties.SetCpuArchitecture]
//   - [IGTDeviceProperties.DeviceClass]
//   - [IGTDeviceProperties.SetDeviceClass]
//   - [IGTDeviceProperties.DeviceSupportsLockdown]
//   - [IGTDeviceProperties.SetDeviceSupportsLockdown]
//   - [IGTDeviceProperties.EffectiveProductionStatusAp]
//   - [IGTDeviceProperties.SetEffectiveProductionStatusAp]
//   - [IGTDeviceProperties.EncodeWithCoder]
//   - [IGTDeviceProperties.HardwareModel]
//   - [IGTDeviceProperties.SetHardwareModel]
//   - [IGTDeviceProperties.IsUIBuild]
//   - [IGTDeviceProperties.SetIsUIBuild]
//   - [IGTDeviceProperties.LocationID]
//   - [IGTDeviceProperties.SetLocationID]
//   - [IGTDeviceProperties.MarketingName]
//   - [IGTDeviceProperties.SetMarketingName]
//   - [IGTDeviceProperties.MobileDeviceMinimumVersion]
//   - [IGTDeviceProperties.SetMobileDeviceMinimumVersion]
//   - [IGTDeviceProperties.OsInstallEnvironment]
//   - [IGTDeviceProperties.SetOsInstallEnvironment]
//   - [IGTDeviceProperties.OsVersion]
//   - [IGTDeviceProperties.SetOsVersion]
//   - [IGTDeviceProperties.ProductName]
//   - [IGTDeviceProperties.SetProductName]
//   - [IGTDeviceProperties.ProductType]
//   - [IGTDeviceProperties.SetProductType]
//   - [IGTDeviceProperties.Reality]
//   - [IGTDeviceProperties.SetReality]
//   - [IGTDeviceProperties.ReleaseType]
//   - [IGTDeviceProperties.SetReleaseType]
//   - [IGTDeviceProperties.RemoteXPCVersionFlags]
//   - [IGTDeviceProperties.SetRemoteXPCVersionFlags]
//   - [IGTDeviceProperties.StoreDemoMode]
//   - [IGTDeviceProperties.SetStoreDemoMode]
//   - [IGTDeviceProperties.UniqueDeviceID]
//   - [IGTDeviceProperties.SetUniqueDeviceID]
//   - [IGTDeviceProperties.InitForEmbeddedSystem]
//   - [IGTDeviceProperties.InitWithCoder]
//   - [IGTDeviceProperties.InitWithXPCObject]
type IGTDeviceProperties interface {
	objectivec.IObject

	// Topic: Methods

	AppleInternal() bool
	SetAppleInternal(value bool)
	BuildVersion() string
	SetBuildVersion(value string)
	CpuArchitecture() string
	SetCpuArchitecture(value string)
	DeviceClass() string
	SetDeviceClass(value string)
	DeviceSupportsLockdown() bool
	SetDeviceSupportsLockdown(value bool)
	EffectiveProductionStatusAp() bool
	SetEffectiveProductionStatusAp(value bool)
	EncodeWithCoder(coder foundation.INSCoder)
	HardwareModel() string
	SetHardwareModel(value string)
	IsUIBuild() bool
	SetIsUIBuild(value bool)
	LocationID() uint64
	SetLocationID(value uint64)
	MarketingName() string
	SetMarketingName(value string)
	MobileDeviceMinimumVersion() string
	SetMobileDeviceMinimumVersion(value string)
	OsInstallEnvironment() bool
	SetOsInstallEnvironment(value bool)
	OsVersion() string
	SetOsVersion(value string)
	ProductName() string
	SetProductName(value string)
	ProductType() string
	SetProductType(value string)
	Reality() string
	SetReality(value string)
	ReleaseType() string
	SetReleaseType(value string)
	RemoteXPCVersionFlags() uint64
	SetRemoteXPCVersionFlags(value uint64)
	StoreDemoMode() bool
	SetStoreDemoMode(value bool)
	UniqueDeviceID() string
	SetUniqueDeviceID(value string)
	InitForEmbeddedSystem() GTDeviceProperties
	InitWithCoder(coder foundation.INSCoder) GTDeviceProperties
	InitWithXPCObject(xPCObject objectivec.IObject) GTDeviceProperties
}

// Init initializes the instance.
func (g GTDeviceProperties) Init() GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDeviceProperties) Autorelease() GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDeviceProperties creates a new GTDeviceProperties instance.
func NewGTDeviceProperties() GTDeviceProperties {
	class := getGTDevicePropertiesClass()
	rv := objc.SendIfResponds[GTDeviceProperties](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDevicePropertiesForEmbeddedSystem() GTDeviceProperties {
	instance := getGTDevicePropertiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForEmbeddedSystem")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDeviceProperties{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForEmbeddedSystem"))
	return GTDevicePropertiesFromID(rv)
}

func NewGTDevicePropertiesWithCoder(coder objectivec.IObject) GTDeviceProperties {
	instance := getGTDevicePropertiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDeviceProperties{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDevicePropertiesFromID(rv)
}

func NewGTDevicePropertiesWithXPCObject(xPCObject objectivec.IObject) GTDeviceProperties {
	instance := getGTDevicePropertiesClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithXPCObject:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDeviceProperties{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithXPCObject:"), xPCObject)
	return GTDevicePropertiesFromID(rv)
}

func (g GTDeviceProperties) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDeviceProperties) InitForEmbeddedSystem() GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("initForEmbeddedSystem"))
	return rv
}
func (g GTDeviceProperties) InitWithCoder(coder foundation.INSCoder) GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTDeviceProperties) InitWithXPCObject(xPCObject objectivec.IObject) GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("initWithXPCObject:"), xPCObject)
	return rv
}

func (_GTDevicePropertiesClass GTDevicePropertiesClass) HardwareUUID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDevicePropertiesClass.class), objc.Sel("hardwareUUID"))
	return objectivec.Object{ID: rv}
}
func (_GTDevicePropertiesClass GTDevicePropertiesClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDevicePropertiesClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDeviceProperties) AppleInternal() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("appleInternal"))
	return rv
}
func (g GTDeviceProperties) SetAppleInternal(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAppleInternal:"), value)
}
func (g GTDeviceProperties) BuildVersion() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("buildVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetBuildVersion(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBuildVersion:"), objc.String(value))
}
func (g GTDeviceProperties) CpuArchitecture() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cpuArchitecture"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetCpuArchitecture(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCpuArchitecture:"), objc.String(value))
}
func (g GTDeviceProperties) DeviceClass() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deviceClass"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetDeviceClass(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceClass:"), objc.String(value))
}
func (g GTDeviceProperties) DeviceSupportsLockdown() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("deviceSupportsLockdown"))
	return rv
}
func (g GTDeviceProperties) SetDeviceSupportsLockdown(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDeviceSupportsLockdown:"), value)
}
func (g GTDeviceProperties) EffectiveProductionStatusAp() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("effectiveProductionStatusAp"))
	return rv
}
func (g GTDeviceProperties) SetEffectiveProductionStatusAp(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEffectiveProductionStatusAp:"), value)
}
func (g GTDeviceProperties) HardwareModel() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("hardwareModel"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetHardwareModel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHardwareModel:"), objc.String(value))
}
func (g GTDeviceProperties) IsUIBuild() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isUIBuild"))
	return rv
}
func (g GTDeviceProperties) SetIsUIBuild(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIsUIBuild:"), value)
}
func (g GTDeviceProperties) LocationID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("locationID"))
	return rv
}
func (g GTDeviceProperties) SetLocationID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLocationID:"), value)
}
func (g GTDeviceProperties) MarketingName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("marketingName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetMarketingName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMarketingName:"), objc.String(value))
}
func (g GTDeviceProperties) MobileDeviceMinimumVersion() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mobileDeviceMinimumVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetMobileDeviceMinimumVersion(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMobileDeviceMinimumVersion:"), objc.String(value))
}
func (g GTDeviceProperties) OsInstallEnvironment() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("osInstallEnvironment"))
	return rv
}
func (g GTDeviceProperties) SetOsInstallEnvironment(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOsInstallEnvironment:"), value)
}
func (g GTDeviceProperties) OsVersion() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("osVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetOsVersion(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOsVersion:"), objc.String(value))
}
func (g GTDeviceProperties) ProductName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("productName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetProductName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProductName:"), objc.String(value))
}
func (g GTDeviceProperties) ProductType() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("productType"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetProductType(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProductType:"), objc.String(value))
}
func (g GTDeviceProperties) Reality() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("reality"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetReality(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReality:"), objc.String(value))
}
func (g GTDeviceProperties) ReleaseType() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("releaseType"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetReleaseType(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReleaseType:"), objc.String(value))
}
func (g GTDeviceProperties) RemoteXPCVersionFlags() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("remoteXPCVersionFlags"))
	return rv
}
func (g GTDeviceProperties) SetRemoteXPCVersionFlags(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRemoteXPCVersionFlags:"), value)
}
func (g GTDeviceProperties) StoreDemoMode() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("storeDemoMode"))
	return rv
}
func (g GTDeviceProperties) SetStoreDemoMode(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStoreDemoMode:"), value)
}
func (g GTDeviceProperties) UniqueDeviceID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("uniqueDeviceID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetUniqueDeviceID(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUniqueDeviceID:"), objc.String(value))
}
