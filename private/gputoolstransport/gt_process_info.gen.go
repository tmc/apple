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
//   - [GTProcessInfo.EncodeWithCoder]
//   - [GTProcessInfo.InitWithCoder]
//   - [GTProcessInfo.ProcessName]
//   - [GTProcessInfo.SetProcessName]
//   - [GTProcessInfo.Arguments]
//   - [GTProcessInfo.SetArguments]
//   - [GTProcessInfo.Environment]
//   - [GTProcessInfo.SetEnvironment]
//   - [GTProcessInfo.ProcessIdentifier]
//   - [GTProcessInfo.SetProcessIdentifier]
//   - [GTProcessInfo.Ppid]
//   - [GTProcessInfo.SetPpid]
//   - [GTProcessInfo.BundleIdentifier]
//   - [GTProcessInfo.SetBundleIdentifier]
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
//   - [IGTProcessInfo.EncodeWithCoder]
//   - [IGTProcessInfo.InitWithCoder]
//   - [IGTProcessInfo.ProcessName]
//   - [IGTProcessInfo.SetProcessName]
//   - [IGTProcessInfo.Arguments]
//   - [IGTProcessInfo.SetArguments]
//   - [IGTProcessInfo.Environment]
//   - [IGTProcessInfo.SetEnvironment]
//   - [IGTProcessInfo.ProcessIdentifier]
//   - [IGTProcessInfo.SetProcessIdentifier]
//   - [IGTProcessInfo.Ppid]
//   - [IGTProcessInfo.SetPpid]
//   - [IGTProcessInfo.BundleIdentifier]
//   - [IGTProcessInfo.SetBundleIdentifier]
type IGTProcessInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTProcessInfo
	ProcessName() string
	SetProcessName(value string)
	Arguments() foundation.INSArray
	SetArguments(value foundation.INSArray)
	Environment() foundation.INSDictionary
	SetEnvironment(value foundation.INSDictionary)
	ProcessIdentifier() int
	SetProcessIdentifier(value int)
	Ppid() int
	SetPpid(value int)
	BundleIdentifier() string
	SetBundleIdentifier(value string)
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTProcessInfoFromID(rv)
}

func (g GTProcessInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTProcessInfo) InitWithCoder(coder foundation.INSCoder) GTProcessInfo {
	rv := objc.SendIfResponds[GTProcessInfo](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTProcessInfoClass GTProcessInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTProcessInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTProcessInfo) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTProcessInfo) SetProcessName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProcessName:"), objc.String(value))
}
func (g GTProcessInfo) Arguments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("arguments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTProcessInfo) SetArguments(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setArguments:"), value)
}
func (g GTProcessInfo) Environment() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("environment"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (g GTProcessInfo) SetEnvironment(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEnvironment:"), value)
}
func (g GTProcessInfo) ProcessIdentifier() int {
	rv := objc.SendIfResponds[int](g.ID, objc.Sel("processIdentifier"))
	return rv
}
func (g GTProcessInfo) SetProcessIdentifier(value int) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProcessIdentifier:"), value)
}
func (g GTProcessInfo) Ppid() int {
	rv := objc.SendIfResponds[int](g.ID, objc.Sel("ppid"))
	return rv
}
func (g GTProcessInfo) SetPpid(value int) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPpid:"), value)
}
func (g GTProcessInfo) BundleIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("bundleIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTProcessInfo) SetBundleIdentifier(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBundleIdentifier:"), objc.String(value))
}
