// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheUploader] class.
var (
	_GanacheGanacheUploaderClass     GanacheGanacheUploaderClass
	_GanacheGanacheUploaderClassOnce sync.Once
)

func getGanacheGanacheUploaderClass() GanacheGanacheUploaderClass {
	_GanacheGanacheUploaderClassOnce.Do(func() {
		_GanacheGanacheUploaderClass = GanacheGanacheUploaderClass{class: objc.GetClass("Ganache.GanacheUploader")}
	})
	return _GanacheGanacheUploaderClass
}

// GetGanacheGanacheUploaderClass returns the class object for Ganache.GanacheUploader.
func GetGanacheGanacheUploaderClass() GanacheGanacheUploaderClass {
	return getGanacheGanacheUploaderClass()
}

type GanacheGanacheUploaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheUploaderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheUploaderClass) Alloc() GanacheGanacheUploader {
	rv := objc.SendIfResponds[GanacheGanacheUploader](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheUploader struct {
	objectivec.Object
}

// GanacheGanacheUploaderFromID constructs a [GanacheGanacheUploader] from an objc.ID.
func GanacheGanacheUploaderFromID(id objc.ID) GanacheGanacheUploader {
	return GanacheGanacheUploader{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheUploader implements IGanacheGanacheUploader.
var _ IGanacheGanacheUploader = GanacheGanacheUploader{}

// An interface definition for the [GanacheGanacheUploader] class.
type IGanacheGanacheUploader interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheUploader) Autorelease() GanacheGanacheUploader {
	rv := objc.SendIfResponds[GanacheGanacheUploader](g.ID, objc.Sel("autorelease"))
	return rv
}
