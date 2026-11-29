// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ModelKeyServerAPIFetchKeyResult] class.
var (
	_ModelKeyServerAPIFetchKeyResultClass     ModelKeyServerAPIFetchKeyResultClass
	_ModelKeyServerAPIFetchKeyResultClassOnce sync.Once
)

func getModelKeyServerAPIFetchKeyResultClass() ModelKeyServerAPIFetchKeyResultClass {
	_ModelKeyServerAPIFetchKeyResultClassOnce.Do(func() {
		_ModelKeyServerAPIFetchKeyResultClass = ModelKeyServerAPIFetchKeyResultClass{class: objc.GetClass("ModelKeyServerAPIFetchKeyResult")}
	})
	return _ModelKeyServerAPIFetchKeyResultClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetModelKeyServerAPIFetchKeyResultClass returns the class object for ModelKeyServerAPIFetchKeyResult.
func GetModelKeyServerAPIFetchKeyResultClass() ModelKeyServerAPIFetchKeyResultClass {
	return getModelKeyServerAPIFetchKeyResultClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type ModelKeyServerAPIFetchKeyResultClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc ModelKeyServerAPIFetchKeyResultClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc ModelKeyServerAPIFetchKeyResultClass) Alloc() ModelKeyServerAPIFetchKeyResult {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResult](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [ModelKeyServerAPIFetchKeyResult.StringAsKey]
//   - [ModelKeyServerAPIFetchKeyResult.ClearOneofValuesForKey]
//   - [ModelKeyServerAPIFetchKeyResult.CopyTo]
//   - [ModelKeyServerAPIFetchKeyResult.DictionaryRepresentation]
//   - [ModelKeyServerAPIFetchKeyResult.HasKey]
//   - [ModelKeyServerAPIFetchKeyResult.SetHasKey]
//   - [ModelKeyServerAPIFetchKeyResult.HasKeyId]
//   - [ModelKeyServerAPIFetchKeyResult.HasModelName]
//   - [ModelKeyServerAPIFetchKeyResult.HasRawKey]
//   - [ModelKeyServerAPIFetchKeyResult.HasSignedKey]
//   - [ModelKeyServerAPIFetchKeyResult.HasTeamId]
//   - [ModelKeyServerAPIFetchKeyResult.Key]
//   - [ModelKeyServerAPIFetchKeyResult.SetKey]
//   - [ModelKeyServerAPIFetchKeyResult.KeyAsString]
//   - [ModelKeyServerAPIFetchKeyResult.KeyId]
//   - [ModelKeyServerAPIFetchKeyResult.SetKeyId]
//   - [ModelKeyServerAPIFetchKeyResult.MergeFrom]
//   - [ModelKeyServerAPIFetchKeyResult.ModelName]
//   - [ModelKeyServerAPIFetchKeyResult.SetModelName]
//   - [ModelKeyServerAPIFetchKeyResult.RawKey]
//   - [ModelKeyServerAPIFetchKeyResult.SetRawKey]
//   - [ModelKeyServerAPIFetchKeyResult.ReadFrom]
//   - [ModelKeyServerAPIFetchKeyResult.SignedKey]
//   - [ModelKeyServerAPIFetchKeyResult.SetSignedKey]
//   - [ModelKeyServerAPIFetchKeyResult.TeamId]
//   - [ModelKeyServerAPIFetchKeyResult.SetTeamId]
//   - [ModelKeyServerAPIFetchKeyResult.WriteTo]
type ModelKeyServerAPIFetchKeyResult struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelKeyServerAPIFetchKeyResultFromID constructs a [ModelKeyServerAPIFetchKeyResult] from an objc.ID.
func ModelKeyServerAPIFetchKeyResultFromID(id objc.ID) ModelKeyServerAPIFetchKeyResult {
	return ModelKeyServerAPIFetchKeyResult{objectivec.Object{ID: id}}
}

// NOTE: ModelKeyServerAPIFetchKeyResult embeds objectivec.Object because the parent type is
// unavailable, but IModelKeyServerAPIFetchKeyResult embeds IPBCodable, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [ModelKeyServerAPIFetchKeyResult] class.
//
// # Methods
//
//   - [IModelKeyServerAPIFetchKeyResult.StringAsKey]
//   - [IModelKeyServerAPIFetchKeyResult.ClearOneofValuesForKey]
//   - [IModelKeyServerAPIFetchKeyResult.CopyTo]
//   - [IModelKeyServerAPIFetchKeyResult.DictionaryRepresentation]
//   - [IModelKeyServerAPIFetchKeyResult.HasKey]
//   - [IModelKeyServerAPIFetchKeyResult.SetHasKey]
//   - [IModelKeyServerAPIFetchKeyResult.HasKeyId]
//   - [IModelKeyServerAPIFetchKeyResult.HasModelName]
//   - [IModelKeyServerAPIFetchKeyResult.HasRawKey]
//   - [IModelKeyServerAPIFetchKeyResult.HasSignedKey]
//   - [IModelKeyServerAPIFetchKeyResult.HasTeamId]
//   - [IModelKeyServerAPIFetchKeyResult.Key]
//   - [IModelKeyServerAPIFetchKeyResult.SetKey]
//   - [IModelKeyServerAPIFetchKeyResult.KeyAsString]
//   - [IModelKeyServerAPIFetchKeyResult.KeyId]
//   - [IModelKeyServerAPIFetchKeyResult.SetKeyId]
//   - [IModelKeyServerAPIFetchKeyResult.MergeFrom]
//   - [IModelKeyServerAPIFetchKeyResult.ModelName]
//   - [IModelKeyServerAPIFetchKeyResult.SetModelName]
//   - [IModelKeyServerAPIFetchKeyResult.RawKey]
//   - [IModelKeyServerAPIFetchKeyResult.SetRawKey]
//   - [IModelKeyServerAPIFetchKeyResult.ReadFrom]
//   - [IModelKeyServerAPIFetchKeyResult.SignedKey]
//   - [IModelKeyServerAPIFetchKeyResult.SetSignedKey]
//   - [IModelKeyServerAPIFetchKeyResult.TeamId]
//   - [IModelKeyServerAPIFetchKeyResult.SetTeamId]
//   - [IModelKeyServerAPIFetchKeyResult.WriteTo]
type IModelKeyServerAPIFetchKeyResult interface {
	IPBCodable

	// Topic: Methods

	StringAsKey(key objectivec.IObject) int32
	ClearOneofValuesForKey()
	CopyTo(to objectivec.IObject)
	DictionaryRepresentation() objectivec.IObject
	HasKey() bool
	SetHasKey(value bool)
	HasKeyId() bool
	HasModelName() bool
	HasRawKey() bool
	HasSignedKey() bool
	HasTeamId() bool
	Key() int32
	SetKey(value int32)
	KeyAsString(string_ int32) objectivec.IObject
	KeyId() string
	SetKeyId(value string)
	MergeFrom(from objectivec.IObject)
	ModelName() string
	SetModelName(value string)
	RawKey() IModelKeyServerAPIRawKey
	SetRawKey(value IModelKeyServerAPIRawKey)
	ReadFrom(from objectivec.IObject) bool
	SignedKey() IModelKeyServerAPISignedKey
	SetSignedKey(value IModelKeyServerAPISignedKey)
	TeamId() string
	SetTeamId(value string)
	WriteTo(to objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m ModelKeyServerAPIFetchKeyResult) Init() ModelKeyServerAPIFetchKeyResult {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResult](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m ModelKeyServerAPIFetchKeyResult) Autorelease() ModelKeyServerAPIFetchKeyResult {
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResult](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewModelKeyServerAPIFetchKeyResult creates a new ModelKeyServerAPIFetchKeyResult instance.
func NewModelKeyServerAPIFetchKeyResult() ModelKeyServerAPIFetchKeyResult {
	class := getModelKeyServerAPIFetchKeyResultClass()
	rv := objc.SendIfResponds[ModelKeyServerAPIFetchKeyResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) StringAsKey(key objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("StringAsKey:"), key)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) ClearOneofValuesForKey() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("clearOneofValuesForKey"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) CopyTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("copyTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) KeyAsString(string_ int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("keyAsString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) MergeFrom(from objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("mergeFrom:"), from)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) ReadFrom(from objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("readFrom:"), from)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) WriteTo(to objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("writeTo:"), to)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) HasKey() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasKey"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SetHasKey(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setHasKey:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) HasKeyId() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasKeyId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) HasModelName() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasModelName"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) HasRawKey() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasRawKey"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) HasSignedKey() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasSignedKey"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) HasTeamId() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasTeamId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) Key() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("key"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SetKey(value int32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setKey:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) KeyId() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("keyId"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SetKeyId(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setKeyId:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) ModelName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SetModelName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) RawKey() IModelKeyServerAPIRawKey {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("rawKey"))
	return ModelKeyServerAPIRawKeyFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SetRawKey(value IModelKeyServerAPIRawKey) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRawKey:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SignedKey() IModelKeyServerAPISignedKey {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("signedKey"))
	return ModelKeyServerAPISignedKeyFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SetSignedKey(value IModelKeyServerAPISignedKey) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSignedKey:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) TeamId() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("teamId"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m ModelKeyServerAPIFetchKeyResult) SetTeamId(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTeamId:"), objc.String(value))
}
