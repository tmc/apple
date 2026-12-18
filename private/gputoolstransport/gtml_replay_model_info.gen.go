// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayModelInfo] class.
var (
	_GTMLReplayModelInfoClass     GTMLReplayModelInfoClass
	_GTMLReplayModelInfoClassOnce sync.Once
)

func getGTMLReplayModelInfoClass() GTMLReplayModelInfoClass {
	_GTMLReplayModelInfoClassOnce.Do(func() {
		_GTMLReplayModelInfoClass = GTMLReplayModelInfoClass{class: objc.GetClass("GTMLReplayModelInfo")}
	})
	return _GTMLReplayModelInfoClass
}

// GetGTMLReplayModelInfoClass returns the class object for GTMLReplayModelInfo.
func GetGTMLReplayModelInfoClass() GTMLReplayModelInfoClass {
	return getGTMLReplayModelInfoClass()
}

type GTMLReplayModelInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayModelInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayModelInfoClass) Alloc() GTMLReplayModelInfo {
	rv := objc.SendIfResponds[GTMLReplayModelInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayModelInfo.EncodeWithCoder]
//   - [GTMLReplayModelInfo.EntryPoint]
//   - [GTMLReplayModelInfo.SetEntryPoint]
//   - [GTMLReplayModelInfo.Functions]
//   - [GTMLReplayModelInfo.SetFunctions]
//   - [GTMLReplayModelInfo.InitWithCoder]
type GTMLReplayModelInfo struct {
	objectivec.Object
}

// GTMLReplayModelInfoFromID constructs a [GTMLReplayModelInfo] from an objc.ID.
func GTMLReplayModelInfoFromID(id objc.ID) GTMLReplayModelInfo {
	return GTMLReplayModelInfo{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayModelInfo implements IGTMLReplayModelInfo.
var _ IGTMLReplayModelInfo = GTMLReplayModelInfo{}

// An interface definition for the [GTMLReplayModelInfo] class.
//
// # Methods
//
//   - [IGTMLReplayModelInfo.EncodeWithCoder]
//   - [IGTMLReplayModelInfo.EntryPoint]
//   - [IGTMLReplayModelInfo.SetEntryPoint]
//   - [IGTMLReplayModelInfo.Functions]
//   - [IGTMLReplayModelInfo.SetFunctions]
//   - [IGTMLReplayModelInfo.InitWithCoder]
type IGTMLReplayModelInfo interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	EntryPoint() string
	SetEntryPoint(value string)
	Functions() foundation.INSArray
	SetFunctions(value foundation.INSArray)
	InitWithCoder(coder foundation.INSCoder) GTMLReplayModelInfo
}

// Init initializes the instance.
func (g GTMLReplayModelInfo) Init() GTMLReplayModelInfo {
	rv := objc.SendIfResponds[GTMLReplayModelInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayModelInfo) Autorelease() GTMLReplayModelInfo {
	rv := objc.SendIfResponds[GTMLReplayModelInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayModelInfo creates a new GTMLReplayModelInfo instance.
func NewGTMLReplayModelInfo() GTMLReplayModelInfo {
	class := getGTMLReplayModelInfoClass()
	rv := objc.SendIfResponds[GTMLReplayModelInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTMLReplayModelInfoWithCoder(coder objectivec.IObject) GTMLReplayModelInfo {
	instance := getGTMLReplayModelInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTMLReplayModelInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTMLReplayModelInfoFromID(rv)
}

func (g GTMLReplayModelInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTMLReplayModelInfo) InitWithCoder(coder foundation.INSCoder) GTMLReplayModelInfo {
	rv := objc.SendIfResponds[GTMLReplayModelInfo](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTMLReplayModelInfoClass GTMLReplayModelInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTMLReplayModelInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTMLReplayModelInfoClass GTMLReplayModelInfoClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTMLReplayModelInfoClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}

func (g GTMLReplayModelInfo) EntryPoint() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("entryPoint"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTMLReplayModelInfo) SetEntryPoint(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEntryPoint:"), objc.String(value))
}
func (g GTMLReplayModelInfo) Functions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("functions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTMLReplayModelInfo) SetFunctions(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFunctions:"), value)
}
