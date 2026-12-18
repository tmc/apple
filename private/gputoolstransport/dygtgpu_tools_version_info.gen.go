// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYGTGPUToolsVersionInfo] class.
var (
	_DYGTGPUToolsVersionInfoClass     DYGTGPUToolsVersionInfoClass
	_DYGTGPUToolsVersionInfoClassOnce sync.Once
)

func getDYGTGPUToolsVersionInfoClass() DYGTGPUToolsVersionInfoClass {
	_DYGTGPUToolsVersionInfoClassOnce.Do(func() {
		_DYGTGPUToolsVersionInfoClass = DYGTGPUToolsVersionInfoClass{class: objc.GetClass("DYGTGPUToolsVersionInfo")}
	})
	return _DYGTGPUToolsVersionInfoClass
}

// GetDYGTGPUToolsVersionInfoClass returns the class object for DYGTGPUToolsVersionInfo.
func GetDYGTGPUToolsVersionInfoClass() DYGTGPUToolsVersionInfoClass {
	return getDYGTGPUToolsVersionInfoClass()
}

type DYGTGPUToolsVersionInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYGTGPUToolsVersionInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYGTGPUToolsVersionInfoClass) Alloc() DYGTGPUToolsVersionInfo {
	rv := objc.SendIfResponds[DYGTGPUToolsVersionInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYGTGPUToolsVersionInfo.EncodeWithCoder]
//   - [DYGTGPUToolsVersionInfo.InfoPlist]
//   - [DYGTGPUToolsVersionInfo.SetInfoPlist]
//   - [DYGTGPUToolsVersionInfo.InterposeVersionGL]
//   - [DYGTGPUToolsVersionInfo.SetInterposeVersionGL]
//   - [DYGTGPUToolsVersionInfo.InterposeVersionMetal]
//   - [DYGTGPUToolsVersionInfo.SetInterposeVersionMetal]
//   - [DYGTGPUToolsVersionInfo.VersionPlist]
//   - [DYGTGPUToolsVersionInfo.SetVersionPlist]
//   - [DYGTGPUToolsVersionInfo.InitWithCoder]
type DYGTGPUToolsVersionInfo struct {
	objectivec.Object
}

// DYGTGPUToolsVersionInfoFromID constructs a [DYGTGPUToolsVersionInfo] from an objc.ID.
func DYGTGPUToolsVersionInfoFromID(id objc.ID) DYGTGPUToolsVersionInfo {
	return DYGTGPUToolsVersionInfo{objectivec.Object{ID: id}}
}

// Ensure DYGTGPUToolsVersionInfo implements IDYGTGPUToolsVersionInfo.
var _ IDYGTGPUToolsVersionInfo = DYGTGPUToolsVersionInfo{}

// An interface definition for the [DYGTGPUToolsVersionInfo] class.
//
// # Methods
//
//   - [IDYGTGPUToolsVersionInfo.EncodeWithCoder]
//   - [IDYGTGPUToolsVersionInfo.InfoPlist]
//   - [IDYGTGPUToolsVersionInfo.SetInfoPlist]
//   - [IDYGTGPUToolsVersionInfo.InterposeVersionGL]
//   - [IDYGTGPUToolsVersionInfo.SetInterposeVersionGL]
//   - [IDYGTGPUToolsVersionInfo.InterposeVersionMetal]
//   - [IDYGTGPUToolsVersionInfo.SetInterposeVersionMetal]
//   - [IDYGTGPUToolsVersionInfo.VersionPlist]
//   - [IDYGTGPUToolsVersionInfo.SetVersionPlist]
//   - [IDYGTGPUToolsVersionInfo.InitWithCoder]
type IDYGTGPUToolsVersionInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InfoPlist() foundation.INSDictionary
	SetInfoPlist(value foundation.INSDictionary)
	InterposeVersionGL() uint32
	SetInterposeVersionGL(value uint32)
	InterposeVersionMetal() uint32
	SetInterposeVersionMetal(value uint32)
	VersionPlist() foundation.INSDictionary
	SetVersionPlist(value foundation.INSDictionary)
	InitWithCoder(coder foundation.INSCoder) DYGTGPUToolsVersionInfo
}

// Init initializes the instance.
func (d DYGTGPUToolsVersionInfo) Init() DYGTGPUToolsVersionInfo {
	rv := objc.SendIfResponds[DYGTGPUToolsVersionInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYGTGPUToolsVersionInfo) Autorelease() DYGTGPUToolsVersionInfo {
	rv := objc.SendIfResponds[DYGTGPUToolsVersionInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYGTGPUToolsVersionInfo creates a new DYGTGPUToolsVersionInfo instance.
func NewDYGTGPUToolsVersionInfo() DYGTGPUToolsVersionInfo {
	class := getDYGTGPUToolsVersionInfoClass()
	rv := objc.SendIfResponds[DYGTGPUToolsVersionInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYGTGPUToolsVersionInfoWithCoder(coder objectivec.IObject) DYGTGPUToolsVersionInfo {
	instance := getDYGTGPUToolsVersionInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYGTGPUToolsVersionInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYGTGPUToolsVersionInfoFromID(rv)
}

func (d DYGTGPUToolsVersionInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYGTGPUToolsVersionInfo) InitWithCoder(coder foundation.INSCoder) DYGTGPUToolsVersionInfo {
	rv := objc.SendIfResponds[DYGTGPUToolsVersionInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYGTGPUToolsVersionInfoClass DYGTGPUToolsVersionInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYGTGPUToolsVersionInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYGTGPUToolsVersionInfo) InfoPlist() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("infoPlist"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYGTGPUToolsVersionInfo) SetInfoPlist(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInfoPlist:"), value)
}
func (d DYGTGPUToolsVersionInfo) InterposeVersionGL() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("interposeVersionGL"))
	return rv
}
func (d DYGTGPUToolsVersionInfo) SetInterposeVersionGL(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInterposeVersionGL:"), value)
}
func (d DYGTGPUToolsVersionInfo) InterposeVersionMetal() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("interposeVersionMetal"))
	return rv
}
func (d DYGTGPUToolsVersionInfo) SetInterposeVersionMetal(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInterposeVersionMetal:"), value)
}
func (d DYGTGPUToolsVersionInfo) VersionPlist() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("versionPlist"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYGTGPUToolsVersionInfo) SetVersionPlist(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVersionPlist:"), value)
}
