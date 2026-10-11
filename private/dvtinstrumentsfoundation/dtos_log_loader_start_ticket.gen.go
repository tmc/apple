// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DTOSLogLoaderStartTicket] class.
var (
	_DTOSLogLoaderStartTicketClass     DTOSLogLoaderStartTicketClass
	_DTOSLogLoaderStartTicketClassOnce sync.Once
)

func getDTOSLogLoaderStartTicketClass() DTOSLogLoaderStartTicketClass {
	_DTOSLogLoaderStartTicketClassOnce.Do(func() {
		_DTOSLogLoaderStartTicketClass = DTOSLogLoaderStartTicketClass{class: objc.GetClass("DTOSLogLoaderStartTicket")}
	})
	return _DTOSLogLoaderStartTicketClass
}

// GetDTOSLogLoaderStartTicketClass returns the class object for DTOSLogLoaderStartTicket.
func GetDTOSLogLoaderStartTicketClass() DTOSLogLoaderStartTicketClass {
	return getDTOSLogLoaderStartTicketClass()
}

type DTOSLogLoaderStartTicketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogLoaderStartTicketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogLoaderStartTicketClass) Alloc() DTOSLogLoaderStartTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderStartTicket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTOSLogLoaderStartTicket struct {
	DTOSLogLoaderTicket
}

// DTOSLogLoaderStartTicketFromID constructs a [DTOSLogLoaderStartTicket] from an objc.ID.
func DTOSLogLoaderStartTicketFromID(id objc.ID) DTOSLogLoaderStartTicket {
	return DTOSLogLoaderStartTicket{DTOSLogLoaderTicket: DTOSLogLoaderTicketFromID(id)}
}

// Ensure DTOSLogLoaderStartTicket implements IDTOSLogLoaderStartTicket.
var _ IDTOSLogLoaderStartTicket = DTOSLogLoaderStartTicket{}

// An interface definition for the [DTOSLogLoaderStartTicket] class.
type IDTOSLogLoaderStartTicket interface {
	IDTOSLogLoaderTicket
}

// Init initializes the instance.
func (d DTOSLogLoaderStartTicket) Init() DTOSLogLoaderStartTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderStartTicket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogLoaderStartTicket) Autorelease() DTOSLogLoaderStartTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderStartTicket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogLoaderStartTicket creates a new DTOSLogLoaderStartTicket instance.
func NewDTOSLogLoaderStartTicket() DTOSLogLoaderStartTicket {
	class := getDTOSLogLoaderStartTicketClass()
	rv := objc.SendIfResponds[DTOSLogLoaderStartTicket](objc.ID(class.class), objc.Sel("new"))
	return rv
}
