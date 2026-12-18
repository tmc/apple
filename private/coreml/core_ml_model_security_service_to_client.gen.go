// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLModelSecurityServiceToClient] class.
var (
	_CoreMLModelSecurityServiceToClientClass     CoreMLModelSecurityServiceToClientClass
	_CoreMLModelSecurityServiceToClientClassOnce sync.Once
)

func getCoreMLModelSecurityServiceToClientClass() CoreMLModelSecurityServiceToClientClass {
	_CoreMLModelSecurityServiceToClientClassOnce.Do(func() {
		_CoreMLModelSecurityServiceToClientClass = CoreMLModelSecurityServiceToClientClass{class: objc.GetClass("CoreMLModelSecurityServiceToClient")}
	})
	return _CoreMLModelSecurityServiceToClientClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLModelSecurityServiceToClientClass returns the class object for CoreMLModelSecurityServiceToClient.
func GetCoreMLModelSecurityServiceToClientClass() CoreMLModelSecurityServiceToClientClass {
	return getCoreMLModelSecurityServiceToClientClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLModelSecurityServiceToClientClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLModelSecurityServiceToClientClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLModelSecurityServiceToClientClass) Alloc() CoreMLModelSecurityServiceToClient {
	rv := objc.SendIfResponds[CoreMLModelSecurityServiceToClient](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [CoreMLModelSecurityServiceToClient.ClientFeatureNamesWithReply]
//   - [CoreMLModelSecurityServiceToClient.ClientFeatureValueForNameUniqueKeyForProviderWithReply]
//   - [CoreMLModelSecurityServiceToClient.FeatureProviderCount]
//   - [CoreMLModelSecurityServiceToClient.SetFeatureProviderCount]
//   - [CoreMLModelSecurityServiceToClient.FeatureProviderMap]
//   - [CoreMLModelSecurityServiceToClient.SetFeatureProviderMap]
//   - [CoreMLModelSecurityServiceToClient.ServiceToClientQueue]
//   - [CoreMLModelSecurityServiceToClient.SetServiceToClientQueue]
type CoreMLModelSecurityServiceToClient struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLModelSecurityServiceToClientFromID constructs a [CoreMLModelSecurityServiceToClient] from an objc.ID.
func CoreMLModelSecurityServiceToClientFromID(id objc.ID) CoreMLModelSecurityServiceToClient {
	return CoreMLModelSecurityServiceToClient{objectivec.Object{ID: id}}
}

// Ensure CoreMLModelSecurityServiceToClient implements ICoreMLModelSecurityServiceToClient.
var _ ICoreMLModelSecurityServiceToClient = CoreMLModelSecurityServiceToClient{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLModelSecurityServiceToClient] class.
//
// # Methods
//
//   - [ICoreMLModelSecurityServiceToClient.ClientFeatureNamesWithReply]
//   - [ICoreMLModelSecurityServiceToClient.ClientFeatureValueForNameUniqueKeyForProviderWithReply]
//   - [ICoreMLModelSecurityServiceToClient.FeatureProviderCount]
//   - [ICoreMLModelSecurityServiceToClient.SetFeatureProviderCount]
//   - [ICoreMLModelSecurityServiceToClient.FeatureProviderMap]
//   - [ICoreMLModelSecurityServiceToClient.SetFeatureProviderMap]
//   - [ICoreMLModelSecurityServiceToClient.ServiceToClientQueue]
//   - [ICoreMLModelSecurityServiceToClient.SetServiceToClientQueue]
type ICoreMLModelSecurityServiceToClient interface {
	objectivec.IObject

	// Topic: Methods

	ClientFeatureNamesWithReply(names objectivec.IObject, reply VoidHandler)
	ClientFeatureValueForNameUniqueKeyForProviderWithReply(name objectivec.IObject, provider objectivec.IObject, reply VoidHandler)
	FeatureProviderCount() foundation.INSCountedSet
	SetFeatureProviderCount(value foundation.INSCountedSet)
	FeatureProviderMap() foundation.INSDictionary
	SetFeatureProviderMap(value foundation.INSDictionary)
	ServiceToClientQueue() objectivec.Object
	SetServiceToClientQueue(value objectivec.Object)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLModelSecurityServiceToClient) Init() CoreMLModelSecurityServiceToClient {
	rv := objc.SendIfResponds[CoreMLModelSecurityServiceToClient](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLModelSecurityServiceToClient) Autorelease() CoreMLModelSecurityServiceToClient {
	rv := objc.SendIfResponds[CoreMLModelSecurityServiceToClient](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLModelSecurityServiceToClient creates a new CoreMLModelSecurityServiceToClient instance.
func NewCoreMLModelSecurityServiceToClient() CoreMLModelSecurityServiceToClient {
	class := getCoreMLModelSecurityServiceToClientClass()
	rv := objc.SendIfResponds[CoreMLModelSecurityServiceToClient](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) ClientFeatureNamesWithReply(names objectivec.IObject, reply VoidHandler) {
	_block1, _cleanup1 := NewVoidBlock(reply)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("clientFeatureNames:withReply:"), names, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) ClientFeatureValueForNameUniqueKeyForProviderWithReply(name objectivec.IObject, provider objectivec.IObject, reply VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(reply)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("clientFeatureValueForName:uniqueKeyForProvider:withReply:"), name, provider, _block2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) FeatureProviderCount() foundation.INSCountedSet {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("featureProviderCount"))
	return foundation.NSCountedSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) SetFeatureProviderCount(value foundation.INSCountedSet) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFeatureProviderCount:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) FeatureProviderMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("featureProviderMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) SetFeatureProviderMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFeatureProviderMap:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) ServiceToClientQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("serviceToClientQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLModelSecurityServiceToClient) SetServiceToClientQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setServiceToClientQueue:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ClientFeatureNamesWithReplySync is a synchronous wrapper around [CoreMLModelSecurityServiceToClient.ClientFeatureNamesWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (c CoreMLModelSecurityServiceToClient) ClientFeatureNamesWithReplySync(ctx context.Context, names objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	c.ClientFeatureNamesWithReply(names, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ClientFeatureValueForNameUniqueKeyForProviderWithReplySync is a synchronous wrapper around [CoreMLModelSecurityServiceToClient.ClientFeatureValueForNameUniqueKeyForProviderWithReply].
// It blocks until the completion handler fires or the context is cancelled.
func (c CoreMLModelSecurityServiceToClient) ClientFeatureValueForNameUniqueKeyForProviderWithReplySync(ctx context.Context, name objectivec.IObject, provider objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	c.ClientFeatureValueForNameUniqueKeyForProviderWithReply(name, provider, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
