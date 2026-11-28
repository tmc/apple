// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [UploadState] class.
var (
	_UploadStateClass     UploadStateClass
	_UploadStateClassOnce sync.Once
)

func getUploadStateClass() UploadStateClass {
	_UploadStateClassOnce.Do(func() {
		_UploadStateClass = UploadStateClass{class: objc.GetClass("_TtCC7Ganache15GanacheUploaderP33_766401207D12C17BFA923EAE39D6D0CB11UploadState")}
	})
	return _UploadStateClass
}

// GetUploadStateClass returns the class object for _TtCC7Ganache15GanacheUploaderP33_766401207D12C17BFA923EAE39D6D0CB11UploadState.
func GetUploadStateClass() UploadStateClass {
	return getUploadStateClass()
}

type UploadStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (uc UploadStateClass) Class() objc.Class {
	return uc.class
}

// Alloc allocates memory for a new instance of the class.
func (uc UploadStateClass) Alloc() UploadState {
	rv := objc.SendIfResponds[UploadState](objc.ID(uc.class), objc.Sel("alloc"))
	return rv
}

type UploadState struct {
	objectivec.Object
}

// UploadStateFromID constructs a [UploadState] from an objc.ID.
func UploadStateFromID(id objc.ID) UploadState {
	return UploadState{objectivec.Object{ID: id}}
}

// Ensure UploadState implements IUploadState.
var _ IUploadState = UploadState{}

// An interface definition for the [UploadState] class.
type IUploadState interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (u UploadState) Autorelease() UploadState {
	rv := objc.SendIfResponds[UploadState](u.ID, objc.Sel("autorelease"))
	return rv
}
