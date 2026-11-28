// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GlyphAtlasState] class.
var (
	_GlyphAtlasStateClass     GlyphAtlasStateClass
	_GlyphAtlasStateClassOnce sync.Once
)

func getGlyphAtlasStateClass() GlyphAtlasStateClass {
	_GlyphAtlasStateClassOnce.Do(func() {
		_GlyphAtlasStateClass = GlyphAtlasStateClass{class: objc.GetClass("_TtCC7Ganache28GanacheTextAssistantRendererP33_3E1BB0B4B960520F3737840BB48AD52415GlyphAtlasState")}
	})
	return _GlyphAtlasStateClass
}

// GetGlyphAtlasStateClass returns the class object for _TtCC7Ganache28GanacheTextAssistantRendererP33_3E1BB0B4B960520F3737840BB48AD52415GlyphAtlasState.
func GetGlyphAtlasStateClass() GlyphAtlasStateClass {
	return getGlyphAtlasStateClass()
}

type GlyphAtlasStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GlyphAtlasStateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GlyphAtlasStateClass) Alloc() GlyphAtlasState {
	rv := objc.SendIfResponds[GlyphAtlasState](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GlyphAtlasState struct {
	objectivec.Object
}

// GlyphAtlasStateFromID constructs a [GlyphAtlasState] from an objc.ID.
func GlyphAtlasStateFromID(id objc.ID) GlyphAtlasState {
	return GlyphAtlasState{objectivec.Object{ID: id}}
}

// Ensure GlyphAtlasState implements IGlyphAtlasState.
var _ IGlyphAtlasState = GlyphAtlasState{}

// An interface definition for the [GlyphAtlasState] class.
type IGlyphAtlasState interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GlyphAtlasState) Autorelease() GlyphAtlasState {
	rv := objc.SendIfResponds[GlyphAtlasState](g.ID, objc.Sel("autorelease"))
	return rv
}
