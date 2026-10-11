// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTUnarchiver] class.
var (
	_GTUnarchiverClass     GTUnarchiverClass
	_GTUnarchiverClassOnce sync.Once
)

func getGTUnarchiverClass() GTUnarchiverClass {
	_GTUnarchiverClassOnce.Do(func() {
		_GTUnarchiverClass = GTUnarchiverClass{class: objc.GetClass("GTUnarchiver")}
	})
	return _GTUnarchiverClass
}

// GetGTUnarchiverClass returns the class object for GTUnarchiver.
func GetGTUnarchiverClass() GTUnarchiverClass {
	return getGTUnarchiverClass()
}

type GTUnarchiverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTUnarchiverClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTUnarchiverClass) Alloc() GTUnarchiver {
	rv := objc.SendIfResponds[GTUnarchiver](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTUnarchiver struct {
	objectivec.Object
}

// GTUnarchiverFromID constructs a [GTUnarchiver] from an objc.ID.
func GTUnarchiverFromID(id objc.ID) GTUnarchiver {
	return GTUnarchiver{objectivec.Object{ID: id}}
}

// Ensure GTUnarchiver implements IGTUnarchiver.
var _ IGTUnarchiver = GTUnarchiver{}

// An interface definition for the [GTUnarchiver] class.
type IGTUnarchiver interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTUnarchiver) Init() GTUnarchiver {
	rv := objc.SendIfResponds[GTUnarchiver](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTUnarchiver) Autorelease() GTUnarchiver {
	rv := objc.SendIfResponds[GTUnarchiver](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTUnarchiver creates a new GTUnarchiver instance.
func NewGTUnarchiver() GTUnarchiver {
	class := getGTUnarchiverClass()
	rv := objc.SendIfResponds[GTUnarchiver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTUnarchiverClass GTUnarchiverClass) BaseClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTUnarchiverClass.class), objc.Sel("baseClassSet"))
	return objectivec.Object{ID: rv}
}
func (_GTUnarchiverClass GTUnarchiverClass) ReplayResponseStreamClassSet() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTUnarchiverClass.class), objc.Sel("replayResponseStreamClassSet"))
	return objectivec.Object{ID: rv}
}
