// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFileSP] class.
var (
	_PLSubmissionFileSPClass     PLSubmissionFileSPClass
	_PLSubmissionFileSPClassOnce sync.Once
)

func getPLSubmissionFileSPClass() PLSubmissionFileSPClass {
	_PLSubmissionFileSPClassOnce.Do(func() {
		_PLSubmissionFileSPClass = PLSubmissionFileSPClass{class: objc.GetClass("PLSubmissionFileSP")}
	})
	return _PLSubmissionFileSPClass
}

// GetPLSubmissionFileSPClass returns the class object for PLSubmissionFileSP.
func GetPLSubmissionFileSPClass() PLSubmissionFileSPClass {
	return getPLSubmissionFileSPClass()
}

type PLSubmissionFileSPClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFileSPClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFileSPClass) Alloc() PLSubmissionFileSP {
	rv := objc.SendIfResponds[PLSubmissionFileSP](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFileSP.CopyAndPrepareLog]
type PLSubmissionFileSP struct {
	PLSubmissionFile
}

// PLSubmissionFileSPFromID constructs a [PLSubmissionFileSP] from an objc.ID.
func PLSubmissionFileSPFromID(id objc.ID) PLSubmissionFileSP {
	return PLSubmissionFileSP{PLSubmissionFile: PLSubmissionFileFromID(id)}
}

// Ensure PLSubmissionFileSP implements IPLSubmissionFileSP.
var _ IPLSubmissionFileSP = PLSubmissionFileSP{}

// An interface definition for the [PLSubmissionFileSP] class.
//
// # Methods
//
//   - [IPLSubmissionFileSP.CopyAndPrepareLog]
type IPLSubmissionFileSP interface {
	IPLSubmissionFile

	// Topic: Methods

	CopyAndPrepareLog() bool
}

// Init initializes the instance.
func (p PLSubmissionFileSP) Init() PLSubmissionFileSP {
	rv := objc.SendIfResponds[PLSubmissionFileSP](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFileSP) Autorelease() PLSubmissionFileSP {
	rv := objc.SendIfResponds[PLSubmissionFileSP](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFileSP creates a new PLSubmissionFileSP instance.
func NewPLSubmissionFileSP() PLSubmissionFileSP {
	class := getPLSubmissionFileSPClass()
	rv := objc.SendIfResponds[PLSubmissionFileSP](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFileSPWithConfig(config objectivec.IObject) PLSubmissionFileSP {
	instance := getPLSubmissionFileSPClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionFileSP{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFileSPFromID(rv)
}

func (p PLSubmissionFileSP) CopyAndPrepareLog() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyAndPrepareLog"))
	return rv
}
