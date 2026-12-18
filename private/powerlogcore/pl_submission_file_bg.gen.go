// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFileBG] class.
var (
	_PLSubmissionFileBGClass     PLSubmissionFileBGClass
	_PLSubmissionFileBGClassOnce sync.Once
)

func getPLSubmissionFileBGClass() PLSubmissionFileBGClass {
	_PLSubmissionFileBGClassOnce.Do(func() {
		_PLSubmissionFileBGClass = PLSubmissionFileBGClass{class: objc.GetClass("PLSubmissionFileBG")}
	})
	return _PLSubmissionFileBGClass
}

// GetPLSubmissionFileBGClass returns the class object for PLSubmissionFileBG.
func GetPLSubmissionFileBGClass() PLSubmissionFileBGClass {
	return getPLSubmissionFileBGClass()
}

type PLSubmissionFileBGClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFileBGClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFileBGClass) Alloc() PLSubmissionFileBG {
	rv := objc.SendIfResponds[PLSubmissionFileBG](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFileBG.CopyAndPrepareLog]
//   - [PLSubmissionFileBG.GetBGSQLFile]
type PLSubmissionFileBG struct {
	PLSubmissionFile
}

// PLSubmissionFileBGFromID constructs a [PLSubmissionFileBG] from an objc.ID.
func PLSubmissionFileBGFromID(id objc.ID) PLSubmissionFileBG {
	return PLSubmissionFileBG{PLSubmissionFile: PLSubmissionFileFromID(id)}
}

// Ensure PLSubmissionFileBG implements IPLSubmissionFileBG.
var _ IPLSubmissionFileBG = PLSubmissionFileBG{}

// An interface definition for the [PLSubmissionFileBG] class.
//
// # Methods
//
//   - [IPLSubmissionFileBG.CopyAndPrepareLog]
//   - [IPLSubmissionFileBG.GetBGSQLFile]
type IPLSubmissionFileBG interface {
	IPLSubmissionFile

	// Topic: Methods

	CopyAndPrepareLog() bool
	GetBGSQLFile() objectivec.IObject
}

// Init initializes the instance.
func (p PLSubmissionFileBG) Init() PLSubmissionFileBG {
	rv := objc.SendIfResponds[PLSubmissionFileBG](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFileBG) Autorelease() PLSubmissionFileBG {
	rv := objc.SendIfResponds[PLSubmissionFileBG](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFileBG creates a new PLSubmissionFileBG instance.
func NewPLSubmissionFileBG() PLSubmissionFileBG {
	class := getPLSubmissionFileBGClass()
	rv := objc.SendIfResponds[PLSubmissionFileBG](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFileBGWithConfig(config objectivec.IObject) PLSubmissionFileBG {
	instance := getPLSubmissionFileBGClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionFileBG{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFileBGFromID(rv)
}

func (p PLSubmissionFileBG) CopyAndPrepareLog() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyAndPrepareLog"))
	return rv
}
func (p PLSubmissionFileBG) GetBGSQLFile() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getBGSQLFile"))
	return objectivec.Object{ID: rv}
}
