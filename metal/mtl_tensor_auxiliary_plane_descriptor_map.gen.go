// Code generated from Apple documentation for Metal. DO NOT EDIT.

package metal

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLTensorAuxiliaryPlaneDescriptorMap] class.
var (
	_MTLTensorAuxiliaryPlaneDescriptorMapClass     MTLTensorAuxiliaryPlaneDescriptorMapClass
	_MTLTensorAuxiliaryPlaneDescriptorMapClassOnce sync.Once
)

func getMTLTensorAuxiliaryPlaneDescriptorMapClass() MTLTensorAuxiliaryPlaneDescriptorMapClass {
	_MTLTensorAuxiliaryPlaneDescriptorMapClassOnce.Do(func() {
		_MTLTensorAuxiliaryPlaneDescriptorMapClass = MTLTensorAuxiliaryPlaneDescriptorMapClass{class: objc.GetClass("MTLTensorAuxiliaryPlaneDescriptorMap")}
	})
	return _MTLTensorAuxiliaryPlaneDescriptorMapClass
}

// GetMTLTensorAuxiliaryPlaneDescriptorMapClass returns the class object for MTLTensorAuxiliaryPlaneDescriptorMap.
func GetMTLTensorAuxiliaryPlaneDescriptorMapClass() MTLTensorAuxiliaryPlaneDescriptorMapClass {
	return getMTLTensorAuxiliaryPlaneDescriptorMapClass()
}

type MTLTensorAuxiliaryPlaneDescriptorMapClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLTensorAuxiliaryPlaneDescriptorMapClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLTensorAuxiliaryPlaneDescriptorMapClass) Alloc() MTLTensorAuxiliaryPlaneDescriptorMap {
	rv := objc.Send[MTLTensorAuxiliaryPlaneDescriptorMap](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// A map of auxiliary plane descriptors keyed by plane type.
//
// # Overview
//
// Use this collection to associate [MTLTensorPlaneType] values with
// [MTLTensorAuxiliaryPlaneDescriptor] configurations, then attach it to a
// [MTLTensorDescriptor] to create a multi-plane tensor.
//
// # Instance Methods
//
//   - [MTLTensorAuxiliaryPlaneDescriptorMap.DescriptorForPlane]: Returns the auxiliary plane descriptor for the given plane type, or `nil` if none has been set.
//   - [MTLTensorAuxiliaryPlaneDescriptorMap.Reset]: Empties the map of all its elements.
//   - [MTLTensorAuxiliaryPlaneDescriptorMap.SetDescriptorForPlane]: Sets the auxiliary plane descriptor for the given plane type.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorAuxiliaryPlaneDescriptorMap
//
// [MTLTensorPlaneType]: https://developer.apple.com/documentation/Metal/MTLTensorPlaneType
type MTLTensorAuxiliaryPlaneDescriptorMap struct {
	objectivec.Object
}

// MTLTensorAuxiliaryPlaneDescriptorMapFromID constructs a [MTLTensorAuxiliaryPlaneDescriptorMap] from an objc.ID.
//
// A map of auxiliary plane descriptors keyed by plane type.
func MTLTensorAuxiliaryPlaneDescriptorMapFromID(id objc.ID) MTLTensorAuxiliaryPlaneDescriptorMap {
	return MTLTensorAuxiliaryPlaneDescriptorMap{objectivec.Object{ID: id}}
}

// NOTE: MTLTensorAuxiliaryPlaneDescriptorMap adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MTLTensorAuxiliaryPlaneDescriptorMap] class.
//
// # Instance Methods
//
//   - [IMTLTensorAuxiliaryPlaneDescriptorMap.DescriptorForPlane]: Returns the auxiliary plane descriptor for the given plane type, or `nil` if none has been set.
//   - [IMTLTensorAuxiliaryPlaneDescriptorMap.Reset]: Empties the map of all its elements.
//   - [IMTLTensorAuxiliaryPlaneDescriptorMap.SetDescriptorForPlane]: Sets the auxiliary plane descriptor for the given plane type.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorAuxiliaryPlaneDescriptorMap
type IMTLTensorAuxiliaryPlaneDescriptorMap interface {
	objectivec.IObject

	// Topic: Instance Methods

	// Returns the auxiliary plane descriptor for the given plane type, or `nil` if none has been set.
	DescriptorForPlane(plane MTLTensorPlaneType) IMTLTensorAuxiliaryPlaneDescriptor
	// Empties the map of all its elements.
	Reset()
	// Sets the auxiliary plane descriptor for the given plane type.
	SetDescriptorForPlane(descriptor IMTLTensorAuxiliaryPlaneDescriptor, plane MTLTensorPlaneType)
}

// Init initializes the instance.
func (t MTLTensorAuxiliaryPlaneDescriptorMap) Init() MTLTensorAuxiliaryPlaneDescriptorMap {
	rv := objc.Send[MTLTensorAuxiliaryPlaneDescriptorMap](t.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (t MTLTensorAuxiliaryPlaneDescriptorMap) Autorelease() MTLTensorAuxiliaryPlaneDescriptorMap {
	rv := objc.Send[MTLTensorAuxiliaryPlaneDescriptorMap](t.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLTensorAuxiliaryPlaneDescriptorMap creates a new MTLTensorAuxiliaryPlaneDescriptorMap instance.
func NewMTLTensorAuxiliaryPlaneDescriptorMap() MTLTensorAuxiliaryPlaneDescriptorMap {
	class := getMTLTensorAuxiliaryPlaneDescriptorMapClass()
	rv := objc.Send[MTLTensorAuxiliaryPlaneDescriptorMap](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMTLTensorAuxiliaryPlaneDescriptorMap] instead.
//
//go:fix inline
func NewTensorAuxiliaryPlaneDescriptorMap() MTLTensorAuxiliaryPlaneDescriptorMap {
	return NewMTLTensorAuxiliaryPlaneDescriptorMap()
}

// NewMTLTensorAuxiliaryPlaneDescriptorMapChecked checks runtime availability before creating an instance.
// It returns an error matching objc.ErrUnrecognizedSelector when the class or selector is absent.
func NewMTLTensorAuxiliaryPlaneDescriptorMapChecked() (MTLTensorAuxiliaryPlaneDescriptorMap, error) {
	if getMTLTensorAuxiliaryPlaneDescriptorMapClass().class == 0 {
		return MTLTensorAuxiliaryPlaneDescriptorMap{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	if !objc.RespondsToSelector(objc.ID(getMTLTensorAuxiliaryPlaneDescriptorMapClass().class), objc.Sel("new")) {
		return MTLTensorAuxiliaryPlaneDescriptorMap{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	rv := objc.Send[objc.ID](objc.ID(getMTLTensorAuxiliaryPlaneDescriptorMapClass().class), objc.Sel("new"))
	if rv == 0 {
		return MTLTensorAuxiliaryPlaneDescriptorMap{}, objc.ErrInitFailed
	}
	return MTLTensorAuxiliaryPlaneDescriptorMapFromID(rv), nil
}

// Returns the auxiliary plane descriptor for the given plane type, or `nil`
// if none has been set.
//
// plane: The plane type to look up.
//
// # Return Value
//
// The descriptor for the given plane type, or `nil`.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorAuxiliaryPlaneDescriptorMap/descriptor(for:)
func (t MTLTensorAuxiliaryPlaneDescriptorMap) DescriptorForPlane(plane MTLTensorPlaneType) IMTLTensorAuxiliaryPlaneDescriptor {
	rv := objc.Send[objc.ID](t.ID, objc.Sel("descriptorForPlane:"), plane)
	return MTLTensorAuxiliaryPlaneDescriptorFromID(rv)
}

// DescriptorForPlaneChecked calls DescriptorForPlane if the receiver responds to descriptorForPlane:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (t MTLTensorAuxiliaryPlaneDescriptorMap) DescriptorForPlaneChecked(plane MTLTensorPlaneType) (IMTLTensorAuxiliaryPlaneDescriptor, error) {
	if !objc.RespondsToSelector(t.ID, objc.Sel("descriptorForPlane:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "descriptorForPlane:"}
		return nil, err
	}
	return t.DescriptorForPlane(plane), nil
}

// Empties the map of all its elements.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorAuxiliaryPlaneDescriptorMap/reset()
func (t MTLTensorAuxiliaryPlaneDescriptorMap) Reset() {
	objc.Send[struct{}](t.ID, objc.Sel("reset"))
}

// ResetChecked calls Reset if the receiver responds to reset.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (t MTLTensorAuxiliaryPlaneDescriptorMap) ResetChecked() error {
	if !objc.RespondsToSelector(t.ID, objc.Sel("reset")) {
		err := &objc.UnrecognizedSelectorError{Selector: "reset"}
		return err
	}
	t.Reset()
	return nil
}

// Sets the auxiliary plane descriptor for the given plane type.
//
// descriptor: The descriptor configuring the auxiliary plane.
//
// plane: The plane type to associate the descriptor with.
//
// # Discussion
//
// [MTLTensorPlaneTypeData] is not a valid plane type for this method. The
// data plane is always present, and you configure it directly on
// [MTLTensorDescriptor].
//
// [MTLTensorPlaneTypeScales] auxiliary planes only support
// [MTLTensorDataTypeMetalFloat8UE8M0] as a data type.
//
// See: https://developer.apple.com/documentation/Metal/MTLTensorAuxiliaryPlaneDescriptorMap/setDescriptor(_:for:)
func (t MTLTensorAuxiliaryPlaneDescriptorMap) SetDescriptorForPlane(descriptor IMTLTensorAuxiliaryPlaneDescriptor, plane MTLTensorPlaneType) {
	objc.Send[struct{}](t.ID, objc.Sel("setDescriptor:forPlane:"), descriptor, plane)
}

// SetDescriptorForPlaneChecked calls SetDescriptorForPlane if the receiver responds to setDescriptor:forPlane:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (t MTLTensorAuxiliaryPlaneDescriptorMap) SetDescriptorForPlaneChecked(descriptor IMTLTensorAuxiliaryPlaneDescriptor, plane MTLTensorPlaneType) error {
	if !objc.RespondsToSelector(t.ID, objc.Sel("setDescriptor:forPlane:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "setDescriptor:forPlane:"}
		return err
	}
	t.SetDescriptorForPlane(descriptor, plane)
	return nil
}
