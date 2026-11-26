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

// GetModelKeyServerAPIResultErrorClass returns the class object for ModelKeyServerAPIResultError.
func GetModelKeyServerAPIResultErrorClass() ModelKeyServerAPIResultErrorClass {
	return getModelKeyServerAPIResultErrorClass()
}

type ModelKeyServerAPIResultErrorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc ModelKeyServerAPIResultErrorClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc ModelKeyServerAPIResultErrorClass) Alloc() ModelKeyServerAPIResultError {
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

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

// ModelKeyServerAPIResultErrorFromID constructs a [ModelKeyServerAPIResultError] from an objc.ID.
func ModelKeyServerAPIResultErrorFromID(id objc.ID) ModelKeyServerAPIResultError {
	return ModelKeyServerAPIResultError{objectivec.Object{ID: id}}
}

// NOTE: ModelKeyServerAPIResultError embeds objectivec.Object because the parent type is
// unavailable, but IModelKeyServerAPIResultError embeds IPBCodable, which that fallback
// cannot satisfy; skip compile-time assertion.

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

// Init initializes the instance.
func (m ModelKeyServerAPIResultError) Init() ModelKeyServerAPIResultError {
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m ModelKeyServerAPIResultError) Autorelease() ModelKeyServerAPIResultError {
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewModelKeyServerAPIResultError creates a new ModelKeyServerAPIResultError instance.
func NewModelKeyServerAPIResultError() ModelKeyServerAPIResultError {
	class := getModelKeyServerAPIResultErrorClass()
	rv := objc.SendIfResponds[ModelKeyServerAPIResultError](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (m ModelKeyServerAPIResultError) CopyTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyTo:"), to)
}
func (m ModelKeyServerAPIResultError) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (m ModelKeyServerAPIResultError) MergeFrom(from objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("mergeFrom:"), from)
}
func (m ModelKeyServerAPIResultError) ReadFrom(from objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("readFrom:"), from)
	return rv
}
func (m ModelKeyServerAPIResultError) WriteTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("writeTo:"), to)
}

func (m ModelKeyServerAPIResultError) HasMessage() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasMessage"))
	return rv
}
func (m ModelKeyServerAPIResultError) Message() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("message"))
	return foundation.NSStringFromID(rv).String()
}
func (m ModelKeyServerAPIResultError) SetMessage(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMessage:"), objc.String(value))
}
