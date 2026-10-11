// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [DTOSLogLoaderStopTicket] class.
var (
	_DTOSLogLoaderStopTicketClass     DTOSLogLoaderStopTicketClass
	_DTOSLogLoaderStopTicketClassOnce sync.Once
)

func getDTOSLogLoaderStopTicketClass() DTOSLogLoaderStopTicketClass {
	_DTOSLogLoaderStopTicketClassOnce.Do(func() {
		_DTOSLogLoaderStopTicketClass = DTOSLogLoaderStopTicketClass{class: objc.GetClass("DTOSLogLoaderStopTicket")}
	})
	return _DTOSLogLoaderStopTicketClass
}

// GetDTOSLogLoaderStopTicketClass returns the class object for DTOSLogLoaderStopTicket.
func GetDTOSLogLoaderStopTicketClass() DTOSLogLoaderStopTicketClass {
	return getDTOSLogLoaderStopTicketClass()
}

type DTOSLogLoaderStopTicketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogLoaderStopTicketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogLoaderStopTicketClass) Alloc() DTOSLogLoaderStopTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderStopTicket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type DTOSLogLoaderStopTicket struct {
	DTOSLogLoaderTicket
}

// DTOSLogLoaderStopTicketFromID constructs a [DTOSLogLoaderStopTicket] from an objc.ID.
func DTOSLogLoaderStopTicketFromID(id objc.ID) DTOSLogLoaderStopTicket {
	return DTOSLogLoaderStopTicket{DTOSLogLoaderTicket: DTOSLogLoaderTicketFromID(id)}
}

// Ensure DTOSLogLoaderStopTicket implements IDTOSLogLoaderStopTicket.
var _ IDTOSLogLoaderStopTicket = DTOSLogLoaderStopTicket{}

// An interface definition for the [DTOSLogLoaderStopTicket] class.
type IDTOSLogLoaderStopTicket interface {
	IDTOSLogLoaderTicket
}

// Init initializes the instance.
func (d DTOSLogLoaderStopTicket) Init() DTOSLogLoaderStopTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderStopTicket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogLoaderStopTicket) Autorelease() DTOSLogLoaderStopTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderStopTicket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogLoaderStopTicket creates a new DTOSLogLoaderStopTicket instance.
func NewDTOSLogLoaderStopTicket() DTOSLogLoaderStopTicket {
	class := getDTOSLogLoaderStopTicketClass()
	rv := objc.SendIfResponds[DTOSLogLoaderStopTicket](objc.ID(class.class), objc.Sel("new"))
	return rv
}
