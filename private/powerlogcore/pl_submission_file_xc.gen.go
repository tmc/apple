// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFileXC] class.
var (
	_PLSubmissionFileXCClass     PLSubmissionFileXCClass
	_PLSubmissionFileXCClassOnce sync.Once
)

func getPLSubmissionFileXCClass() PLSubmissionFileXCClass {
	_PLSubmissionFileXCClassOnce.Do(func() {
		_PLSubmissionFileXCClass = PLSubmissionFileXCClass{class: objc.GetClass("PLSubmissionFileXC")}
	})
	return _PLSubmissionFileXCClass
}

// GetPLSubmissionFileXCClass returns the class object for PLSubmissionFileXC.
func GetPLSubmissionFileXCClass() PLSubmissionFileXCClass {
	return getPLSubmissionFileXCClass()
}

type PLSubmissionFileXCClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFileXCClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFileXCClass) Alloc() PLSubmissionFileXC {
	rv := objc.SendIfResponds[PLSubmissionFileXC](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFileXC.CopyAndPrepareLog]
//   - [PLSubmissionFileXC.CopyDatabaseToPath]
//   - [PLSubmissionFileXC.GetXCSQLFile]
//   - [PLSubmissionFileXC.ObfuscateTimestampsForTableConnectionWithOffset]
//   - [PLSubmissionFileXC.RandomizedBaseOffset]
//   - [PLSubmissionFileXC.UserActionCountForConnection]
//   - [PLSubmissionFileXC.XcodeVersionFromUserActions]
type PLSubmissionFileXC struct {
	PLSubmissionFile
}

// PLSubmissionFileXCFromID constructs a [PLSubmissionFileXC] from an objc.ID.
func PLSubmissionFileXCFromID(id objc.ID) PLSubmissionFileXC {
	return PLSubmissionFileXC{PLSubmissionFile: PLSubmissionFileFromID(id)}
}

// Ensure PLSubmissionFileXC implements IPLSubmissionFileXC.
var _ IPLSubmissionFileXC = PLSubmissionFileXC{}

// An interface definition for the [PLSubmissionFileXC] class.
//
// # Methods
//
//   - [IPLSubmissionFileXC.CopyAndPrepareLog]
//   - [IPLSubmissionFileXC.CopyDatabaseToPath]
//   - [IPLSubmissionFileXC.GetXCSQLFile]
//   - [IPLSubmissionFileXC.ObfuscateTimestampsForTableConnectionWithOffset]
//   - [IPLSubmissionFileXC.RandomizedBaseOffset]
//   - [IPLSubmissionFileXC.UserActionCountForConnection]
//   - [IPLSubmissionFileXC.XcodeVersionFromUserActions]
type IPLSubmissionFileXC interface {
	IPLSubmissionFile

	// Topic: Methods

	CopyAndPrepareLog() bool
	CopyDatabaseToPath(path objectivec.IObject) bool
	GetXCSQLFile() objectivec.IObject
	ObfuscateTimestampsForTableConnectionWithOffset(table objectivec.IObject, connection objectivec.IObject, offset float64)
	RandomizedBaseOffset() float64
	UserActionCountForConnection(connection objectivec.IObject) int32
	XcodeVersionFromUserActions() float64
}

// Init initializes the instance.
func (p PLSubmissionFileXC) Init() PLSubmissionFileXC {
	rv := objc.SendIfResponds[PLSubmissionFileXC](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFileXC) Autorelease() PLSubmissionFileXC {
	rv := objc.SendIfResponds[PLSubmissionFileXC](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFileXC creates a new PLSubmissionFileXC instance.
func NewPLSubmissionFileXC() PLSubmissionFileXC {
	class := getPLSubmissionFileXCClass()
	rv := objc.SendIfResponds[PLSubmissionFileXC](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFileXCWithConfig(config objectivec.IObject) PLSubmissionFileXC {
	instance := getPLSubmissionFileXCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionFileXC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFileXCFromID(rv)
}

func (p PLSubmissionFileXC) CopyAndPrepareLog() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyAndPrepareLog"))
	return rv
}
func (p PLSubmissionFileXC) CopyDatabaseToPath(path objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyDatabaseToPath:"), path)
	return rv
}
func (p PLSubmissionFileXC) GetXCSQLFile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getXCSQLFile"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFileXC) ObfuscateTimestampsForTableConnectionWithOffset(table objectivec.IObject, connection objectivec.IObject, offset float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("obfuscateTimestampsForTable:connection:withOffset:"), table, connection, offset)
}
func (p PLSubmissionFileXC) RandomizedBaseOffset() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("randomizedBaseOffset"))
	return rv
}
func (p PLSubmissionFileXC) UserActionCountForConnection(connection objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](p.ID, objc.Sel("userActionCountForConnection:"), connection)
	return rv
}
func (p PLSubmissionFileXC) XcodeVersionFromUserActions() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("xcodeVersionFromUserActions"))
	return rv
}
