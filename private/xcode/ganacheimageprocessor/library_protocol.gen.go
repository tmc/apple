// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLLibrary protocol.
type MTLLibrary interface {
	objectivec.IObject

	// NewFunctionWithName protocol.
	NewFunctionWithName(name objectivec.IObject) objectivec.IObject

	// NewFunctionWithNameConstantValuesError protocol.
	NewFunctionWithNameConstantValuesError(name objectivec.IObject, values objectivec.IObject) (objectivec.IObject, error)

	// NewFunctionWithNameConstantValuesCompletionHandler protocol.
	NewFunctionWithNameConstantValuesCompletionHandler(name objectivec.IObject, values objectivec.IObject, handler unsafe.Pointer)

	// ReflectionForFunctionWithName protocol.
	ReflectionForFunctionWithName(name objectivec.IObject) objectivec.IObject

	// NewFunctionWithDescriptorCompletionHandler protocol.
	NewFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer)

	// NewFunctionWithDescriptorError protocol.
	NewFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewIntersectionFunctionWithDescriptorCompletionHandler protocol.
	NewIntersectionFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer)

	// NewIntersectionFunctionWithDescriptorError protocol.
	NewIntersectionFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
}

// MTLLibraryObject wraps an existing Objective-C object that conforms to the MTLLibrary protocol.
type MTLLibraryObject struct {
	objectivec.Object
}

func (o MTLLibraryObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLLibraryObjectFromID constructs a [MTLLibraryObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLLibraryObjectFromID(id objc.ID) MTLLibraryObject {
	return MTLLibraryObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLLibraryObject) NewFunctionWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newFunctionWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (o MTLLibraryObject) NewFunctionWithNameConstantValuesError(name objectivec.IObject, values objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newFunctionWithName:constantValues:error:"), name, values)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLLibraryObject) NewFunctionWithNameConstantValuesCompletionHandler(name objectivec.IObject, values objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newFunctionWithName:constantValues:completionHandler:"), name, values, handler)
}
func (o MTLLibraryObject) ReflectionForFunctionWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflectionForFunctionWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (o MTLLibraryObject) NewFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newFunctionWithDescriptor:completionHandler:"), descriptor, handler)
}
func (o MTLLibraryObject) NewFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newFunctionWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLLibraryObject) NewIntersectionFunctionWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("newIntersectionFunctionWithDescriptor:completionHandler:"), descriptor, handler)
}
func (o MTLLibraryObject) NewIntersectionFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newIntersectionFunctionWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
