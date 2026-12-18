// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelMetadata] class.
var (
	_MLModelMetadataClass     MLModelMetadataClass
	_MLModelMetadataClassOnce sync.Once
)

func getMLModelMetadataClass() MLModelMetadataClass {
	_MLModelMetadataClassOnce.Do(func() {
		_MLModelMetadataClass = MLModelMetadataClass{class: objc.GetClass("MLModelMetadata")}
	})
	return _MLModelMetadataClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelMetadataClass returns the class object for MLModelMetadata.
func GetMLModelMetadataClass() MLModelMetadataClass {
	return getMLModelMetadataClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelMetadataClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelMetadataClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelMetadataClass) Alloc() MLModelMetadata {
	rv := objc.SendIfResponds[MLModelMetadata](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelMetadata.Author]
//   - [MLModelMetadata.CreatorDefined]
//   - [MLModelMetadata.License]
//   - [MLModelMetadata.Name]
//   - [MLModelMetadata.ShortDescription]
//   - [MLModelMetadata.VersionString]
//   - [MLModelMetadata.InitWithName]
//   - [MLModelMetadata.InitWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined]
type MLModelMetadata struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelMetadataFromID constructs a [MLModelMetadata] from an objc.ID.
func MLModelMetadataFromID(id objc.ID) MLModelMetadata {
	return MLModelMetadata{objectivec.Object{ID: id}}
}

// Ensure MLModelMetadata implements IMLModelMetadata.
var _ IMLModelMetadata = MLModelMetadata{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelMetadata] class.
//
// # Methods
//
//   - [IMLModelMetadata.Author]
//   - [IMLModelMetadata.CreatorDefined]
//   - [IMLModelMetadata.License]
//   - [IMLModelMetadata.Name]
//   - [IMLModelMetadata.ShortDescription]
//   - [IMLModelMetadata.VersionString]
//   - [IMLModelMetadata.InitWithName]
//   - [IMLModelMetadata.InitWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined]
type IMLModelMetadata interface {
	objectivec.IObject

	// Topic: Methods

	Author() string
	CreatorDefined() foundation.INSDictionary
	License() string
	Name() string
	ShortDescription() string
	VersionString() string
	InitWithName(name objectivec.IObject) MLModelMetadata
	InitWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined(name objectivec.IObject, description objectivec.IObject, string_ objectivec.IObject, author objectivec.IObject, license objectivec.IObject, defined objectivec.IObject) MLModelMetadata
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelMetadata) Init() MLModelMetadata {
	rv := objc.SendIfResponds[MLModelMetadata](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelMetadata) Autorelease() MLModelMetadata {
	rv := objc.SendIfResponds[MLModelMetadata](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelMetadata creates a new MLModelMetadata instance.
func NewMLModelMetadata() MLModelMetadata {
	class := getMLModelMetadataClass()
	rv := objc.SendIfResponds[MLModelMetadata](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelMetadataWithName(name objectivec.IObject) MLModelMetadata {
	instance := getMLModelMetadataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelMetadata{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:"), name)
	return MLModelMetadataFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelMetadataWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined(name objectivec.IObject, description objectivec.IObject, string_ objectivec.IObject, author objectivec.IObject, license objectivec.IObject, defined objectivec.IObject) MLModelMetadata {
	instance := getMLModelMetadataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:shortDescription:versionString:author:license:creatorDefined:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelMetadata{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:shortDescription:versionString:author:license:creatorDefined:"), name, description, string_, author, license, defined)
	return MLModelMetadataFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) InitWithName(name objectivec.IObject) MLModelMetadata {
	rv := objc.SendIfResponds[MLModelMetadata](m.ID, objc.Sel("initWithName:"), name)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) InitWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined(name objectivec.IObject, description objectivec.IObject, string_ objectivec.IObject, author objectivec.IObject, license objectivec.IObject, defined objectivec.IObject) MLModelMetadata {
	rv := objc.SendIfResponds[MLModelMetadata](m.ID, objc.Sel("initWithName:shortDescription:versionString:author:license:creatorDefined:"), name, description, string_, author, license, defined)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) Author() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("author"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) CreatorDefined() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("creatorDefined"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) License() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("license"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) Name() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) ShortDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("shortDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelMetadata) VersionString() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("versionString"))
	return foundation.NSStringFromID(rv).String()
}
