// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTKPConfiguration protocol.
type DTKPConfiguration interface {
	objectivec.IObject

	// Apply protocol.
	Apply() objectivec.IObject

	// BufferSize protocol.
	BufferSize() uint64

	// CollectionInterval protocol.
	CollectionInterval() uint64

	// CollectionMode protocol.
	CollectionMode() byte

	// EnabledKPCClasses protocol.
	EnabledKPCClasses() uint32

	// GenerateConfigWords protocol.
	GenerateConfigWords() objectivec.IObject

	// HasEnabledCounting protocol.
	HasEnabledCounting() bool

	// HasEnabledCountingWithManualConfiguration protocol.
	HasEnabledCountingWithManualConfiguration() bool

	// ProviderOptions protocol.
	ProviderOptions() objectivec.IObject

	// Reset protocol.
	Reset() objectivec.IObject

	// SetBufferSize protocol.
	SetBufferSize(size uint64)

	// SetCollectionInterval protocol.
	SetCollectionInterval(interval uint64)

	// SetCollectionMode protocol.
	SetCollectionMode(mode byte)

	// SetProviderOptions protocol.
	SetProviderOptions(options objectivec.IObject)

	// Triggers protocol.
	Triggers() objectivec.IObject
}

// DTKPConfigurationObject wraps an existing Objective-C object that conforms to the DTKPConfiguration protocol.
type DTKPConfigurationObject struct {
	objectivec.Object
}

func (o DTKPConfigurationObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTKPConfigurationObjectFromID constructs a [DTKPConfigurationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTKPConfigurationObjectFromID(id objc.ID) DTKPConfigurationObject {
	return DTKPConfigurationObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTKPConfigurationObject) Apply() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("apply"))
	return objectivec.Object{ID: rv}
}
func (o DTKPConfigurationObject) BufferSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("bufferSize"))
	return rv
}
func (o DTKPConfigurationObject) CollectionInterval() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("collectionInterval"))
	return rv
}
func (o DTKPConfigurationObject) CollectionMode() byte {
	rv := objc.SendIfResponds[byte](o.ID, objc.Sel("collectionMode"))
	return rv
}
func (o DTKPConfigurationObject) EnabledKPCClasses() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("enabledKPCClasses"))
	return rv
}
func (o DTKPConfigurationObject) GenerateConfigWords() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("generateConfigWords"))
	return objectivec.Object{ID: rv}
}
func (o DTKPConfigurationObject) HasEnabledCounting() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasEnabledCounting"))
	return rv
}
func (o DTKPConfigurationObject) HasEnabledCountingWithManualConfiguration() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasEnabledCountingWithManualConfiguration"))
	return rv
}
func (o DTKPConfigurationObject) ProviderOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("providerOptions"))
	return objectivec.Object{ID: rv}
}
func (o DTKPConfigurationObject) Reset() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reset"))
	return objectivec.Object{ID: rv}
}
func (o DTKPConfigurationObject) SetBufferSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setBufferSize:"), size)
}
func (o DTKPConfigurationObject) SetCollectionInterval(interval uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCollectionInterval:"), interval)
}
func (o DTKPConfigurationObject) SetCollectionMode(mode byte) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setCollectionMode:"), mode)
}
func (o DTKPConfigurationObject) SetProviderOptions(options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setProviderOptions:"), options)
}
func (o DTKPConfigurationObject) Triggers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("triggers"))
	return objectivec.Object{ID: rv}
}
