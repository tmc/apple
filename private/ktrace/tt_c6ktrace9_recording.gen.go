// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Recording] class.
var (
	_RecordingClass     RecordingClass
	_RecordingClassOnce sync.Once
)

func getRecordingClass() RecordingClass {
	_RecordingClassOnce.Do(func() {
		_RecordingClass = RecordingClass{class: objc.GetClass("_TtC6ktrace9Recording")}
	})
	return _RecordingClass
}

// GetRecordingClass returns the class object for _TtC6ktrace9Recording.
func GetRecordingClass() RecordingClass {
	return getRecordingClass()
}

type RecordingClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RecordingClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RecordingClass) Alloc() Recording {
	rv := objc.SendIfResponds[Recording](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type Recording struct {
	objectivec.Object
}

// RecordingFromID constructs a [Recording] from an objc.ID.
func RecordingFromID(id objc.ID) Recording {
	return Recording{objectivec.Object{ID: id}}
}

// NOTE: Recording struct embeds objectivec.Object (parent type unavailable) but
// IRecording embeds the parent interface; skip compile-time assertion.

// An interface definition for the [Recording] class.
type IRecording interface {
	objectivec.IObject
}

// Init initializes the instance.
func (r Recording) Init() Recording {
	rv := objc.SendIfResponds[Recording](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r Recording) Autorelease() Recording {
	rv := objc.SendIfResponds[Recording](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRecording creates a new Recording instance.
func NewRecording() Recording {
	class := getRecordingClass()
	rv := objc.SendIfResponds[Recording](objc.ID(class.class), objc.Sel("new"))
	return rv
}
