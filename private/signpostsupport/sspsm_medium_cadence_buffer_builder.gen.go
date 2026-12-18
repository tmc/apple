// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMMediumCadenceBufferBuilder] class.
var (
	_SSPSMMediumCadenceBufferBuilderClass     SSPSMMediumCadenceBufferBuilderClass
	_SSPSMMediumCadenceBufferBuilderClassOnce sync.Once
)

func getSSPSMMediumCadenceBufferBuilderClass() SSPSMMediumCadenceBufferBuilderClass {
	_SSPSMMediumCadenceBufferBuilderClassOnce.Do(func() {
		_SSPSMMediumCadenceBufferBuilderClass = SSPSMMediumCadenceBufferBuilderClass{class: objc.GetClass("SSPSMMediumCadenceBufferBuilder")}
	})
	return _SSPSMMediumCadenceBufferBuilderClass
}

// GetSSPSMMediumCadenceBufferBuilderClass returns the class object for SSPSMMediumCadenceBufferBuilder.
func GetSSPSMMediumCadenceBufferBuilderClass() SSPSMMediumCadenceBufferBuilderClass {
	return getSSPSMMediumCadenceBufferBuilderClass()
}

type SSPSMMediumCadenceBufferBuilderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMediumCadenceBufferBuilderClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMediumCadenceBufferBuilderClass) Alloc() SSPSMMediumCadenceBufferBuilder {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferBuilder](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SSPSMMediumCadenceBufferBuilder struct {
	objectivec.Object
}

// SSPSMMediumCadenceBufferBuilderFromID constructs a [SSPSMMediumCadenceBufferBuilder] from an objc.ID.
func SSPSMMediumCadenceBufferBuilderFromID(id objc.ID) SSPSMMediumCadenceBufferBuilder {
	return SSPSMMediumCadenceBufferBuilder{objectivec.Object{ID: id}}
}

// Ensure SSPSMMediumCadenceBufferBuilder implements ISSPSMMediumCadenceBufferBuilder.
var _ ISSPSMMediumCadenceBufferBuilder = SSPSMMediumCadenceBufferBuilder{}

// An interface definition for the [SSPSMMediumCadenceBufferBuilder] class.
type ISSPSMMediumCadenceBufferBuilder interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s SSPSMMediumCadenceBufferBuilder) Init() SSPSMMediumCadenceBufferBuilder {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferBuilder](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMediumCadenceBufferBuilder) Autorelease() SSPSMMediumCadenceBufferBuilder {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferBuilder](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMediumCadenceBufferBuilder creates a new SSPSMMediumCadenceBufferBuilder instance.
func NewSSPSMMediumCadenceBufferBuilder() SSPSMMediumCadenceBufferBuilder {
	class := getSSPSMMediumCadenceBufferBuilderClass()
	rv := objc.SendIfResponds[SSPSMMediumCadenceBufferBuilder](objc.ID(class.class), objc.Sel("new"))
	return rv
}
