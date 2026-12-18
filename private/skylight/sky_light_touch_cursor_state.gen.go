// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SkyLightTouchCursorState] class.
var (
	_SkyLightTouchCursorStateClass     SkyLightTouchCursorStateClass
	_SkyLightTouchCursorStateClassOnce sync.Once
)

func getSkyLightTouchCursorStateClass() SkyLightTouchCursorStateClass {
	_SkyLightTouchCursorStateClassOnce.Do(func() {
		_SkyLightTouchCursorStateClass = SkyLightTouchCursorStateClass{class: objc.GetClass("SkyLight.TouchCursorState")}
	})
	return _SkyLightTouchCursorStateClass
}

// GetSkyLightTouchCursorStateClass returns the class object for SkyLight.TouchCursorState.
func GetSkyLightTouchCursorStateClass() SkyLightTouchCursorStateClass {
	return getSkyLightTouchCursorStateClass()
}

type SkyLightTouchCursorStateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SkyLightTouchCursorStateClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SkyLightTouchCursorStateClass) Alloc() SkyLightTouchCursorState {
	rv := objc.SendIfResponds[SkyLightTouchCursorState](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SkyLightTouchCursorState struct {
	objectivec.Object
}

// SkyLightTouchCursorStateFromID constructs a [SkyLightTouchCursorState] from an objc.ID.
func SkyLightTouchCursorStateFromID(id objc.ID) SkyLightTouchCursorState {
	return SkyLightTouchCursorState{objectivec.Object{ID: id}}
}

// Ensure SkyLightTouchCursorState implements ISkyLightTouchCursorState.
var _ ISkyLightTouchCursorState = SkyLightTouchCursorState{}

// An interface definition for the [SkyLightTouchCursorState] class.
type ISkyLightTouchCursorState interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SkyLightTouchCursorState) Autorelease() SkyLightTouchCursorState {
	rv := objc.SendIfResponds[SkyLightTouchCursorState](s.ID, objc.Sel("autorelease"))
	return rv
}
