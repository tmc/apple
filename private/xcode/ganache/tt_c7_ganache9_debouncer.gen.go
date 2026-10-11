// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Debouncer] class.
var (
	_DebouncerClass     DebouncerClass
	_DebouncerClassOnce sync.Once
)

func getDebouncerClass() DebouncerClass {
	_DebouncerClassOnce.Do(func() {
		_DebouncerClass = DebouncerClass{class: objc.GetClass("_TtC7Ganache9Debouncer")}
	})
	return _DebouncerClass
}

// GetDebouncerClass returns the class object for _TtC7Ganache9Debouncer.
func GetDebouncerClass() DebouncerClass {
	return getDebouncerClass()
}

type DebouncerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DebouncerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DebouncerClass) Alloc() Debouncer {
	rv := objc.SendIfResponds[Debouncer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type Debouncer struct {
	objectivec.Object
}

// DebouncerFromID constructs a [Debouncer] from an objc.ID.
func DebouncerFromID(id objc.ID) Debouncer {
	return Debouncer{objectivec.Object{ID: id}}
}

// NOTE: Debouncer struct embeds objectivec.Object (parent type unavailable) but
// IDebouncer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [Debouncer] class.
type IDebouncer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d Debouncer) Init() Debouncer {
	rv := objc.SendIfResponds[Debouncer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d Debouncer) Autorelease() Debouncer {
	rv := objc.SendIfResponds[Debouncer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDebouncer creates a new Debouncer instance.
func NewDebouncer() Debouncer {
	class := getDebouncerClass()
	rv := objc.SendIfResponds[Debouncer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
