// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheTextElementAccessibilityStaticText] class.
var (
	_GanacheTextElementAccessibilityStaticTextClass     GanacheTextElementAccessibilityStaticTextClass
	_GanacheTextElementAccessibilityStaticTextClassOnce sync.Once
)

func getGanacheTextElementAccessibilityStaticTextClass() GanacheTextElementAccessibilityStaticTextClass {
	_GanacheTextElementAccessibilityStaticTextClassOnce.Do(func() {
		_GanacheTextElementAccessibilityStaticTextClass = GanacheTextElementAccessibilityStaticTextClass{class: objc.GetClass("_TtCC7Ganache18GanacheTextElementP33_01418ED8E7284512B2160800E984452223AccessibilityStaticText")}
	})
	return _GanacheTextElementAccessibilityStaticTextClass
}

// GetGanacheTextElementAccessibilityStaticTextClass returns the class object for _TtCC7Ganache18GanacheTextElementP33_01418ED8E7284512B2160800E984452223AccessibilityStaticText.
func GetGanacheTextElementAccessibilityStaticTextClass() GanacheTextElementAccessibilityStaticTextClass {
	return getGanacheTextElementAccessibilityStaticTextClass()
}

type GanacheTextElementAccessibilityStaticTextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTextElementAccessibilityStaticTextClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTextElementAccessibilityStaticTextClass) Alloc() GanacheTextElementAccessibilityStaticText {
	rv := objc.SendIfResponds[GanacheTextElementAccessibilityStaticText](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTextElementAccessibilityStaticText struct {
	GanacheGanachePlatformAccessibilityElement
}

// GanacheTextElementAccessibilityStaticTextFromID constructs a [GanacheTextElementAccessibilityStaticText] from an objc.ID.
func GanacheTextElementAccessibilityStaticTextFromID(id objc.ID) GanacheTextElementAccessibilityStaticText {
	return GanacheTextElementAccessibilityStaticText{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure GanacheTextElementAccessibilityStaticText implements IGanacheTextElementAccessibilityStaticText.
var _ IGanacheTextElementAccessibilityStaticText = GanacheTextElementAccessibilityStaticText{}

// An interface definition for the [GanacheTextElementAccessibilityStaticText] class.
type IGanacheTextElementAccessibilityStaticText interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (g GanacheTextElementAccessibilityStaticText) Init() GanacheTextElementAccessibilityStaticText {
	rv := objc.SendIfResponds[GanacheTextElementAccessibilityStaticText](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTextElementAccessibilityStaticText) Autorelease() GanacheTextElementAccessibilityStaticText {
	rv := objc.SendIfResponds[GanacheTextElementAccessibilityStaticText](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTextElementAccessibilityStaticText creates a new GanacheTextElementAccessibilityStaticText instance.
func NewGanacheTextElementAccessibilityStaticText() GanacheTextElementAccessibilityStaticText {
	class := getGanacheTextElementAccessibilityStaticTextClass()
	rv := objc.SendIfResponds[GanacheTextElementAccessibilityStaticText](objc.ID(class.class), objc.Sel("new"))
	return rv
}
