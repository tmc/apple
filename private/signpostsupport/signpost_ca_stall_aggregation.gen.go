// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostCAStallAggregation] class.
var (
	_SignpostCAStallAggregationClass     SignpostCAStallAggregationClass
	_SignpostCAStallAggregationClassOnce sync.Once
)

func getSignpostCAStallAggregationClass() SignpostCAStallAggregationClass {
	_SignpostCAStallAggregationClassOnce.Do(func() {
		_SignpostCAStallAggregationClass = SignpostCAStallAggregationClass{class: objc.GetClass("SignpostCAStallAggregation")}
	})
	return _SignpostCAStallAggregationClass
}

// GetSignpostCAStallAggregationClass returns the class object for SignpostCAStallAggregation.
func GetSignpostCAStallAggregationClass() SignpostCAStallAggregationClass {
	return getSignpostCAStallAggregationClass()
}

type SignpostCAStallAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostCAStallAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostCAStallAggregationClass) Alloc() SignpostCAStallAggregation {
	rv := objc.SendIfResponds[SignpostCAStallAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostCAStallAggregation._addDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem]
//   - [SignpostCAStallAggregation._addSystemDurationOfType]
//   - [SignpostCAStallAggregation.ExecutablePathToStallAggregation]
//   - [SignpostCAStallAggregation.SystemAggregation]
type SignpostCAStallAggregation struct {
	objectivec.Object
}

// SignpostCAStallAggregationFromID constructs a [SignpostCAStallAggregation] from an objc.ID.
func SignpostCAStallAggregationFromID(id objc.ID) SignpostCAStallAggregation {
	return SignpostCAStallAggregation{objectivec.Object{ID: id}}
}

// Ensure SignpostCAStallAggregation implements ISignpostCAStallAggregation.
var _ ISignpostCAStallAggregation = SignpostCAStallAggregation{}

// An interface definition for the [SignpostCAStallAggregation] class.
//
// # Methods
//
//   - [ISignpostCAStallAggregation._addDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem]
//   - [ISignpostCAStallAggregation._addSystemDurationOfType]
//   - [ISignpostCAStallAggregation.ExecutablePathToStallAggregation]
//   - [ISignpostCAStallAggregation.SystemAggregation]
type ISignpostCAStallAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_addDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem(duration uint64, type_ byte, path objectivec.IObject, pid int32, system bool)
	_addSystemDurationOfType(duration uint64, type_ byte)
	ExecutablePathToStallAggregation() foundation.INSDictionary
	SystemAggregation() ISignpostCAProcessStallAggregation
}

// Init initializes the instance.
func (s SignpostCAStallAggregation) Init() SignpostCAStallAggregation {
	rv := objc.SendIfResponds[SignpostCAStallAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostCAStallAggregation) Autorelease() SignpostCAStallAggregation {
	rv := objc.SendIfResponds[SignpostCAStallAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostCAStallAggregation creates a new SignpostCAStallAggregation instance.
func NewSignpostCAStallAggregation() SignpostCAStallAggregation {
	class := getSignpostCAStallAggregationClass()
	rv := objc.SendIfResponds[SignpostCAStallAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostCAStallAggregation) _addDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem(duration uint64, type_ byte, path objectivec.IObject, pid int32, system bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addDuration:ofType:procExecutablePath:responsiblePID:aggregateForSystem:"), duration, type_, path, pid, system)
}

// AddDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem is an exported wrapper for the private method _addDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem.
func (s SignpostCAStallAggregation) AddDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem(duration uint64, type_ byte, path objectivec.IObject, pid int32, system bool) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addDuration:ofType:procExecutablePath:responsiblePID:aggregateForSystem:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addDuration:ofType:procExecutablePath:responsiblePID:aggregateForSystem:"}
		return err
	}
	s._addDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem(duration, type_, path, pid, system)
	return nil
}

// CanAddDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem reports whether the receiver responds to the private selector _addDuration:ofType:procExecutablePath:responsiblePID:aggregateForSystem:.
func (s SignpostCAStallAggregation) CanAddDurationOfTypeProcExecutablePathResponsiblePIDAggregateForSystem() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addDuration:ofType:procExecutablePath:responsiblePID:aggregateForSystem:"))
}
func (s SignpostCAStallAggregation) _addSystemDurationOfType(duration uint64, type_ byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addSystemDuration:ofType:"), duration, type_)
}

// AddSystemDurationOfType is an exported wrapper for the private method _addSystemDurationOfType.
func (s SignpostCAStallAggregation) AddSystemDurationOfType(duration uint64, type_ byte) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addSystemDuration:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addSystemDuration:ofType:"}
		return err
	}
	s._addSystemDurationOfType(duration, type_)
	return nil
}

// CanAddSystemDurationOfType reports whether the receiver responds to the private selector _addSystemDuration:ofType:.
func (s SignpostCAStallAggregation) CanAddSystemDurationOfType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addSystemDuration:ofType:"))
}

func (s SignpostCAStallAggregation) ExecutablePathToStallAggregation() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("executablePathToStallAggregation"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SignpostCAStallAggregation) SystemAggregation() ISignpostCAProcessStallAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("systemAggregation"))
	return SignpostCAProcessStallAggregationFromID(objc.ID(rv))
}
