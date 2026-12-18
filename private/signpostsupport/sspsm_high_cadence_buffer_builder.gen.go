// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMHighCadenceBufferBuilder] class.
var (
	_SSPSMHighCadenceBufferBuilderClass     SSPSMHighCadenceBufferBuilderClass
	_SSPSMHighCadenceBufferBuilderClassOnce sync.Once
)

func getSSPSMHighCadenceBufferBuilderClass() SSPSMHighCadenceBufferBuilderClass {
	_SSPSMHighCadenceBufferBuilderClassOnce.Do(func() {
		_SSPSMHighCadenceBufferBuilderClass = SSPSMHighCadenceBufferBuilderClass{class: objc.GetClass("SSPSMHighCadenceBufferBuilder")}
	})
	return _SSPSMHighCadenceBufferBuilderClass
}

// GetSSPSMHighCadenceBufferBuilderClass returns the class object for SSPSMHighCadenceBufferBuilder.
func GetSSPSMHighCadenceBufferBuilderClass() SSPSMHighCadenceBufferBuilderClass {
	return getSSPSMHighCadenceBufferBuilderClass()
}

type SSPSMHighCadenceBufferBuilderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMHighCadenceBufferBuilderClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMHighCadenceBufferBuilderClass) Alloc() SSPSMHighCadenceBufferBuilder {
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferBuilder](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SSPSMHighCadenceBufferBuilder struct {
	objectivec.Object
}

// SSPSMHighCadenceBufferBuilderFromID constructs a [SSPSMHighCadenceBufferBuilder] from an objc.ID.
func SSPSMHighCadenceBufferBuilderFromID(id objc.ID) SSPSMHighCadenceBufferBuilder {
	return SSPSMHighCadenceBufferBuilder{objectivec.Object{ID: id}}
}

// Ensure SSPSMHighCadenceBufferBuilder implements ISSPSMHighCadenceBufferBuilder.
var _ ISSPSMHighCadenceBufferBuilder = SSPSMHighCadenceBufferBuilder{}

// An interface definition for the [SSPSMHighCadenceBufferBuilder] class.
type ISSPSMHighCadenceBufferBuilder interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s SSPSMHighCadenceBufferBuilder) Init() SSPSMHighCadenceBufferBuilder {
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferBuilder](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMHighCadenceBufferBuilder) Autorelease() SSPSMHighCadenceBufferBuilder {
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferBuilder](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMHighCadenceBufferBuilder creates a new SSPSMHighCadenceBufferBuilder instance.
func NewSSPSMHighCadenceBufferBuilder() SSPSMHighCadenceBufferBuilder {
	class := getSSPSMHighCadenceBufferBuilderClass()
	rv := objc.SendIfResponds[SSPSMHighCadenceBufferBuilder](objc.ID(class.class), objc.Sel("new"))
	return rv
}
