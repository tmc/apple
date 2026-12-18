// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSReportedStateAggregationKey] class.
var (
	_SSReportedStateAggregationKeyClass     SSReportedStateAggregationKeyClass
	_SSReportedStateAggregationKeyClassOnce sync.Once
)

func getSSReportedStateAggregationKeyClass() SSReportedStateAggregationKeyClass {
	_SSReportedStateAggregationKeyClassOnce.Do(func() {
		_SSReportedStateAggregationKeyClass = SSReportedStateAggregationKeyClass{class: objc.GetClass("SSReportedStateAggregationKey")}
	})
	return _SSReportedStateAggregationKeyClass
}

// GetSSReportedStateAggregationKeyClass returns the class object for SSReportedStateAggregationKey.
func GetSSReportedStateAggregationKeyClass() SSReportedStateAggregationKeyClass {
	return getSSReportedStateAggregationKeyClass()
}

type SSReportedStateAggregationKeyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSReportedStateAggregationKeyClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSReportedStateAggregationKeyClass) Alloc() SSReportedStateAggregationKey {
	rv := objc.SendIfResponds[SSReportedStateAggregationKey](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSReportedStateAggregationKey._initWithInfo]
//   - [SSReportedStateAggregationKey.Domain]
//   - [SSReportedStateAggregationKey.Info]
//   - [SSReportedStateAggregationKey.Label]
//   - [SSReportedStateAggregationKey.Pid]
//   - [SSReportedStateAggregationKey.ProcessImagePath]
//   - [SSReportedStateAggregationKey.ProcessImageUUID]
//   - [SSReportedStateAggregationKey.ProcessName]
//   - [SSReportedStateAggregationKey.StableMetadata]
//   - [SSReportedStateAggregationKey.StableState]
//   - [SSReportedStateAggregationKey.InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath]
//   - [SSReportedStateAggregationKey.InitWithDomainLabelStableStatePidProcessNameProcessImageUUIDProcessImagePath]
type SSReportedStateAggregationKey struct {
	objectivec.Object
}

// SSReportedStateAggregationKeyFromID constructs a [SSReportedStateAggregationKey] from an objc.ID.
func SSReportedStateAggregationKeyFromID(id objc.ID) SSReportedStateAggregationKey {
	return SSReportedStateAggregationKey{objectivec.Object{ID: id}}
}

// Ensure SSReportedStateAggregationKey implements ISSReportedStateAggregationKey.
var _ ISSReportedStateAggregationKey = SSReportedStateAggregationKey{}

// An interface definition for the [SSReportedStateAggregationKey] class.
//
// # Methods
//
//   - [ISSReportedStateAggregationKey._initWithInfo]
//   - [ISSReportedStateAggregationKey.Domain]
//   - [ISSReportedStateAggregationKey.Info]
//   - [ISSReportedStateAggregationKey.Label]
//   - [ISSReportedStateAggregationKey.Pid]
//   - [ISSReportedStateAggregationKey.ProcessImagePath]
//   - [ISSReportedStateAggregationKey.ProcessImageUUID]
//   - [ISSReportedStateAggregationKey.ProcessName]
//   - [ISSReportedStateAggregationKey.StableMetadata]
//   - [ISSReportedStateAggregationKey.StableState]
//   - [ISSReportedStateAggregationKey.InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath]
//   - [ISSReportedStateAggregationKey.InitWithDomainLabelStableStatePidProcessNameProcessImageUUIDProcessImagePath]
type ISSReportedStateAggregationKey interface {
	objectivec.IObject

	// Topic: Methods

	_initWithInfo(info objectivec.IObject) objectivec.IObject
	Domain() string
	Info() ISSReportedStateInfo
	Label() string
	Pid() foundation.NSNumber
	ProcessImagePath() string
	ProcessImageUUID() foundation.NSUUID
	ProcessName() string
	StableMetadata() foundation.INSDictionary
	StableState() foundation.INSDictionary
	InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, metadata objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateAggregationKey
	InitWithDomainLabelStableStatePidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, state objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateAggregationKey
}

// Init initializes the instance.
func (s SSReportedStateAggregationKey) Init() SSReportedStateAggregationKey {
	rv := objc.SendIfResponds[SSReportedStateAggregationKey](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSReportedStateAggregationKey) Autorelease() SSReportedStateAggregationKey {
	rv := objc.SendIfResponds[SSReportedStateAggregationKey](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSReportedStateAggregationKey creates a new SSReportedStateAggregationKey instance.
func NewSSReportedStateAggregationKey() SSReportedStateAggregationKey {
	class := getSSReportedStateAggregationKeyClass()
	rv := objc.SendIfResponds[SSReportedStateAggregationKey](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSReportedStateAggregationKeyWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, metadata objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateAggregationKey {
	instance := getSSReportedStateAggregationKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDomain:label:stableMetadata:pid:processName:processImageUUID:processImagePath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedStateAggregationKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDomain:label:stableMetadata:pid:processName:processImageUUID:processImagePath:"), domain, label, metadata, pid, name, uuid, path)
	return SSReportedStateAggregationKeyFromID(rv)
}

func NewSSReportedStateAggregationKeyWithDomainLabelStableStatePidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, state objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateAggregationKey {
	instance := getSSReportedStateAggregationKeyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDomain:label:stableState:pid:processName:processImageUUID:processImagePath:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSReportedStateAggregationKey{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDomain:label:stableState:pid:processName:processImageUUID:processImagePath:"), domain, label, state, pid, name, uuid, path)
	return SSReportedStateAggregationKeyFromID(rv)
}

func (s SSReportedStateAggregationKey) _initWithInfo(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithInfo:"), info)
	return objectivec.Object{ID: rv}
}

// InitWithInfo is an exported wrapper for the private method _initWithInfo.
func (s SSReportedStateAggregationKey) InitWithInfo(info objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithInfo:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithInfo:"}
		return nil, err
	}
	return s._initWithInfo(info), nil
}

// CanInitWithInfo reports whether the receiver responds to the private selector _initWithInfo:.
func (s SSReportedStateAggregationKey) CanInitWithInfo() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithInfo:"))
}
func (s SSReportedStateAggregationKey) InitWithDomainLabelStableMetadataPidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, metadata objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateAggregationKey {
	rv := objc.SendIfResponds[SSReportedStateAggregationKey](s.ID, objc.Sel("initWithDomain:label:stableMetadata:pid:processName:processImageUUID:processImagePath:"), domain, label, metadata, pid, name, uuid, path)
	return rv
}
func (s SSReportedStateAggregationKey) InitWithDomainLabelStableStatePidProcessNameProcessImageUUIDProcessImagePath(domain objectivec.IObject, label objectivec.IObject, state objectivec.IObject, pid objectivec.IObject, name objectivec.IObject, uuid objectivec.IObject, path objectivec.IObject) SSReportedStateAggregationKey {
	rv := objc.SendIfResponds[SSReportedStateAggregationKey](s.ID, objc.Sel("initWithDomain:label:stableState:pid:processName:processImageUUID:processImagePath:"), domain, label, state, pid, name, uuid, path)
	return rv
}

func (s SSReportedStateAggregationKey) Domain() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("domain"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateAggregationKey) Info() ISSReportedStateInfo {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("info"))
	return SSReportedStateInfoFromID(objc.ID(rv))
}
func (s SSReportedStateAggregationKey) Label() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("label"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateAggregationKey) Pid() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pid"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSReportedStateAggregationKey) ProcessImagePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImagePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateAggregationKey) ProcessImageUUID() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processImageUUID"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}
func (s SSReportedStateAggregationKey) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSReportedStateAggregationKey) StableMetadata() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stableMetadata"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSReportedStateAggregationKey) StableState() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("stableState"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
