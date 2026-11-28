// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogLoaderTicket] class.
var (
	_DTOSLogLoaderTicketClass     DTOSLogLoaderTicketClass
	_DTOSLogLoaderTicketClassOnce sync.Once
)

func getDTOSLogLoaderTicketClass() DTOSLogLoaderTicketClass {
	_DTOSLogLoaderTicketClassOnce.Do(func() {
		_DTOSLogLoaderTicketClass = DTOSLogLoaderTicketClass{class: objc.GetClass("DTOSLogLoaderTicket")}
	})
	return _DTOSLogLoaderTicketClass
}

// GetDTOSLogLoaderTicketClass returns the class object for DTOSLogLoaderTicket.
func GetDTOSLogLoaderTicketClass() DTOSLogLoaderTicketClass {
	return getDTOSLogLoaderTicketClass()
}

type DTOSLogLoaderTicketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogLoaderTicketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogLoaderTicketClass) Alloc() DTOSLogLoaderTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderTicket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTOSLogLoaderTicket.EscortAgentLoader]
//   - [DTOSLogLoaderTicket.HoldAgentLoader]
//   - [DTOSLogLoaderTicket.NeedsHold]
//   - [DTOSLogLoaderTicket.PrepareAgentLoader]
type DTOSLogLoaderTicket struct {
	objectivec.Object
}

// DTOSLogLoaderTicketFromID constructs a [DTOSLogLoaderTicket] from an objc.ID.
func DTOSLogLoaderTicketFromID(id objc.ID) DTOSLogLoaderTicket {
	return DTOSLogLoaderTicket{objectivec.Object{ID: id}}
}

// Ensure DTOSLogLoaderTicket implements IDTOSLogLoaderTicket.
var _ IDTOSLogLoaderTicket = DTOSLogLoaderTicket{}

// An interface definition for the [DTOSLogLoaderTicket] class.
//
// # Methods
//
//   - [IDTOSLogLoaderTicket.EscortAgentLoader]
//   - [IDTOSLogLoaderTicket.HoldAgentLoader]
//   - [IDTOSLogLoaderTicket.NeedsHold]
//   - [IDTOSLogLoaderTicket.PrepareAgentLoader]
type IDTOSLogLoaderTicket interface {
	objectivec.IObject

	// Topic: Methods

	EscortAgentLoader(agent objectivec.IObject, loader objectivec.IObject)
	HoldAgentLoader(agent objectivec.IObject, loader objectivec.IObject)
	NeedsHold() bool
	PrepareAgentLoader(agent objectivec.IObject, loader objectivec.IObject)
}

// Init initializes the instance.
func (d DTOSLogLoaderTicket) Init() DTOSLogLoaderTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderTicket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogLoaderTicket) Autorelease() DTOSLogLoaderTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderTicket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogLoaderTicket creates a new DTOSLogLoaderTicket instance.
func NewDTOSLogLoaderTicket() DTOSLogLoaderTicket {
	class := getDTOSLogLoaderTicketClass()
	rv := objc.SendIfResponds[DTOSLogLoaderTicket](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTOSLogLoaderTicket) EscortAgentLoader(agent objectivec.IObject, loader objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("escortAgent:loader:"), agent, loader)
}
func (d DTOSLogLoaderTicket) HoldAgentLoader(agent objectivec.IObject, loader objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("holdAgent:loader:"), agent, loader)
}
func (d DTOSLogLoaderTicket) NeedsHold() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("needsHold"))
	return rv
}
func (d DTOSLogLoaderTicket) PrepareAgentLoader(agent objectivec.IObject, loader objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("prepareAgent:loader:"), agent, loader)
}
