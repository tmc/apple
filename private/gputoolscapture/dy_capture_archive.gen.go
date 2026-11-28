// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYCaptureArchive] class.
var (
	_DYCaptureArchiveClass     DYCaptureArchiveClass
	_DYCaptureArchiveClassOnce sync.Once
)

func getDYCaptureArchiveClass() DYCaptureArchiveClass {
	_DYCaptureArchiveClassOnce.Do(func() {
		_DYCaptureArchiveClass = DYCaptureArchiveClass{class: objc.GetClass("DYCaptureArchive")}
	})
	return _DYCaptureArchiveClass
}

// GetDYCaptureArchiveClass returns the class object for DYCaptureArchive.
func GetDYCaptureArchiveClass() DYCaptureArchiveClass {
	return getDYCaptureArchiveClass()
}

type DYCaptureArchiveClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYCaptureArchiveClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYCaptureArchiveClass) Alloc() DYCaptureArchive {
	rv := objc.SendIfResponds[DYCaptureArchive](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DYCaptureArchive struct {
	objectivec.Object
}

// DYCaptureArchiveFromID constructs a [DYCaptureArchive] from an objc.ID.
func DYCaptureArchiveFromID(id objc.ID) DYCaptureArchive {
	return DYCaptureArchive{objectivec.Object{ID: id}}
}

// Ensure DYCaptureArchive implements IDYCaptureArchive.
var _ IDYCaptureArchive = DYCaptureArchive{}

// An interface definition for the [DYCaptureArchive] class.
type IDYCaptureArchive interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d DYCaptureArchive) Init() DYCaptureArchive {
	rv := objc.SendIfResponds[DYCaptureArchive](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYCaptureArchive) Autorelease() DYCaptureArchive {
	rv := objc.SendIfResponds[DYCaptureArchive](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYCaptureArchive creates a new DYCaptureArchive instance.
func NewDYCaptureArchive() DYCaptureArchive {
	class := getDYCaptureArchiveClass()
	rv := objc.SendIfResponds[DYCaptureArchive](objc.ID(class.class), objc.Sel("new"))
	return rv
}
