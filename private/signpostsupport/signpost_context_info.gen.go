// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostContextInfo] class.
var (
	_SignpostContextInfoClass     SignpostContextInfoClass
	_SignpostContextInfoClassOnce sync.Once
)

func getSignpostContextInfoClass() SignpostContextInfoClass {
	_SignpostContextInfoClassOnce.Do(func() {
		_SignpostContextInfoClass = SignpostContextInfoClass{class: objc.GetClass("SignpostContextInfo")}
	})
	return _SignpostContextInfoClass
}

// GetSignpostContextInfoClass returns the class object for SignpostContextInfo.
func GetSignpostContextInfoClass() SignpostContextInfoClass {
	return getSignpostContextInfoClass()
}

type SignpostContextInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostContextInfoClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostContextInfoClass) Alloc() SignpostContextInfo {
	rv := objc.SendIfResponds[SignpostContextInfo](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostContextInfo.ContextId]
//   - [SignpostContextInfo.EarliestMCT]
//   - [SignpostContextInfo.ExecutablePath]
//   - [SignpostContextInfo.FrameSeed]
//   - [SignpostContextInfo.InProcessAnimationDisplayTargetMCT]
//   - [SignpostContextInfo.Pid]
//   - [SignpostContextInfo.PreviousPresentationMCT]
//   - [SignpostContextInfo.ProcessName]
//   - [SignpostContextInfo.TransactionSeed]
//   - [SignpostContextInfo.InitWithContextInfoEvent]
//   - [SignpostContextInfo.InitWithContextInfoEventContributor]
type SignpostContextInfo struct {
	objectivec.Object
}

// SignpostContextInfoFromID constructs a [SignpostContextInfo] from an objc.ID.
func SignpostContextInfoFromID(id objc.ID) SignpostContextInfo {
	return SignpostContextInfo{objectivec.Object{ID: id}}
}

// Ensure SignpostContextInfo implements ISignpostContextInfo.
var _ ISignpostContextInfo = SignpostContextInfo{}

// An interface definition for the [SignpostContextInfo] class.
//
// # Methods
//
//   - [ISignpostContextInfo.ContextId]
//   - [ISignpostContextInfo.EarliestMCT]
//   - [ISignpostContextInfo.ExecutablePath]
//   - [ISignpostContextInfo.FrameSeed]
//   - [ISignpostContextInfo.InProcessAnimationDisplayTargetMCT]
//   - [ISignpostContextInfo.Pid]
//   - [ISignpostContextInfo.PreviousPresentationMCT]
//   - [ISignpostContextInfo.ProcessName]
//   - [ISignpostContextInfo.TransactionSeed]
//   - [ISignpostContextInfo.InitWithContextInfoEvent]
//   - [ISignpostContextInfo.InitWithContextInfoEventContributor]
type ISignpostContextInfo interface {
	objectivec.IObject

	// Topic: Methods

	ContextId() uint32
	EarliestMCT() uint64
	ExecutablePath() string
	FrameSeed() uint32
	InProcessAnimationDisplayTargetMCT() uint64
	Pid() int32
	PreviousPresentationMCT() uint64
	ProcessName() string
	TransactionSeed() uint32
	InitWithContextInfoEvent(event objectivec.IObject) SignpostContextInfo
	InitWithContextInfoEventContributor(event objectivec.IObject, contributor unsafe.Pointer) SignpostContextInfo
}

// Init initializes the instance.
func (s SignpostContextInfo) Init() SignpostContextInfo {
	rv := objc.SendIfResponds[SignpostContextInfo](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostContextInfo) Autorelease() SignpostContextInfo {
	rv := objc.SendIfResponds[SignpostContextInfo](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostContextInfo creates a new SignpostContextInfo instance.
func NewSignpostContextInfo() SignpostContextInfo {
	class := getSignpostContextInfoClass()
	rv := objc.SendIfResponds[SignpostContextInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSignpostContextInfoWithContextInfoEvent(event objectivec.IObject) SignpostContextInfo {
	instance := getSignpostContextInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContextInfoEvent:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostContextInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContextInfoEvent:"), event)
	return SignpostContextInfoFromID(rv)
}

func NewSignpostContextInfoWithContextInfoEventContributor(event objectivec.IObject, contributor unsafe.Pointer) SignpostContextInfo {
	instance := getSignpostContextInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContextInfoEvent:contributor:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SignpostContextInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContextInfoEvent:contributor:"), event, contributor)
	return SignpostContextInfoFromID(rv)
}

func (s SignpostContextInfo) InitWithContextInfoEvent(event objectivec.IObject) SignpostContextInfo {
	rv := objc.SendIfResponds[SignpostContextInfo](s.ID, objc.Sel("initWithContextInfoEvent:"), event)
	return rv
}
func (s SignpostContextInfo) InitWithContextInfoEventContributor(event objectivec.IObject, contributor unsafe.Pointer) SignpostContextInfo {
	rv := objc.SendIfResponds[SignpostContextInfo](s.ID, objc.Sel("initWithContextInfoEvent:contributor:"), event, contributor)
	return rv
}

func (s SignpostContextInfo) ContextId() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("contextId"))
	return rv
}
func (s SignpostContextInfo) EarliestMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("earliestMCT"))
	return rv
}
func (s SignpostContextInfo) ExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("executablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostContextInfo) FrameSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("frameSeed"))
	return rv
}
func (s SignpostContextInfo) InProcessAnimationDisplayTargetMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("inProcessAnimationDisplayTargetMCT"))
	return rv
}
func (s SignpostContextInfo) Pid() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("pid"))
	return rv
}
func (s SignpostContextInfo) PreviousPresentationMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("previousPresentationMCT"))
	return rv
}
func (s SignpostContextInfo) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostContextInfo) TransactionSeed() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("transactionSeed"))
	return rv
}
