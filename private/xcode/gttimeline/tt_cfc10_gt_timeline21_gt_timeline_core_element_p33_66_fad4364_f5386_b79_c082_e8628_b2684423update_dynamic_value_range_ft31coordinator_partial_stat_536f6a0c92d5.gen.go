// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PeerGroupValueRangeAndMembers] class.
var (
	_PeerGroupValueRangeAndMembersClass     PeerGroupValueRangeAndMembersClass
	_PeerGroupValueRangeAndMembersClassOnce sync.Once
)

func getPeerGroupValueRangeAndMembersClass() PeerGroupValueRangeAndMembersClass {
	_PeerGroupValueRangeAndMembersClassOnce.Do(func() {
		_PeerGroupValueRangeAndMembersClass = PeerGroupValueRangeAndMembersClass{class: objc.GetClass("_TtCFC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684423updateDynamicValueRangeFT31coordinatorPartialStateSnapshotVS_41GTTimelineCoordinatorPartialStateSnapshot16foregroundLayoutVS0_P33_66FAD4364F5386B79C082E8628B2684416ForegroundLayout17visualDefinitionsGSaGSqCS_26GTTimelineVisualDefinition___T_L_29PeerGroupValueRangeAndMembers")}
	})
	return _PeerGroupValueRangeAndMembersClass
}

// GetPeerGroupValueRangeAndMembersClass returns the class object for _TtCFC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684423updateDynamicValueRangeFT31coordinatorPartialStateSnapshotVS_41GTTimelineCoordinatorPartialStateSnapshot16foregroundLayoutVS0_P33_66FAD4364F5386B79C082E8628B2684416ForegroundLayout17visualDefinitionsGSaGSqCS_26GTTimelineVisualDefinition___T_L_29PeerGroupValueRangeAndMembers.
func GetPeerGroupValueRangeAndMembersClass() PeerGroupValueRangeAndMembersClass {
	return getPeerGroupValueRangeAndMembersClass()
}

type PeerGroupValueRangeAndMembersClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PeerGroupValueRangeAndMembersClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PeerGroupValueRangeAndMembersClass) Alloc() PeerGroupValueRangeAndMembers {
	rv := objc.SendIfResponds[PeerGroupValueRangeAndMembers](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PeerGroupValueRangeAndMembers struct {
	objectivec.Object
}

// PeerGroupValueRangeAndMembersFromID constructs a [PeerGroupValueRangeAndMembers] from an objc.ID.
func PeerGroupValueRangeAndMembersFromID(id objc.ID) PeerGroupValueRangeAndMembers {
	return PeerGroupValueRangeAndMembers{objectivec.Object{ID: id}}
}

// Ensure PeerGroupValueRangeAndMembers implements IPeerGroupValueRangeAndMembers.
var _ IPeerGroupValueRangeAndMembers = PeerGroupValueRangeAndMembers{}

// An interface definition for the [PeerGroupValueRangeAndMembers] class.
type IPeerGroupValueRangeAndMembers interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PeerGroupValueRangeAndMembers) Autorelease() PeerGroupValueRangeAndMembers {
	rv := objc.SendIfResponds[PeerGroupValueRangeAndMembers](p.ID, objc.Sel("autorelease"))
	return rv
}
