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
//   - [GTDeviceProperties.EncodeWithCoder]
//   - [GTDeviceProperties.InitWithXPCObject]
//   - [GTDeviceProperties.InitWithCoder]
//   - [GTDeviceProperties.InitForEmbeddedSystem]
//   - [GTDeviceProperties.UniqueDeviceID]
//   - [GTDeviceProperties.SetUniqueDeviceID]
//   - [GTDeviceProperties.LocationID]
//   - [GTDeviceProperties.SetLocationID]
//   - [GTDeviceProperties.RemoteXPCVersionFlags]
//   - [GTDeviceProperties.SetRemoteXPCVersionFlags]
//   - [GTDeviceProperties.BuildVersion]
//   - [GTDeviceProperties.SetBuildVersion]
//   - [GTDeviceProperties.HardwareModel]
//   - [GTDeviceProperties.SetHardwareModel]
//   - [GTDeviceProperties.OsVersion]
//   - [GTDeviceProperties.SetOsVersion]
//   - [GTDeviceProperties.ProductType]
//   - [GTDeviceProperties.SetProductType]
//   - [GTDeviceProperties.CpuArchitecture]
//   - [GTDeviceProperties.SetCpuArchitecture]
//   - [GTDeviceProperties.DeviceClass]
//   - [GTDeviceProperties.SetDeviceClass]
//   - [GTDeviceProperties.MobileDeviceMinimumVersion]
//   - [GTDeviceProperties.SetMobileDeviceMinimumVersion]
//   - [GTDeviceProperties.ProductName]
//   - [GTDeviceProperties.SetProductName]
//   - [GTDeviceProperties.ReleaseType]
//   - [GTDeviceProperties.SetReleaseType]
//   - [GTDeviceProperties.Reality]
//   - [GTDeviceProperties.SetReality]
//   - [GTDeviceProperties.AppleInternal]
//   - [GTDeviceProperties.SetAppleInternal]
//   - [GTDeviceProperties.DeviceSupportsLockdown]
//   - [GTDeviceProperties.SetDeviceSupportsLockdown]
//   - [GTDeviceProperties.EffectiveProductionStatusAp]
//   - [GTDeviceProperties.SetEffectiveProductionStatusAp]
//   - [GTDeviceProperties.IsUIBuild]
//   - [GTDeviceProperties.SetIsUIBuild]
//   - [GTDeviceProperties.OsInstallEnvironment]
//   - [GTDeviceProperties.SetOsInstallEnvironment]
//   - [GTDeviceProperties.StoreDemoMode]
//   - [GTDeviceProperties.SetStoreDemoMode]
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
//   - [IGTDeviceProperties.EncodeWithCoder]
//   - [IGTDeviceProperties.InitWithXPCObject]
//   - [IGTDeviceProperties.InitWithCoder]
//   - [IGTDeviceProperties.InitForEmbeddedSystem]
//   - [IGTDeviceProperties.UniqueDeviceID]
//   - [IGTDeviceProperties.SetUniqueDeviceID]
//   - [IGTDeviceProperties.LocationID]
//   - [IGTDeviceProperties.SetLocationID]
//   - [IGTDeviceProperties.RemoteXPCVersionFlags]
//   - [IGTDeviceProperties.SetRemoteXPCVersionFlags]
//   - [IGTDeviceProperties.BuildVersion]
//   - [IGTDeviceProperties.SetBuildVersion]
//   - [IGTDeviceProperties.HardwareModel]
//   - [IGTDeviceProperties.SetHardwareModel]
//   - [IGTDeviceProperties.OsVersion]
//   - [IGTDeviceProperties.SetOsVersion]
//   - [IGTDeviceProperties.ProductType]
//   - [IGTDeviceProperties.SetProductType]
//   - [IGTDeviceProperties.CpuArchitecture]
//   - [IGTDeviceProperties.SetCpuArchitecture]
//   - [IGTDeviceProperties.DeviceClass]
//   - [IGTDeviceProperties.SetDeviceClass]
//   - [IGTDeviceProperties.MobileDeviceMinimumVersion]
//   - [IGTDeviceProperties.SetMobileDeviceMinimumVersion]
//   - [IGTDeviceProperties.ProductName]
//   - [IGTDeviceProperties.SetProductName]
//   - [IGTDeviceProperties.ReleaseType]
//   - [IGTDeviceProperties.SetReleaseType]
//   - [IGTDeviceProperties.Reality]
//   - [IGTDeviceProperties.SetReality]
//   - [IGTDeviceProperties.AppleInternal]
//   - [IGTDeviceProperties.SetAppleInternal]
//   - [IGTDeviceProperties.DeviceSupportsLockdown]
//   - [IGTDeviceProperties.SetDeviceSupportsLockdown]
//   - [IGTDeviceProperties.EffectiveProductionStatusAp]
//   - [IGTDeviceProperties.SetEffectiveProductionStatusAp]
//   - [IGTDeviceProperties.IsUIBuild]
//   - [IGTDeviceProperties.SetIsUIBuild]
//   - [IGTDeviceProperties.OsInstallEnvironment]
//   - [IGTDeviceProperties.SetOsInstallEnvironment]
//   - [IGTDeviceProperties.StoreDemoMode]
//   - [IGTDeviceProperties.SetStoreDemoMode]
type IGTDeviceProperties interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithXPCObject(xpcobject objectivec.IObject) GTDeviceProperties
	InitWithCoder(coder foundation.INSCoder) GTDeviceProperties
	InitForEmbeddedSystem() GTDeviceProperties
	UniqueDeviceID() string
	SetUniqueDeviceID(value string)
	LocationID() uint64
	SetLocationID(value uint64)
	RemoteXPCVersionFlags() uint64
	SetRemoteXPCVersionFlags(value uint64)
	BuildVersion() string
	SetBuildVersion(value string)
	HardwareModel() string
	SetHardwareModel(value string)
	OsVersion() string
	SetOsVersion(value string)
	ProductType() string
	SetProductType(value string)
	CpuArchitecture() string
	SetCpuArchitecture(value string)
	DeviceClass() string
	SetDeviceClass(value string)
	MobileDeviceMinimumVersion() string
	SetMobileDeviceMinimumVersion(value string)
	ProductName() string
	SetProductName(value string)
	ReleaseType() string
	SetReleaseType(value string)
	Reality() string
	SetReality(value string)
	AppleInternal() bool
	SetAppleInternal(value bool)
	DeviceSupportsLockdown() bool
	SetDeviceSupportsLockdown(value bool)
	EffectiveProductionStatusAp() bool
	SetEffectiveProductionStatusAp(value bool)
	IsUIBuild() bool
	SetIsUIBuild(value bool)
	OsInstallEnvironment() bool
	SetOsInstallEnvironment(value bool)
	StoreDemoMode() bool
	SetStoreDemoMode(value bool)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForEmbeddedSystem"))
	return GTDevicePropertiesFromID(rv)
}

func NewGTDevicePropertiesWithCoder(coder objectivec.IObject) GTDeviceProperties {
	instance := getGTDevicePropertiesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDevicePropertiesFromID(rv)
}

func NewGTDevicePropertiesWithXPCObject(xpcobject objectivec.IObject) GTDeviceProperties {
	instance := getGTDevicePropertiesClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithXPCObject:"), xpcobject)
	return GTDevicePropertiesFromID(rv)
}

func (g GTDeviceProperties) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDeviceProperties) InitWithXPCObject(xpcobject objectivec.IObject) GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("initWithXPCObject:"), xpcobject)
	return rv
}
func (g GTDeviceProperties) InitWithCoder(coder foundation.INSCoder) GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTDeviceProperties) InitForEmbeddedSystem() GTDeviceProperties {
	rv := objc.SendIfResponds[GTDeviceProperties](g.ID, objc.Sel("initForEmbeddedSystem"))
	return rv
}

func (_GTDevicePropertiesClass GTDevicePropertiesClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDevicePropertiesClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTDevicePropertiesClass GTDevicePropertiesClass) HardwareUUID() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDevicePropertiesClass.class), objc.Sel("hardwareUUID"))
	return objectivec.Object{ID: rv}
}

func (g GTDeviceProperties) LocationID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("locationID"))
	return rv
}
func (g GTDeviceProperties) SetLocationID(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setLocationID:"), value)
}
func (g GTDeviceProperties) RemoteXPCVersionFlags() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("remoteXPCVersionFlags"))
	return rv
}
func (g GTDeviceProperties) SetRemoteXPCVersionFlags(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRemoteXPCVersionFlags:"), value)
}
func (g GTDeviceProperties) BuildVersion() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("buildVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetBuildVersion(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBuildVersion:"), objc.String(value))
}
func (g GTDeviceProperties) HardwareModel() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("hardwareModel"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetHardwareModel(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setHardwareModel:"), objc.String(value))
}
func (g GTDeviceProperties) OsVersion() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("osVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetOsVersion(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOsVersion:"), objc.String(value))
}
func (g GTDeviceProperties) ProductType() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("productType"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetProductType(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProductType:"), objc.String(value))
}
func (g GTDeviceProperties) UniqueDeviceID() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("uniqueDeviceID"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetUniqueDeviceID(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUniqueDeviceID:"), objc.String(value))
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
func (g GTDeviceProperties) MobileDeviceMinimumVersion() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("mobileDeviceMinimumVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetMobileDeviceMinimumVersion(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMobileDeviceMinimumVersion:"), objc.String(value))
}
func (g GTDeviceProperties) ProductName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("productName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetProductName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProductName:"), objc.String(value))
}
func (g GTDeviceProperties) ReleaseType() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("releaseType"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetReleaseType(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReleaseType:"), objc.String(value))
}
func (g GTDeviceProperties) Reality() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("reality"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDeviceProperties) SetReality(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReality:"), objc.String(value))
}
func (g GTDeviceProperties) AppleInternal() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("appleInternal"))
	return rv
}
func (g GTDeviceProperties) SetAppleInternal(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAppleInternal:"), value)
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
func (g GTDeviceProperties) IsUIBuild() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isUIBuild"))
	return rv
}
func (g GTDeviceProperties) SetIsUIBuild(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIsUIBuild:"), value)
}
func (g GTDeviceProperties) OsInstallEnvironment() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("osInstallEnvironment"))
	return rv
}
func (g GTDeviceProperties) SetOsInstallEnvironment(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOsInstallEnvironment:"), value)
}
func (g GTDeviceProperties) StoreDemoMode() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("storeDemoMode"))
	return rv
}
func (g GTDeviceProperties) SetStoreDemoMode(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setStoreDemoMode:"), value)
}
