// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTStreamManager] class.
var (
	_DVTStreamManagerClass     DVTStreamManagerClass
	_DVTStreamManagerClassOnce sync.Once
)

func getDVTStreamManagerClass() DVTStreamManagerClass {
	_DVTStreamManagerClassOnce.Do(func() {
		_DVTStreamManagerClass = DVTStreamManagerClass{class: objc.GetClass("DVTStreamManager")}
	})
	return _DVTStreamManagerClass
}

// GetDVTStreamManagerClass returns the class object for DVTStreamManager.
func GetDVTStreamManagerClass() DVTStreamManagerClass {
	return getDVTStreamManagerClass()
}

type DVTStreamManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTStreamManagerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTStreamManagerClass) Alloc() DVTStreamManager {
	rv := objc.SendIfResponds[DVTStreamManager](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTStreamManager.CommitBufferSizeErrorDestructor]
//   - [DVTStreamManager.CommitError]
//   - [DVTStreamManager.CurrentStreamSize]
//   - [DVTStreamManager.Export]
//   - [DVTStreamManager.InitWithStream]
type DVTStreamManager struct {
	objectivec.Object
}

// DVTStreamManagerFromID constructs a [DVTStreamManager] from an objc.ID.
func DVTStreamManagerFromID(id objc.ID) DVTStreamManager {
	return DVTStreamManager{objectivec.Object{ID: id}}
}

// Ensure DVTStreamManager implements IDVTStreamManager.
var _ IDVTStreamManager = DVTStreamManager{}

// An interface definition for the [DVTStreamManager] class.
//
// # Methods
//
//   - [IDVTStreamManager.CommitBufferSizeErrorDestructor]
//   - [IDVTStreamManager.CommitError]
//   - [IDVTStreamManager.CurrentStreamSize]
//   - [IDVTStreamManager.Export]
//   - [IDVTStreamManager.InitWithStream]
type IDVTStreamManager interface {
	objectivec.IObject

	// Topic: Methods

	CommitBufferSizeErrorDestructor(commit unsafe.Pointer, size uint64, error_ *objc.ID, destructor VoidHandler) int64
	CommitError(commit objectivec.IObject) (int64, error)
	CurrentStreamSize() uint64
	Export() objectivec.IObject
	InitWithStream(stream objectivec.IObject) DVTStreamManager
}

// Init initializes the instance.
func (d DVTStreamManager) Init() DVTStreamManager {
	rv := objc.SendIfResponds[DVTStreamManager](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTStreamManager) Autorelease() DVTStreamManager {
	rv := objc.SendIfResponds[DVTStreamManager](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTStreamManager creates a new DVTStreamManager instance.
func NewDVTStreamManager() DVTStreamManager {
	class := getDVTStreamManagerClass()
	rv := objc.SendIfResponds[DVTStreamManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTStreamManagerWithStream(stream objectivec.IObject) DVTStreamManager {
	instance := getDVTStreamManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithStream:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTStreamManager{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithStream:"), stream)
	return DVTStreamManagerFromID(rv)
}

func (d DVTStreamManager) CommitBufferSizeErrorDestructor(commit unsafe.Pointer, size uint64, error_ *objc.ID, destructor VoidHandler) int64 {
	_block3, _cleanup3 := NewVoidBlock(destructor)
	defer _cleanup3()
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("commit:bufferSize:error:destructor:"), commit, size, error_, _block3)
	return rv
}
func (d DVTStreamManager) CommitError(commit objectivec.IObject) (int64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("commit:error:"), commit, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}
func (d DVTStreamManager) Export() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("export"))
	return objectivec.Object{ID: rv}
}
func (d DVTStreamManager) InitWithStream(stream objectivec.IObject) DVTStreamManager {
	rv := objc.SendIfResponds[DVTStreamManager](d.ID, objc.Sel("initWithStream:"), stream)
	return rv
}

func (d DVTStreamManager) CurrentStreamSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("currentStreamSize"))
	return rv
}

// CommitBufferSizeErrorDestructorSync is a synchronous wrapper around [DVTStreamManager.CommitBufferSizeErrorDestructor].
// It blocks until the completion handler fires or the context is cancelled.
func (d DVTStreamManager) CommitBufferSizeErrorDestructorSync(ctx context.Context, commit unsafe.Pointer, size uint64, error_ *objc.ID) error {
	done := objcresult.New(func(*struct{}) {})
	d.CommitBufferSizeErrorDestructor(commit, size, error_, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
