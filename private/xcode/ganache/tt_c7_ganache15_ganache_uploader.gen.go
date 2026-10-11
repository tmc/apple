// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheUploader] class.
var (
	_GanacheUploaderClass     GanacheUploaderClass
	_GanacheUploaderClassOnce sync.Once
)

func getGanacheUploaderClass() GanacheUploaderClass {
	_GanacheUploaderClassOnce.Do(func() {
		_GanacheUploaderClass = GanacheUploaderClass{class: objc.GetClass("_TtC7Ganache15GanacheUploader")}
	})
	return _GanacheUploaderClass
}

// GetGanacheUploaderClass returns the class object for _TtC7Ganache15GanacheUploader.
func GetGanacheUploaderClass() GanacheUploaderClass {
	return getGanacheUploaderClass()
}

type GanacheUploaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheUploaderClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheUploaderClass) Alloc() GanacheUploader {
	rv := objc.SendIfResponds[GanacheUploader](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheUploader struct {
	objectivec.Object
}

// GanacheUploaderFromID constructs a [GanacheUploader] from an objc.ID.
func GanacheUploaderFromID(id objc.ID) GanacheUploader {
	return GanacheUploader{objectivec.Object{ID: id}}
}

// NOTE: GanacheUploader struct embeds objectivec.Object (parent type unavailable) but
// IGanacheUploader embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheUploader] class.
type IGanacheUploader interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheUploader) Init() GanacheUploader {
	rv := objc.SendIfResponds[GanacheUploader](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheUploader) Autorelease() GanacheUploader {
	rv := objc.SendIfResponds[GanacheUploader](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheUploader creates a new GanacheUploader instance.
func NewGanacheUploader() GanacheUploader {
	class := getGanacheUploaderClass()
	rv := objc.SendIfResponds[GanacheUploader](objc.ID(class.class), objc.Sel("new"))
	return rv
}
