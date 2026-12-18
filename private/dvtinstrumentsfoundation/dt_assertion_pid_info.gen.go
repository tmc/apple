// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssertionPidInfo] class.
var (
	_DTAssertionPidInfoClass     DTAssertionPidInfoClass
	_DTAssertionPidInfoClassOnce sync.Once
)

func getDTAssertionPidInfoClass() DTAssertionPidInfoClass {
	_DTAssertionPidInfoClassOnce.Do(func() {
		_DTAssertionPidInfoClass = DTAssertionPidInfoClass{class: objc.GetClass("DTAssertionPidInfo")}
	})
	return _DTAssertionPidInfoClass
}

// GetDTAssertionPidInfoClass returns the class object for DTAssertionPidInfo.
func GetDTAssertionPidInfoClass() DTAssertionPidInfoClass {
	return getDTAssertionPidInfoClass()
}

type DTAssertionPidInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssertionPidInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssertionPidInfoClass) Alloc() DTAssertionPidInfo {
	rv := objc.SendIfResponds[DTAssertionPidInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssertionPidInfo.AddClaimForClient]
//   - [DTAssertionPidInfo.Blocks]
//   - [DTAssertionPidInfo.HasNoMoreClients]
//   - [DTAssertionPidInfo.Pid]
//   - [DTAssertionPidInfo.RemoveAssertions]
//   - [DTAssertionPidInfo.RemoveClaimFromClient]
//   - [DTAssertionPidInfo.InitForPidWithRemoveBlocksOnBehalfOfClient]
type DTAssertionPidInfo struct {
	objectivec.Object
}

// DTAssertionPidInfoFromID constructs a [DTAssertionPidInfo] from an objc.ID.
func DTAssertionPidInfoFromID(id objc.ID) DTAssertionPidInfo {
	return DTAssertionPidInfo{objectivec.Object{ID: id}}
}

// Ensure DTAssertionPidInfo implements IDTAssertionPidInfo.
var _ IDTAssertionPidInfo = DTAssertionPidInfo{}

// An interface definition for the [DTAssertionPidInfo] class.
//
// # Methods
//
//   - [IDTAssertionPidInfo.AddClaimForClient]
//   - [IDTAssertionPidInfo.Blocks]
//   - [IDTAssertionPidInfo.HasNoMoreClients]
//   - [IDTAssertionPidInfo.Pid]
//   - [IDTAssertionPidInfo.RemoveAssertions]
//   - [IDTAssertionPidInfo.RemoveClaimFromClient]
//   - [IDTAssertionPidInfo.InitForPidWithRemoveBlocksOnBehalfOfClient]
type IDTAssertionPidInfo interface {
	objectivec.IObject

	// Topic: Methods

	AddClaimForClient(client objectivec.IObject)
	Blocks() foundation.INSArray
	HasNoMoreClients() bool
	Pid() int32
	RemoveAssertions()
	RemoveClaimFromClient(client objectivec.IObject) bool
	InitForPidWithRemoveBlocksOnBehalfOfClient(pid int32, blocks objectivec.IObject, client objectivec.IObject) DTAssertionPidInfo
}

// Init initializes the instance.
func (d DTAssertionPidInfo) Init() DTAssertionPidInfo {
	rv := objc.SendIfResponds[DTAssertionPidInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssertionPidInfo) Autorelease() DTAssertionPidInfo {
	rv := objc.SendIfResponds[DTAssertionPidInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssertionPidInfo creates a new DTAssertionPidInfo instance.
func NewDTAssertionPidInfo() DTAssertionPidInfo {
	class := getDTAssertionPidInfoClass()
	rv := objc.SendIfResponds[DTAssertionPidInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTAssertionPidInfoForPidWithRemoveBlocksOnBehalfOfClient(pid int32, blocks objectivec.IObject, client objectivec.IObject) DTAssertionPidInfo {
	instance := getDTAssertionPidInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForPid:withRemoveBlocks:onBehalfOfClient:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssertionPidInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForPid:withRemoveBlocks:onBehalfOfClient:"), pid, blocks, client)
	return DTAssertionPidInfoFromID(rv)
}

func (d DTAssertionPidInfo) AddClaimForClient(client objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("addClaimForClient:"), client)
}
func (d DTAssertionPidInfo) HasNoMoreClients() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasNoMoreClients"))
	return rv
}
func (d DTAssertionPidInfo) RemoveAssertions() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeAssertions"))
}
func (d DTAssertionPidInfo) RemoveClaimFromClient(client objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("removeClaimFromClient:"), client)
	return rv
}
func (d DTAssertionPidInfo) InitForPidWithRemoveBlocksOnBehalfOfClient(pid int32, blocks objectivec.IObject, client objectivec.IObject) DTAssertionPidInfo {
	rv := objc.SendIfResponds[DTAssertionPidInfo](d.ID, objc.Sel("initForPid:withRemoveBlocks:onBehalfOfClient:"), pid, blocks, client)
	return rv
}

func (d DTAssertionPidInfo) Blocks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("blocks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DTAssertionPidInfo) Pid() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("pid"))
	return rv
}
