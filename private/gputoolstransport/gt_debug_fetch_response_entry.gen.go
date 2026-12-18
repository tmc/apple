// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugFetchResponseEntry] class.
var (
	_GTDebugFetchResponseEntryClass     GTDebugFetchResponseEntryClass
	_GTDebugFetchResponseEntryClassOnce sync.Once
)

func getGTDebugFetchResponseEntryClass() GTDebugFetchResponseEntryClass {
	_GTDebugFetchResponseEntryClassOnce.Do(func() {
		_GTDebugFetchResponseEntryClass = GTDebugFetchResponseEntryClass{class: objc.GetClass("GTDebugFetchResponseEntry")}
	})
	return _GTDebugFetchResponseEntryClass
}

// GetGTDebugFetchResponseEntryClass returns the class object for GTDebugFetchResponseEntry.
func GetGTDebugFetchResponseEntryClass() GTDebugFetchResponseEntryClass {
	return getGTDebugFetchResponseEntryClass()
}

type GTDebugFetchResponseEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugFetchResponseEntryClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugFetchResponseEntryClass) Alloc() GTDebugFetchResponseEntry {
	rv := objc.SendIfResponds[GTDebugFetchResponseEntry](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugFetchResponseEntry.Data]
//   - [GTDebugFetchResponseEntry.SetData]
//   - [GTDebugFetchResponseEntry.EncodeWithCoder]
//   - [GTDebugFetchResponseEntry.SuggestedFilename]
//   - [GTDebugFetchResponseEntry.SetSuggestedFilename]
//   - [GTDebugFetchResponseEntry.InitWithCoder]
type GTDebugFetchResponseEntry struct {
	objectivec.Object
}

// GTDebugFetchResponseEntryFromID constructs a [GTDebugFetchResponseEntry] from an objc.ID.
func GTDebugFetchResponseEntryFromID(id objc.ID) GTDebugFetchResponseEntry {
	return GTDebugFetchResponseEntry{objectivec.Object{ID: id}}
}

// Ensure GTDebugFetchResponseEntry implements IGTDebugFetchResponseEntry.
var _ IGTDebugFetchResponseEntry = GTDebugFetchResponseEntry{}

// An interface definition for the [GTDebugFetchResponseEntry] class.
//
// # Methods
//
//   - [IGTDebugFetchResponseEntry.Data]
//   - [IGTDebugFetchResponseEntry.SetData]
//   - [IGTDebugFetchResponseEntry.EncodeWithCoder]
//   - [IGTDebugFetchResponseEntry.SuggestedFilename]
//   - [IGTDebugFetchResponseEntry.SetSuggestedFilename]
//   - [IGTDebugFetchResponseEntry.InitWithCoder]
type IGTDebugFetchResponseEntry interface {
	objectivec.IObject

	// Topic: Methods

	Data() foundation.NSData
	SetData(value foundation.NSData)
	EncodeWithCoder(coder foundation.INSCoder)
	SuggestedFilename() string
	SetSuggestedFilename(value string)
	InitWithCoder(coder foundation.INSCoder) GTDebugFetchResponseEntry
}

// Init initializes the instance.
func (g GTDebugFetchResponseEntry) Init() GTDebugFetchResponseEntry {
	rv := objc.SendIfResponds[GTDebugFetchResponseEntry](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugFetchResponseEntry) Autorelease() GTDebugFetchResponseEntry {
	rv := objc.SendIfResponds[GTDebugFetchResponseEntry](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugFetchResponseEntry creates a new GTDebugFetchResponseEntry instance.
func NewGTDebugFetchResponseEntry() GTDebugFetchResponseEntry {
	class := getGTDebugFetchResponseEntryClass()
	rv := objc.SendIfResponds[GTDebugFetchResponseEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugFetchResponseEntryWithCoder(coder objectivec.IObject) GTDebugFetchResponseEntry {
	instance := getGTDebugFetchResponseEntryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugFetchResponseEntry{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTDebugFetchResponseEntryFromID(rv)
}

func (g GTDebugFetchResponseEntry) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTDebugFetchResponseEntry) InitWithCoder(coder foundation.INSCoder) GTDebugFetchResponseEntry {
	rv := objc.SendIfResponds[GTDebugFetchResponseEntry](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_GTDebugFetchResponseEntryClass GTDebugFetchResponseEntryClass) EntryWithFilenameData(filename objectivec.IObject, data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTDebugFetchResponseEntryClass.class), objc.Sel("entryWithFilename:data:"), filename, data)
	return objectivec.Object{ID: rv}
}
func (_GTDebugFetchResponseEntryClass GTDebugFetchResponseEntryClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTDebugFetchResponseEntryClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTDebugFetchResponseEntry) Data() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("data"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GTDebugFetchResponseEntry) SetData(value foundation.NSData) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setData:"), value)
}
func (g GTDebugFetchResponseEntry) SuggestedFilename() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("suggestedFilename"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugFetchResponseEntry) SetSuggestedFilename(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSuggestedFilename:"), objc.String(value))
}
