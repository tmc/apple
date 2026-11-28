// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheNSPanGestureRecognizer] class.
var (
	_GanacheGanacheNSPanGestureRecognizerClass     GanacheGanacheNSPanGestureRecognizerClass
	_GanacheGanacheNSPanGestureRecognizerClassOnce sync.Once
)

func getGanacheGanacheNSPanGestureRecognizerClass() GanacheGanacheNSPanGestureRecognizerClass {
	_GanacheGanacheNSPanGestureRecognizerClassOnce.Do(func() {
		_GanacheGanacheNSPanGestureRecognizerClass = GanacheGanacheNSPanGestureRecognizerClass{class: objc.GetClass("Ganache.GanacheNSPanGestureRecognizer")}
	})
	return _GanacheGanacheNSPanGestureRecognizerClass
}

// GetGanacheGanacheNSPanGestureRecognizerClass returns the class object for Ganache.GanacheNSPanGestureRecognizer.
func GetGanacheGanacheNSPanGestureRecognizerClass() GanacheGanacheNSPanGestureRecognizerClass {
	return getGanacheGanacheNSPanGestureRecognizerClass()
}

type GanacheGanacheNSPanGestureRecognizerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheNSPanGestureRecognizerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheNSPanGestureRecognizerClass) Alloc() GanacheGanacheNSPanGestureRecognizer {
	rv := objc.SendIfResponds[GanacheGanacheNSPanGestureRecognizer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheNSPanGestureRecognizer struct {
	appkit.NSPanGestureRecognizer
}

// GanacheGanacheNSPanGestureRecognizerFromID constructs a [GanacheGanacheNSPanGestureRecognizer] from an objc.ID.
func GanacheGanacheNSPanGestureRecognizerFromID(id objc.ID) GanacheGanacheNSPanGestureRecognizer {
	return GanacheGanacheNSPanGestureRecognizer{NSPanGestureRecognizer: appkit.NSPanGestureRecognizerFromID(id)}
}

// Ensure GanacheGanacheNSPanGestureRecognizer implements IGanacheGanacheNSPanGestureRecognizer.
var _ IGanacheGanacheNSPanGestureRecognizer = GanacheGanacheNSPanGestureRecognizer{}

// An interface definition for the [GanacheGanacheNSPanGestureRecognizer] class.
type IGanacheGanacheNSPanGestureRecognizer interface {
	appkit.INSPanGestureRecognizer
}

// Init initializes the instance.
func (g GanacheGanacheNSPanGestureRecognizer) Init() GanacheGanacheNSPanGestureRecognizer {
	rv := objc.SendIfResponds[GanacheGanacheNSPanGestureRecognizer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheNSPanGestureRecognizer) Autorelease() GanacheGanacheNSPanGestureRecognizer {
	rv := objc.SendIfResponds[GanacheGanacheNSPanGestureRecognizer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanacheNSPanGestureRecognizer creates a new GanacheGanacheNSPanGestureRecognizer instance.
func NewGanacheGanacheNSPanGestureRecognizer() GanacheGanacheNSPanGestureRecognizer {
	class := getGanacheGanacheNSPanGestureRecognizerClass()
	rv := objc.SendIfResponds[GanacheGanacheNSPanGestureRecognizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheGanacheNSPanGestureRecognizerWithCoder(coder objectivec.IObject) GanacheGanacheNSPanGestureRecognizer {
	instance := getGanacheGanacheNSPanGestureRecognizerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheGanacheNSPanGestureRecognizerFromID(rv)
}

func NewGanacheGanacheNSPanGestureRecognizerWithTargetAction(target objectivec.IObject, action objc.SEL) GanacheGanacheNSPanGestureRecognizer {
	instance := getGanacheGanacheNSPanGestureRecognizerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTarget:action:"), target, action)
	return GanacheGanacheNSPanGestureRecognizerFromID(rv)
}
