// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTOSLogLoader] class.
var (
	_DTOSLogLoaderClass     DTOSLogLoaderClass
	_DTOSLogLoaderClassOnce sync.Once
)

func getDTOSLogLoaderClass() DTOSLogLoaderClass {
	_DTOSLogLoaderClassOnce.Do(func() {
		_DTOSLogLoaderClass = DTOSLogLoaderClass{class: objc.GetClass("DTOSLogLoader")}
	})
	return _DTOSLogLoaderClass
}

// GetDTOSLogLoaderClass returns the class object for DTOSLogLoader.
func GetDTOSLogLoaderClass() DTOSLogLoaderClass {
	return getDTOSLogLoaderClass()
}

type DTOSLogLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTOSLogLoaderClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTOSLogLoaderClass) Alloc() DTOSLogLoader {
	rv := objc.SendIfResponds[DTOSLogLoader](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTOSLogLoader._escortAgentToExitWithTicket]
//   - [DTOSLogLoader._handleRecord]
//   - [DTOSLogLoader._holdReceivedAgentTicket]
//   - [DTOSLogLoader._performResetOnOutputStream]
//   - [DTOSLogLoader._prepareAgentToExecuteWithTicket]
//   - [DTOSLogLoader._setupCommonStreamParameters]
//   - [DTOSLogLoader._setupLiveStream]
//   - [DTOSLogLoader._setupLoggedStreamForNextChunk]
//   - [DTOSLogLoader._stackReferenceForRepeatedString]
//   - [DTOSLogLoader._stackReferenceForRepeatedUUID]
//   - [DTOSLogLoader.Delegate]
//   - [DTOSLogLoader.SetDelegate]
//   - [DTOSLogLoader.FailureReason]
//   - [DTOSLogLoader.Invalidate]
//   - [DTOSLogLoader.TicketToFetchDataWindowFetchStartTime]
//   - [DTOSLogLoader.TicketToPrepareConfiguration]
//   - [DTOSLogLoader.TicketToStartStream]
//   - [DTOSLogLoader.TicketToStopStream]
type DTOSLogLoader struct {
	objectivec.Object
}

// DTOSLogLoaderFromID constructs a [DTOSLogLoader] from an objc.ID.
func DTOSLogLoaderFromID(id objc.ID) DTOSLogLoader {
	return DTOSLogLoader{objectivec.Object{ID: id}}
}

// NOTE: DTOSLogLoader embeds objectivec.Object because the parent type is
// unavailable, but IDTOSLogLoader embeds IXRMobileAgentQueueStop, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTOSLogLoader] class.
//
// # Methods
//
//   - [IDTOSLogLoader._escortAgentToExitWithTicket]
//   - [IDTOSLogLoader._handleRecord]
//   - [IDTOSLogLoader._holdReceivedAgentTicket]
//   - [IDTOSLogLoader._performResetOnOutputStream]
//   - [IDTOSLogLoader._prepareAgentToExecuteWithTicket]
//   - [IDTOSLogLoader._setupCommonStreamParameters]
//   - [IDTOSLogLoader._setupLiveStream]
//   - [IDTOSLogLoader._setupLoggedStreamForNextChunk]
//   - [IDTOSLogLoader._stackReferenceForRepeatedString]
//   - [IDTOSLogLoader._stackReferenceForRepeatedUUID]
//   - [IDTOSLogLoader.Delegate]
//   - [IDTOSLogLoader.SetDelegate]
//   - [IDTOSLogLoader.FailureReason]
//   - [IDTOSLogLoader.Invalidate]
//   - [IDTOSLogLoader.TicketToFetchDataWindowFetchStartTime]
//   - [IDTOSLogLoader.TicketToPrepareConfiguration]
//   - [IDTOSLogLoader.TicketToStartStream]
//   - [IDTOSLogLoader.TicketToStopStream]
type IDTOSLogLoader interface {
	IXRMobileAgentQueueStop

	// Topic: Methods

	_escortAgentToExitWithTicket(exit objectivec.IObject, ticket objectivec.IObject)
	_handleRecord(record objectivec.IObject)
	_holdReceivedAgentTicket(agent objectivec.IObject, ticket objectivec.IObject) bool
	_performResetOnOutputStream()
	_prepareAgentToExecuteWithTicket(execute objectivec.IObject, ticket objectivec.IObject)
	_setupCommonStreamParameters(parameters objectivec.IObject)
	_setupLiveStream(stream objectivec.IObject)
	_setupLoggedStreamForNextChunk(chunk objectivec.IObject) objectivec.IObject
	_stackReferenceForRepeatedString(string_ objectivec.IObject) objectivec.IObject
	_stackReferenceForRepeatedUUID(uuid objectivec.IObject) objectivec.IObject
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	FailureReason() foundation.NSError
	Invalidate()
	TicketToFetchDataWindowFetchStartTime(data objectivec.IObject, window float64, time float64) objectivec.IObject
	TicketToPrepareConfiguration(prepare objectivec.IObject, configuration objectivec.IObject) objectivec.IObject
	TicketToStartStream(stream objectivec.IObject) objectivec.IObject
	TicketToStopStream(stream objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (d DTOSLogLoader) Init() DTOSLogLoader {
	rv := objc.SendIfResponds[DTOSLogLoader](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTOSLogLoader) Autorelease() DTOSLogLoader {
	rv := objc.SendIfResponds[DTOSLogLoader](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTOSLogLoader creates a new DTOSLogLoader instance.
func NewDTOSLogLoader() DTOSLogLoader {
	class := getDTOSLogLoaderClass()
	rv := objc.SendIfResponds[DTOSLogLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTOSLogLoader) _escortAgentToExitWithTicket(exit objectivec.IObject, ticket objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_escortAgentToExit:withTicket:"), exit, ticket)
}

// EscortAgentToExitWithTicket is an exported wrapper for the private method _escortAgentToExitWithTicket.
func (d DTOSLogLoader) EscortAgentToExitWithTicket(exit objectivec.IObject, ticket objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_escortAgentToExit:withTicket:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_escortAgentToExit:withTicket:"}
		return err
	}
	d._escortAgentToExitWithTicket(exit, ticket)
	return nil
}

// CanEscortAgentToExitWithTicket reports whether the receiver responds to the private selector _escortAgentToExit:withTicket:.
func (d DTOSLogLoader) CanEscortAgentToExitWithTicket() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_escortAgentToExit:withTicket:"))
}
func (d DTOSLogLoader) _handleRecord(record objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_handleRecord:"), record)
}

// HandleRecord is an exported wrapper for the private method _handleRecord.
func (d DTOSLogLoader) HandleRecord(record objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_handleRecord:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleRecord:"}
		return err
	}
	d._handleRecord(record)
	return nil
}

// CanHandleRecord reports whether the receiver responds to the private selector _handleRecord:.
func (d DTOSLogLoader) CanHandleRecord() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_handleRecord:"))
}
func (d DTOSLogLoader) _holdReceivedAgentTicket(agent objectivec.IObject, ticket objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("_holdReceivedAgent:ticket:"), agent, ticket)
	return rv
}

// HoldReceivedAgentTicket is an exported wrapper for the private method _holdReceivedAgentTicket.
func (d DTOSLogLoader) HoldReceivedAgentTicket(agent objectivec.IObject, ticket objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_holdReceivedAgent:ticket:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_holdReceivedAgent:ticket:"}
		return false, err
	}
	return d._holdReceivedAgentTicket(agent, ticket), nil
}

// CanHoldReceivedAgentTicket reports whether the receiver responds to the private selector _holdReceivedAgent:ticket:.
func (d DTOSLogLoader) CanHoldReceivedAgentTicket() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_holdReceivedAgent:ticket:"))
}
func (d DTOSLogLoader) _performResetOnOutputStream() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_performResetOnOutputStream"))
}

// PerformResetOnOutputStream is an exported wrapper for the private method _performResetOnOutputStream.
func (d DTOSLogLoader) PerformResetOnOutputStream() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_performResetOnOutputStream")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_performResetOnOutputStream"}
		return err
	}
	d._performResetOnOutputStream()
	return nil
}

// CanPerformResetOnOutputStream reports whether the receiver responds to the private selector _performResetOnOutputStream.
func (d DTOSLogLoader) CanPerformResetOnOutputStream() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_performResetOnOutputStream"))
}
func (d DTOSLogLoader) _prepareAgentToExecuteWithTicket(execute objectivec.IObject, ticket objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_prepareAgentToExecute:withTicket:"), execute, ticket)
}

// PrepareAgentToExecuteWithTicket is an exported wrapper for the private method _prepareAgentToExecuteWithTicket.
func (d DTOSLogLoader) PrepareAgentToExecuteWithTicket(execute objectivec.IObject, ticket objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_prepareAgentToExecute:withTicket:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_prepareAgentToExecute:withTicket:"}
		return err
	}
	d._prepareAgentToExecuteWithTicket(execute, ticket)
	return nil
}

// CanPrepareAgentToExecuteWithTicket reports whether the receiver responds to the private selector _prepareAgentToExecute:withTicket:.
func (d DTOSLogLoader) CanPrepareAgentToExecuteWithTicket() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_prepareAgentToExecute:withTicket:"))
}
func (d DTOSLogLoader) _setupCommonStreamParameters(parameters objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setupCommonStreamParameters:"), parameters)
}

// SetupCommonStreamParameters is an exported wrapper for the private method _setupCommonStreamParameters.
func (d DTOSLogLoader) SetupCommonStreamParameters(parameters objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupCommonStreamParameters:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupCommonStreamParameters:"}
		return err
	}
	d._setupCommonStreamParameters(parameters)
	return nil
}

// CanSetupCommonStreamParameters reports whether the receiver responds to the private selector _setupCommonStreamParameters:.
func (d DTOSLogLoader) CanSetupCommonStreamParameters() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupCommonStreamParameters:"))
}
func (d DTOSLogLoader) _setupLiveStream(stream objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setupLiveStream:"), stream)
}

// SetupLiveStream is an exported wrapper for the private method _setupLiveStream.
func (d DTOSLogLoader) SetupLiveStream(stream objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupLiveStream:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupLiveStream:"}
		return err
	}
	d._setupLiveStream(stream)
	return nil
}

// CanSetupLiveStream reports whether the receiver responds to the private selector _setupLiveStream:.
func (d DTOSLogLoader) CanSetupLiveStream() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupLiveStream:"))
}
func (d DTOSLogLoader) _setupLoggedStreamForNextChunk(chunk objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_setupLoggedStreamForNextChunk:"), chunk)
	return objectivec.Object{ID: rv}
}

// SetupLoggedStreamForNextChunk is an exported wrapper for the private method _setupLoggedStreamForNextChunk.
func (d DTOSLogLoader) SetupLoggedStreamForNextChunk(chunk objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupLoggedStreamForNextChunk:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupLoggedStreamForNextChunk:"}
		return nil, err
	}
	return d._setupLoggedStreamForNextChunk(chunk), nil
}

// CanSetupLoggedStreamForNextChunk reports whether the receiver responds to the private selector _setupLoggedStreamForNextChunk:.
func (d DTOSLogLoader) CanSetupLoggedStreamForNextChunk() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupLoggedStreamForNextChunk:"))
}
func (d DTOSLogLoader) _stackReferenceForRepeatedString(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_stackReferenceForRepeatedString:"), string_)
	return objectivec.Object{ID: rv}
}

// StackReferenceForRepeatedString is an exported wrapper for the private method _stackReferenceForRepeatedString.
func (d DTOSLogLoader) StackReferenceForRepeatedString(string_ objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_stackReferenceForRepeatedString:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_stackReferenceForRepeatedString:"}
		return nil, err
	}
	return d._stackReferenceForRepeatedString(string_), nil
}

// CanStackReferenceForRepeatedString reports whether the receiver responds to the private selector _stackReferenceForRepeatedString:.
func (d DTOSLogLoader) CanStackReferenceForRepeatedString() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_stackReferenceForRepeatedString:"))
}
func (d DTOSLogLoader) _stackReferenceForRepeatedUUID(uuid objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_stackReferenceForRepeatedUUID:"), uuid)
	return objectivec.Object{ID: rv}
}

// StackReferenceForRepeatedUUID is an exported wrapper for the private method _stackReferenceForRepeatedUUID.
func (d DTOSLogLoader) StackReferenceForRepeatedUUID(uuid objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_stackReferenceForRepeatedUUID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_stackReferenceForRepeatedUUID:"}
		return nil, err
	}
	return d._stackReferenceForRepeatedUUID(uuid), nil
}

// CanStackReferenceForRepeatedUUID reports whether the receiver responds to the private selector _stackReferenceForRepeatedUUID:.
func (d DTOSLogLoader) CanStackReferenceForRepeatedUUID() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_stackReferenceForRepeatedUUID:"))
}
func (d DTOSLogLoader) Invalidate() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("invalidate"))
}
func (d DTOSLogLoader) TicketToFetchDataWindowFetchStartTime(data objectivec.IObject, window float64, time float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ticketToFetchData:window:fetchStartTime:"), data, window, time)
	return objectivec.Object{ID: rv}
}
func (d DTOSLogLoader) TicketToPrepareConfiguration(prepare objectivec.IObject, configuration objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ticketToPrepare:configuration:"), prepare, configuration)
	return objectivec.Object{ID: rv}
}
func (d DTOSLogLoader) TicketToStartStream(stream objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ticketToStartStream:"), stream)
	return objectivec.Object{ID: rv}
}
func (d DTOSLogLoader) TicketToStopStream(stream objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ticketToStopStream:"), stream)
	return objectivec.Object{ID: rv}
}

func (_DTOSLogLoaderClass DTOSLogLoaderClass) Heartbeat() {
	objc.SendIfResponds[struct{}](objc.ID(_DTOSLogLoaderClass.class), objc.Sel("heartbeat"))
}
func (_DTOSLogLoaderClass DTOSLogLoaderClass) HeartbeatPredicate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTOSLogLoaderClass.class), objc.Sel("heartbeatPredicate"))
	return objectivec.Object{ID: rv}
}

func (d DTOSLogLoader) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("delegate"))
	return rv
}
func (d DTOSLogLoader) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDelegate:"), value)
}
func (d DTOSLogLoader) FailureReason() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("failureReason"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
