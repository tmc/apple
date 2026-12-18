// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PKGCoreUIWork] class.
var (
	_PKGCoreUIWorkClass     PKGCoreUIWorkClass
	_PKGCoreUIWorkClassOnce sync.Once
)

func getPKGCoreUIWorkClass() PKGCoreUIWorkClass {
	_PKGCoreUIWorkClassOnce.Do(func() {
		_PKGCoreUIWorkClass = PKGCoreUIWorkClass{class: objc.GetClass("PKGCoreUIWork")}
	})
	return _PKGCoreUIWorkClass
}

// GetPKGCoreUIWorkClass returns the class object for PKGCoreUIWork.
func GetPKGCoreUIWorkClass() PKGCoreUIWorkClass {
	return getPKGCoreUIWorkClass()
}

type PKGCoreUIWorkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PKGCoreUIWorkClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PKGCoreUIWorkClass) Alloc() PKGCoreUIWork {
	rv := objc.SendIfResponds[PKGCoreUIWork](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PKGCoreUIWork.SetMainThreadWork]
//   - [PKGCoreUIWork.SetRendererWork]
type PKGCoreUIWork struct {
	objectivec.Object
}

// PKGCoreUIWorkFromID constructs a [PKGCoreUIWork] from an objc.ID.
func PKGCoreUIWorkFromID(id objc.ID) PKGCoreUIWork {
	return PKGCoreUIWork{objectivec.Object{ID: id}}
}

// Ensure PKGCoreUIWork implements IPKGCoreUIWork.
var _ IPKGCoreUIWork = PKGCoreUIWork{}

// An interface definition for the [PKGCoreUIWork] class.
//
// # Methods
//
//   - [IPKGCoreUIWork.SetMainThreadWork]
//   - [IPKGCoreUIWork.SetRendererWork]
type IPKGCoreUIWork interface {
	objectivec.IObject

	// Topic: Methods

	SetMainThreadWork(work VoidHandler)
	SetRendererWork(work VoidHandler)
}

// Init initializes the instance.
func (p PKGCoreUIWork) Init() PKGCoreUIWork {
	rv := objc.SendIfResponds[PKGCoreUIWork](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PKGCoreUIWork) Autorelease() PKGCoreUIWork {
	rv := objc.SendIfResponds[PKGCoreUIWork](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPKGCoreUIWork creates a new PKGCoreUIWork instance.
func NewPKGCoreUIWork() PKGCoreUIWork {
	class := getPKGCoreUIWorkClass()
	rv := objc.SendIfResponds[PKGCoreUIWork](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PKGCoreUIWork) SetMainThreadWork(work VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(work)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setMainThreadWork:"), _block0)
}
func (p PKGCoreUIWork) SetRendererWork(work VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(work)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRendererWork:"), _block0)
}

// SetMainThreadWorkSync is a synchronous wrapper around [PKGCoreUIWork.SetMainThreadWork].
// It blocks until the completion handler fires or the context is cancelled.
func (p PKGCoreUIWork) SetMainThreadWorkSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.SetMainThreadWork(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRendererWorkSync is a synchronous wrapper around [PKGCoreUIWork.SetRendererWork].
// It blocks until the completion handler fires or the context is cancelled.
func (p PKGCoreUIWork) SetRendererWorkSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.SetRendererWork(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
