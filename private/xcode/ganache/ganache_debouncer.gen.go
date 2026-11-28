// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheDebouncer] class.
var (
	_GanacheDebouncerClass     GanacheDebouncerClass
	_GanacheDebouncerClassOnce sync.Once
)

func getGanacheDebouncerClass() GanacheDebouncerClass {
	_GanacheDebouncerClassOnce.Do(func() {
		_GanacheDebouncerClass = GanacheDebouncerClass{class: objc.GetClass("Ganache.Debouncer")}
	})
	return _GanacheDebouncerClass
}

// GetGanacheDebouncerClass returns the class object for Ganache.Debouncer.
func GetGanacheDebouncerClass() GanacheDebouncerClass {
	return getGanacheDebouncerClass()
}

type GanacheDebouncerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheDebouncerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheDebouncerClass) Alloc() GanacheDebouncer {
	rv := objc.SendIfResponds[GanacheDebouncer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheDebouncer struct {
	objectivec.Object
}

// GanacheDebouncerFromID constructs a [GanacheDebouncer] from an objc.ID.
func GanacheDebouncerFromID(id objc.ID) GanacheDebouncer {
	return GanacheDebouncer{objectivec.Object{ID: id}}
}

// Ensure GanacheDebouncer implements IGanacheDebouncer.
var _ IGanacheDebouncer = GanacheDebouncer{}

// An interface definition for the [GanacheDebouncer] class.
type IGanacheDebouncer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheDebouncer) Autorelease() GanacheDebouncer {
	rv := objc.SendIfResponds[GanacheDebouncer](g.ID, objc.Sel("autorelease"))
	return rv
}
