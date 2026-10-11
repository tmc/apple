// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportObjectFilter] class.
var (
	_SignpostSupportObjectFilterClass     SignpostSupportObjectFilterClass
	_SignpostSupportObjectFilterClassOnce sync.Once
)

func getSignpostSupportObjectFilterClass() SignpostSupportObjectFilterClass {
	_SignpostSupportObjectFilterClassOnce.Do(func() {
		_SignpostSupportObjectFilterClass = SignpostSupportObjectFilterClass{class: objc.GetClass("SignpostSupportObjectFilter")}
	})
	return _SignpostSupportObjectFilterClass
}

// GetSignpostSupportObjectFilterClass returns the class object for SignpostSupportObjectFilter.
func GetSignpostSupportObjectFilterClass() SignpostSupportObjectFilterClass {
	return getSignpostSupportObjectFilterClass()
}

type SignpostSupportObjectFilterClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportObjectFilterClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportObjectFilterClass) Alloc() SignpostSupportObjectFilter {
	rv := objc.SendIfResponds[SignpostSupportObjectFilter](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportObjectFilter.PassesObject]
//   - [SignpostSupportObjectFilter.InitWithFilterBlock]
//   - [SignpostSupportObjectFilter.FilterBlock]
type SignpostSupportObjectFilter struct {
	objectivec.Object
}

// SignpostSupportObjectFilterFromID constructs a [SignpostSupportObjectFilter] from an objc.ID.
func SignpostSupportObjectFilterFromID(id objc.ID) SignpostSupportObjectFilter {
	return SignpostSupportObjectFilter{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportObjectFilter implements ISignpostSupportObjectFilter.
var _ ISignpostSupportObjectFilter = SignpostSupportObjectFilter{}

// An interface definition for the [SignpostSupportObjectFilter] class.
//
// # Methods
//
//   - [ISignpostSupportObjectFilter.PassesObject]
//   - [ISignpostSupportObjectFilter.InitWithFilterBlock]
//   - [ISignpostSupportObjectFilter.FilterBlock]
type ISignpostSupportObjectFilter interface {
	objectivec.IObject

	// Topic: Methods

	PassesObject(object objectivec.IObject) bool
	InitWithFilterBlock(block unsafe.Pointer) SignpostSupportObjectFilter
	FilterBlock() unsafe.Pointer
}

// Init initializes the instance.
func (s SignpostSupportObjectFilter) Init() SignpostSupportObjectFilter {
	rv := objc.SendIfResponds[SignpostSupportObjectFilter](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportObjectFilter) Autorelease() SignpostSupportObjectFilter {
	rv := objc.SendIfResponds[SignpostSupportObjectFilter](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportObjectFilter creates a new SignpostSupportObjectFilter instance.
func NewSignpostSupportObjectFilter() SignpostSupportObjectFilter {
	class := getSignpostSupportObjectFilterClass()
	rv := objc.SendIfResponds[SignpostSupportObjectFilter](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostSupportObjectFilterWithFilterBlock(block unsafe.Pointer) SignpostSupportObjectFilter {
	instance := getSignpostSupportObjectFilterClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilterBlock:"), block)
	return SignpostSupportObjectFilterFromID(rv)
}

func (s SignpostSupportObjectFilter) PassesObject(object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("passesObject:"), object)
	return rv
}
func (s SignpostSupportObjectFilter) InitWithFilterBlock(block unsafe.Pointer) SignpostSupportObjectFilter {
	rv := objc.SendIfResponds[SignpostSupportObjectFilter](s.ID, objc.Sel("initWithFilterBlock:"), block)
	return rv
}

func (s SignpostSupportObjectFilter) FilterBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("filterBlock"))
	return rv
}
