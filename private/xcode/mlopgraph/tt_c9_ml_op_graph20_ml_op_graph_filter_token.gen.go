// Code generated from Apple documentation for mlopgraph. DO NOT EDIT.

package mlopgraph

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOpGraphFilterToken] class.
var (
	_MLOpGraphFilterTokenClass     MLOpGraphFilterTokenClass
	_MLOpGraphFilterTokenClassOnce sync.Once
)

func getMLOpGraphFilterTokenClass() MLOpGraphFilterTokenClass {
	_MLOpGraphFilterTokenClassOnce.Do(func() {
		_MLOpGraphFilterTokenClass = MLOpGraphFilterTokenClass{class: objc.GetClass("_TtC9MLOpGraph20MLOpGraphFilterToken")}
	})
	return _MLOpGraphFilterTokenClass
}

// GetMLOpGraphFilterTokenClass returns the class object for _TtC9MLOpGraph20MLOpGraphFilterToken.
func GetMLOpGraphFilterTokenClass() MLOpGraphFilterTokenClass {
	return getMLOpGraphFilterTokenClass()
}

type MLOpGraphFilterTokenClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLOpGraphFilterTokenClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLOpGraphFilterTokenClass) Alloc() MLOpGraphFilterToken {
	rv := objc.SendIfResponds[MLOpGraphFilterToken](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MLOpGraphFilterToken struct {
	objectivec.Object
}

// MLOpGraphFilterTokenFromID constructs a [MLOpGraphFilterToken] from an objc.ID.
func MLOpGraphFilterTokenFromID(id objc.ID) MLOpGraphFilterToken {
	return MLOpGraphFilterToken{objectivec.Object{ID: id}}
}

// NOTE: MLOpGraphFilterToken struct embeds objectivec.Object (parent type unavailable) but
// IMLOpGraphFilterToken embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MLOpGraphFilterToken] class.
type IMLOpGraphFilterToken interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MLOpGraphFilterToken) Init() MLOpGraphFilterToken {
	rv := objc.SendIfResponds[MLOpGraphFilterToken](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLOpGraphFilterToken) Autorelease() MLOpGraphFilterToken {
	rv := objc.SendIfResponds[MLOpGraphFilterToken](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLOpGraphFilterToken creates a new MLOpGraphFilterToken instance.
func NewMLOpGraphFilterToken() MLOpGraphFilterToken {
	class := getMLOpGraphFilterTokenClass()
	rv := objc.SendIfResponds[MLOpGraphFilterToken](objc.ID(class.class), objc.Sel("new"))
	return rv
}
