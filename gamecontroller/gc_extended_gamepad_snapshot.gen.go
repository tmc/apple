// Code generated from Apple documentation for GameController. DO NOT EDIT.

package gamecontroller

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GCExtendedGamepadSnapshot] class.
var (
	_GCExtendedGamepadSnapshotClass     GCExtendedGamepadSnapshotClass
	_GCExtendedGamepadSnapshotClassOnce sync.Once
)

func getGCExtendedGamepadSnapshotClass() GCExtendedGamepadSnapshotClass {
	_GCExtendedGamepadSnapshotClassOnce.Do(func() {
		_GCExtendedGamepadSnapshotClass = GCExtendedGamepadSnapshotClass{class: objc.GetClass("GCExtendedGamepadSnapshot")}
	})
	return _GCExtendedGamepadSnapshotClass
}

// GetGCExtendedGamepadSnapshotClass returns the class object for GCExtendedGamepadSnapshot.
func GetGCExtendedGamepadSnapshotClass() GCExtendedGamepadSnapshotClass {
	return getGCExtendedGamepadSnapshotClass()
}

type GCExtendedGamepadSnapshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GCExtendedGamepadSnapshotClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GCExtendedGamepadSnapshotClass) Alloc() GCExtendedGamepadSnapshot {
	rv := objc.Send[GCExtendedGamepadSnapshot](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// A recording of all of the values provided by a [GCExtendedGamepad] object.
//
// # Overview
//
// To create a gamepad snapshot, call the [saveSnapshot()] method on a
// [GCExtendedGamepad] object. The [GCExtendedGamepadSnapshot] class is a
// subclass of the [GCExtendedGamepad] class, so you use the parent class’s
// properties to read the individual element values. The snapshot is stored in
// a device independent format. To get the flattened data representation of
// the snapshot data, read the [GCExtendedGamepadSnapshot.SnapshotData]
// property.
//
// # Converting Between Extended Snapshots and Data Objects
//
//   - [GCExtendedGamepadSnapshot.SnapshotData]: Flattens a snapshot into an archivable memory representation.
//   - [GCExtendedGamepadSnapshot.SetSnapshotData]
//
// See: https://developer.apple.com/documentation/GameController/GCExtendedGamepadSnapshot
//
// [saveSnapshot()]: https://developer.apple.com/documentation/GameController/GCExtendedGamepad/saveSnapshot()
type GCExtendedGamepadSnapshot struct {
	GCExtendedGamepad
}

// GCExtendedGamepadSnapshotFromID constructs a [GCExtendedGamepadSnapshot] from an objc.ID.
//
// A recording of all of the values provided by a [GCExtendedGamepad] object.
func GCExtendedGamepadSnapshotFromID(id objc.ID) GCExtendedGamepadSnapshot {
	return GCExtendedGamepadSnapshot{GCExtendedGamepad: GCExtendedGamepadFromID(id)}
}

// NOTE: GCExtendedGamepadSnapshot adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [GCExtendedGamepadSnapshot] class.
//
// # Converting Between Extended Snapshots and Data Objects
//
//   - [IGCExtendedGamepadSnapshot.SnapshotData]: Flattens a snapshot into an archivable memory representation.
//   - [IGCExtendedGamepadSnapshot.SetSnapshotData]
//
// See: https://developer.apple.com/documentation/GameController/GCExtendedGamepadSnapshot
type IGCExtendedGamepadSnapshot interface {
	IGCExtendedGamepad

	// Topic: Converting Between Extended Snapshots and Data Objects

	// Flattens a snapshot into an archivable memory representation.
	SnapshotData() foundation.NSData
	SetSnapshotData(value foundation.NSData)
}

// Init initializes the instance.
func (g GCExtendedGamepadSnapshot) Init() GCExtendedGamepadSnapshot {
	rv := objc.Send[GCExtendedGamepadSnapshot](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GCExtendedGamepadSnapshot) Autorelease() GCExtendedGamepadSnapshot {
	rv := objc.Send[GCExtendedGamepadSnapshot](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGCExtendedGamepadSnapshot creates a new GCExtendedGamepadSnapshot instance.
func NewGCExtendedGamepadSnapshot() GCExtendedGamepadSnapshot {
	class := getGCExtendedGamepadSnapshotClass()
	rv := objc.Send[GCExtendedGamepadSnapshot](objc.ID(class.class), objc.Sel("new"))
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
// be created from flattened data previously obtained from an extended
// snapshot.
//
// See: https://developer.apple.com/documentation/GameController/GCExtendedGamepadSnapshot/init(controller:snapshotData:)
func NewGCExtendedGamepadSnapshotWithControllerSnapshotData(controller IGCController, data foundation.NSData) GCExtendedGamepadSnapshot {
	instance := getGCExtendedGamepadSnapshotClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithController:snapshotData:"), controller, data)
	return GCExtendedGamepadSnapshotFromID(rv)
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
// be created from flattened data previously obtained from an extended
// snapshot.
//
// See: https://developer.apple.com/documentation/GameController/GCExtendedGamepadSnapshot/init(snapshotData:)
func NewGCExtendedGamepadSnapshotWithSnapshotData(data foundation.NSData) GCExtendedGamepadSnapshot {
	instance := getGCExtendedGamepadSnapshotClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithSnapshotData:"), data)
	return GCExtendedGamepadSnapshotFromID(rv)
}

// Flattens a snapshot into an archivable memory representation.
//
// # Discussion
//
// You can assign another [NSData] object containing extended snapshot data to
// this property. The elements of the extended snapshot are updated to the
// values stored in the flattened data. This triggers any value handlers
// attached to those elements.
//
// See: https://developer.apple.com/documentation/GameController/GCExtendedGamepadSnapshot/snapshotData
//
// [NSData]: https://developer.apple.com/documentation/Foundation/NSData
func (g GCExtendedGamepadSnapshot) SnapshotData() foundation.NSData {
	rv := objc.Send[objc.ID](g.ID, objc.Sel("snapshotData"))
	return foundation.NSDataFromID(objc.ID(rv))
}
func (g GCExtendedGamepadSnapshot) SetSnapshotData(value foundation.NSData) {
	objc.Send[struct{}](g.ID, objc.Sel("setSnapshotData:"), value)
}
