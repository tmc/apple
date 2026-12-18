// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFileBDC] class.
var (
	_PLSubmissionFileBDCClass     PLSubmissionFileBDCClass
	_PLSubmissionFileBDCClassOnce sync.Once
)

func getPLSubmissionFileBDCClass() PLSubmissionFileBDCClass {
	_PLSubmissionFileBDCClassOnce.Do(func() {
		_PLSubmissionFileBDCClass = PLSubmissionFileBDCClass{class: objc.GetClass("PLSubmissionFileBDC")}
	})
	return _PLSubmissionFileBDCClass
}

// GetPLSubmissionFileBDCClass returns the class object for PLSubmissionFileBDC.
func GetPLSubmissionFileBDCClass() PLSubmissionFileBDCClass {
	return getPLSubmissionFileBDCClass()
}

type PLSubmissionFileBDCClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFileBDCClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFileBDCClass) Alloc() PLSubmissionFileBDC {
	rv := objc.SendIfResponds[PLSubmissionFileBDC](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFileBDC.CopyAndPrepareLog]
//   - [PLSubmissionFileBDC.GetBDCPlistFile]
//   - [PLSubmissionFileBDC.GetEPSQLFile]
//   - [PLSubmissionFileBDC.GetListOfRequiredBDCFiles]
type PLSubmissionFileBDC struct {
	PLSubmissionFile
}

// PLSubmissionFileBDCFromID constructs a [PLSubmissionFileBDC] from an objc.ID.
func PLSubmissionFileBDCFromID(id objc.ID) PLSubmissionFileBDC {
	return PLSubmissionFileBDC{PLSubmissionFile: PLSubmissionFileFromID(id)}
}

// Ensure PLSubmissionFileBDC implements IPLSubmissionFileBDC.
var _ IPLSubmissionFileBDC = PLSubmissionFileBDC{}

// An interface definition for the [PLSubmissionFileBDC] class.
//
// # Methods
//
//   - [IPLSubmissionFileBDC.CopyAndPrepareLog]
//   - [IPLSubmissionFileBDC.GetBDCPlistFile]
//   - [IPLSubmissionFileBDC.GetEPSQLFile]
//   - [IPLSubmissionFileBDC.GetListOfRequiredBDCFiles]
type IPLSubmissionFileBDC interface {
	IPLSubmissionFile

	// Topic: Methods

	CopyAndPrepareLog() bool
	GetBDCPlistFile() objectivec.IObject
	GetEPSQLFile() objectivec.IObject
	GetListOfRequiredBDCFiles() objectivec.IObject
}

// Init initializes the instance.
func (p PLSubmissionFileBDC) Init() PLSubmissionFileBDC {
	rv := objc.SendIfResponds[PLSubmissionFileBDC](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFileBDC) Autorelease() PLSubmissionFileBDC {
	rv := objc.SendIfResponds[PLSubmissionFileBDC](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFileBDC creates a new PLSubmissionFileBDC instance.
func NewPLSubmissionFileBDC() PLSubmissionFileBDC {
	class := getPLSubmissionFileBDCClass()
	rv := objc.SendIfResponds[PLSubmissionFileBDC](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFileBDCWithConfig(config objectivec.IObject) PLSubmissionFileBDC {
	instance := getPLSubmissionFileBDCClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionFileBDC{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFileBDCFromID(rv)
}

func (p PLSubmissionFileBDC) CopyAndPrepareLog() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyAndPrepareLog"))
	return rv
}
func (p PLSubmissionFileBDC) GetBDCPlistFile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getBDCPlistFile"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFileBDC) GetEPSQLFile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getEPSQLFile"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFileBDC) GetListOfRequiredBDCFiles() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getListOfRequiredBDCFiles"))
	return objectivec.Object{ID: rv}
}
