// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogLoaderPrepareTicket] class.
var (
	_DTOSLogLoaderPrepareTicketClass     DTOSLogLoaderPrepareTicketClass
	_DTOSLogLoaderPrepareTicketClassOnce sync.Once
)

func getDTOSLogLoaderPrepareTicketClass() DTOSLogLoaderPrepareTicketClass {
	_DTOSLogLoaderPrepareTicketClassOnce.Do(func() {
		_DTOSLogLoaderPrepareTicketClass = DTOSLogLoaderPrepareTicketClass{class: objc.GetClass("DTOSLogLoaderPrepareTicket")}
	})
	return _DTOSLogLoaderPrepareTicketClass
}

// GetDTOSLogLoaderPrepareTicketClass returns the class object for DTOSLogLoaderPrepareTicket.
func GetDTOSLogLoaderPrepareTicketClass() DTOSLogLoaderPrepareTicketClass {
	return getDTOSLogLoaderPrepareTicketClass()
}

type DTOSLogLoaderPrepareTicketClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogLoaderPrepareTicketClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogLoaderPrepareTicketClass) Alloc() DTOSLogLoaderPrepareTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderPrepareTicket](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTOSLogLoaderPrepareTicket._setupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason]
//   - [DTOSLogLoaderPrepareTicket.Configuration]
//   - [DTOSLogLoaderPrepareTicket.SetConfiguration]
type DTOSLogLoaderPrepareTicket struct {
	DTOSLogLoaderTicket
}

// DTOSLogLoaderPrepareTicketFromID constructs a [DTOSLogLoaderPrepareTicket] from an objc.ID.
func DTOSLogLoaderPrepareTicketFromID(id objc.ID) DTOSLogLoaderPrepareTicket {
	return DTOSLogLoaderPrepareTicket{DTOSLogLoaderTicket: DTOSLogLoaderTicketFromID(id)}
}

// Ensure DTOSLogLoaderPrepareTicket implements IDTOSLogLoaderPrepareTicket.
var _ IDTOSLogLoaderPrepareTicket = DTOSLogLoaderPrepareTicket{}

// An interface definition for the [DTOSLogLoaderPrepareTicket] class.
//
// # Methods
//
//   - [IDTOSLogLoaderPrepareTicket._setupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason]
//   - [IDTOSLogLoaderPrepareTicket.Configuration]
//   - [IDTOSLogLoaderPrepareTicket.SetConfiguration]
type IDTOSLogLoaderPrepareTicket interface {
	IDTOSLogLoaderTicket

	// Topic: Methods

	_setupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason(store objectivec.IObject, agent objectivec.IObject, source bool, reason objectivec.IObject)
	Configuration() IDTOSLogLoaderConfiguration
	SetConfiguration(value IDTOSLogLoaderConfiguration)
}

// Init initializes the instance.
func (d DTOSLogLoaderPrepareTicket) Init() DTOSLogLoaderPrepareTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderPrepareTicket](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogLoaderPrepareTicket) Autorelease() DTOSLogLoaderPrepareTicket {
	rv := objc.SendIfResponds[DTOSLogLoaderPrepareTicket](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogLoaderPrepareTicket creates a new DTOSLogLoaderPrepareTicket instance.
func NewDTOSLogLoaderPrepareTicket() DTOSLogLoaderPrepareTicket {
	class := getDTOSLogLoaderPrepareTicketClass()
	rv := objc.SendIfResponds[DTOSLogLoaderPrepareTicket](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTOSLogLoaderPrepareTicket) _setupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason(store objectivec.IObject, agent objectivec.IObject, source bool, reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setupLoaderForLoggedEventStore:agent:setDatesBasedOnSource:genericFailureReason:"), store, agent, source, reason)
}

// SetupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason is an exported wrapper for the private method _setupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason.
func (d DTOSLogLoaderPrepareTicket) SetupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason(store objectivec.IObject, agent objectivec.IObject, source bool, reason objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupLoaderForLoggedEventStore:agent:setDatesBasedOnSource:genericFailureReason:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupLoaderForLoggedEventStore:agent:setDatesBasedOnSource:genericFailureReason:"}
		return err
	}
	d._setupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason(store, agent, source, reason)
	return nil
}

// CanSetupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason reports whether the receiver responds to the private selector _setupLoaderForLoggedEventStore:agent:setDatesBasedOnSource:genericFailureReason:.
func (d DTOSLogLoaderPrepareTicket) CanSetupLoaderForLoggedEventStoreAgentSetDatesBasedOnSourceGenericFailureReason() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupLoaderForLoggedEventStore:agent:setDatesBasedOnSource:genericFailureReason:"))
}

func (d DTOSLogLoaderPrepareTicket) Configuration() IDTOSLogLoaderConfiguration {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("configuration"))
	return DTOSLogLoaderConfigurationFromID(objc.ID(rv))
}
func (d DTOSLogLoaderPrepareTicket) SetConfiguration(value IDTOSLogLoaderConfiguration) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConfiguration:"), value)
}
