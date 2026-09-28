// Code generated from Apple documentation for GameController. DO NOT EDIT.

package gamecontroller

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [GCGamepad] class.
var (
	_GCGamepadClass     GCGamepadClass
	_GCGamepadClassOnce sync.Once
)

func getGCGamepadClass() GCGamepadClass {
	_GCGamepadClassOnce.Do(func() {
		_GCGamepadClass = GCGamepadClass{class: objc.GetClass("GCGamepad")}
	})
	return _GCGamepadClass
}

// GetGCGamepadClass returns the class object for GCGamepad.
func GetGCGamepadClass() GCGamepadClass {
	return getGCGamepadClass()
}

type GCGamepadClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GCGamepadClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GCGamepadClass) Alloc() GCGamepad {
	rv := objc.Send[GCGamepad](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// The standard set of gamepad controls.
//
// # Overview
//
// The controls associated with the gamepad profile include the following:
//
// - Two shoulder buttons. - Four face buttons arranged in a diamond pattern.
// - One directional pad (D-pad).
//
// [media-2556316]
//
// # Determining the Controller That Owns This Profile
//
//   - [GCGamepad.Controller]: The controller this profile is associated with.
//
// # Determining When Any Element in the Profile Changes
//
//   - [GCGamepad.ValueChangedHandler]: A block called when any element in the profile changes.
//   - [GCGamepad.SetValueChangedHandler]
//
// # Reading Shoulder Button Inputs
//
//   - [GCGamepad.LeftShoulder]: The left shoulder button element.
//   - [GCGamepad.RightShoulder]: The right shoulder button element.
//
// # Reading Directional Pad Inputs
//
//   - [GCGamepad.Dpad]: The D-pad element.
//
// # Reading Face Button Inputs
//
//   - [GCGamepad.ButtonA]: The bottom face button.
//   - [GCGamepad.ButtonB]: The right face button.
//   - [GCGamepad.ButtonX]: The left face button.
//   - [GCGamepad.ButtonY]: The top face button.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad
type GCGamepad struct {
	GCPhysicalInputProfile
}

// GCGamepadFromID constructs a [GCGamepad] from an objc.ID.
//
// The standard set of gamepad controls.
func GCGamepadFromID(id objc.ID) GCGamepad {
	return GCGamepad{GCPhysicalInputProfile: GCPhysicalInputProfileFromID(id)}
}

// NOTE: GCGamepad adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GCGamepad] class.
//
// # Determining the Controller That Owns This Profile
//
//   - [IGCGamepad.Controller]: The controller this profile is associated with.
//
// # Determining When Any Element in the Profile Changes
//
//   - [IGCGamepad.ValueChangedHandler]: A block called when any element in the profile changes.
//   - [IGCGamepad.SetValueChangedHandler]
//
// # Reading Shoulder Button Inputs
//
//   - [IGCGamepad.LeftShoulder]: The left shoulder button element.
//   - [IGCGamepad.RightShoulder]: The right shoulder button element.
//
// # Reading Directional Pad Inputs
//
//   - [IGCGamepad.Dpad]: The D-pad element.
//
// # Reading Face Button Inputs
//
//   - [IGCGamepad.ButtonA]: The bottom face button.
//   - [IGCGamepad.ButtonB]: The right face button.
//   - [IGCGamepad.ButtonX]: The left face button.
//   - [IGCGamepad.ButtonY]: The top face button.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad
type IGCGamepad interface {
	IGCPhysicalInputProfile

	// Topic: Determining the Controller That Owns This Profile

	// The controller this profile is associated with.
	Controller() IGCController

	// Topic: Determining When Any Element in the Profile Changes

	// A block called when any element in the profile changes.
	ValueChangedHandler() GCGamepadGCControllerElementHandler
	SetValueChangedHandler(value GCGamepadGCControllerElementHandler)

	// Topic: Reading Shoulder Button Inputs

	// The left shoulder button element.
	LeftShoulder() IGCControllerButtonInput
	// The right shoulder button element.
	RightShoulder() IGCControllerButtonInput

	// Topic: Reading Directional Pad Inputs

	// The D-pad element.
	Dpad() IGCControllerDirectionPad

	// Topic: Reading Face Button Inputs

	// The bottom face button.
	ButtonA() IGCControllerButtonInput
	// The right face button.
	ButtonB() IGCControllerButtonInput
	// The left face button.
	ButtonX() IGCControllerButtonInput
	// The top face button.
	ButtonY() IGCControllerButtonInput
}

// Init initializes the instance.
func (g GCGamepad) Init() GCGamepad {
	rv := objc.Send[GCGamepad](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GCGamepad) Autorelease() GCGamepad {
	rv := objc.Send[GCGamepad](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGCGamepad creates a new GCGamepad instance.
func NewGCGamepad() GCGamepad {
	class := getGCGamepadClass()
	rv := objc.Send[GCGamepad](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// The controller this profile is associated with.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/controller
func (g GCGamepad) Controller() IGCController {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("controller"))
	return GCControllerFromID(objc.ID(rv))
}

// A block called when any element in the profile changes.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/valueChangedHandler
func (g GCGamepad) ValueChangedHandler() GCGamepadGCControllerElementHandler {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("valueChangedHandler"))
	_ = rv
	return nil
}
func (g GCGamepad) SetValueChangedHandler(value GCGamepadGCControllerElementHandler) {
	block, cleanup := NewGCGamepadGCControllerElementBlock(value)
	defer cleanup()
	objc.Send[struct{}](g.ID, objc.Sel("setValueChangedHandler:"), block)
}

// The left shoulder button element.
//
// # Discussion
//
// The shoulder buttons in the gamepad profile are analog buttons.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/leftShoulder
func (g GCGamepad) LeftShoulder() IGCControllerButtonInput {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("leftShoulder"))
	return GCControllerButtonInputFromID(objc.ID(rv))
}

// The right shoulder button element.
//
// # Discussion
//
// The shoulder buttons in the gamepad profile are analog buttons.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/rightShoulder
func (g GCGamepad) RightShoulder() IGCControllerButtonInput {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("rightShoulder"))
	return GCControllerButtonInputFromID(objc.ID(rv))
}

// The D-pad element.
//
// # Discussion
//
// The directional pad in the gamepad profile is an analog control.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/dpad
func (g GCGamepad) Dpad() IGCControllerDirectionPad {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("dpad"))
	return GCControllerDirectionPadFromID(objc.ID(rv))
}

// The bottom face button.
//
// # Discussion
//
// The face buttons in the gamepad profile are analog buttons.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/buttonA
func (g GCGamepad) ButtonA() IGCControllerButtonInput {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("buttonA"))
	return GCControllerButtonInputFromID(objc.ID(rv))
}

// The right face button.
//
// # Discussion
//
// The face buttons in the gamepad profile are analog buttons.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/buttonB
func (g GCGamepad) ButtonB() IGCControllerButtonInput {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("buttonB"))
	return GCControllerButtonInputFromID(objc.ID(rv))
}

// The left face button.
//
// # Discussion
//
// The face buttons in the gamepad profile are analog buttons.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/buttonX
func (g GCGamepad) ButtonX() IGCControllerButtonInput {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("buttonX"))
	return GCControllerButtonInputFromID(objc.ID(rv))
}

// The top face button.
//
// # Discussion
//
// The face buttons in the gamepad profile are analog buttons.
//
// See: https://developer.apple.com/documentation/GameController/GCGamepad/buttonY
func (g GCGamepad) ButtonY() IGCControllerButtonInput {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("buttonY"))
	return GCControllerButtonInputFromID(objc.ID(rv))
}
