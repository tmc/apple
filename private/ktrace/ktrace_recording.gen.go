// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [KtraceRecording] class.
var (
	_KtraceRecordingClass     KtraceRecordingClass
	_KtraceRecordingClassOnce sync.Once
)

func getKtraceRecordingClass() KtraceRecordingClass {
	_KtraceRecordingClassOnce.Do(func() {
		_KtraceRecordingClass = KtraceRecordingClass{class: objc.GetClass("ktrace.Recording")}
	})
	return _KtraceRecordingClass
}

// GetKtraceRecordingClass returns the class object for ktrace.Recording.
func GetKtraceRecordingClass() KtraceRecordingClass {
	return getKtraceRecordingClass()
}

type KtraceRecordingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (kc KtraceRecordingClass) Class() objc.Class {
	return kc.class
}

// Alloc allocates memory for a new instance of the class.
func (kc KtraceRecordingClass) Alloc() KtraceRecording {
	rv := objc.SendIfResponds[KtraceRecording](objc.ID(kc.class), objc.Sel("alloc"))
	return rv
}

type KtraceRecording struct {
	objectivec.Object
}

// KtraceRecordingFromID constructs a [KtraceRecording] from an objc.ID.
func KtraceRecordingFromID(id objc.ID) KtraceRecording {
	return KtraceRecording{objectivec.Object{ID: id}}
}

// Ensure KtraceRecording implements IKtraceRecording.
var _ IKtraceRecording = KtraceRecording{}

// An interface definition for the [KtraceRecording] class.
type IKtraceRecording interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (k KtraceRecording) Autorelease() KtraceRecording {
	rv := objc.SendIfResponds[KtraceRecording](k.ID, objc.Sel("autorelease"))
	return rv
}
