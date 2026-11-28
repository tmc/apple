// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineLinePalette] class.
var (
	_GTTimelineGTTimelineLinePaletteClass     GTTimelineGTTimelineLinePaletteClass
	_GTTimelineGTTimelineLinePaletteClassOnce sync.Once
)

func getGTTimelineGTTimelineLinePaletteClass() GTTimelineGTTimelineLinePaletteClass {
	_GTTimelineGTTimelineLinePaletteClassOnce.Do(func() {
		_GTTimelineGTTimelineLinePaletteClass = GTTimelineGTTimelineLinePaletteClass{class: objc.GetClass("GTTimeline.GTTimelineLinePalette")}
	})
	return _GTTimelineGTTimelineLinePaletteClass
}

// GetGTTimelineGTTimelineLinePaletteClass returns the class object for GTTimeline.GTTimelineLinePalette.
func GetGTTimelineGTTimelineLinePaletteClass() GTTimelineGTTimelineLinePaletteClass {
	return getGTTimelineGTTimelineLinePaletteClass()
}

type GTTimelineGTTimelineLinePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineLinePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineLinePaletteClass) Alloc() GTTimelineGTTimelineLinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineLinePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineLinePalette.InitTransform]
type GTTimelineGTTimelineLinePalette struct {
	GTTimelineGTTimelinePalette
}

// GTTimelineGTTimelineLinePaletteFromID constructs a [GTTimelineGTTimelineLinePalette] from an objc.ID.
func GTTimelineGTTimelineLinePaletteFromID(id objc.ID) GTTimelineGTTimelineLinePalette {
	return GTTimelineGTTimelineLinePalette{GTTimelineGTTimelinePalette: GTTimelineGTTimelinePaletteFromID(id)}
}

// Ensure GTTimelineGTTimelineLinePalette implements IGTTimelineGTTimelineLinePalette.
var _ IGTTimelineGTTimelineLinePalette = GTTimelineGTTimelineLinePalette{}

// An interface definition for the [GTTimelineGTTimelineLinePalette] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineLinePalette.InitTransform]
type IGTTimelineGTTimelineLinePalette interface {
	IGTTimelineGTTimelinePalette

	// Topic: Methods

	InitTransform(init_ objectivec.IObject, transform VoidHandler) GTTimelineGTTimelineLinePalette
}

// Init initializes the instance.
func (g GTTimelineGTTimelineLinePalette) Init() GTTimelineGTTimelineLinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineLinePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineLinePalette) Autorelease() GTTimelineGTTimelineLinePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineLinePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineLinePalette creates a new GTTimelineGTTimelineLinePalette instance.
func NewGTTimelineGTTimelineLinePalette() GTTimelineGTTimelineLinePalette {
	class := getGTTimelineGTTimelineLinePaletteClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineLinePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTimelineGTTimelineLinePalette) InitTransform(init_ objectivec.IObject, transform VoidHandler) GTTimelineGTTimelineLinePalette {
	_block1, _ := NewVoidBlock(transform)
	rv := objc.SendIfResponds[GTTimelineGTTimelineLinePalette](g.ID, objc.Sel("init:transform:"), init_, _block1)
	return rv
}

// InitTransformSync is a synchronous wrapper around [GTTimelineGTTimelineLinePalette.InitTransform].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTimelineGTTimelineLinePalette) InitTransformSync(ctx context.Context, init_ objectivec.IObject) error {
	done := make(chan struct{}, 1)
	g.InitTransform(init_, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
