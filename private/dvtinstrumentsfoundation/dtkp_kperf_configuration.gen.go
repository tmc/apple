// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTKPKperfConfiguration] class.
var (
	_DTKPKperfConfigurationClass     DTKPKperfConfigurationClass
	_DTKPKperfConfigurationClassOnce sync.Once
)

func getDTKPKperfConfigurationClass() DTKPKperfConfigurationClass {
	_DTKPKperfConfigurationClassOnce.Do(func() {
		_DTKPKperfConfigurationClass = DTKPKperfConfigurationClass{class: objc.GetClass("DTKPKperfConfiguration")}
	})
	return _DTKPKperfConfigurationClass
}

// GetDTKPKperfConfigurationClass returns the class object for DTKPKperfConfiguration.
func GetDTKPKperfConfigurationClass() DTKPKperfConfigurationClass {
	return getDTKPKperfConfigurationClass()
}

type DTKPKperfConfigurationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTKPKperfConfigurationClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTKPKperfConfigurationClass) Alloc() DTKPKperfConfiguration {
	rv := objc.SendIfResponds[DTKPKperfConfiguration](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTKPKperfConfiguration._disableKdebugCodes]
//   - [DTKPKperfConfiguration._enableKdebugCodes]
//   - [DTKPKperfConfiguration._reinitializeKperf]
//   - [DTKPKperfConfiguration._validateConfigLocked]
//   - [DTKPKperfConfiguration.AddCodeSet]
//   - [DTKPKperfConfiguration.AllTriggerTime]
//   - [DTKPKperfConfiguration.Apply]
//   - [DTKPKperfConfiguration.BufferSize]
//   - [DTKPKperfConfiguration.SetBufferSize]
//   - [DTKPKperfConfiguration.ClearAllTriggerTime]
//   - [DTKPKperfConfiguration.ClearTriggerKDebug]
//   - [DTKPKperfConfiguration.ClearTriggerPMI]
//   - [DTKPKperfConfiguration.ClearTriggerTimeAtIndex]
//   - [DTKPKperfConfiguration.CollectionInterval]
//   - [DTKPKperfConfiguration.SetCollectionInterval]
//   - [DTKPKperfConfiguration.CollectionMode]
//   - [DTKPKperfConfiguration.SetCollectionMode]
//   - [DTKPKperfConfiguration.CounterAllocator]
//   - [DTKPKperfConfiguration.CreateTriggerKDebug]
//   - [DTKPKperfConfiguration.CreateTriggerPMI]
//   - [DTKPKperfConfiguration.CreateTriggerTime]
//   - [DTKPKperfConfiguration.EnabledKPCClasses]
//   - [DTKPKperfConfiguration.FirstTriggerTime]
//   - [DTKPKperfConfiguration.GenerateConfigWords]
//   - [DTKPKperfConfiguration.HasEnabledCounting]
//   - [DTKPKperfConfiguration.HasEnabledCountingWithManualConfiguration]
//   - [DTKPKperfConfiguration.ProviderOptions]
//   - [DTKPKperfConfiguration.SetProviderOptions]
//   - [DTKPKperfConfiguration.QueryCodeSet]
//   - [DTKPKperfConfiguration.QueryCounterAllocator]
//   - [DTKPKperfConfiguration.Reset]
//   - [DTKPKperfConfiguration.SetRecountConfiguration]
//   - [DTKPKperfConfiguration.TriggerKDebug]
//   - [DTKPKperfConfiguration.TriggerPMI]
//   - [DTKPKperfConfiguration.Triggers]
//   - [DTKPKperfConfiguration.DebugDescription]
//   - [DTKPKperfConfiguration.Description]
//   - [DTKPKperfConfiguration.Hash]
//   - [DTKPKperfConfiguration.Superclass]
type DTKPKperfConfiguration struct {
	objectivec.Object
}

// DTKPKperfConfigurationFromID constructs a [DTKPKperfConfiguration] from an objc.ID.
func DTKPKperfConfigurationFromID(id objc.ID) DTKPKperfConfiguration {
	return DTKPKperfConfiguration{objectivec.Object{ID: id}}
}

// Ensure DTKPKperfConfiguration implements IDTKPKperfConfiguration.
var _ IDTKPKperfConfiguration = DTKPKperfConfiguration{}

// An interface definition for the [DTKPKperfConfiguration] class.
//
// # Methods
//
//   - [IDTKPKperfConfiguration._disableKdebugCodes]
//   - [IDTKPKperfConfiguration._enableKdebugCodes]
//   - [IDTKPKperfConfiguration._reinitializeKperf]
//   - [IDTKPKperfConfiguration._validateConfigLocked]
//   - [IDTKPKperfConfiguration.AddCodeSet]
//   - [IDTKPKperfConfiguration.AllTriggerTime]
//   - [IDTKPKperfConfiguration.Apply]
//   - [IDTKPKperfConfiguration.BufferSize]
//   - [IDTKPKperfConfiguration.SetBufferSize]
//   - [IDTKPKperfConfiguration.ClearAllTriggerTime]
//   - [IDTKPKperfConfiguration.ClearTriggerKDebug]
//   - [IDTKPKperfConfiguration.ClearTriggerPMI]
//   - [IDTKPKperfConfiguration.ClearTriggerTimeAtIndex]
//   - [IDTKPKperfConfiguration.CollectionInterval]
//   - [IDTKPKperfConfiguration.SetCollectionInterval]
//   - [IDTKPKperfConfiguration.CollectionMode]
//   - [IDTKPKperfConfiguration.SetCollectionMode]
//   - [IDTKPKperfConfiguration.CounterAllocator]
//   - [IDTKPKperfConfiguration.CreateTriggerKDebug]
//   - [IDTKPKperfConfiguration.CreateTriggerPMI]
//   - [IDTKPKperfConfiguration.CreateTriggerTime]
//   - [IDTKPKperfConfiguration.EnabledKPCClasses]
//   - [IDTKPKperfConfiguration.FirstTriggerTime]
//   - [IDTKPKperfConfiguration.GenerateConfigWords]
//   - [IDTKPKperfConfiguration.HasEnabledCounting]
//   - [IDTKPKperfConfiguration.HasEnabledCountingWithManualConfiguration]
//   - [IDTKPKperfConfiguration.ProviderOptions]
//   - [IDTKPKperfConfiguration.SetProviderOptions]
//   - [IDTKPKperfConfiguration.QueryCodeSet]
//   - [IDTKPKperfConfiguration.QueryCounterAllocator]
//   - [IDTKPKperfConfiguration.Reset]
//   - [IDTKPKperfConfiguration.SetRecountConfiguration]
//   - [IDTKPKperfConfiguration.TriggerKDebug]
//   - [IDTKPKperfConfiguration.TriggerPMI]
//   - [IDTKPKperfConfiguration.Triggers]
//   - [IDTKPKperfConfiguration.DebugDescription]
//   - [IDTKPKperfConfiguration.Description]
//   - [IDTKPKperfConfiguration.Hash]
//   - [IDTKPKperfConfiguration.Superclass]
type IDTKPKperfConfiguration interface {
	objectivec.IObject

	// Topic: Methods

	_disableKdebugCodes()
	_enableKdebugCodes()
	_reinitializeKperf() objectivec.IObject
	_validateConfigLocked() objectivec.IObject
	AddCodeSet(set objectivec.IObject)
	AllTriggerTime() objectivec.IObject
	Apply() objectivec.IObject
	BufferSize() uint64
	SetBufferSize(value uint64)
	ClearAllTriggerTime()
	ClearTriggerKDebug()
	ClearTriggerPMI()
	ClearTriggerTimeAtIndex(index uint64)
	CollectionInterval() uint64
	SetCollectionInterval(value uint64)
	CollectionMode() byte
	SetCollectionMode(value byte)
	CounterAllocator() objectivec.IObject
	CreateTriggerKDebug(kDebug []objectivec.IObject) objectivec.IObject
	CreateTriggerPMI(pmi []objectivec.IObject) objectivec.IObject
	CreateTriggerTime(time []objectivec.IObject) objectivec.IObject
	EnabledKPCClasses() uint32
	FirstTriggerTime() objectivec.IObject
	GenerateConfigWords() objectivec.IObject
	HasEnabledCounting() bool
	HasEnabledCountingWithManualConfiguration() bool
	ProviderOptions() foundation.INSDictionary
	SetProviderOptions(value foundation.INSDictionary)
	QueryCodeSet() IDTKPKDebugCodeSet
	QueryCounterAllocator() objectivec.IObject
	Reset() objectivec.IObject
	SetRecountConfiguration(configuration objectivec.IObject)
	TriggerKDebug() objectivec.IObject
	TriggerPMI() objectivec.IObject
	Triggers() foundation.INSArray
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTKPKperfConfiguration) Init() DTKPKperfConfiguration {
	rv := objc.SendIfResponds[DTKPKperfConfiguration](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTKPKperfConfiguration) Autorelease() DTKPKperfConfiguration {
	rv := objc.SendIfResponds[DTKPKperfConfiguration](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTKPKperfConfiguration creates a new DTKPKperfConfiguration instance.
func NewDTKPKperfConfiguration() DTKPKperfConfiguration {
	class := getDTKPKperfConfigurationClass()
	rv := objc.SendIfResponds[DTKPKperfConfiguration](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTKPKperfConfiguration) _disableKdebugCodes() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_disableKdebugCodes"))
}

// DisableKdebugCodes is an exported wrapper for the private method _disableKdebugCodes.
func (d DTKPKperfConfiguration) DisableKdebugCodes() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_disableKdebugCodes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_disableKdebugCodes"}
		return err
	}
	d._disableKdebugCodes()
	return nil
}

// CanDisableKdebugCodes reports whether the receiver responds to the private selector _disableKdebugCodes.
func (d DTKPKperfConfiguration) CanDisableKdebugCodes() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_disableKdebugCodes"))
}
func (d DTKPKperfConfiguration) _enableKdebugCodes() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_enableKdebugCodes"))
}

// EnableKdebugCodes is an exported wrapper for the private method _enableKdebugCodes.
func (d DTKPKperfConfiguration) EnableKdebugCodes() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_enableKdebugCodes")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_enableKdebugCodes"}
		return err
	}
	d._enableKdebugCodes()
	return nil
}

// CanEnableKdebugCodes reports whether the receiver responds to the private selector _enableKdebugCodes.
func (d DTKPKperfConfiguration) CanEnableKdebugCodes() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_enableKdebugCodes"))
}
func (d DTKPKperfConfiguration) _reinitializeKperf() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_reinitializeKperf"))
	return objectivec.Object{ID: rv}
}

// ReinitializeKperf is an exported wrapper for the private method _reinitializeKperf.
func (d DTKPKperfConfiguration) ReinitializeKperf() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_reinitializeKperf")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_reinitializeKperf"}
		return nil, err
	}
	return d._reinitializeKperf(), nil
}

// CanReinitializeKperf reports whether the receiver responds to the private selector _reinitializeKperf.
func (d DTKPKperfConfiguration) CanReinitializeKperf() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_reinitializeKperf"))
}
func (d DTKPKperfConfiguration) _validateConfigLocked() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_validateConfigLocked"))
	return objectivec.Object{ID: rv}
}

// ValidateConfigLocked is an exported wrapper for the private method _validateConfigLocked.
func (d DTKPKperfConfiguration) ValidateConfigLocked() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_validateConfigLocked")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_validateConfigLocked"}
		return nil, err
	}
	return d._validateConfigLocked(), nil
}

// CanValidateConfigLocked reports whether the receiver responds to the private selector _validateConfigLocked.
func (d DTKPKperfConfiguration) CanValidateConfigLocked() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_validateConfigLocked"))
}
func (d DTKPKperfConfiguration) AddCodeSet(set objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("addCodeSet:"), set)
}
func (d DTKPKperfConfiguration) AllTriggerTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allTriggerTime"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) Apply() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("apply"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) ClearAllTriggerTime() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("clearAllTriggerTime"))
}
func (d DTKPKperfConfiguration) ClearTriggerKDebug() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("clearTriggerKDebug"))
}
func (d DTKPKperfConfiguration) ClearTriggerPMI() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("clearTriggerPMI"))
}
func (d DTKPKperfConfiguration) ClearTriggerTimeAtIndex(index uint64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("clearTriggerTimeAtIndex:"), index)
}
func (d DTKPKperfConfiguration) CounterAllocator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("counterAllocator"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) CreateTriggerKDebug(kDebug []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createTriggerKDebug:"), objectivec.IObjectSliceToNSArray(kDebug))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) CreateTriggerPMI(pmi []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createTriggerPMI:"), objectivec.IObjectSliceToNSArray(pmi))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) CreateTriggerTime(time []objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("createTriggerTime:"), objectivec.IObjectSliceToNSArray(time))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) FirstTriggerTime() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("firstTriggerTime"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) GenerateConfigWords() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("generateConfigWords"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) QueryCounterAllocator() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("queryCounterAllocator"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) Reset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("reset"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) SetRecountConfiguration(configuration objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("setRecountConfiguration:"), configuration)
}
func (d DTKPKperfConfiguration) TriggerKDebug() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("triggerKDebug"))
	return objectivec.Object{ID: rv}
}
func (d DTKPKperfConfiguration) TriggerPMI() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("triggerPMI"))
	return objectivec.Object{ID: rv}
}

func (d DTKPKperfConfiguration) BufferSize() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("bufferSize"))
	return rv
}
func (d DTKPKperfConfiguration) SetBufferSize(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBufferSize:"), value)
}
func (d DTKPKperfConfiguration) CollectionInterval() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("collectionInterval"))
	return rv
}
func (d DTKPKperfConfiguration) SetCollectionInterval(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCollectionInterval:"), value)
}
func (d DTKPKperfConfiguration) CollectionMode() byte {
	rv := objc.SendIfResponds[byte](d.ID, objc.Sel("collectionMode"))
	return rv
}
func (d DTKPKperfConfiguration) SetCollectionMode(value byte) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCollectionMode:"), value)
}
func (d DTKPKperfConfiguration) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPKperfConfiguration) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTKPKperfConfiguration) EnabledKPCClasses() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("enabledKPCClasses"))
	return rv
}
func (d DTKPKperfConfiguration) HasEnabledCounting() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasEnabledCounting"))
	return rv
}
func (d DTKPKperfConfiguration) HasEnabledCountingWithManualConfiguration() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasEnabledCountingWithManualConfiguration"))
	return rv
}
func (d DTKPKperfConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTKPKperfConfiguration) ProviderOptions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("providerOptions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DTKPKperfConfiguration) SetProviderOptions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProviderOptions:"), value)
}
func (d DTKPKperfConfiguration) QueryCodeSet() IDTKPKDebugCodeSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("queryCodeSet"))
	return DTKPKDebugCodeSetFromID(objc.ID(rv))
}
func (d DTKPKperfConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
func (d DTKPKperfConfiguration) Triggers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("triggers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
