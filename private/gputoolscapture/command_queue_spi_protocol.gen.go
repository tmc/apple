// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLCommandQueueSPI protocol.
type MTLCommandQueueSPI interface {
	objectivec.IObject

	// StatLocations protocol.
	StatLocations() uint64

	// StatOptions protocol.
	StatOptions() uint64

	// AvailableCounters protocol.
	AvailableCounters() objectivec.IObject

	// AvailableCountersAndDict protocol.
	AvailableCountersAndDict() objectivec.IObject

	// BackgroundTrackingPID protocol.
	BackgroundTrackingPID() int32

	// CommitQueue protocol.
	CommitQueue() objectivec.IObject

	// CommitSynchronously protocol.
	CommitSynchronously() bool

	// CommitsWithQoS protocol.
	CommitsWithQoS() bool

	// CompletionQueue protocol.
	CompletionQueue() objectivec.IObject

	// CounterInfo protocol.
	CounterInfo() objectivec.IObject

	// DisableCrossQueueHazardTracking protocol.
	DisableCrossQueueHazardTracking() bool

	// DispatchAvailableCompletionNotifications protocol.
	DispatchAvailableCompletionNotifications()

	// ExecutionEnabled protocol.
	ExecutionEnabled() bool

	// Finish protocol.
	Finish()

	// GetBackgroundGPUPriority protocol.
	GetBackgroundGPUPriority() uint64

	// GetGPUPriority protocol.
	GetGPUPriority() uint64

	// GetRequestedCounters protocol.
	GetRequestedCounters() objectivec.IObject

	// GetStatLocations protocol.
	GetStatLocations() uint64

	// GetStatOptions protocol.
	GetStatOptions() uint64

	// IsOpenGLQueue protocol.
	IsOpenGLQueue() bool

	// IsProfilingEnabled protocol.
	IsProfilingEnabled() bool

	// IsStatEnabled protocol.
	IsStatEnabled() bool

	// MaxCommandBufferCount protocol.
	MaxCommandBufferCount() uint64

	// NumInternalSampleCounters protocol.
	NumInternalSampleCounters() uint64

	// NumRequestedCounters protocol.
	NumRequestedCounters() uint64

	// QosLevel protocol.
	QosLevel() uint64

	// RequestCounters protocol.
	RequestCounters(counters objectivec.IObject) int32

	// RequestCountersWithIndex protocol.
	RequestCountersWithIndex(counters objectivec.IObject, index uint64) int32

	// SetBackgroundGPUPriority protocol.
	SetBackgroundGPUPriority(gPUPriority uint64) bool

	// SetBackgroundGPUPriorityOffset protocol.
	SetBackgroundGPUPriorityOffset(gPUPriority uint64, offset uint16) bool

	// SetBackgroundTrackingPID protocol.
	SetBackgroundTrackingPID(pid int32)

	// SetCompletionQueue protocol.
	SetCompletionQueue(queue objectivec.IObject)

	// SetCounterInfo protocol.
	SetCounterInfo(info objectivec.IObject)

	// SetExecutionEnabled protocol.
	SetExecutionEnabled(enabled bool)

	// SetGPUPriority protocol.
	SetGPUPriority(gPUPriority uint64) bool

	// SetGPUPriorityOffset protocol.
	SetGPUPriorityOffset(gPUPriority uint64, offset uint16) bool

	// SetNumInternalSampleCounters protocol.
	SetNumInternalSampleCounters(counters uint64)

	// SetNumRequestedCounters protocol.
	SetNumRequestedCounters(counters uint64)

	// SetProfilingEnabled protocol.
	SetProfilingEnabled(enabled bool)

	// SetSkipRender protocol.
	SetSkipRender(render bool)

	// SetStatEnabled protocol.
	SetStatEnabled(enabled bool)

	// SetStatLocations protocol.
	SetStatLocations(locations uint64)

	// SetStatOptions protocol.
	SetStatOptions(options uint64)

	// SetSubmissionQueue protocol.
	SetSubmissionQueue(queue objectivec.IObject)

	// SkipRender protocol.
	SkipRender() bool

	// SubdivideCounterList protocol.
	SubdivideCounterList(list objectivec.IObject) objectivec.IObject
}

// MTLCommandQueueSPIObject wraps an existing Objective-C object that conforms to the MTLCommandQueueSPI protocol.
type MTLCommandQueueSPIObject struct {
	objectivec.Object
}

func (o MTLCommandQueueSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLCommandQueueSPIObjectFromID constructs a [MTLCommandQueueSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLCommandQueueSPIObjectFromID(id objc.ID) MTLCommandQueueSPIObject {
	return MTLCommandQueueSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLCommandQueueSPIObject) StatLocations() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("StatLocations"))
	return rv
}
func (o MTLCommandQueueSPIObject) StatOptions() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("StatOptions"))
	return rv
}
func (o MTLCommandQueueSPIObject) AvailableCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableCounters"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueSPIObject) AvailableCountersAndDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("availableCountersAndDict"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueSPIObject) BackgroundTrackingPID() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("backgroundTrackingPID"))
	return rv
}
func (o MTLCommandQueueSPIObject) CommitQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("commitQueue"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueSPIObject) CommitSynchronously() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("commitSynchronously"))
	return rv
}
func (o MTLCommandQueueSPIObject) CommitsWithQoS() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("commitsWithQoS"))
	return rv
}
func (o MTLCommandQueueSPIObject) CompletionQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("completionQueue"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueSPIObject) CounterInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("counterInfo"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueSPIObject) DisableCrossQueueHazardTracking() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("disableCrossQueueHazardTracking"))
	return rv
}
func (o MTLCommandQueueSPIObject) DispatchAvailableCompletionNotifications() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("dispatchAvailableCompletionNotifications"))
}
func (o MTLCommandQueueSPIObject) ExecutionEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("executionEnabled"))
	return rv
}
func (o MTLCommandQueueSPIObject) Finish() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("finish"))
}
func (o MTLCommandQueueSPIObject) GetBackgroundGPUPriority() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getBackgroundGPUPriority"))
	return rv
}
func (o MTLCommandQueueSPIObject) GetGPUPriority() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getGPUPriority"))
	return rv
}
func (o MTLCommandQueueSPIObject) GetRequestedCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("getRequestedCounters"))
	return objectivec.Object{ID: rv}
}
func (o MTLCommandQueueSPIObject) GetStatLocations() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getStatLocations"))
	return rv
}
func (o MTLCommandQueueSPIObject) GetStatOptions() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("getStatOptions"))
	return rv
}
func (o MTLCommandQueueSPIObject) IsOpenGLQueue() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isOpenGLQueue"))
	return rv
}
func (o MTLCommandQueueSPIObject) IsProfilingEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isProfilingEnabled"))
	return rv
}
func (o MTLCommandQueueSPIObject) IsStatEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isStatEnabled"))
	return rv
}
func (o MTLCommandQueueSPIObject) MaxCommandBufferCount() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("maxCommandBufferCount"))
	return rv
}
func (o MTLCommandQueueSPIObject) NumInternalSampleCounters() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("numInternalSampleCounters"))
	return rv
}
func (o MTLCommandQueueSPIObject) NumRequestedCounters() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("numRequestedCounters"))
	return rv
}
func (o MTLCommandQueueSPIObject) QosLevel() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("qosLevel"))
	return rv
}
func (o MTLCommandQueueSPIObject) RequestCounters(counters objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("requestCounters:"), counters)
	return rv
}
func (o MTLCommandQueueSPIObject) RequestCountersWithIndex(counters objectivec.IObject, index uint64) int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("requestCounters:withIndex:"), counters, index)
	return rv
}
func (o MTLCommandQueueSPIObject) SetBackgroundGPUPriority(gPUPriority uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("setBackgroundGPUPriority:"), gPUPriority)
	return rv
}
func (o MTLCommandQueueSPIObject) SetBackgroundGPUPriorityOffset(gPUPriority uint64, offset uint16) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("setBackgroundGPUPriority:offset:"), gPUPriority, offset)
	return rv
}
func (o MTLCommandQueueSPIObject) SetBackgroundTrackingPID(pid int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBackgroundTrackingPID:"), pid)
}
func (o MTLCommandQueueSPIObject) SetCompletionQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCompletionQueue:"), queue)
}
func (o MTLCommandQueueSPIObject) SetCounterInfo(info objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCounterInfo:"), info)
}
func (o MTLCommandQueueSPIObject) SetExecutionEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setExecutionEnabled:"), enabled)
}
func (o MTLCommandQueueSPIObject) SetGPUPriority(gPUPriority uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("setGPUPriority:"), gPUPriority)
	return rv
}
func (o MTLCommandQueueSPIObject) SetGPUPriorityOffset(gPUPriority uint64, offset uint16) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("setGPUPriority:offset:"), gPUPriority, offset)
	return rv
}
func (o MTLCommandQueueSPIObject) SetNumInternalSampleCounters(counters uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setNumInternalSampleCounters:"), counters)
}
func (o MTLCommandQueueSPIObject) SetNumRequestedCounters(counters uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setNumRequestedCounters:"), counters)
}
func (o MTLCommandQueueSPIObject) SetProfilingEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProfilingEnabled:"), enabled)
}
func (o MTLCommandQueueSPIObject) SetSkipRender(render bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSkipRender:"), render)
}
func (o MTLCommandQueueSPIObject) SetStatEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStatEnabled:"), enabled)
}
func (o MTLCommandQueueSPIObject) SetStatLocations(locations uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStatLocations:"), locations)
}
func (o MTLCommandQueueSPIObject) SetStatOptions(options uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setStatOptions:"), options)
}
func (o MTLCommandQueueSPIObject) SetSubmissionQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSubmissionQueue:"), queue)
}
func (o MTLCommandQueueSPIObject) SkipRender() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("skipRender"))
	return rv
}
func (o MTLCommandQueueSPIObject) SubdivideCounterList(list objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("subdivideCounterList:"), list)
	return objectivec.Object{ID: rv}
}
