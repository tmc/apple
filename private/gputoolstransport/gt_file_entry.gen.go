// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTFileEntry] class.
var (
	_GTFileEntryClass     GTFileEntryClass
	_GTFileEntryClassOnce sync.Once
)

func getGTFileEntryClass() GTFileEntryClass {
	_GTFileEntryClassOnce.Do(func() {
		_GTFileEntryClass = GTFileEntryClass{class: objc.GetClass("GTFileEntry")}
	})
	return _GTFileEntryClass
}

// GetGTFileEntryClass returns the class object for GTFileEntry.
func GetGTFileEntryClass() GTFileEntryClass {
	return getGTFileEntryClass()
}

type GTFileEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTFileEntryClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTFileEntryClass) Alloc() GTFileEntry {
	rv := objc.SendIfResponds[GTFileEntry](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTFileEntry.Destination]
//   - [GTFileEntry.EncodeWithCoder]
//   - [GTFileEntry.FileSize]
//   - [GTFileEntry.Path]
//   - [GTFileEntry.InitWithCoder]
//   - [GTFileEntry.InitWithLinkDestination]
//   - [GTFileEntry.InitWithPathFileSize]
type GTFileEntry struct {
	objectivec.Object
}

// GTFileEntryFromID constructs a [GTFileEntry] from an objc.ID.
func GTFileEntryFromID(id objc.ID) GTFileEntry {
	return GTFileEntry{objectivec.Object{ID: id}}
}

// Ensure GTFileEntry implements IGTFileEntry.
var _ IGTFileEntry = GTFileEntry{}

// An interface definition for the [GTFileEntry] class.
//
// # Methods
//
//   - [IGTFileEntry.Destination]
//   - [IGTFileEntry.EncodeWithCoder]
//   - [IGTFileEntry.FileSize]
//   - [IGTFileEntry.Path]
//   - [IGTFileEntry.InitWithCoder]
//   - [IGTFileEntry.InitWithLinkDestination]
//   - [IGTFileEntry.InitWithPathFileSize]
type IGTFileEntry interface {
	objectivec.IObject

	// Topic: Methods

	Destination() string
	EncodeWithCoder(coder foundation.INSCoder)
	FileSize() uint64
	Path() string
	InitWithCoder(coder foundation.INSCoder) GTFileEntry
	InitWithLinkDestination(link objectivec.IObject, destination objectivec.IObject) GTFileEntry
	InitWithPathFileSize(path objectivec.IObject, size uint64) GTFileEntry
}

// Init initializes the instance.
func (g GTFileEntry) Init() GTFileEntry {
	rv := objc.SendIfResponds[GTFileEntry](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTFileEntry) Autorelease() GTFileEntry {
	rv := objc.SendIfResponds[GTFileEntry](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTFileEntry creates a new GTFileEntry instance.
func NewGTFileEntry() GTFileEntry {
	class := getGTFileEntryClass()
	rv := objc.SendIfResponds[GTFileEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTFileEntryWithCoder(coder objectivec.IObject) GTFileEntry {
	instance := getGTFileEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFileEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTFileEntryFromID(rv)
}

func NewGTFileEntryWithLinkDestination(link objectivec.IObject, destination objectivec.IObject) GTFileEntry {
	instance := getGTFileEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithLink:destination:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFileEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLink:destination:"), link, destination)
	return GTFileEntryFromID(rv)
}

func NewGTFileEntryWithPathFileSize(path objectivec.IObject, size uint64) GTFileEntry {
	instance := getGTFileEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPath:fileSize:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTFileEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPath:fileSize:"), path, size)
	return GTFileEntryFromID(rv)
}

func (g GTFileEntry) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTFileEntry) InitWithCoder(coder foundation.INSCoder) GTFileEntry {
	rv := objc.SendIfResponds[GTFileEntry](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTFileEntry) InitWithLinkDestination(link objectivec.IObject, destination objectivec.IObject) GTFileEntry {
	rv := objc.SendIfResponds[GTFileEntry](g.ID, objc.Sel("initWithLink:destination:"), link, destination)
	return rv
}
func (g GTFileEntry) InitWithPathFileSize(path objectivec.IObject, size uint64) GTFileEntry {
	rv := objc.SendIfResponds[GTFileEntry](g.ID, objc.Sel("initWithPath:fileSize:"), path, size)
	return rv
}

func (_GTFileEntryClass GTFileEntryClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTFileEntryClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTFileEntry) Destination() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("destination"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTFileEntry) FileSize() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("fileSize"))
	return rv
}
func (g GTFileEntry) Path() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("path"))
	return foundation.NSStringFromID(rv).String()
}
