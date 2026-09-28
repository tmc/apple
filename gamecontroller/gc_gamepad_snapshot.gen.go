// Code generated from Apple documentation for GameController. DO NOT EDIT.

package gamecontroller

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GCGamepadSnapshot] class.
var (
	_GCGamepadSnapshotClass     GCGamepadSnapshotClass
	_GCGamepadSnapshotClassOnce sync.Once
)

func getGCGamepadSnapshotClass() GCGamepadSnapshotClass {
	_GCGamepadSnapshotClassOnce.Do(func() {
		_GCGamepadSnapshotClass = GCGamepadSnapshotClass{class: objc.GetClass("GCGamepadSnapshot")}
	})
	return _GCGamepadSnapshotClass
}

// GetGCGamepadSnapshotClass returns the class object for GCGamepadSnapshot.
func GetGCGamepadSnapshotClass() GCGamepadSnapshotClass {
	return getGCGamepadSnapshotClass()
}

type GCGamepadSnapshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GCGamepadSnapshotClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GCGamepadSnapshotClass) Alloc() GCGamepadSnapshot {
	rv := objc.Send[GCGamepadSnapshot](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A recording of all of the values provided by a [GCGamepad] object.
//
// # Overview
//
// To create a gamepad snapshot, call the [saveSnapshot()] method on a
// [GCGamepad] object. The [GCGamepadSnapshot] class is a subclass of the
// [GCGamepad] class, so you use the parent class’s properties to read the
// individual element values. The snapshot is stored in a device independent
// format. To get the flattened data representation of the snapshot data, read
// the [GCGamepadSnapshot.SnapshotData] property.
//
// # Converting Between Snapshots and Data Objects
//
//   - [GCGamepadSnapshot.SnapshotData]: The flattened control input values for the snapshot.
//   - [GCGamepadSnapshot.SetSnapshotData]
//
// See: https://developer.apple.com/documentation/GameController/GCGamepadSnapshot
//
// [saveSnapshot()]: https://developer.apple.com/documentation/GameController/GCGamepad/saveSnapshot()
type GCGamepadSnapshot struct {
	GCGamepad
}

// GCGamepadSnapshotFromID constructs a [GCGamepadSnapshot] from an objc.ID.
//
// A recording of all of the values provided by a [GCGamepad] object.
func GCGamepadSnapshotFromID(id objc.ID) GCGamepadSnapshot {
	return GCGamepadSnapshot{GCGamepad: GCGamepadFromID(id)}
}

// NOTE: GCGamepadSnapshot adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GCGamepadSnapshot] class.
//
// # Converting Between Snapshots and Data Objects
//
//   - [IGCGamepadSnapshot.SnapshotData]: The flattened control input values for the snapshot.
//   - [IGCGamepadSnapshot.SetSnapshotData]
//
// See: https://developer.apple.com/documentation/GameController/GCGamepadSnapshot
type IGCGamepadSnapshot interface {
	IGCGamepad

	// Topic: Converting Between Snapshots and Data Objects

	// The flattened control input values for the snapshot.
	SnapshotData() foundation.NSData
	SetSnapshotData(value foundation.NSData)
}

// Init initializes the instance.
func (g GCGamepadSnapshot) Init() GCGamepadSnapshot {
	rv := objc.Send[GCGamepadSnapshot](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GCGamepadSnapshot) Autorelease() GCGamepadSnapshot {
	rv := objc.Send[GCGamepadSnapshot](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGCGamepadSnapshot creates a new GCGamepadSnapshot instance.
func NewGCGamepadSnapshot() GCGamepadSnapshot {
	class := getGCGamepadSnapshotClass()
	rv := objc.Send[GCGamepadSnapshot](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Initializes a snapshot object associated with a specific controller using a
// flattened data representation obtained from another snapshot.
//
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
// See: https://developer.apple.com/documentation/GameController/GCGamepadSnapshot/init(controller:snapshotData:)
func NewGCGamepadSnapshotWithControllerSnapshotData(controller IGCController, data foundation.NSData) GCGamepadSnapshot {
	instance := getGCGamepadSnapshotClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithController:snapshotData:"), controller, data)
	return GCGamepadSnapshotFromID(rv)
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
// See: https://developer.apple.com/documentation/GameController/GCGamepadSnapshot/init(snapshotData:)
func NewGCGamepadSnapshotWithSnapshotData(data foundation.NSData) GCGamepadSnapshot {
	instance := getGCGamepadSnapshotClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSnapshotData:"), data)
	return GCGamepadSnapshotFromID(rv)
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
// See: https://developer.apple.com/documentation/GameController/GCGamepadSnapshot/snapshotData
//
// [NSData]: https://developer.apple.com/documentation/Foundation/NSData
func (g GCGamepadSnapshot) SnapshotData() foundation.NSData {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("snapshotData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GCGamepadSnapshot) SetSnapshotData(value foundation.NSData) {
	objc.Send[struct{}](g.ID, objc.Sel("setSnapshotData:"), value)
}
