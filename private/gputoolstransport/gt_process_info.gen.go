// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTProcessInfo] class.
var (
	_GTProcessInfoClass     GTProcessInfoClass
	_GTProcessInfoClassOnce sync.Once
)

func getGTProcessInfoClass() GTProcessInfoClass {
	_GTProcessInfoClassOnce.Do(func() {
		_GTProcessInfoClass = GTProcessInfoClass{class: objc.GetClass("GTProcessInfo")}
	})
	return _GTProcessInfoClass
}

// GetGTProcessInfoClass returns the class object for GTProcessInfo.
func GetGTProcessInfoClass() GTProcessInfoClass {
	return getGTProcessInfoClass()
}

type GTProcessInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTProcessInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTProcessInfoClass) Alloc() GTProcessInfo {
	rv := objc.SendIfResponds[GTProcessInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTProcessInfo.Arguments]
//   - [GTProcessInfo.SetArguments]
//   - [GTProcessInfo.BundleIdentifier]
//   - [GTProcessInfo.SetBundleIdentifier]
//   - [GTProcessInfo.EncodeWithCoder]
//   - [GTProcessInfo.Environment]
//   - [GTProcessInfo.SetEnvironment]
//   - [GTProcessInfo.Ppid]
//   - [GTProcessInfo.SetPpid]
//   - [GTProcessInfo.ProcessIdentifier]
//   - [GTProcessInfo.SetProcessIdentifier]
//   - [GTProcessInfo.ProcessName]
//   - [GTProcessInfo.SetProcessName]
//   - [GTProcessInfo.InitWithCoder]
type GTProcessInfo struct {
	objectivec.Object
}

// GTProcessInfoFromID constructs a [GTProcessInfo] from an objc.ID.
func GTProcessInfoFromID(id objc.ID) GTProcessInfo {
	return GTProcessInfo{objectivec.Object{ID: id}}
}

// Ensure GTProcessInfo implements IGTProcessInfo.
var _ IGTProcessInfo = GTProcessInfo{}

// An interface definition for the [GTProcessInfo] class.
//
// # Methods
//
//   - [IGTProcessInfo.Arguments]
//   - [IGTProcessInfo.SetArguments]
//   - [IGTProcessInfo.BundleIdentifier]
//   - [IGTProcessInfo.SetBundleIdentifier]
//   - [IGTProcessInfo.EncodeWithCoder]
//   - [IGTProcessInfo.Environment]
//   - [IGTProcessInfo.SetEnvironment]
//   - [IGTProcessInfo.Ppid]
//   - [IGTProcessInfo.SetPpid]
//   - [IGTProcessInfo.ProcessIdentifier]
//   - [IGTProcessInfo.SetProcessIdentifier]
//   - [IGTProcessInfo.ProcessName]
//   - [IGTProcessInfo.SetProcessName]
//   - [IGTProcessInfo.InitWithCoder]
type IGTProcessInfo interface {
	objectivec.IObject

	// Topic: Methods

	Arguments() foundation.INSArray
	SetArguments(value foundation.INSArray)
	BundleIdentifier() string
	SetBundleIdentifier(value string)
	EncodeWithCoder(coder foundation.INSCoder)
	Environment() foundation.INSDictionary
	SetEnvironment(value foundation.INSDictionary)
	Ppid() int32
	SetPpid(value int32)
	ProcessIdentifier() int32
	SetProcessIdentifier(value int32)
	ProcessName() string
	SetProcessName(value string)
	InitWithCoder(coder foundation.INSCoder) GTProcessInfo
}

// Init initializes the instance.
func (g GTProcessInfo) Init() GTProcessInfo {
	rv := objc.SendIfResponds[GTProcessInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTProcessInfo) Autorelease() GTProcessInfo {
	rv := objc.SendIfResponds[GTProcessInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTProcessInfo creates a new GTProcessInfo instance.
func NewGTProcessInfo() GTProcessInfo {
	class := getGTProcessInfoClass()
	rv := objc.SendIfResponds[GTProcessInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTProcessInfoWithCoder(coder objectivec.IObject) GTProcessInfo {
	instance := getGTProcessInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTProcessInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTProcessInfoFromID(rv)
}

func (g GTProcessInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTProcessInfo) InitWithCoder(coder foundation.INSCoder) GTProcessInfo {
	rv := objc.SendIfResponds[GTProcessInfo](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTProcessInfoClass GTProcessInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTProcessInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTProcessInfo) Arguments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("arguments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTProcessInfo) SetArguments(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setArguments:"), value)
}
func (g GTProcessInfo) BundleIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bundleIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTProcessInfo) SetBundleIdentifier(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBundleIdentifier:"), objc.String(value))
}
func (g GTProcessInfo) Environment() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("environment"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTProcessInfo) SetEnvironment(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnvironment:"), value)
}
func (g GTProcessInfo) Ppid() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("ppid"))
	return rv
}
func (g GTProcessInfo) SetPpid(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPpid:"), value)
}
func (g GTProcessInfo) ProcessIdentifier() int32 {
	rv := objc.SendIfResponds[int32](g.ID, objc.Sel("processIdentifier"))
	return rv
}
func (g GTProcessInfo) SetProcessIdentifier(value int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProcessIdentifier:"), value)
}
func (g GTProcessInfo) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTProcessInfo) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProcessName:"), objc.String(value))
}
