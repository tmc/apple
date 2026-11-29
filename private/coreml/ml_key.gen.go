// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLKey] class.
var (
	_MLKeyClass     MLKeyClass
	_MLKeyClassOnce sync.Once
)

func getMLKeyClass() MLKeyClass {
	_MLKeyClassOnce.Do(func() {
		_MLKeyClass = MLKeyClass{class: objc.GetClass("MLKey")}
	})
	return _MLKeyClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLKeyClass returns the class object for MLKey.
func GetMLKeyClass() MLKeyClass {
	return getMLKeyClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLKeyClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLKeyClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLKey extends [publicapi.MLKey] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLKey{MLKey: x}
//
// # Methods
//
//   - [MLKey.DeletingPrefixingScope]
//   - [MLKey.HasGlobalScope]
//   - [MLKey.HasSameNameAsKey]
//   - [MLKey.ScopedTo]
//   - [MLKey.InitWithKeyName]
//   - [MLKey.InitWithKeyNameScope]
type MLKey struct {
	publicapi.MLKey
}

var _ publicapi.IMLKey = MLKey{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLKey) DeletingPrefixingScope(scope objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("deletingPrefixingScope:"), scope)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLKey) HasGlobalScope() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGlobalScope"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLKey) HasSameNameAsKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasSameNameAsKey:"), key)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLKey) ScopedTo(to objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("scopedTo:"), to)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLKey) InitWithKeyName(name objectivec.IObject) publicapi.MLKey {
	rv := objc.SendIfResponds[publicapi.MLKey](m.ID, objc.Sel("initWithKeyName:"), name)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLKey) InitWithKeyNameScope(name objectivec.IObject, scope objectivec.IObject) publicapi.MLKey {
	rv := objc.SendIfResponds[publicapi.MLKey](m.ID, objc.Sel("initWithKeyName:scope:"), name, scope)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLKeyClass MLKeyClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLKeyClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}
