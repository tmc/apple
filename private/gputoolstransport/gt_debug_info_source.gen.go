// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoSource] class.
var (
	_GTDebugInfoSourceClass     GTDebugInfoSourceClass
	_GTDebugInfoSourceClassOnce sync.Once
)

func getGTDebugInfoSourceClass() GTDebugInfoSourceClass {
	_GTDebugInfoSourceClassOnce.Do(func() {
		_GTDebugInfoSourceClass = GTDebugInfoSourceClass{class: objc.GetClass("GTDebugInfoSource")}
	})
	return _GTDebugInfoSourceClass
}

// GetGTDebugInfoSourceClass returns the class object for GTDebugInfoSource.
func GetGTDebugInfoSourceClass() GTDebugInfoSourceClass {
	return getGTDebugInfoSourceClass()
}

type GTDebugInfoSourceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoSourceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoSourceClass) Alloc() GTDebugInfoSource {
	rv := objc.SendIfResponds[GTDebugInfoSource](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoSource.Filename]
//   - [GTDebugInfoSource.SetFilename]
//   - [GTDebugInfoSource.Source]
//   - [GTDebugInfoSource.SetSource]
type GTDebugInfoSource struct {
	GTDebugInfoEntry
}

// GTDebugInfoSourceFromID constructs a [GTDebugInfoSource] from an objc.ID.
func GTDebugInfoSourceFromID(id objc.ID) GTDebugInfoSource {
	return GTDebugInfoSource{GTDebugInfoEntry: GTDebugInfoEntryFromID(id)}
}

// Ensure GTDebugInfoSource implements IGTDebugInfoSource.
var _ IGTDebugInfoSource = GTDebugInfoSource{}

// An interface definition for the [GTDebugInfoSource] class.
//
// # Methods
//
//   - [IGTDebugInfoSource.Filename]
//   - [IGTDebugInfoSource.SetFilename]
//   - [IGTDebugInfoSource.Source]
//   - [IGTDebugInfoSource.SetSource]
type IGTDebugInfoSource interface {
	IGTDebugInfoEntry

	// Topic: Methods

	Filename() string
	SetFilename(value string)
	Source() string
	SetSource(value string)
}

// Init initializes the instance.
func (g GTDebugInfoSource) Init() GTDebugInfoSource {
	rv := objc.SendIfResponds[GTDebugInfoSource](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoSource) Autorelease() GTDebugInfoSource {
	rv := objc.SendIfResponds[GTDebugInfoSource](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoSource creates a new GTDebugInfoSource instance.
func NewGTDebugInfoSource() GTDebugInfoSource {
	class := getGTDebugInfoSourceClass()
	rv := objc.SendIfResponds[GTDebugInfoSource](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoSourceWithCoder(coder objectivec.IObject) GTDebugInfoSource {
	instance := getGTDebugInfoSourceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoSource{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoSourceFromID(rv)
}

func (g GTDebugInfoSource) Filename() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("filename"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugInfoSource) SetFilename(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setFilename:"), objc.String(value))
}
func (g GTDebugInfoSource) Source() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("source"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugInfoSource) SetSource(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSource:"), objc.String(value))
}
