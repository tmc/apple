// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFileCE] class.
var (
	_PLSubmissionFileCEClass     PLSubmissionFileCEClass
	_PLSubmissionFileCEClassOnce sync.Once
)

func getPLSubmissionFileCEClass() PLSubmissionFileCEClass {
	_PLSubmissionFileCEClassOnce.Do(func() {
		_PLSubmissionFileCEClass = PLSubmissionFileCEClass{class: objc.GetClass("PLSubmissionFileCE")}
	})
	return _PLSubmissionFileCEClass
}

// GetPLSubmissionFileCEClass returns the class object for PLSubmissionFileCE.
func GetPLSubmissionFileCEClass() PLSubmissionFileCEClass {
	return getPLSubmissionFileCEClass()
}

type PLSubmissionFileCEClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFileCEClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFileCEClass) Alloc() PLSubmissionFileCE {
	rv := objc.SendIfResponds[PLSubmissionFileCE](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFileCE.CopyAndPrepareLog]
//   - [PLSubmissionFileCE.GetCESQLFile]
//   - [PLSubmissionFileCE.PerformCopyTablesToDB]
//   - [PLSubmissionFileCE.TablesToMigrateForCE]
type PLSubmissionFileCE struct {
	PLSubmissionFile
}

// PLSubmissionFileCEFromID constructs a [PLSubmissionFileCE] from an objc.ID.
func PLSubmissionFileCEFromID(id objc.ID) PLSubmissionFileCE {
	return PLSubmissionFileCE{PLSubmissionFile: PLSubmissionFileFromID(id)}
}

// Ensure PLSubmissionFileCE implements IPLSubmissionFileCE.
var _ IPLSubmissionFileCE = PLSubmissionFileCE{}

// An interface definition for the [PLSubmissionFileCE] class.
//
// # Methods
//
//   - [IPLSubmissionFileCE.CopyAndPrepareLog]
//   - [IPLSubmissionFileCE.GetCESQLFile]
//   - [IPLSubmissionFileCE.PerformCopyTablesToDB]
//   - [IPLSubmissionFileCE.TablesToMigrateForCE]
type IPLSubmissionFileCE interface {
	IPLSubmissionFile

	// Topic: Methods

	CopyAndPrepareLog() bool
	GetCESQLFile() objectivec.IObject
	PerformCopyTablesToDB(db objectivec.IObject) bool
	TablesToMigrateForCE() objectivec.IObject
}

// Init initializes the instance.
func (p PLSubmissionFileCE) Init() PLSubmissionFileCE {
	rv := objc.SendIfResponds[PLSubmissionFileCE](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFileCE) Autorelease() PLSubmissionFileCE {
	rv := objc.SendIfResponds[PLSubmissionFileCE](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFileCE creates a new PLSubmissionFileCE instance.
func NewPLSubmissionFileCE() PLSubmissionFileCE {
	class := getPLSubmissionFileCEClass()
	rv := objc.SendIfResponds[PLSubmissionFileCE](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFileCEWithConfig(config objectivec.IObject) PLSubmissionFileCE {
	instance := getPLSubmissionFileCEClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionFileCE{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFileCEFromID(rv)
}

func (p PLSubmissionFileCE) CopyAndPrepareLog() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyAndPrepareLog"))
	return rv
}
func (p PLSubmissionFileCE) GetCESQLFile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getCESQLFile"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFileCE) PerformCopyTablesToDB(db objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("performCopyTablesToDB:"), db)
	return rv
}
func (p PLSubmissionFileCE) TablesToMigrateForCE() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("tablesToMigrateForCE"))
	return objectivec.Object{ID: rv}
}
