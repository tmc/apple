// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYGTDeviceInfo] class.
var (
	_DYGTDeviceInfoClass     DYGTDeviceInfoClass
	_DYGTDeviceInfoClassOnce sync.Once
)

func getDYGTDeviceInfoClass() DYGTDeviceInfoClass {
	_DYGTDeviceInfoClassOnce.Do(func() {
		_DYGTDeviceInfoClass = DYGTDeviceInfoClass{class: objc.GetClass("DYGTDeviceInfo")}
	})
	return _DYGTDeviceInfoClass
}

// GetDYGTDeviceInfoClass returns the class object for DYGTDeviceInfo.
func GetDYGTDeviceInfoClass() DYGTDeviceInfoClass {
	return getDYGTDeviceInfoClass()
}

type DYGTDeviceInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYGTDeviceInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYGTDeviceInfoClass) Alloc() DYGTDeviceInfo {
	rv := objc.SendIfResponds[DYGTDeviceInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYGTDeviceInfo.Build]
//   - [DYGTDeviceInfo.SetBuild]
//   - [DYGTDeviceInfo.EncodeWithCoder]
//   - [DYGTDeviceInfo.GputoolsVersionInfo]
//   - [DYGTDeviceInfo.SetGputoolsVersionInfo]
//   - [DYGTDeviceInfo.MetalVersion]
//   - [DYGTDeviceInfo.SetMetalVersion]
//   - [DYGTDeviceInfo.Name]
//   - [DYGTDeviceInfo.SetName]
//   - [DYGTDeviceInfo.NativePointerSize]
//   - [DYGTDeviceInfo.SetNativePointerSize]
//   - [DYGTDeviceInfo.PermanentIdentifier]
//   - [DYGTDeviceInfo.SetPermanentIdentifier]
//   - [DYGTDeviceInfo.Platform]
//   - [DYGTDeviceInfo.SetPlatform]
//   - [DYGTDeviceInfo.ProductType]
//   - [DYGTDeviceInfo.SetProductType]
//   - [DYGTDeviceInfo.Profiles]
//   - [DYGTDeviceInfo.SetProfiles]
//   - [DYGTDeviceInfo.RuntimeIdentifier]
//   - [DYGTDeviceInfo.SetRuntimeIdentifier]
//   - [DYGTDeviceInfo.InitWithCoder]
//   - [DYGTDeviceInfo.Version]
//   - [DYGTDeviceInfo.SetVersion]
type DYGTDeviceInfo struct {
	objectivec.Object
}

// DYGTDeviceInfoFromID constructs a [DYGTDeviceInfo] from an objc.ID.
func DYGTDeviceInfoFromID(id objc.ID) DYGTDeviceInfo {
	return DYGTDeviceInfo{objectivec.Object{ID: id}}
}

// Ensure DYGTDeviceInfo implements IDYGTDeviceInfo.
var _ IDYGTDeviceInfo = DYGTDeviceInfo{}

// An interface definition for the [DYGTDeviceInfo] class.
//
// # Methods
//
//   - [IDYGTDeviceInfo.Build]
//   - [IDYGTDeviceInfo.SetBuild]
//   - [IDYGTDeviceInfo.EncodeWithCoder]
//   - [IDYGTDeviceInfo.GputoolsVersionInfo]
//   - [IDYGTDeviceInfo.SetGputoolsVersionInfo]
//   - [IDYGTDeviceInfo.MetalVersion]
//   - [IDYGTDeviceInfo.SetMetalVersion]
//   - [IDYGTDeviceInfo.Name]
//   - [IDYGTDeviceInfo.SetName]
//   - [IDYGTDeviceInfo.NativePointerSize]
//   - [IDYGTDeviceInfo.SetNativePointerSize]
//   - [IDYGTDeviceInfo.PermanentIdentifier]
//   - [IDYGTDeviceInfo.SetPermanentIdentifier]
//   - [IDYGTDeviceInfo.Platform]
//   - [IDYGTDeviceInfo.SetPlatform]
//   - [IDYGTDeviceInfo.ProductType]
//   - [IDYGTDeviceInfo.SetProductType]
//   - [IDYGTDeviceInfo.Profiles]
//   - [IDYGTDeviceInfo.SetProfiles]
//   - [IDYGTDeviceInfo.RuntimeIdentifier]
//   - [IDYGTDeviceInfo.SetRuntimeIdentifier]
//   - [IDYGTDeviceInfo.InitWithCoder]
//   - [IDYGTDeviceInfo.Version]
//   - [IDYGTDeviceInfo.SetVersion]
type IDYGTDeviceInfo interface {
	objectivec.IObject

	// Topic: Methods

	Build() string
	SetBuild(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	GputoolsVersionInfo() IDYGTGPUToolsVersionInfo
	SetGputoolsVersionInfo(value IDYGTGPUToolsVersionInfo)
	MetalVersion() string
	SetMetalVersion(value string)
	Name() string
	SetName(value string)
	NativePointerSize() uint32
	SetNativePointerSize(value uint32)
	PermanentIdentifier() string
	SetPermanentIdentifier(value string)
	Platform() int32
	SetPlatform(value int32)
	ProductType() string
	SetProductType(value string)
	Profiles() foundation.INSArray
	SetProfiles(value foundation.INSArray)
	RuntimeIdentifier() uint64
	SetRuntimeIdentifier(value uint64)
	InitWithCoder(coder foundation.INSCoder) DYGTDeviceInfo
	Version() string
	SetVersion(value string)
}

// Init initializes the instance.
func (d DYGTDeviceInfo) Init() DYGTDeviceInfo {
	rv := objc.SendIfResponds[DYGTDeviceInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYGTDeviceInfo) Autorelease() DYGTDeviceInfo {
	rv := objc.SendIfResponds[DYGTDeviceInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYGTDeviceInfo creates a new DYGTDeviceInfo instance.
func NewDYGTDeviceInfo() DYGTDeviceInfo {
	class := getDYGTDeviceInfoClass()
	rv := objc.SendIfResponds[DYGTDeviceInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYGTDeviceInfoWithCoder(coder objectivec.IObject) DYGTDeviceInfo {
	instance := getDYGTDeviceInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYGTDeviceInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYGTDeviceInfoFromID(rv)
}

func (d DYGTDeviceInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYGTDeviceInfo) InitWithCoder(coder foundation.INSCoder) DYGTDeviceInfo {
	rv := objc.SendIfResponds[DYGTDeviceInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYGTDeviceInfoClass DYGTDeviceInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYGTDeviceInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYGTDeviceInfo) Build() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("build"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTDeviceInfo) SetBuild(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBuild:"), objc.String(value))
}
func (d DYGTDeviceInfo) GputoolsVersionInfo() IDYGTGPUToolsVersionInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("gputoolsVersionInfo"))
	return DYGTGPUToolsVersionInfoFromID(objc.ID(rv))
}
func (d DYGTDeviceInfo) SetGputoolsVersionInfo(value IDYGTGPUToolsVersionInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGputoolsVersionInfo:"), value)
}
func (d DYGTDeviceInfo) MetalVersion() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("metalVersion"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTDeviceInfo) SetMetalVersion(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setMetalVersion:"), objc.String(value))
}
func (d DYGTDeviceInfo) Name() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTDeviceInfo) SetName(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setName:"), objc.String(value))
}
func (d DYGTDeviceInfo) NativePointerSize() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("nativePointerSize"))
	return rv
}
func (d DYGTDeviceInfo) SetNativePointerSize(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setNativePointerSize:"), value)
}
func (d DYGTDeviceInfo) PermanentIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("permanentIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTDeviceInfo) SetPermanentIdentifier(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPermanentIdentifier:"), objc.String(value))
}
func (d DYGTDeviceInfo) Platform() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("platform"))
	return rv
}
func (d DYGTDeviceInfo) SetPlatform(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPlatform:"), value)
}
func (d DYGTDeviceInfo) ProductType() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("productType"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTDeviceInfo) SetProductType(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProductType:"), objc.String(value))
}
func (d DYGTDeviceInfo) Profiles() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("profiles"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYGTDeviceInfo) SetProfiles(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProfiles:"), value)
}
func (d DYGTDeviceInfo) RuntimeIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("runtimeIdentifier"))
	return rv
}
func (d DYGTDeviceInfo) SetRuntimeIdentifier(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRuntimeIdentifier:"), value)
}
func (d DYGTDeviceInfo) Version() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("version"))
	return foundation.NSStringFromID(rv).String()
}
func (d DYGTDeviceInfo) SetVersion(value string) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVersion:"), objc.String(value))
}
