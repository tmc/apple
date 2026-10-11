// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTNStatSourceMapEntry] class.
var (
	_DTNStatSourceMapEntryClass     DTNStatSourceMapEntryClass
	_DTNStatSourceMapEntryClassOnce sync.Once
)

func getDTNStatSourceMapEntryClass() DTNStatSourceMapEntryClass {
	_DTNStatSourceMapEntryClassOnce.Do(func() {
		_DTNStatSourceMapEntryClass = DTNStatSourceMapEntryClass{class: objc.GetClass("DTNStatSourceMapEntry")}
	})
	return _DTNStatSourceMapEntryClass
}

// GetDTNStatSourceMapEntryClass returns the class object for DTNStatSourceMapEntry.
func GetDTNStatSourceMapEntryClass() DTNStatSourceMapEntryClass {
	return getDTNStatSourceMapEntryClass()
}

type DTNStatSourceMapEntryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTNStatSourceMapEntryClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTNStatSourceMapEntryClass) Alloc() DTNStatSourceMapEntry {
	rv := objc.SendIfResponds[DTNStatSourceMapEntry](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTNStatSourceMapEntry.LastStats]
//   - [DTNStatSourceMapEntry.SetLastStats]
//   - [DTNStatSourceMapEntry.Pid]
//   - [DTNStatSourceMapEntry.SetPid]
//   - [DTNStatSourceMapEntry.SerialNumber]
type DTNStatSourceMapEntry struct {
	objectivec.Object
}

// DTNStatSourceMapEntryFromID constructs a [DTNStatSourceMapEntry] from an objc.ID.
func DTNStatSourceMapEntryFromID(id objc.ID) DTNStatSourceMapEntry {
	return DTNStatSourceMapEntry{objectivec.Object{ID: id}}
}

// Ensure DTNStatSourceMapEntry implements IDTNStatSourceMapEntry.
var _ IDTNStatSourceMapEntry = DTNStatSourceMapEntry{}

// An interface definition for the [DTNStatSourceMapEntry] class.
//
// # Methods
//
//   - [IDTNStatSourceMapEntry.LastStats]
//   - [IDTNStatSourceMapEntry.SetLastStats]
//   - [IDTNStatSourceMapEntry.Pid]
//   - [IDTNStatSourceMapEntry.SetPid]
//   - [IDTNStatSourceMapEntry.SerialNumber]
type IDTNStatSourceMapEntry interface {
	objectivec.IObject

	// Topic: Methods

	LastStats() IXRNetworkingServiceObservationTuple
	SetLastStats(value IXRNetworkingServiceObservationTuple)
	Pid() int32
	SetPid(value int32)
	SerialNumber() int64
}

// Init initializes the instance.
func (d DTNStatSourceMapEntry) Init() DTNStatSourceMapEntry {
	rv := objc.SendIfResponds[DTNStatSourceMapEntry](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTNStatSourceMapEntry) Autorelease() DTNStatSourceMapEntry {
	rv := objc.SendIfResponds[DTNStatSourceMapEntry](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTNStatSourceMapEntry creates a new DTNStatSourceMapEntry instance.
func NewDTNStatSourceMapEntry() DTNStatSourceMapEntry {
	class := getDTNStatSourceMapEntryClass()
	rv := objc.SendIfResponds[DTNStatSourceMapEntry](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTNStatSourceMapEntry) LastStats() IXRNetworkingServiceObservationTuple {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("lastStats"))
	return XRNetworkingServiceObservationTupleFromID(objc.ID(rv))
}
func (d DTNStatSourceMapEntry) SetLastStats(value IXRNetworkingServiceObservationTuple) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLastStats:"), value)
}
func (d DTNStatSourceMapEntry) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
func (d DTNStatSourceMapEntry) SetPid(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPid:"), value)
}
func (d DTNStatSourceMapEntry) SerialNumber() int64 {
	rv := objc.SendIfResponds[int64](d.ID, objc.Sel("serialNumber"))
	return rv
}
