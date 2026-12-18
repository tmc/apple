// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSubmissionFileMSS] class.
var (
	_PLSubmissionFileMSSClass     PLSubmissionFileMSSClass
	_PLSubmissionFileMSSClassOnce sync.Once
)

func getPLSubmissionFileMSSClass() PLSubmissionFileMSSClass {
	_PLSubmissionFileMSSClassOnce.Do(func() {
		_PLSubmissionFileMSSClass = PLSubmissionFileMSSClass{class: objc.GetClass("PLSubmissionFileMSS")}
	})
	return _PLSubmissionFileMSSClass
}

// GetPLSubmissionFileMSSClass returns the class object for PLSubmissionFileMSS.
func GetPLSubmissionFileMSSClass() PLSubmissionFileMSSClass {
	return getPLSubmissionFileMSSClass()
}

type PLSubmissionFileMSSClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSubmissionFileMSSClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSubmissionFileMSSClass) Alloc() PLSubmissionFileMSS {
	rv := objc.SendIfResponds[PLSubmissionFileMSS](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSubmissionFileMSS.CollectMSS]
//   - [PLSubmissionFileMSS.CopyAndPrepareLog]
//   - [PLSubmissionFileMSS.FlushMicrostackshots]
//   - [PLSubmissionFileMSS.GenerateMSS]
//   - [PLSubmissionFileMSS.GetFileList]
//   - [PLSubmissionFileMSS.MssTextFilePath]
//   - [PLSubmissionFileMSS.PackageDirectoryTo]
type PLSubmissionFileMSS struct {
	PLSubmissionFile
}

// PLSubmissionFileMSSFromID constructs a [PLSubmissionFileMSS] from an objc.ID.
func PLSubmissionFileMSSFromID(id objc.ID) PLSubmissionFileMSS {
	return PLSubmissionFileMSS{PLSubmissionFile: PLSubmissionFileFromID(id)}
}

// Ensure PLSubmissionFileMSS implements IPLSubmissionFileMSS.
var _ IPLSubmissionFileMSS = PLSubmissionFileMSS{}

// An interface definition for the [PLSubmissionFileMSS] class.
//
// # Methods
//
//   - [IPLSubmissionFileMSS.CollectMSS]
//   - [IPLSubmissionFileMSS.CopyAndPrepareLog]
//   - [IPLSubmissionFileMSS.FlushMicrostackshots]
//   - [IPLSubmissionFileMSS.GenerateMSS]
//   - [IPLSubmissionFileMSS.GetFileList]
//   - [IPLSubmissionFileMSS.MssTextFilePath]
//   - [IPLSubmissionFileMSS.PackageDirectoryTo]
type IPLSubmissionFileMSS interface {
	IPLSubmissionFile

	// Topic: Methods

	CollectMSS() bool
	CopyAndPrepareLog() bool
	FlushMicrostackshots() bool
	GenerateMSS() bool
	GetFileList() objectivec.IObject
	MssTextFilePath() objectivec.IObject
	PackageDirectoryTo(directory objectivec.IObject, to objectivec.IObject) bool
}

// Init initializes the instance.
func (p PLSubmissionFileMSS) Init() PLSubmissionFileMSS {
	rv := objc.SendIfResponds[PLSubmissionFileMSS](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSubmissionFileMSS) Autorelease() PLSubmissionFileMSS {
	rv := objc.SendIfResponds[PLSubmissionFileMSS](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSubmissionFileMSS creates a new PLSubmissionFileMSS instance.
func NewPLSubmissionFileMSS() PLSubmissionFileMSS {
	class := getPLSubmissionFileMSSClass()
	rv := objc.SendIfResponds[PLSubmissionFileMSS](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSubmissionFileMSSWithConfig(config objectivec.IObject) PLSubmissionFileMSS {
	instance := getPLSubmissionFileMSSClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfig:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSubmissionFileMSS{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfig:"), config)
	return PLSubmissionFileMSSFromID(rv)
}

func (p PLSubmissionFileMSS) CollectMSS() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("collectMSS"))
	return rv
}
func (p PLSubmissionFileMSS) CopyAndPrepareLog() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("copyAndPrepareLog"))
	return rv
}
func (p PLSubmissionFileMSS) FlushMicrostackshots() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("flushMicrostackshots"))
	return rv
}
func (p PLSubmissionFileMSS) GenerateMSS() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("generateMSS"))
	return rv
}
func (p PLSubmissionFileMSS) GetFileList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("getFileList"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFileMSS) MssTextFilePath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("mssTextFilePath"))
	return objectivec.Object{ID: rv}
}
func (p PLSubmissionFileMSS) PackageDirectoryTo(directory objectivec.IObject, to objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("packageDirectory:to:"), directory, to)
	return rv
}
