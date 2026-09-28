// Code generated from Apple documentation for GameController. DO NOT EDIT.

package gamecontroller

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GCMicroGamepadSnapshot] class.
var (
	_GCMicroGamepadSnapshotClass     GCMicroGamepadSnapshotClass
	_GCMicroGamepadSnapshotClassOnce sync.Once
)

func getGCMicroGamepadSnapshotClass() GCMicroGamepadSnapshotClass {
	_GCMicroGamepadSnapshotClassOnce.Do(func() {
		_GCMicroGamepadSnapshotClass = GCMicroGamepadSnapshotClass{class: objc.GetClass("GCMicroGamepadSnapshot")}
	})
	return _GCMicroGamepadSnapshotClass
}

// GetGCMicroGamepadSnapshotClass returns the class object for GCMicroGamepadSnapshot.
func GetGCMicroGamepadSnapshotClass() GCMicroGamepadSnapshotClass {
	return getGCMicroGamepadSnapshotClass()
}

type GCMicroGamepadSnapshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GCMicroGamepadSnapshotClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GCMicroGamepadSnapshotClass) Alloc() GCMicroGamepadSnapshot {
	rv := objc.Send[GCMicroGamepadSnapshot](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A recording of all of the values provided by a [GCMicroGamepad] object.
//
// # Overview
//
// To create a gamepad snapshot, call the [saveSnapshot()] method on a
// [GCMicroGamepad] object. The [GCMicroGamepadSnapshot] class is a subclass
// of the [GCMicroGamepad] class, so you use the parent class’s properties
// to read the individual element values. The snapshot is stored in a device
// independent format. To get the flattened data representation of the
// snapshot data, read the [GCMicroGamepadSnapshot.SnapshotData] property.
//
// # Converting Between Snapshots and Data Objects
//
//   - [GCMicroGamepadSnapshot.SnapshotData]: The flattened control input values for the snapshot.
//   - [GCMicroGamepadSnapshot.SetSnapshotData]
//
// See: https://developer.apple.com/documentation/GameController/GCMicroGamepadSnapshot
//
// [saveSnapshot()]: https://developer.apple.com/documentation/GameController/GCGamepad/saveSnapshot()
type GCMicroGamepadSnapshot struct {
	GCMicroGamepad
}

// GCMicroGamepadSnapshotFromID constructs a [GCMicroGamepadSnapshot] from an objc.ID.
//
// A recording of all of the values provided by a [GCMicroGamepad] object.
func GCMicroGamepadSnapshotFromID(id objc.ID) GCMicroGamepadSnapshot {
	return GCMicroGamepadSnapshot{GCMicroGamepad: GCMicroGamepadFromID(id)}
}

// NOTE: GCMicroGamepadSnapshot adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GCMicroGamepadSnapshot] class.
//
// # Converting Between Snapshots and Data Objects
//
//   - [IGCMicroGamepadSnapshot.SnapshotData]: The flattened control input values for the snapshot.
//   - [IGCMicroGamepadSnapshot.SetSnapshotData]
//
// See: https://developer.apple.com/documentation/GameController/GCMicroGamepadSnapshot
type IGCMicroGamepadSnapshot interface {
	IGCMicroGamepad

	// Topic: Converting Between Snapshots and Data Objects

	// The flattened control input values for the snapshot.
	SnapshotData() foundation.NSData
	SetSnapshotData(value foundation.NSData)
}

// Init initializes the instance.
func (g GCMicroGamepadSnapshot) Init() GCMicroGamepadSnapshot {
	rv := objc.Send[GCMicroGamepadSnapshot](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GCMicroGamepadSnapshot) Autorelease() GCMicroGamepadSnapshot {
	rv := objc.Send[GCMicroGamepadSnapshot](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGCMicroGamepadSnapshot creates a new GCMicroGamepadSnapshot instance.
func NewGCMicroGamepadSnapshot() GCMicroGamepadSnapshot {
	class := getGCMicroGamepadSnapshotClass()
	rv := objc.Send[GCMicroGamepadSnapshot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// controller: The controller to associate the snapshot with.
//
// data: A data object that contains snapshot data.
//
// # Return Value
//
// A new snapshot object.
//
// # Discussion
//
// The data format for a snapshot is private. Your snapshot object should only
// be created from flattened data previously obtained from a snapshot.
//
// See: https://developer.apple.com/documentation/GameController/GCMicroGamepadSnapshot/init(controller:snapshotData:)
func NewGCMicroGamepadSnapshotWithControllerSnapshotData(controller IGCController, data foundation.NSData) GCMicroGamepadSnapshot {
	instance := getGCMicroGamepadSnapshotClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithController:snapshotData:"), controller, data)
	return GCMicroGamepadSnapshotFromID(rv)
}

// Initializes a snapshot object with the flattened data representation
// obtained from another snapshot.
//
// data: A data object that contains snapshot data.
//
// # Return Value
//
// A new snapshot object.
//
// # Discussion
//
// The data format for a snapshot is private. Your snapshot object should only
// be created from flattened data previously obtained from a snapshot.
//
// See: https://developer.apple.com/documentation/GameController/GCMicroGamepadSnapshot/init(snapshotData:)
func NewGCMicroGamepadSnapshotWithSnapshotData(data foundation.NSData) GCMicroGamepadSnapshot {
	instance := getGCMicroGamepadSnapshotClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSnapshotData:"), data)
	return GCMicroGamepadSnapshotFromID(rv)
}

// The flattened control input values for the snapshot.
//
// # Discussion
//
// You can assign another [NSData] object containing snapshot data to this
// property. The elements of the snapshot are updated to the values stored in
// the flattened data. This triggers any value handlers attached to those
// elements.
//
// See: https://developer.apple.com/documentation/GameController/GCMicroGamepadSnapshot/snapshotData
//
// [NSData]: https://developer.apple.com/documentation/Foundation/NSData
func (g GCMicroGamepadSnapshot) SnapshotData() foundation.NSData {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("snapshotData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GCMicroGamepadSnapshot) SetSnapshotData(value foundation.NSData) {
	objc.Send[struct{}](g.ID, objc.Sel("setSnapshotData:"), value)
}
