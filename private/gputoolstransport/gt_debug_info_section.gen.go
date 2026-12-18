// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoSection] class.
var (
	_GTDebugInfoSectionClass     GTDebugInfoSectionClass
	_GTDebugInfoSectionClassOnce sync.Once
)

func getGTDebugInfoSectionClass() GTDebugInfoSectionClass {
	_GTDebugInfoSectionClassOnce.Do(func() {
		_GTDebugInfoSectionClass = GTDebugInfoSectionClass{class: objc.GetClass("GTDebugInfoSection")}
	})
	return _GTDebugInfoSectionClass
}

// GetGTDebugInfoSectionClass returns the class object for GTDebugInfoSection.
func GetGTDebugInfoSectionClass() GTDebugInfoSectionClass {
	return getGTDebugInfoSectionClass()
}

type GTDebugInfoSectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoSectionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoSectionClass) Alloc() GTDebugInfoSection {
	rv := objc.SendIfResponds[GTDebugInfoSection](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoSection.Title]
//   - [GTDebugInfoSection.SetTitle]
type GTDebugInfoSection struct {
	GTDebugInfoEntry
}

// GTDebugInfoSectionFromID constructs a [GTDebugInfoSection] from an objc.ID.
func GTDebugInfoSectionFromID(id objc.ID) GTDebugInfoSection {
	return GTDebugInfoSection{GTDebugInfoEntry: GTDebugInfoEntryFromID(id)}
}

// Ensure GTDebugInfoSection implements IGTDebugInfoSection.
var _ IGTDebugInfoSection = GTDebugInfoSection{}

// An interface definition for the [GTDebugInfoSection] class.
//
// # Methods
//
//   - [IGTDebugInfoSection.Title]
//   - [IGTDebugInfoSection.SetTitle]
type IGTDebugInfoSection interface {
	IGTDebugInfoEntry

	// Topic: Methods

	Title() string
	SetTitle(value string)
}

// Init initializes the instance.
func (g GTDebugInfoSection) Init() GTDebugInfoSection {
	rv := objc.SendIfResponds[GTDebugInfoSection](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoSection) Autorelease() GTDebugInfoSection {
	rv := objc.SendIfResponds[GTDebugInfoSection](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoSection creates a new GTDebugInfoSection instance.
func NewGTDebugInfoSection() GTDebugInfoSection {
	class := getGTDebugInfoSectionClass()
	rv := objc.SendIfResponds[GTDebugInfoSection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoSectionWithCoder(coder objectivec.IObject) GTDebugInfoSection {
	instance := getGTDebugInfoSectionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoSection{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoSectionFromID(rv)
}

func (g GTDebugInfoSection) Title() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("title"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugInfoSection) SetTitle(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTitle:"), objc.String(value))
}
