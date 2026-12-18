// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DTTapHeartbeatMemo] class.
var (
	_DTTapHeartbeatMemoClass     DTTapHeartbeatMemoClass
	_DTTapHeartbeatMemoClassOnce sync.Once
)

func getDTTapHeartbeatMemoClass() DTTapHeartbeatMemoClass {
	_DTTapHeartbeatMemoClassOnce.Do(func() {
		_DTTapHeartbeatMemoClass = DTTapHeartbeatMemoClass{class: objc.GetClass("DTTapHeartbeatMemo")}
	})
	return _DTTapHeartbeatMemoClass
}

// GetDTTapHeartbeatMemoClass returns the class object for DTTapHeartbeatMemo.
func GetDTTapHeartbeatMemoClass() DTTapHeartbeatMemoClass {
	return getDTTapHeartbeatMemoClass()
}

type DTTapHeartbeatMemoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTTapHeartbeatMemoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTTapHeartbeatMemoClass) Alloc() DTTapHeartbeatMemo {
	rv := objc.SendIfResponds[DTTapHeartbeatMemo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTTapHeartbeatMemo.Timestamp]
//   - [DTTapHeartbeatMemo.SetTimestamp]
//   - [DTTapHeartbeatMemo.InitWithTimestamp]
type DTTapHeartbeatMemo struct {
	DTTapMemo
}

// DTTapHeartbeatMemoFromID constructs a [DTTapHeartbeatMemo] from an objc.ID.
func DTTapHeartbeatMemoFromID(id objc.ID) DTTapHeartbeatMemo {
	return DTTapHeartbeatMemo{DTTapMemo: DTTapMemoFromID(id)}
}

// Ensure DTTapHeartbeatMemo implements IDTTapHeartbeatMemo.
var _ IDTTapHeartbeatMemo = DTTapHeartbeatMemo{}

// An interface definition for the [DTTapHeartbeatMemo] class.
//
// # Methods
//
//   - [IDTTapHeartbeatMemo.Timestamp]
//   - [IDTTapHeartbeatMemo.SetTimestamp]
//   - [IDTTapHeartbeatMemo.InitWithTimestamp]
type IDTTapHeartbeatMemo interface {
	IDTTapMemo

	// Topic: Methods

	Timestamp() uint64
	SetTimestamp(value uint64)
	InitWithTimestamp(timestamp uint64) DTTapHeartbeatMemo
}

// Init initializes the instance.
func (d DTTapHeartbeatMemo) Init() DTTapHeartbeatMemo {
	rv := objc.SendIfResponds[DTTapHeartbeatMemo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTTapHeartbeatMemo) Autorelease() DTTapHeartbeatMemo {
	rv := objc.SendIfResponds[DTTapHeartbeatMemo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTTapHeartbeatMemo creates a new DTTapHeartbeatMemo instance.
func NewDTTapHeartbeatMemo() DTTapHeartbeatMemo {
	class := getDTTapHeartbeatMemoClass()
	rv := objc.SendIfResponds[DTTapHeartbeatMemo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTTapHeartbeatMemoWithTimestamp(timestamp uint64) DTTapHeartbeatMemo {
	instance := getDTTapHeartbeatMemoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithTimestamp:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTTapHeartbeatMemo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithTimestamp:"), timestamp)
	return DTTapHeartbeatMemoFromID(rv)
}

func (d DTTapHeartbeatMemo) InitWithTimestamp(timestamp uint64) DTTapHeartbeatMemo {
	rv := objc.SendIfResponds[DTTapHeartbeatMemo](d.ID, objc.Sel("initWithTimestamp:"), timestamp)
	return rv
}

func (d DTTapHeartbeatMemo) Timestamp() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("timestamp"))
	return rv
}
func (d DTTapHeartbeatMemo) SetTimestamp(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTimestamp:"), value)
}
