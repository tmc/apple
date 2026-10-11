// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLShaderProfilerShaderInfo] class.
var (
	_DYMTLShaderProfilerShaderInfoClass     DYMTLShaderProfilerShaderInfoClass
	_DYMTLShaderProfilerShaderInfoClassOnce sync.Once
)

func getDYMTLShaderProfilerShaderInfoClass() DYMTLShaderProfilerShaderInfoClass {
	_DYMTLShaderProfilerShaderInfoClassOnce.Do(func() {
		_DYMTLShaderProfilerShaderInfoClass = DYMTLShaderProfilerShaderInfoClass{class: objc.GetClass("DYMTLShaderProfilerShaderInfo")}
	})
	return _DYMTLShaderProfilerShaderInfoClass
}

// GetDYMTLShaderProfilerShaderInfoClass returns the class object for DYMTLShaderProfilerShaderInfo.
func GetDYMTLShaderProfilerShaderInfoClass() DYMTLShaderProfilerShaderInfoClass {
	return getDYMTLShaderProfilerShaderInfoClass()
}

type DYMTLShaderProfilerShaderInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLShaderProfilerShaderInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLShaderProfilerShaderInfoClass) Alloc() DYMTLShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYMTLShaderProfilerShaderInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLShaderProfilerShaderInfo.InitWithLibraryId]
//   - [DYMTLShaderProfilerShaderInfo.LibraryId]
//   - [DYMTLShaderProfilerShaderInfo.SetLibraryId]
type DYMTLShaderProfilerShaderInfo struct {
	objectivec.Object
}

// DYMTLShaderProfilerShaderInfoFromID constructs a [DYMTLShaderProfilerShaderInfo] from an objc.ID.
func DYMTLShaderProfilerShaderInfoFromID(id objc.ID) DYMTLShaderProfilerShaderInfo {
	return DYMTLShaderProfilerShaderInfo{objectivec.Object{ID: id}}
}

// NOTE: DYMTLShaderProfilerShaderInfo struct embeds objectivec.Object (parent type unavailable) but
// IDYMTLShaderProfilerShaderInfo embeds the parent interface; skip compile-time assertion.

// An interface definition for the [DYMTLShaderProfilerShaderInfo] class.
//
// # Methods
//
//   - [IDYMTLShaderProfilerShaderInfo.InitWithLibraryId]
//   - [IDYMTLShaderProfilerShaderInfo.LibraryId]
//   - [IDYMTLShaderProfilerShaderInfo.SetLibraryId]
type IDYMTLShaderProfilerShaderInfo interface {
	IDYShaderProfilerShaderInfo

	// Topic: Methods

	InitWithLibraryId(libraryID uint64) DYMTLShaderProfilerShaderInfo
	LibraryId() uint64
	SetLibraryId(value uint64)
}

// Init initializes the instance.
func (d DYMTLShaderProfilerShaderInfo) Init() DYMTLShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYMTLShaderProfilerShaderInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLShaderProfilerShaderInfo) Autorelease() DYMTLShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYMTLShaderProfilerShaderInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLShaderProfilerShaderInfo creates a new DYMTLShaderProfilerShaderInfo instance.
func NewDYMTLShaderProfilerShaderInfo() DYMTLShaderProfilerShaderInfo {
	class := getDYMTLShaderProfilerShaderInfoClass()
	rv := objc.SendIfResponds[DYMTLShaderProfilerShaderInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYMTLShaderProfilerShaderInfoWithLibraryId(libraryID uint64) DYMTLShaderProfilerShaderInfo {
	instance := getDYMTLShaderProfilerShaderInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLibraryId:"), libraryID)
	return DYMTLShaderProfilerShaderInfoFromID(rv)
}

func (d DYMTLShaderProfilerShaderInfo) InitWithLibraryId(libraryID uint64) DYMTLShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[DYMTLShaderProfilerShaderInfo](d.ID, objc.Sel("initWithLibraryId:"), libraryID)
	return rv
}

func (_DYMTLShaderProfilerShaderInfoClass DYMTLShaderProfilerShaderInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYMTLShaderProfilerShaderInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYMTLShaderProfilerShaderInfo) LibraryId() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("libraryId"))
	return rv
}
func (d DYMTLShaderProfilerShaderInfo) SetLibraryId(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLibraryId:"), value)
}
