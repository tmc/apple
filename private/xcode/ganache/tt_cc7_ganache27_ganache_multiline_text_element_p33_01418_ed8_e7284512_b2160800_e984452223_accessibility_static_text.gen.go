// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GanacheMultilineTextElementAccessibilityStaticText] class.
var (
	_GanacheMultilineTextElementAccessibilityStaticTextClass     GanacheMultilineTextElementAccessibilityStaticTextClass
	_GanacheMultilineTextElementAccessibilityStaticTextClassOnce sync.Once
)

func getGanacheMultilineTextElementAccessibilityStaticTextClass() GanacheMultilineTextElementAccessibilityStaticTextClass {
	_GanacheMultilineTextElementAccessibilityStaticTextClassOnce.Do(func() {
		_GanacheMultilineTextElementAccessibilityStaticTextClass = GanacheMultilineTextElementAccessibilityStaticTextClass{class: objc.GetClass("_TtCC7Ganache27GanacheMultilineTextElementP33_01418ED8E7284512B2160800E984452223AccessibilityStaticText")}
	})
	return _GanacheMultilineTextElementAccessibilityStaticTextClass
}

// GetGanacheMultilineTextElementAccessibilityStaticTextClass returns the class object for _TtCC7Ganache27GanacheMultilineTextElementP33_01418ED8E7284512B2160800E984452223AccessibilityStaticText.
func GetGanacheMultilineTextElementAccessibilityStaticTextClass() GanacheMultilineTextElementAccessibilityStaticTextClass {
	return getGanacheMultilineTextElementAccessibilityStaticTextClass()
}

type GanacheMultilineTextElementAccessibilityStaticTextClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheMultilineTextElementAccessibilityStaticTextClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheMultilineTextElementAccessibilityStaticTextClass) Alloc() GanacheMultilineTextElementAccessibilityStaticText {
	rv := objc.SendIfResponds[GanacheMultilineTextElementAccessibilityStaticText](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheMultilineTextElementAccessibilityStaticText struct {
	GanacheGanachePlatformAccessibilityElement
}

// GanacheMultilineTextElementAccessibilityStaticTextFromID constructs a [GanacheMultilineTextElementAccessibilityStaticText] from an objc.ID.
func GanacheMultilineTextElementAccessibilityStaticTextFromID(id objc.ID) GanacheMultilineTextElementAccessibilityStaticText {
	return GanacheMultilineTextElementAccessibilityStaticText{GanacheGanachePlatformAccessibilityElement: GanacheGanachePlatformAccessibilityElementFromID(id)}
}

// Ensure GanacheMultilineTextElementAccessibilityStaticText implements IGanacheMultilineTextElementAccessibilityStaticText.
var _ IGanacheMultilineTextElementAccessibilityStaticText = GanacheMultilineTextElementAccessibilityStaticText{}

// An interface definition for the [GanacheMultilineTextElementAccessibilityStaticText] class.
type IGanacheMultilineTextElementAccessibilityStaticText interface {
	IGanacheGanachePlatformAccessibilityElement
}

// Init initializes the instance.
func (g GanacheMultilineTextElementAccessibilityStaticText) Init() GanacheMultilineTextElementAccessibilityStaticText {
	rv := objc.SendIfResponds[GanacheMultilineTextElementAccessibilityStaticText](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheMultilineTextElementAccessibilityStaticText) Autorelease() GanacheMultilineTextElementAccessibilityStaticText {
	rv := objc.SendIfResponds[GanacheMultilineTextElementAccessibilityStaticText](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheMultilineTextElementAccessibilityStaticText creates a new GanacheMultilineTextElementAccessibilityStaticText instance.
func NewGanacheMultilineTextElementAccessibilityStaticText() GanacheMultilineTextElementAccessibilityStaticText {
	class := getGanacheMultilineTextElementAccessibilityStaticTextClass()
	rv := objc.SendIfResponds[GanacheMultilineTextElementAccessibilityStaticText](objc.ID(class.class), objc.Sel("new"))
	return rv
}
