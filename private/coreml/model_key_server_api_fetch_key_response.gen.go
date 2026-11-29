// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ModelKeyServerAPIFetchKeyResponse] class.
var (
	_ModelKeyServerAPIFetchKeyResponseClass     ModelKeyServerAPIFetchKeyResponseClass
	_ModelKeyServerAPIFetchKeyResponseClassOnce sync.Once
)

func getModelKeyServerAPIFetchKeyResponseClass() ModelKeyServerAPIFetchKeyResponseClass {
	_ModelKeyServerAPIFetchKeyResponseClassOnce.Do(func() {
		_ModelKeyServerAPIFetchKeyResponseClass = ModelKeyServerAPIFetchKeyResponseClass{class: objc.GetClass("ModelKeyServerAPIFetchKeyResponse")}
	})
	return _ModelKeyServerAPIFetchKeyResponseClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetModelKeyServerAPIFetchKeyResponseClass returns the class object for ModelKeyServerAPIFetchKeyResponse.
func GetModelKeyServerAPIFetchKeyResponseClass() ModelKeyServerAPIFetchKeyResponseClass {
	return getModelKeyServerAPIFetchKeyResponseClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type ModelKeyServerAPIFetchKeyResponseClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc ModelKeyServerAPIFetchKeyResponseClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc ModelKeyServerAPIFetchKeyResponseClass) Alloc() ModelKeyServerAPIFetchKeyResponse {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResponse](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [ModelKeyServerAPIFetchKeyResponse.StringAsResult]
//   - [ModelKeyServerAPIFetchKeyResponse.ClearOneofValuesForResult]
//   - [ModelKeyServerAPIFetchKeyResponse.CopyTo]
//   - [ModelKeyServerAPIFetchKeyResponse.DictionaryRepresentation]
//   - [ModelKeyServerAPIFetchKeyResponse.Error]
//   - [ModelKeyServerAPIFetchKeyResponse.SetError]
//   - [ModelKeyServerAPIFetchKeyResponse.HasError]
//   - [ModelKeyServerAPIFetchKeyResponse.HasResult]
//   - [ModelKeyServerAPIFetchKeyResponse.SetHasResult]
//   - [ModelKeyServerAPIFetchKeyResponse.HasSuccess]
//   - [ModelKeyServerAPIFetchKeyResponse.MergeFrom]
//   - [ModelKeyServerAPIFetchKeyResponse.ReadFrom]
//   - [ModelKeyServerAPIFetchKeyResponse.Result]
//   - [ModelKeyServerAPIFetchKeyResponse.SetResult]
//   - [ModelKeyServerAPIFetchKeyResponse.ResultAsString]
//   - [ModelKeyServerAPIFetchKeyResponse.Success]
//   - [ModelKeyServerAPIFetchKeyResponse.SetSuccess]
//   - [ModelKeyServerAPIFetchKeyResponse.WriteTo]
type ModelKeyServerAPIFetchKeyResponse struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelKeyServerAPIFetchKeyResponseFromID constructs a [ModelKeyServerAPIFetchKeyResponse] from an objc.ID.
func ModelKeyServerAPIFetchKeyResponseFromID(id objc.ID) ModelKeyServerAPIFetchKeyResponse {
	return ModelKeyServerAPIFetchKeyResponse{objectivec.Object{ID: id}}
}

// NOTE: ModelKeyServerAPIFetchKeyResponse embeds objectivec.Object because the parent type is
// unavailable, but IModelKeyServerAPIFetchKeyResponse embeds IPBCodable, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [ModelKeyServerAPIFetchKeyResponse] class.
//
// # Methods
//
//   - [IModelKeyServerAPIFetchKeyResponse.StringAsResult]
//   - [IModelKeyServerAPIFetchKeyResponse.ClearOneofValuesForResult]
//   - [IModelKeyServerAPIFetchKeyResponse.CopyTo]
//   - [IModelKeyServerAPIFetchKeyResponse.DictionaryRepresentation]
//   - [IModelKeyServerAPIFetchKeyResponse.Error]
//   - [IModelKeyServerAPIFetchKeyResponse.SetError]
//   - [IModelKeyServerAPIFetchKeyResponse.HasError]
//   - [IModelKeyServerAPIFetchKeyResponse.HasResult]
//   - [IModelKeyServerAPIFetchKeyResponse.SetHasResult]
//   - [IModelKeyServerAPIFetchKeyResponse.HasSuccess]
//   - [IModelKeyServerAPIFetchKeyResponse.MergeFrom]
//   - [IModelKeyServerAPIFetchKeyResponse.ReadFrom]
//   - [IModelKeyServerAPIFetchKeyResponse.Result]
//   - [IModelKeyServerAPIFetchKeyResponse.SetResult]
//   - [IModelKeyServerAPIFetchKeyResponse.ResultAsString]
//   - [IModelKeyServerAPIFetchKeyResponse.Success]
//   - [IModelKeyServerAPIFetchKeyResponse.SetSuccess]
//   - [IModelKeyServerAPIFetchKeyResponse.WriteTo]
type IModelKeyServerAPIFetchKeyResponse interface {
	IPBCodable

	// Topic: Methods

	StringAsResult(result objectivec.IObject) int32
	ClearOneofValuesForResult()
	CopyTo(to objectivec.IObject)
	DictionaryRepresentation() objectivec.IObject
	Error() IModelKeyServerAPIResultError
	SetError(value IModelKeyServerAPIResultError)
	HasError() bool
	HasResult() bool
	SetHasResult(value bool)
	HasSuccess() bool
	MergeFrom(from objectivec.IObject)
	ReadFrom(from objectivec.IObject) bool
	Result() int32
	SetResult(value int32)
	ResultAsString(string_ int32) objectivec.IObject
	Success() IModelKeyServerAPIFetchKeyResult
	SetSuccess(value IModelKeyServerAPIFetchKeyResult)
	WriteTo(to objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m ModelKeyServerAPIFetchKeyResponse) Init() ModelKeyServerAPIFetchKeyResponse {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResponse](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m ModelKeyServerAPIFetchKeyResponse) Autorelease() ModelKeyServerAPIFetchKeyResponse {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResponse](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewModelKeyServerAPIFetchKeyResponse creates a new ModelKeyServerAPIFetchKeyResponse instance.
func NewModelKeyServerAPIFetchKeyResponse() ModelKeyServerAPIFetchKeyResponse {
	class := getModelKeyServerAPIFetchKeyResponseClass()
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResponse](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) StringAsResult(result objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("StringAsResult:"), result)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) ClearOneofValuesForResult() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("clearOneofValuesForResult"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) CopyTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) MergeFrom(from objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("mergeFrom:"), from)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) ReadFrom(from objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("readFrom:"), from)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) ResultAsString(string_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resultAsString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) WriteTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("writeTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) Error() IModelKeyServerAPIResultError {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("error"))
	return ModelKeyServerAPIResultErrorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) SetError(value IModelKeyServerAPIResultError) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setError:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) HasError() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasError"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) HasResult() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasResult"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) SetHasResult(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setHasResult:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) HasSuccess() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasSuccess"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) Result() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("result"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) SetResult(value int32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setResult:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) Success() IModelKeyServerAPIFetchKeyResult {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("success"))
	return ModelKeyServerAPIFetchKeyResultFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResponse) SetSuccess(value IModelKeyServerAPIFetchKeyResult) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSuccess:"), value)
}
