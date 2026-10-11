// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheNSPanGestureRecognizer] class.
var (
	_GanacheNSPanGestureRecognizerClass     GanacheNSPanGestureRecognizerClass
	_GanacheNSPanGestureRecognizerClassOnce sync.Once
)

func getGanacheNSPanGestureRecognizerClass() GanacheNSPanGestureRecognizerClass {
	_GanacheNSPanGestureRecognizerClassOnce.Do(func() {
		_GanacheNSPanGestureRecognizerClass = GanacheNSPanGestureRecognizerClass{class: objc.GetClass("_TtC7Ganache29GanacheNSPanGestureRecognizer")}
	})
	return _GanacheNSPanGestureRecognizerClass
}

// GetGanacheNSPanGestureRecognizerClass returns the class object for _TtC7Ganache29GanacheNSPanGestureRecognizer.
func GetGanacheNSPanGestureRecognizerClass() GanacheNSPanGestureRecognizerClass {
	return getGanacheNSPanGestureRecognizerClass()
}

type GanacheNSPanGestureRecognizerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheNSPanGestureRecognizerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheNSPanGestureRecognizerClass) Alloc() GanacheNSPanGestureRecognizer {
	rv := objc.SendIfResponds[GanacheNSPanGestureRecognizer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheNSPanGestureRecognizer struct {
	appkit.NSPanGestureRecognizer
}

// GanacheNSPanGestureRecognizerFromID constructs a [GanacheNSPanGestureRecognizer] from an objc.ID.
func GanacheNSPanGestureRecognizerFromID(id objc.ID) GanacheNSPanGestureRecognizer {
	return GanacheNSPanGestureRecognizer{NSPanGestureRecognizer: appkit.NSPanGestureRecognizerFromID(id)}
}

// Ensure GanacheNSPanGestureRecognizer implements IGanacheNSPanGestureRecognizer.
var _ IGanacheNSPanGestureRecognizer = GanacheNSPanGestureRecognizer{}

// An interface definition for the [GanacheNSPanGestureRecognizer] class.
type IGanacheNSPanGestureRecognizer interface {
	appkit.INSPanGestureRecognizer
}

// Init initializes the instance.
func (g GanacheNSPanGestureRecognizer) Init() GanacheNSPanGestureRecognizer {
	rv := objc.SendIfResponds[GanacheNSPanGestureRecognizer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheNSPanGestureRecognizer) Autorelease() GanacheNSPanGestureRecognizer {
	rv := objc.SendIfResponds[GanacheNSPanGestureRecognizer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheNSPanGestureRecognizer creates a new GanacheNSPanGestureRecognizer instance.
func NewGanacheNSPanGestureRecognizer() GanacheNSPanGestureRecognizer {
	class := getGanacheNSPanGestureRecognizerClass()
	rv := objc.SendIfResponds[GanacheNSPanGestureRecognizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
