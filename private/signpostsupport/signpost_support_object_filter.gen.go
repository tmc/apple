// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"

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
//   - [SignpostSupportObjectFilter.FilterBlock]
//   - [SignpostSupportObjectFilter.PassesObject]
//   - [SignpostSupportObjectFilter.InitWithFilterBlock]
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
//   - [ISignpostSupportObjectFilter.FilterBlock]
//   - [ISignpostSupportObjectFilter.PassesObject]
//   - [ISignpostSupportObjectFilter.InitWithFilterBlock]
type ISignpostSupportObjectFilter interface {
	objectivec.IObject

	// Topic: Methods

	FilterBlock() VoidHandler
	PassesObject(object objectivec.IObject) bool
	InitWithFilterBlock(block VoidHandler) SignpostSupportObjectFilter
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

func (s SignpostSupportObjectFilter) PassesObject(object objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("passesObject:"), object)
	return rv
}
func (s SignpostSupportObjectFilter) InitWithFilterBlock(block VoidHandler) SignpostSupportObjectFilter {
	_block0, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[SignpostSupportObjectFilter](s.ID, objc.Sel("initWithFilterBlock:"), _block0)
	return rv
}

func (s SignpostSupportObjectFilter) FilterBlock() VoidHandler {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("filterBlock"))
	_ = rv
	return nil
}

// InitWithFilterBlockSync is a synchronous wrapper around [SignpostSupportObjectFilter.InitWithFilterBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostSupportObjectFilter) InitWithFilterBlockSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	s.InitWithFilterBlock(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
