// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSReportedStateInfo] class.
var (
	_SSReportedStateInfoClass     SSReportedStateInfoClass
	_SSReportedStateInfoClassOnce sync.Once
)

func getSSReportedStateInfoClass() SSReportedStateInfoClass {
	_SSReportedStateInfoClassOnce.Do(func() {
		_SSReportedStateInfoClass = SSReportedStateInfoClass{class: objc.GetClass("_SSReportedStateInfo")}
	})
	return _SSReportedStateInfoClass
}

// GetSSReportedStateInfoClass returns the class object for _SSReportedStateInfo.
func GetSSReportedStateInfoClass() SSReportedStateInfoClass {
	return getSSReportedStateInfoClass()
}

type SSReportedStateInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSReportedStateInfoClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSReportedStateInfoClass) Alloc() SSReportedStateInfo {
	rv := objc.SendIfResponds[SSReportedStateInfo](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSReportedStateInfo.Domain]
//   - [SSReportedStateInfo.Label]
//   - [SSReportedStateInfo.Pid]
//   - [SSReportedStateInfo.ProcessImagePath]
//   - [SSReportedStateInfo.ProcessImageUUID]
//   - [SSReportedStateInfo.ProcessName]
//   - [SSReportedStateInfo.StableMetadata]
//   - [SSReportedStateInfo.InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath]
type SSReportedStateInfo struct {
	objectivec.Object
}

// SSReportedStateInfoFromID constructs a [SSReportedStateInfo] from an objc.ID.
func SSReportedStateInfoFromID(id objc.ID) SSReportedStateInfo {
	return SSReportedStateInfo{objectivec.Object{ID: id}}
}

// Ensure SSReportedStateInfo implements ISSReportedStateInfo.
var _ ISSReportedStateInfo = SSReportedStateInfo{}

// An interface definition for the [SSReportedStateInfo] class.
//
// # Methods
//
//   - [ISSReportedStateInfo.Domain]
//   - [ISSReportedStateInfo.Label]
//   - [ISSReportedStateInfo.Pid]
//   - [ISSReportedStateInfo.ProcessImagePath]
//   - [ISSReportedStateInfo.ProcessImageUUID]
//   - [ISSReportedStateInfo.ProcessName]
//   - [ISSReportedStateInfo.StableMetadata]
//   - [ISSReportedStateInfo.InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath]
type ISSReportedStateInfo interface {
	objectivec.IObject

	// Topic: Methods

	Domain() string
	Label() string
	Pid() foundation.NSNumber
	ProcessImagePath() string
	ProcessImageUUID() foundation.NSUUID
	ProcessName() string
	StableMetadata() foundation.INSDictionary
	InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, metadata objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateInfo
}

// Init initializes the instance.
func (s SSReportedStateInfo) Init() SSReportedStateInfo {
	rv := objc.SendIfResponds[SSReportedStateInfo](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSReportedStateInfo) Autorelease() SSReportedStateInfo {
	rv := objc.SendIfResponds[SSReportedStateInfo](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSReportedStateInfo creates a new SSReportedStateInfo instance.
func NewSSReportedStateInfo() SSReportedStateInfo {
	class := getSSReportedStateInfoClass()
	rv := objc.SendIfResponds[SSReportedStateInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSReportedStateInfoWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, metadata objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateInfo {
	instance := getSSReportedStateInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDomain:label:stableMetadata:pid:processName:processImageUUID:processImagePath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedStateInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDomain:label:stableMetadata:pid:processName:processImageUUID:processImagePath:"), domain, label, metadata, pid, name, uuid, path)
	return SSReportedStateInfoFromID(rv)
}

func (s SSReportedStateInfo) InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, metadata objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateInfo {
	rv := objc.SendIfResponds[SSReportedStateInfo](s.ID, objc.Sel("initWithDomain:label:stableMetadata:pid:processName:processImageUUID:processImagePath:"), domain, label, metadata, pid, name, uuid, path)
	return rv
}

func (s SSReportedStateInfo) Domain() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("domain"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateInfo) Label() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateInfo) Pid() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pid"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSReportedStateInfo) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateInfo) ProcessImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SSReportedStateInfo) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateInfo) StableMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stableMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
