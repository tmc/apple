// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [RemoteBundleLoader] class.
var (
	_RemoteBundleLoaderClass     RemoteBundleLoaderClass
	_RemoteBundleLoaderClassOnce sync.Once
)

func getRemoteBundleLoaderClass() RemoteBundleLoaderClass {
	_RemoteBundleLoaderClassOnce.Do(func() {
		_RemoteBundleLoaderClass = RemoteBundleLoaderClass{class: objc.GetClass("RemoteBundleLoader")}
	})
	return _RemoteBundleLoaderClass
}

// GetRemoteBundleLoaderClass returns the class object for RemoteBundleLoader.
func GetRemoteBundleLoaderClass() RemoteBundleLoaderClass {
	return getRemoteBundleLoaderClass()
}

type RemoteBundleLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RemoteBundleLoaderClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RemoteBundleLoaderClass) Alloc() RemoteBundleLoader {
	rv := objc.SendIfResponds[RemoteBundleLoader](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [RemoteBundleLoader._lookupFunctionAddresses]
//   - [RemoteBundleLoader.ScheduleLibraryLoadCallingArgumentsCallback]
//   - [RemoteBundleLoader.InitWithTask]
type RemoteBundleLoader struct {
	objectivec.Object
}

// RemoteBundleLoaderFromID constructs a [RemoteBundleLoader] from an objc.ID.
func RemoteBundleLoaderFromID(id objc.ID) RemoteBundleLoader {
	return RemoteBundleLoader{objectivec.Object{ID: id}}
}

// Ensure RemoteBundleLoader implements IRemoteBundleLoader.
var _ IRemoteBundleLoader = RemoteBundleLoader{}

// An interface definition for the [RemoteBundleLoader] class.
//
// # Methods
//
//   - [IRemoteBundleLoader._lookupFunctionAddresses]
//   - [IRemoteBundleLoader.ScheduleLibraryLoadCallingArgumentsCallback]
//   - [IRemoteBundleLoader.InitWithTask]
type IRemoteBundleLoader interface {
	objectivec.IObject

	// Topic: Methods

	_lookupFunctionAddresses(addresses CSTypeRef)
	ScheduleLibraryLoadCallingArgumentsCallback(load objectivec.IObject, calling objectivec.IObject, arguments objectivec.IObject, callback VoidHandler)
	InitWithTask(task uint32) RemoteBundleLoader
}

// Init initializes the instance.
func (r RemoteBundleLoader) Init() RemoteBundleLoader {
	rv := objc.SendIfResponds[RemoteBundleLoader](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RemoteBundleLoader) Autorelease() RemoteBundleLoader {
	rv := objc.SendIfResponds[RemoteBundleLoader](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRemoteBundleLoader creates a new RemoteBundleLoader instance.
func NewRemoteBundleLoader() RemoteBundleLoader {
	class := getRemoteBundleLoaderClass()
	rv := objc.SendIfResponds[RemoteBundleLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewRemoteBundleLoaderWithTask(task uint32) RemoteBundleLoader {
	instance := getRemoteBundleLoaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTask:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return RemoteBundleLoader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTask:"), task)
	return RemoteBundleLoaderFromID(rv)
}

func (r RemoteBundleLoader) _lookupFunctionAddresses(addresses CSTypeRef) {
	objc.SendIfResponds[struct{}](r.ID, objc.Sel("_lookupFunctionAddresses:"), addresses)
}

// LookupFunctionAddresses is an exported wrapper for the private method _lookupFunctionAddresses.
func (r RemoteBundleLoader) LookupFunctionAddresses(addresses CSTypeRef) error {
	if !objc.RespondsToSelector(r.ID, objc.Sel("_lookupFunctionAddresses:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_lookupFunctionAddresses:"}
		return err
	}
	r._lookupFunctionAddresses(addresses)
	return nil
}

// CanLookupFunctionAddresses reports whether the receiver responds to the private selector _lookupFunctionAddresses:.
func (r RemoteBundleLoader) CanLookupFunctionAddresses() bool {
	return objc.RespondsToSelector(r.ID, objc.Sel("_lookupFunctionAddresses:"))
}
func (r RemoteBundleLoader) ScheduleLibraryLoadCallingArgumentsCallback(load objectivec.IObject, calling objectivec.IObject, arguments objectivec.IObject, callback VoidHandler) {
	_block3, _cleanup3 := NewVoidBlock(callback)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](r.ID, objc.Sel("scheduleLibraryLoad:calling:arguments:callback:"), load, calling, arguments, _block3)
}
func (r RemoteBundleLoader) InitWithTask(task uint32) RemoteBundleLoader {
	rv := objc.SendIfResponds[RemoteBundleLoader](r.ID, objc.Sel("initWithTask:"), task)
	return rv
}

// ScheduleLibraryLoadCallingArgumentsCallbackSync is a synchronous wrapper around [RemoteBundleLoader.ScheduleLibraryLoadCallingArgumentsCallback].
// It blocks until the completion handler fires or the context is cancelled.
func (r RemoteBundleLoader) ScheduleLibraryLoadCallingArgumentsCallbackSync(ctx context.Context, load objectivec.IObject, calling objectivec.IObject, arguments objectivec.IObject) error {
	done := objcresult.New(func(*struct{}) {})
	r.ScheduleLibraryLoadCallingArgumentsCallback(load, calling, arguments, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
