// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogLoaderFetchTicket] class.
var (
	_DTOSLogLoaderFetchTicketClass     DTOSLogLoaderFetchTicketClass
	_DTOSLogLoaderFetchTicketClassOnce sync.Once
)

func getDTOSLogLoaderFetchTicketClass() DTOSLogLoaderFetchTicketClass {
	_DTOSLogLoaderFetchTicketClassOnce.Do(func() {
		_DTOSLogLoaderFetchTicketClass = DTOSLogLoaderFetchTicketClass{class: objc.GetClass("DTOSLogLoaderFetchTicket")}
	})
	return _DTOSLogLoaderFetchTicketClass
}

// GetDTOSLogLoaderFetchTicketClass returns the class object for DTOSLogLoaderFetchTicket.
func GetDTOSLogLoaderFetchTicketClass() DTOSLogLoaderFetchTicketClass {
	return getDTOSLogLoaderFetchTicketClass()
}

type DTOSLogLoaderFetchTicketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogLoaderFetchTicketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogLoaderFetchTicketClass) Alloc() DTOSLogLoaderFetchTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderFetchTicket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTOSLogLoaderFetchTicket.CurrentPosition]
//   - [DTOSLogLoaderFetchTicket.SetCurrentPosition]
//   - [DTOSLogLoaderFetchTicket.FetchStartTime]
//   - [DTOSLogLoaderFetchTicket.SetFetchStartTime]
//   - [DTOSLogLoaderFetchTicket.StartDateForLoader]
//   - [DTOSLogLoaderFetchTicket.WindowInSeconds]
//   - [DTOSLogLoaderFetchTicket.SetWindowInSeconds]
type DTOSLogLoaderFetchTicket struct {
	DTOSLogLoaderTicket
}

// DTOSLogLoaderFetchTicketFromID constructs a [DTOSLogLoaderFetchTicket] from an objc.ID.
func DTOSLogLoaderFetchTicketFromID(id objc.ID) DTOSLogLoaderFetchTicket {
	return DTOSLogLoaderFetchTicket{DTOSLogLoaderTicket: DTOSLogLoaderTicketFromID(id)}
}

// Ensure DTOSLogLoaderFetchTicket implements IDTOSLogLoaderFetchTicket.
var _ IDTOSLogLoaderFetchTicket = DTOSLogLoaderFetchTicket{}

// An interface definition for the [DTOSLogLoaderFetchTicket] class.
//
// # Methods
//
//   - [IDTOSLogLoaderFetchTicket.CurrentPosition]
//   - [IDTOSLogLoaderFetchTicket.SetCurrentPosition]
//   - [IDTOSLogLoaderFetchTicket.FetchStartTime]
//   - [IDTOSLogLoaderFetchTicket.SetFetchStartTime]
//   - [IDTOSLogLoaderFetchTicket.StartDateForLoader]
//   - [IDTOSLogLoaderFetchTicket.WindowInSeconds]
//   - [IDTOSLogLoaderFetchTicket.SetWindowInSeconds]
type IDTOSLogLoaderFetchTicket interface {
	IDTOSLogLoaderTicket

	// Topic: Methods

	CurrentPosition() unsafe.Pointer
	SetCurrentPosition(value unsafe.Pointer)
	FetchStartTime() float64
	SetFetchStartTime(value float64)
	StartDateForLoader(loader objectivec.IObject) objectivec.IObject
	WindowInSeconds() float64
	SetWindowInSeconds(value float64)
}

// Init initializes the instance.
func (d DTOSLogLoaderFetchTicket) Init() DTOSLogLoaderFetchTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderFetchTicket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogLoaderFetchTicket) Autorelease() DTOSLogLoaderFetchTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderFetchTicket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogLoaderFetchTicket creates a new DTOSLogLoaderFetchTicket instance.
func NewDTOSLogLoaderFetchTicket() DTOSLogLoaderFetchTicket {
	class := getDTOSLogLoaderFetchTicketClass()
	rv := objc.SendIfResponds[DTOSLogLoaderFetchTicket](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTOSLogLoaderFetchTicket) StartDateForLoader(loader objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("startDateForLoader:"), loader)
	return objectivec.Object{ID: rv}
}

func (d DTOSLogLoaderFetchTicket) CurrentPosition() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("currentPosition"))
	return rv
}
func (d DTOSLogLoaderFetchTicket) SetCurrentPosition(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCurrentPosition:"), value)
}
func (d DTOSLogLoaderFetchTicket) FetchStartTime() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("fetchStartTime"))
	return rv
}
func (d DTOSLogLoaderFetchTicket) SetFetchStartTime(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFetchStartTime:"), value)
}
func (d DTOSLogLoaderFetchTicket) WindowInSeconds() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("windowInSeconds"))
	return rv
}
func (d DTOSLogLoaderFetchTicket) SetWindowInSeconds(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setWindowInSeconds:"), value)
}
