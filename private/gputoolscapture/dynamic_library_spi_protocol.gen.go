// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDynamicLibrarySPI protocol.
type MTLDynamicLibrarySPI interface {
	objectivec.IObject

	// BinaryData protocol.
	BinaryData() objectivec.IObject

	// DebugInstrumentationData protocol.
	DebugInstrumentationData() objectivec.IObject

	// ExportedFunctions protocol.
	ExportedFunctions() objectivec.IObject

	// ExportedVariables protocol.
	ExportedVariables() objectivec.IObject

	// FormattedDescription protocol.
	FormattedDescription(description uint64) objectivec.IObject

	// GlobalConstantsBase protocol.
	GlobalConstantsBase() uint64

	// GlobalConstantsSize protocol.
	GlobalConstantsSize() uint64

	// ImportedLibraries protocol.
	ImportedLibraries() objectivec.IObject

	// ImportedSymbols protocol.
	ImportedSymbols() objectivec.IObject

	// LibraryPath protocol.
	LibraryPath() objectivec.IObject

	// LibraryUUID protocol.
	LibraryUUID() unsafe.Pointer

	// ReflectionData protocol.
	ReflectionData() objectivec.IObject

	// Relocations protocol.
	Relocations() objectivec.IObject

	// SerializeToURLOptionsError protocol.
	SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error)

	// SetDebugInstrumentationData protocol.
	SetDebugInstrumentationData(data objectivec.IObject)

	// SetGlobalConstantsBase protocol.
	SetGlobalConstantsBase(base uint64)

	// SetGlobalConstantsSize protocol.
	SetGlobalConstantsSize(size uint64)

	// SetRelocations protocol.
	SetRelocations(relocations objectivec.IObject)

	// ShaderValidationEnabled protocol.
	ShaderValidationEnabled() bool
}

// MTLDynamicLibrarySPIObject wraps an existing Objective-C object that conforms to the MTLDynamicLibrarySPI protocol.
type MTLDynamicLibrarySPIObject struct {
	objectivec.Object
}

func (o MTLDynamicLibrarySPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDynamicLibrarySPIObjectFromID constructs a [MTLDynamicLibrarySPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDynamicLibrarySPIObjectFromID(id objc.ID) MTLDynamicLibrarySPIObject {
	return MTLDynamicLibrarySPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDynamicLibrarySPIObject) BinaryData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("binaryData"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) DebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) ExportedFunctions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("exportedFunctions"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) ExportedVariables() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("exportedVariables"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) FormattedDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("formattedDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) GlobalConstantsBase() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalConstantsBase"))
	return rv
}
func (o MTLDynamicLibrarySPIObject) GlobalConstantsSize() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("globalConstantsSize"))
	return rv
}
func (o MTLDynamicLibrarySPIObject) ImportedLibraries() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("importedLibraries"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) ImportedSymbols() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("importedSymbols"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) LibraryPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("libraryPath"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) LibraryUUID() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("libraryUUID"))
	return rv
}
func (o MTLDynamicLibrarySPIObject) ReflectionData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflectionData"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) Relocations() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("relocations"))
	return objectivec.Object{ID: rv}
}
func (o MTLDynamicLibrarySPIObject) SerializeToURLOptionsError(url foundation.NSURL, options uint64) (bool, error) {
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("serializeToURL:options:error:"), url, options)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLDynamicLibrarySPIObject) SetDebugInstrumentationData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDebugInstrumentationData:"), data)
}
func (o MTLDynamicLibrarySPIObject) SetGlobalConstantsBase(base uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setGlobalConstantsBase:"), base)
}
func (o MTLDynamicLibrarySPIObject) SetGlobalConstantsSize(size uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setGlobalConstantsSize:"), size)
}
func (o MTLDynamicLibrarySPIObject) SetRelocations(relocations objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRelocations:"), relocations)
}
func (o MTLDynamicLibrarySPIObject) ShaderValidationEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("shaderValidationEnabled"))
	return rv
}
