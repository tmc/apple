// Code generated from Apple documentation for gtshaderprofiler. DO NOT EDIT.

package gtshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTProfileErrors] class.
var (
	_GTProfileErrorsClass     GTProfileErrorsClass
	_GTProfileErrorsClassOnce sync.Once
)

func getGTProfileErrorsClass() GTProfileErrorsClass {
	_GTProfileErrorsClassOnce.Do(func() {
		_GTProfileErrorsClass = GTProfileErrorsClass{class: objc.GetClass("GTProfileErrors")}
	})
	return _GTProfileErrorsClass
}

// GetGTProfileErrorsClass returns the class object for GTProfileErrors.
func GetGTProfileErrorsClass() GTProfileErrorsClass {
	return getGTProfileErrorsClass()
}

type GTProfileErrorsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTProfileErrorsClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTProfileErrorsClass) Alloc() GTProfileErrors {
	rv := objc.SendIfResponds[GTProfileErrors](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTProfileErrors struct {
	objectivec.Object
}

// GTProfileErrorsFromID constructs a [GTProfileErrors] from an objc.ID.
func GTProfileErrorsFromID(id objc.ID) GTProfileErrors {
	return GTProfileErrors{objectivec.Object{ID: id}}
}

// Ensure GTProfileErrors implements IGTProfileErrors.
var _ IGTProfileErrors = GTProfileErrors{}

// An interface definition for the [GTProfileErrors] class.
type IGTProfileErrors interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTProfileErrors) Init() GTProfileErrors {
	rv := objc.SendIfResponds[GTProfileErrors](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTProfileErrors) Autorelease() GTProfileErrors {
	rv := objc.SendIfResponds[GTProfileErrors](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTProfileErrors creates a new GTProfileErrors instance.
func NewGTProfileErrors() GTProfileErrors {
	class := getGTProfileErrorsClass()
	rv := objc.SendIfResponds[GTProfileErrors](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_GTProfileErrorsClass GTProfileErrorsClass) ErrorWithCodeUnderlyingError(code int64, error_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTProfileErrorsClass.class), objc.Sel("errorWithCode:underlyingError:"), code, error_)
	return objectivec.Object{ID: rv}
}
func (_GTProfileErrorsClass GTProfileErrorsClass) InformativeTextForCode(code int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTProfileErrorsClass.class), objc.Sel("informativeTextForCode:"), code)
	return objectivec.Object{ID: rv}
}
func (_GTProfileErrorsClass GTProfileErrorsClass) InformativeTextForWarning(warning int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTProfileErrorsClass.class), objc.Sel("informativeTextForWarning:"), warning)
	return objectivec.Object{ID: rv}
}
func (_GTProfileErrorsClass GTProfileErrorsClass) MessageTextForCode(code int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTProfileErrorsClass.class), objc.Sel("messageTextForCode:"), code)
	return objectivec.Object{ID: rv}
}
func (_GTProfileErrorsClass GTProfileErrorsClass) MessageTextForWarning(warning int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_GTProfileErrorsClass.class), objc.Sel("messageTextForWarning:"), warning)
	return objectivec.Object{ID: rv}
}
