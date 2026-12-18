// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugInfoEntry] class.
var (
	_GTDebugInfoEntryClass     GTDebugInfoEntryClass
	_GTDebugInfoEntryClassOnce sync.Once
)

func getGTDebugInfoEntryClass() GTDebugInfoEntryClass {
	_GTDebugInfoEntryClassOnce.Do(func() {
		_GTDebugInfoEntryClass = GTDebugInfoEntryClass{class: objc.GetClass("GTDebugInfoEntry")}
	})
	return _GTDebugInfoEntryClass
}

// GetGTDebugInfoEntryClass returns the class object for GTDebugInfoEntry.
func GetGTDebugInfoEntryClass() GTDebugInfoEntryClass {
	return getGTDebugInfoEntryClass()
}

type GTDebugInfoEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugInfoEntryClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugInfoEntryClass) Alloc() GTDebugInfoEntry {
	rv := objc.SendIfResponds[GTDebugInfoEntry](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugInfoEntry.EncodeWithCoder]
//   - [GTDebugInfoEntry.InitWithCoder]
type GTDebugInfoEntry struct {
	objectivec.Object
}

// GTDebugInfoEntryFromID constructs a [GTDebugInfoEntry] from an objc.ID.
func GTDebugInfoEntryFromID(id objc.ID) GTDebugInfoEntry {
	return GTDebugInfoEntry{objectivec.Object{ID: id}}
}

// Ensure GTDebugInfoEntry implements IGTDebugInfoEntry.
var _ IGTDebugInfoEntry = GTDebugInfoEntry{}

// An interface definition for the [GTDebugInfoEntry] class.
//
// # Methods
//
//   - [IGTDebugInfoEntry.EncodeWithCoder]
//   - [IGTDebugInfoEntry.InitWithCoder]
type IGTDebugInfoEntry interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	InitWithCoder(coder foundation.INSCoder) GTDebugInfoEntry
}

// Init initializes the instance.
func (g GTDebugInfoEntry) Init() GTDebugInfoEntry {
	rv := objc.SendIfResponds[GTDebugInfoEntry](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugInfoEntry) Autorelease() GTDebugInfoEntry {
	rv := objc.SendIfResponds[GTDebugInfoEntry](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugInfoEntry creates a new GTDebugInfoEntry instance.
func NewGTDebugInfoEntry() GTDebugInfoEntry {
	class := getGTDebugInfoEntryClass()
	rv := objc.SendIfResponds[GTDebugInfoEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugInfoEntryWithCoder(coder objectivec.IObject) GTDebugInfoEntry {
	instance := getGTDebugInfoEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugInfoEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugInfoEntryFromID(rv)
}

func (g GTDebugInfoEntry) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugInfoEntry) InitWithCoder(coder foundation.INSCoder) GTDebugInfoEntry {
	rv := objc.SendIfResponds[GTDebugInfoEntry](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugInfoEntryClass GTDebugInfoEntryClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugInfoEntryClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
func (_GTDebugInfoEntryClass GTDebugInfoEntryClass) UnarchiverClasses() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugInfoEntryClass.class), objc.Sel("unarchiverClasses"))
	return objectivec.Object{ID: rv}
}
