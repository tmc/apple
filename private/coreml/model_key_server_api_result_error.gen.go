// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ModelKeyServerAPIResultError] class.
var (
	_ModelKeyServerAPIResultErrorClass     ModelKeyServerAPIResultErrorClass
	_ModelKeyServerAPIResultErrorClassOnce sync.Once
)

func getModelKeyServerAPIResultErrorClass() ModelKeyServerAPIResultErrorClass {
	_ModelKeyServerAPIResultErrorClassOnce.Do(func() {
		_ModelKeyServerAPIResultErrorClass = ModelKeyServerAPIResultErrorClass{class: objc.GetClass("ModelKeyServerAPIResultError")}
	})
	return _ModelKeyServerAPIResultErrorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetModelKeyServerAPIResultErrorClass returns the class object for ModelKeyServerAPIResultError.
func GetModelKeyServerAPIResultErrorClass() ModelKeyServerAPIResultErrorClass {
	return getModelKeyServerAPIResultErrorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type ModelKeyServerAPIResultErrorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc ModelKeyServerAPIResultErrorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc ModelKeyServerAPIResultErrorClass) Alloc() ModelKeyServerAPIResultError {
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [ModelKeyServerAPIResultError.CopyTo]
//   - [ModelKeyServerAPIResultError.DictionaryRepresentation]
//   - [ModelKeyServerAPIResultError.HasMessage]
//   - [ModelKeyServerAPIResultError.MergeFrom]
//   - [ModelKeyServerAPIResultError.Message]
//   - [ModelKeyServerAPIResultError.SetMessage]
//   - [ModelKeyServerAPIResultError.ReadFrom]
//   - [ModelKeyServerAPIResultError.WriteTo]
type ModelKeyServerAPIResultError struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelKeyServerAPIResultErrorFromID constructs a [ModelKeyServerAPIResultError] from an objc.ID.
func ModelKeyServerAPIResultErrorFromID(id objc.ID) ModelKeyServerAPIResultError {
	return ModelKeyServerAPIResultError{objectivec.Object{ID: id}}
}

// NOTE: ModelKeyServerAPIResultError embeds objectivec.Object because the parent type is
// unavailable, but IModelKeyServerAPIResultError embeds IPBCodable, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [ModelKeyServerAPIResultError] class.
//
// # Methods
//
//   - [IModelKeyServerAPIResultError.CopyTo]
//   - [IModelKeyServerAPIResultError.DictionaryRepresentation]
//   - [IModelKeyServerAPIResultError.HasMessage]
//   - [IModelKeyServerAPIResultError.MergeFrom]
//   - [IModelKeyServerAPIResultError.Message]
//   - [IModelKeyServerAPIResultError.SetMessage]
//   - [IModelKeyServerAPIResultError.ReadFrom]
//   - [IModelKeyServerAPIResultError.WriteTo]
type IModelKeyServerAPIResultError interface {
	IPBCodable

	// Topic: Methods

	CopyTo(to objectivec.IObject)
	DictionaryRepresentation() objectivec.IObject
	HasMessage() bool
	MergeFrom(from objectivec.IObject)
	Message() string
	SetMessage(value string)
	ReadFrom(from objectivec.IObject) bool
	WriteTo(to objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m ModelKeyServerAPIResultError) Init() ModelKeyServerAPIResultError {
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m ModelKeyServerAPIResultError) Autorelease() ModelKeyServerAPIResultError {
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewModelKeyServerAPIResultError creates a new ModelKeyServerAPIResultError instance.
func NewModelKeyServerAPIResultError() ModelKeyServerAPIResultError {
	class := getModelKeyServerAPIResultErrorClass()
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) CopyTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) MergeFrom(from objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("mergeFrom:"), from)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) ReadFrom(from objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("readFrom:"), from)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) WriteTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("writeTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) HasMessage() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasMessage"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) Message() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("message"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIResultError) SetMessage(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMessage:"), objc.String(value))
}
