// Code generated from Apple documentation for MetalPerformanceShaders. DO NOT EDIT.

package metalperformanceshaders

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MPSFunction] class.
var (
	_MPSFunctionClass     MPSFunctionClass
	_MPSFunctionClassOnce sync.Once
)

func getMPSFunctionClass() MPSFunctionClass {
	_MPSFunctionClassOnce.Do(func() {
		_MPSFunctionClass = MPSFunctionClass{class: objc.GetClass("MPSFunction")}
	})
	return _MPSFunctionClass
}

// GetMPSFunctionClass returns the class object for MPSFunction.
func GetMPSFunctionClass() MPSFunctionClass {
	return getMPSFunctionClass()
}

type MPSFunctionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MPSFunctionClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MPSFunctionClass) Alloc() MPSFunction {
	rv := objc.Send[MPSFunction](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Initializers
//
//   - [MPSFunction.InitWithCoder]
//
// # Instance Properties
//
//   - [MPSFunction.Device]
//   - [MPSFunction.Error]: The error produced when attempting to build the function
//   - [MPSFunction.Function]: A MTLFunction that you can link into your shader
//   - [MPSFunction.Name]
//
// # Instance Methods
//
//   - [MPSFunction.CopyWithZoneDevice]
//   - [MPSFunction.FunctionPrototype]
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction
type MPSFunction struct {
	objectivec.Object
}

// MPSFunctionFromID constructs a [MPSFunction] from an objc.ID.
func MPSFunctionFromID(id objc.ID) MPSFunction {
	return MPSFunction{objectivec.Object{ID: id}}
}

// NOTE: MPSFunction adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MPSFunction] class.
//
// # Initializers
//
//   - [IMPSFunction.InitWithCoder]
//
// # Instance Properties
//
//   - [IMPSFunction.Device]
//   - [IMPSFunction.Error]: The error produced when attempting to build the function
//   - [IMPSFunction.Function]: A MTLFunction that you can link into your shader
//   - [IMPSFunction.Name]
//
// # Instance Methods
//
//   - [IMPSFunction.CopyWithZoneDevice]
//   - [IMPSFunction.FunctionPrototype]
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction
type IMPSFunction interface {
	objectivec.IObject

	// Topic: Initializers

	InitWithCoder(aDecoder foundation.INSCoder) MPSFunction

	// Topic: Instance Properties

	Device() metal.MTLDevice
	// The error produced when attempting to build the function
	Error() foundation.NSError
	// A MTLFunction that you can link into your shader
	Function() metal.MTLFunction
	Name() string

	// Topic: Instance Methods

	CopyWithZoneDevice(zone unsafe.Pointer, device metal.MTLDevice) IMPSFunction
	FunctionPrototype() string

	EncodeWithCoder(coder foundation.INSCoder)
}

// Init initializes the instance.
func (f MPSFunction) Init() MPSFunction {
	rv := objc.Send[MPSFunction](f.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (f MPSFunction) Autorelease() MPSFunction {
	rv := objc.Send[MPSFunction](f.ID, objc.Sel("autorelease"))
	return rv
}

// NewMPSFunction creates a new MPSFunction instance.
func NewMPSFunction() MPSFunction {
	class := getMPSFunctionClass()
	rv := objc.Send[MPSFunction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMPSFunction] instead.
//
//go:fix inline
func NewFunction() MPSFunction {
	return NewMPSFunction()
}

// # Discussion
//
// # Called by NSCoder to decode MPSKernels
//
// This standard method doesn’t allow for control over which device the
// object targets. By default this will be the Metal system default device. If
// you want another device, use the MPSKeyedUnarchiver or other to decode the
// function.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/init(coder:)
func NewMPSFunctionWithCoder(aDecoder foundation.INSCoder) MPSFunction {
	instance := getMPSFunctionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), aDecoder)
	return MPSFunctionFromID(rv)
}

// Deprecated: Use [NewMPSFunctionWithCoder] instead.
//
//go:fix inline
func NewFunctionWithCoder(aDecoder foundation.INSCoder) MPSFunction {
	return NewMPSFunctionWithCoder(aDecoder)
}

// NewMPSFunctionChecked checks runtime availability before creating an instance.
// It returns an error matching objc.ErrUnrecognizedSelector when the class or selector is absent.
func NewMPSFunctionChecked() (MPSFunction, error) {
	if getMPSFunctionClass().class == 0 {
		return MPSFunction{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	if !objc.RespondsToSelector(objc.ID(getMPSFunctionClass().class), objc.Sel("new")) {
		return MPSFunction{}, &objc.UnrecognizedSelectorError{Selector: "new"}
	}
	rv := objc.Send[objc.ID](objc.ID(getMPSFunctionClass().class), objc.Sel("new"))
	if rv == 0 {
		return MPSFunction{}, objc.ErrInitFailed
	}
	return MPSFunctionFromID(rv), nil
}

// NewMPSFunctionWithCoderChecked checks runtime availability before creating an instance.
// It returns an error matching objc.ErrUnrecognizedSelector when the class or selector is absent.
func NewMPSFunctionWithCoderChecked(aDecoder foundation.INSCoder) (MPSFunction, error) {
	if getMPSFunctionClass().class == 0 {
		return MPSFunction{}, &objc.UnrecognizedSelectorError{Selector: "initWithCoder:"}
	}
	if !objc.RespondsToSelector(objc.ID(getMPSFunctionClass().class), objc.Sel("alloc")) {
		return MPSFunction{}, &objc.UnrecognizedSelectorError{Selector: "alloc"}
	}
	instance := getMPSFunctionClass().Alloc()
	if instance.ID == 0 {
		return MPSFunction{}, objc.ErrInitFailed
	}
	if !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.Send[objc.ID](instance.ID, objc.Sel("release"))
		return MPSFunction{}, &objc.UnrecognizedSelectorError{Selector: "initWithCoder:"}
	}
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), aDecoder)
	if rv == 0 {
		return MPSFunction{}, objc.ErrInitFailed
	}
	return MPSFunctionFromID(rv), nil
}

// # Discussion
//
// # Called by NSCoder to decode MPSKernels
//
// This standard method doesn’t allow for control over which device the
// object targets. By default this will be the Metal system default device. If
// you want another device, use the MPSKeyedUnarchiver or other to decode the
// function.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/init(coder:)
func (f MPSFunction) InitWithCoder(aDecoder foundation.INSCoder) MPSFunction {
	rv := objc.Send[MPSFunction](f.ID, objc.Sel("initWithCoder:"), aDecoder)
	return rv
}

// InitWithCoderChecked calls InitWithCoder if the receiver responds to initWithCoder:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) InitWithCoderChecked(aDecoder foundation.INSCoder) (MPSFunction, error) {
	if !objc.RespondsToSelector(f.ID, objc.Sel("initWithCoder:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "initWithCoder:"}
		return MPSFunction{}, err
	}
	return f.InitWithCoder(aDecoder), nil
}

// zone: The NSZone in which to allocate the object
//
// device: The device for the new MPSKernel. If nil, then use self.device.
//
// # Return Value
//
// A pointer to a copy of this MPSKernel. This will fail, returning nil if the
// device is not supported. Devices must be MTLFeatureSet_iOS_GPUFamily2_v1 or
// later.
//
// # Discussion
//
// # Make a copy of this MPSFunction for a new device
//
// -copyWithZone: will call this API to make a copy of the MPSKernel on the
// same device. This interface may also be called directly to make a copy of
// the MPSFunction on a new device.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/copy(with:device:)
func (f MPSFunction) CopyWithZoneDevice(zone unsafe.Pointer, device metal.MTLDevice) IMPSFunction {
	rv := objc.Send[objc.ID](f.ID, objc.Sel("copyWithZone:device:"), zone, device)
	return MPSFunctionFromID(rv)
}

// CopyWithZoneDeviceChecked calls CopyWithZoneDevice if the receiver responds to copyWithZone:device:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) CopyWithZoneDeviceChecked(zone unsafe.Pointer, device metal.MTLDevice) (IMPSFunction, error) {
	if !objc.RespondsToSelector(f.ID, objc.Sel("copyWithZone:device:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "copyWithZone:device:"}
		return nil, err
	}
	return f.CopyWithZoneDevice(zone, device), nil
}

// # Discussion
//
// # Get a source level representation of the function prototype
//
// If your application is building its shaders from source at run time, this
// string will declare the appropriate function prototypes for the conversion
// routine appropriate to the version of MetalHDR you are currently running.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/functionPrototype()
func (f MPSFunction) FunctionPrototype() string {
	rv := objc.Send[objc.ID](f.ID, objc.Sel("functionPrototype"))
	return foundation.NSStringFromID(rv).String()
}

// FunctionPrototypeChecked calls FunctionPrototype if the receiver responds to functionPrototype.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) FunctionPrototypeChecked() (string, error) {
	if !objc.RespondsToSelector(f.ID, objc.Sel("functionPrototype")) {
		err := &objc.UnrecognizedSelectorError{Selector: "functionPrototype"}
		return "", err
	}
	return f.FunctionPrototype(), nil
}
func (f MPSFunction) EncodeWithCoder(coder foundation.INSCoder) {
	objc.Send[struct{}](f.ID, objc.Sel("encodeWithCoder:"), coder)
}

// EncodeWithCoderChecked calls EncodeWithCoder if the receiver responds to encodeWithCoder:.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) EncodeWithCoderChecked(coder foundation.INSCoder) error {
	if !objc.RespondsToSelector(f.ID, objc.Sel("encodeWithCoder:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "encodeWithCoder:"}
		return err
	}
	f.EncodeWithCoder(coder)
	return nil
}

// # Discussion
//
// # Part of the NSSecureCoding
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/supportsSecureCoding()
func (_MPSFunctionClass MPSFunctionClass) SupportsSecureCoding() bool {
	rv := objc.Send[bool](objc.ID(_MPSFunctionClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SupportsSecureCodingChecked calls SupportsSecureCoding if the receiver responds to supportsSecureCoding.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (_MPSFunctionClass MPSFunctionClass) SupportsSecureCodingChecked() (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_MPSFunctionClass.class), objc.Sel("supportsSecureCoding")) {
		err := &objc.UnrecognizedSelectorError{Selector: "supportsSecureCoding"}
		return false, err
	}
	return _MPSFunctionClass.SupportsSecureCoding(), nil
}

// # Discussion
//
// # The device where the Metal Shading Language function will run
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/device
func (f MPSFunction) Device() metal.MTLDevice {
	rv := objc.Send[objc.ID](f.ID, objc.Sel("device"))
	return metal.MTLDeviceObjectFromID(rv)
}

// DeviceChecked calls Device if the receiver responds to the getter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) DeviceChecked() (metal.MTLDevice, error) {
	if !objc.RespondsToSelector(f.ID, objc.Sel("device")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "device"}
	}
	return f.Device(), nil
}

// The error produced when attempting to build the function
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/error
func (f MPSFunction) Error() foundation.NSError {
	rv := objc.Send[objc.ID](f.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}

// ErrorChecked calls Error if the receiver responds to the getter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) ErrorChecked() (foundation.NSError, error) {
	if !objc.RespondsToSelector(f.ID, objc.Sel("error")) {
		return foundation.NSError{}, &objc.UnrecognizedSelectorError{Selector: "error"}
	}
	return f.Error(), nil
}

// A MTLFunction that you can link into your shader
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/function
func (f MPSFunction) Function() metal.MTLFunction {
	rv := objc.Send[objc.ID](f.ID, objc.Sel("function"))
	return metal.MTLFunctionObjectFromID(rv)
}

// FunctionChecked calls Function if the receiver responds to the getter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) FunctionChecked() (metal.MTLFunction, error) {
	if !objc.RespondsToSelector(f.ID, objc.Sel("function")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "function"}
	}
	return f.Function(), nil
}

// # Discussion
//
// # The name of the Metal Shading Language function built by this object
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSFunction/name
func (f MPSFunction) Name() string {
	rv := objc.Send[objc.ID](f.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// NameChecked calls Name if the receiver responds to the getter selector.
// It returns an error matching objc.ErrUnrecognizedSelector when unavailable.
func (f MPSFunction) NameChecked() (string, error) {
	if !objc.RespondsToSelector(f.ID, objc.Sel("name")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "name"}
	}
	return f.Name(), nil
}
