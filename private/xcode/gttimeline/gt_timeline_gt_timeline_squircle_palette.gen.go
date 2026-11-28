// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"context"
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineSquirclePalette] class.
var (
	_GTTimelineGTTimelineSquirclePaletteClass     GTTimelineGTTimelineSquirclePaletteClass
	_GTTimelineGTTimelineSquirclePaletteClassOnce sync.Once
)

func getGTTimelineGTTimelineSquirclePaletteClass() GTTimelineGTTimelineSquirclePaletteClass {
	_GTTimelineGTTimelineSquirclePaletteClassOnce.Do(func() {
		_GTTimelineGTTimelineSquirclePaletteClass = GTTimelineGTTimelineSquirclePaletteClass{class: objc.GetClass("GTTimeline.GTTimelineSquirclePalette")}
	})
	return _GTTimelineGTTimelineSquirclePaletteClass
}

// GetGTTimelineGTTimelineSquirclePaletteClass returns the class object for GTTimeline.GTTimelineSquirclePalette.
func GetGTTimelineGTTimelineSquirclePaletteClass() GTTimelineGTTimelineSquirclePaletteClass {
	return getGTTimelineGTTimelineSquirclePaletteClass()
}

type GTTimelineGTTimelineSquirclePaletteClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineSquirclePaletteClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineSquirclePaletteClass) Alloc() GTTimelineGTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineSquirclePalette](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineSquirclePalette.InitTransform]
//   - [GTTimelineGTTimelineSquirclePalette.InitWithNumberOfColorsGenerate]
type GTTimelineGTTimelineSquirclePalette struct {
	GTTimelineGTTimelinePalette
}

// GTTimelineGTTimelineSquirclePaletteFromID constructs a [GTTimelineGTTimelineSquirclePalette] from an objc.ID.
func GTTimelineGTTimelineSquirclePaletteFromID(id objc.ID) GTTimelineGTTimelineSquirclePalette {
	return GTTimelineGTTimelineSquirclePalette{GTTimelineGTTimelinePalette: GTTimelineGTTimelinePaletteFromID(id)}
}

// Ensure GTTimelineGTTimelineSquirclePalette implements IGTTimelineGTTimelineSquirclePalette.
var _ IGTTimelineGTTimelineSquirclePalette = GTTimelineGTTimelineSquirclePalette{}

// An interface definition for the [GTTimelineGTTimelineSquirclePalette] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineSquirclePalette.InitTransform]
//   - [IGTTimelineGTTimelineSquirclePalette.InitWithNumberOfColorsGenerate]
type IGTTimelineGTTimelineSquirclePalette interface {
	IGTTimelineGTTimelinePalette

	// Topic: Methods

	InitTransform(init_ objectivec.IObject, transform VoidHandler) GTTimelineGTTimelineSquirclePalette
	InitWithNumberOfColorsGenerate(colors int64, generate VoidHandler) GTTimelineGTTimelineSquirclePalette
}

// Init initializes the instance.
func (g GTTimelineGTTimelineSquirclePalette) Init() GTTimelineGTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineSquirclePalette](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineSquirclePalette) Autorelease() GTTimelineGTTimelineSquirclePalette {
	rv := objc.SendIfResponds[GTTimelineGTTimelineSquirclePalette](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineSquirclePalette creates a new GTTimelineGTTimelineSquirclePalette instance.
func NewGTTimelineGTTimelineSquirclePalette() GTTimelineGTTimelineSquirclePalette {
	class := getGTTimelineGTTimelineSquirclePaletteClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineSquirclePalette](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTimelineGTTimelineSquirclePalette) InitTransform(init_ objectivec.IObject, transform VoidHandler) GTTimelineGTTimelineSquirclePalette {
	_block1, _ := NewVoidBlock(transform)
	rv := objc.SendIfResponds[GTTimelineGTTimelineSquirclePalette](g.ID, objc.Sel("init:transform:"), init_, _block1)
	return rv
}
func (g GTTimelineGTTimelineSquirclePalette) InitWithNumberOfColorsGenerate(colors int64, generate VoidHandler) GTTimelineGTTimelineSquirclePalette {
	_block1, _ := NewVoidBlock(generate)
	rv := objc.SendIfResponds[GTTimelineGTTimelineSquirclePalette](g.ID, objc.Sel("initWithNumberOfColors:generate:"), colors, _block1)
	return rv
}

// InitTransformSync is a synchronous wrapper around [GTTimelineGTTimelineSquirclePalette.InitTransform].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTimelineGTTimelineSquirclePalette) InitTransformSync(ctx context.Context, init_ objectivec.IObject) error {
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

// InitWithNumberOfColorsGenerateSync is a synchronous wrapper around [GTTimelineGTTimelineSquirclePalette.InitWithNumberOfColorsGenerate].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTimelineGTTimelineSquirclePalette) InitWithNumberOfColorsGenerateSync(ctx context.Context, colors int64) error {
	done := make(chan struct{}, 1)
	g.InitWithNumberOfColorsGenerate(colors, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
