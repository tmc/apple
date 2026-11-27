// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ModelKeyServerAPIFetchKeyRequest] class.
var (
	_ModelKeyServerAPIFetchKeyRequestClass     ModelKeyServerAPIFetchKeyRequestClass
	_ModelKeyServerAPIFetchKeyRequestClassOnce sync.Once
)

func getModelKeyServerAPIFetchKeyRequestClass() ModelKeyServerAPIFetchKeyRequestClass {
	_ModelKeyServerAPIFetchKeyRequestClassOnce.Do(func() {
		_ModelKeyServerAPIFetchKeyRequestClass = ModelKeyServerAPIFetchKeyRequestClass{class: objc.GetClass("ModelKeyServerAPIFetchKeyRequest")}
	})
	return _ModelKeyServerAPIFetchKeyRequestClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetModelKeyServerAPIFetchKeyRequestClass returns the class object for ModelKeyServerAPIFetchKeyRequest.
func GetModelKeyServerAPIFetchKeyRequestClass() ModelKeyServerAPIFetchKeyRequestClass {
	return getModelKeyServerAPIFetchKeyRequestClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type ModelKeyServerAPIFetchKeyRequestClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc ModelKeyServerAPIFetchKeyRequestClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc ModelKeyServerAPIFetchKeyRequestClass) Alloc() ModelKeyServerAPIFetchKeyRequest {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyRequest](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [ModelKeyServerAPIFetchKeyRequest.CopyTo]
//   - [ModelKeyServerAPIFetchKeyRequest.DictionaryRepresentation]
//   - [ModelKeyServerAPIFetchKeyRequest.HasKeyId]
//   - [ModelKeyServerAPIFetchKeyRequest.HasRawRequest]
//   - [ModelKeyServerAPIFetchKeyRequest.SetHasRawRequest]
//   - [ModelKeyServerAPIFetchKeyRequest.HasSignedKeyRequest]
//   - [ModelKeyServerAPIFetchKeyRequest.HasTeamId]
//   - [ModelKeyServerAPIFetchKeyRequest.KeyId]
//   - [ModelKeyServerAPIFetchKeyRequest.SetKeyId]
//   - [ModelKeyServerAPIFetchKeyRequest.MergeFrom]
//   - [ModelKeyServerAPIFetchKeyRequest.RawRequest]
//   - [ModelKeyServerAPIFetchKeyRequest.SetRawRequest]
//   - [ModelKeyServerAPIFetchKeyRequest.ReadFrom]
//   - [ModelKeyServerAPIFetchKeyRequest.SignedKeyRequest]
//   - [ModelKeyServerAPIFetchKeyRequest.SetSignedKeyRequest]
//   - [ModelKeyServerAPIFetchKeyRequest.TeamId]
//   - [ModelKeyServerAPIFetchKeyRequest.SetTeamId]
//   - [ModelKeyServerAPIFetchKeyRequest.WriteTo]
type ModelKeyServerAPIFetchKeyRequest struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelKeyServerAPIFetchKeyRequestFromID constructs a [ModelKeyServerAPIFetchKeyRequest] from an objc.ID.
func ModelKeyServerAPIFetchKeyRequestFromID(id objc.ID) ModelKeyServerAPIFetchKeyRequest {
	return ModelKeyServerAPIFetchKeyRequest{objectivec.Object{ID: id}}
}

// NOTE: ModelKeyServerAPIFetchKeyRequest embeds objectivec.Object because the parent type is
// unavailable, but IModelKeyServerAPIFetchKeyRequest embeds IPBRequest, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [ModelKeyServerAPIFetchKeyRequest] class.
//
// # Methods
//
//   - [IModelKeyServerAPIFetchKeyRequest.CopyTo]
//   - [IModelKeyServerAPIFetchKeyRequest.DictionaryRepresentation]
//   - [IModelKeyServerAPIFetchKeyRequest.HasKeyId]
//   - [IModelKeyServerAPIFetchKeyRequest.HasRawRequest]
//   - [IModelKeyServerAPIFetchKeyRequest.SetHasRawRequest]
//   - [IModelKeyServerAPIFetchKeyRequest.HasSignedKeyRequest]
//   - [IModelKeyServerAPIFetchKeyRequest.HasTeamId]
//   - [IModelKeyServerAPIFetchKeyRequest.KeyId]
//   - [IModelKeyServerAPIFetchKeyRequest.SetKeyId]
//   - [IModelKeyServerAPIFetchKeyRequest.MergeFrom]
//   - [IModelKeyServerAPIFetchKeyRequest.RawRequest]
//   - [IModelKeyServerAPIFetchKeyRequest.SetRawRequest]
//   - [IModelKeyServerAPIFetchKeyRequest.ReadFrom]
//   - [IModelKeyServerAPIFetchKeyRequest.SignedKeyRequest]
//   - [IModelKeyServerAPIFetchKeyRequest.SetSignedKeyRequest]
//   - [IModelKeyServerAPIFetchKeyRequest.TeamId]
//   - [IModelKeyServerAPIFetchKeyRequest.SetTeamId]
//   - [IModelKeyServerAPIFetchKeyRequest.WriteTo]
type IModelKeyServerAPIFetchKeyRequest interface {
	IPBRequest

	// Topic: Methods

	CopyTo(to objectivec.IObject)
	DictionaryRepresentation() objectivec.IObject
	HasKeyId() bool
	HasRawRequest() bool
	SetHasRawRequest(value bool)
	HasSignedKeyRequest() bool
	HasTeamId() bool
	KeyId() string
	SetKeyId(value string)
	MergeFrom(from objectivec.IObject)
	RawRequest() bool
	SetRawRequest(value bool)
	ReadFrom(from objectivec.IObject) bool
	SignedKeyRequest() foundation.NSData
	SetSignedKeyRequest(value foundation.NSData)
	TeamId() string
	SetTeamId(value string)
	WriteTo(to objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m ModelKeyServerAPIFetchKeyRequest) Init() ModelKeyServerAPIFetchKeyRequest {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyRequest](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m ModelKeyServerAPIFetchKeyRequest) Autorelease() ModelKeyServerAPIFetchKeyRequest {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyRequest](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewModelKeyServerAPIFetchKeyRequest creates a new ModelKeyServerAPIFetchKeyRequest instance.
func NewModelKeyServerAPIFetchKeyRequest() ModelKeyServerAPIFetchKeyRequest {
	class := getModelKeyServerAPIFetchKeyRequestClass()
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) CopyTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) MergeFrom(from objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("mergeFrom:"), from)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) ReadFrom(from objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("readFrom:"), from)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) WriteTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("writeTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) HasKeyId() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasKeyId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) HasRawRequest() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasRawRequest"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) SetHasRawRequest(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setHasRawRequest:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) HasSignedKeyRequest() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasSignedKeyRequest"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) HasTeamId() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasTeamId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) KeyId() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("keyId"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) SetKeyId(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setKeyId:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) RawRequest() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("rawRequest"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) SetRawRequest(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRawRequest:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) SignedKeyRequest() foundation.NSData {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("signedKeyRequest"))
	return foundation.NSDataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) SetSignedKeyRequest(value foundation.NSData) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSignedKeyRequest:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) TeamId() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("teamId"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyRequest) SetTeamId(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTeamId:"), objc.String(value))
}
