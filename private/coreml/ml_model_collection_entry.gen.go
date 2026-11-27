// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelCollectionEntry] class.
var (
	_MLModelCollectionEntryClass     MLModelCollectionEntryClass
	_MLModelCollectionEntryClassOnce sync.Once
)

func getMLModelCollectionEntryClass() MLModelCollectionEntryClass {
	_MLModelCollectionEntryClassOnce.Do(func() {
		_MLModelCollectionEntryClass = MLModelCollectionEntryClass{class: objc.GetClass("MLModelCollectionEntry")}
	})
	return _MLModelCollectionEntryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelCollectionEntryClass returns the class object for MLModelCollectionEntry.
func GetMLModelCollectionEntryClass() MLModelCollectionEntryClass {
	return getMLModelCollectionEntryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelCollectionEntryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelCollectionEntryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelCollectionEntryClass) Alloc() MLModelCollectionEntry {
	rv := objc.SendIfResponds[MLModelCollectionEntry](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelCollectionEntry._initWithModelIdentifierModelUrl]
//   - [MLModelCollectionEntry.IsEqualToModelCollectionEntry]
//   - [MLModelCollectionEntry.ModelIdentifier]
//   - [MLModelCollectionEntry.ModelURL]
type MLModelCollectionEntry struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelCollectionEntryFromID constructs a [MLModelCollectionEntry] from an objc.ID.
func MLModelCollectionEntryFromID(id objc.ID) MLModelCollectionEntry {
	return MLModelCollectionEntry{objectivec.Object{ID: id}}
}

// Ensure MLModelCollectionEntry implements IMLModelCollectionEntry.
var _ IMLModelCollectionEntry = MLModelCollectionEntry{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelCollectionEntry] class.
//
// # Methods
//
//   - [IMLModelCollectionEntry._initWithModelIdentifierModelUrl]
//   - [IMLModelCollectionEntry.IsEqualToModelCollectionEntry]
//   - [IMLModelCollectionEntry.ModelIdentifier]
//   - [IMLModelCollectionEntry.ModelURL]
type IMLModelCollectionEntry interface {
	objectivec.IObject

	// Topic: Methods

	_initWithModelIdentifierModelUrl(identifier objectivec.IObject, url foundation.NSURL) objectivec.IObject
	IsEqualToModelCollectionEntry(entry objectivec.IObject) bool
	ModelIdentifier() string
	ModelURL() foundation.NSURL
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelCollectionEntry) Init() MLModelCollectionEntry {
	rv := objc.SendIfResponds[MLModelCollectionEntry](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelCollectionEntry) Autorelease() MLModelCollectionEntry {
	rv := objc.SendIfResponds[MLModelCollectionEntry](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelCollectionEntry creates a new MLModelCollectionEntry instance.
func NewMLModelCollectionEntry() MLModelCollectionEntry {
	class := getMLModelCollectionEntryClass()
	rv := objc.SendIfResponds[MLModelCollectionEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m MLModelCollectionEntry) _initWithModelIdentifierModelUrl(identifier objectivec.IObject, url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_initWithModelIdentifier:modelUrl:"), identifier, url)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithModelIdentifierModelUrl is an exported wrapper for the private method _initWithModelIdentifierModelUrl.
func (m MLModelCollectionEntry) InitWithModelIdentifierModelUrl(identifier objectivec.IObject, url foundation.NSURL) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_initWithModelIdentifier:modelUrl:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithModelIdentifier:modelUrl:"}
		return nil, err
	}
	return m._initWithModelIdentifierModelUrl(identifier, url), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithModelIdentifierModelUrl reports whether the receiver responds to the private selector _initWithModelIdentifier:modelUrl:.
func (m MLModelCollectionEntry) CanInitWithModelIdentifierModelUrl() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_initWithModelIdentifier:modelUrl:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollectionEntry) IsEqualToModelCollectionEntry(entry objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isEqualToModelCollectionEntry:"), entry)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelCollectionEntryClass MLModelCollectionEntryClass) EntryWithModelIdentifierModelURL(identifier objectivec.IObject, url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelCollectionEntryClass.class), objc.Sel("entryWithModelIdentifier:modelURL:"), identifier, url)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollectionEntry) ModelIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelCollectionEntry) ModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
