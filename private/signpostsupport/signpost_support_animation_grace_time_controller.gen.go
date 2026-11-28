// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostSupportAnimationGraceTimeController] class.
var (
	_SignpostSupportAnimationGraceTimeControllerClass     SignpostSupportAnimationGraceTimeControllerClass
	_SignpostSupportAnimationGraceTimeControllerClassOnce sync.Once
)

func getSignpostSupportAnimationGraceTimeControllerClass() SignpostSupportAnimationGraceTimeControllerClass {
	_SignpostSupportAnimationGraceTimeControllerClassOnce.Do(func() {
		_SignpostSupportAnimationGraceTimeControllerClass = SignpostSupportAnimationGraceTimeControllerClass{class: objc.GetClass("SignpostSupportAnimationGraceTimeController")}
	})
	return _SignpostSupportAnimationGraceTimeControllerClass
}

// GetSignpostSupportAnimationGraceTimeControllerClass returns the class object for SignpostSupportAnimationGraceTimeController.
func GetSignpostSupportAnimationGraceTimeControllerClass() SignpostSupportAnimationGraceTimeControllerClass {
	return getSignpostSupportAnimationGraceTimeControllerClass()
}

type SignpostSupportAnimationGraceTimeControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostSupportAnimationGraceTimeControllerClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostSupportAnimationGraceTimeControllerClass) Alloc() SignpostSupportAnimationGraceTimeController {
	rv := objc.SendIfResponds[SignpostSupportAnimationGraceTimeController](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostSupportAnimationGraceTimeController.DefaultGraceTimeMs]
//   - [SignpostSupportAnimationGraceTimeController.SetDefaultGraceTimeMs]
//   - [SignpostSupportAnimationGraceTimeController.GracetimeMsForSubsystemCategoryName]
//   - [SignpostSupportAnimationGraceTimeController.SetAnimationTypeForSubsystemCategoryName]
//   - [SignpostSupportAnimationGraceTimeController.SetFirstFrameGraceTimeMsForSubsystemCategoryName]
//   - [SignpostSupportAnimationGraceTimeController.UserInitiatedGraceTimeMs]
//   - [SignpostSupportAnimationGraceTimeController.SetUserInitiatedGraceTimeMs]
//   - [SignpostSupportAnimationGraceTimeController.UserInteractiveGraceTimeMs]
//   - [SignpostSupportAnimationGraceTimeController.SetUserInteractiveGraceTimeMs]
type SignpostSupportAnimationGraceTimeController struct {
	objectivec.Object
}

// SignpostSupportAnimationGraceTimeControllerFromID constructs a [SignpostSupportAnimationGraceTimeController] from an objc.ID.
func SignpostSupportAnimationGraceTimeControllerFromID(id objc.ID) SignpostSupportAnimationGraceTimeController {
	return SignpostSupportAnimationGraceTimeController{objectivec.Object{ID: id}}
}

// Ensure SignpostSupportAnimationGraceTimeController implements ISignpostSupportAnimationGraceTimeController.
var _ ISignpostSupportAnimationGraceTimeController = SignpostSupportAnimationGraceTimeController{}

// An interface definition for the [SignpostSupportAnimationGraceTimeController] class.
//
// # Methods
//
//   - [ISignpostSupportAnimationGraceTimeController.DefaultGraceTimeMs]
//   - [ISignpostSupportAnimationGraceTimeController.SetDefaultGraceTimeMs]
//   - [ISignpostSupportAnimationGraceTimeController.GracetimeMsForSubsystemCategoryName]
//   - [ISignpostSupportAnimationGraceTimeController.SetAnimationTypeForSubsystemCategoryName]
//   - [ISignpostSupportAnimationGraceTimeController.SetFirstFrameGraceTimeMsForSubsystemCategoryName]
//   - [ISignpostSupportAnimationGraceTimeController.UserInitiatedGraceTimeMs]
//   - [ISignpostSupportAnimationGraceTimeController.SetUserInitiatedGraceTimeMs]
//   - [ISignpostSupportAnimationGraceTimeController.UserInteractiveGraceTimeMs]
//   - [ISignpostSupportAnimationGraceTimeController.SetUserInteractiveGraceTimeMs]
type ISignpostSupportAnimationGraceTimeController interface {
	objectivec.IObject

	// Topic: Methods

	DefaultGraceTimeMs() uint64
	SetDefaultGraceTimeMs(value uint64)
	GracetimeMsForSubsystemCategoryName(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject) uint64
	SetAnimationTypeForSubsystemCategoryName(type_ uint64, subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject)
	SetFirstFrameGraceTimeMsForSubsystemCategoryName(ms uint64, subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject)
	UserInitiatedGraceTimeMs() uint64
	SetUserInitiatedGraceTimeMs(value uint64)
	UserInteractiveGraceTimeMs() uint64
	SetUserInteractiveGraceTimeMs(value uint64)
}

// Init initializes the instance.
func (s SignpostSupportAnimationGraceTimeController) Init() SignpostSupportAnimationGraceTimeController {
	rv := objc.SendIfResponds[SignpostSupportAnimationGraceTimeController](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostSupportAnimationGraceTimeController) Autorelease() SignpostSupportAnimationGraceTimeController {
	rv := objc.SendIfResponds[SignpostSupportAnimationGraceTimeController](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostSupportAnimationGraceTimeController creates a new SignpostSupportAnimationGraceTimeController instance.
func NewSignpostSupportAnimationGraceTimeController() SignpostSupportAnimationGraceTimeController {
	class := getSignpostSupportAnimationGraceTimeControllerClass()
	rv := objc.SendIfResponds[SignpostSupportAnimationGraceTimeController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostSupportAnimationGraceTimeController) GracetimeMsForSubsystemCategoryName(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("gracetimeMsForSubsystem:category:name:"), subsystem, category, name)
	return rv
}
func (s SignpostSupportAnimationGraceTimeController) SetAnimationTypeForSubsystemCategoryName(type_ uint64, subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAnimationType:forSubsystem:category:name:"), type_, subsystem, category, name)
}
func (s SignpostSupportAnimationGraceTimeController) SetFirstFrameGraceTimeMsForSubsystemCategoryName(ms uint64, subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setFirstFrameGraceTimeMs:forSubsystem:category:name:"), ms, subsystem, category, name)
}

func (s SignpostSupportAnimationGraceTimeController) DefaultGraceTimeMs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("defaultGraceTimeMs"))
	return rv
}
func (s SignpostSupportAnimationGraceTimeController) SetDefaultGraceTimeMs(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDefaultGraceTimeMs:"), value)
}
func (s SignpostSupportAnimationGraceTimeController) UserInitiatedGraceTimeMs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("userInitiatedGraceTimeMs"))
	return rv
}
func (s SignpostSupportAnimationGraceTimeController) SetUserInitiatedGraceTimeMs(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUserInitiatedGraceTimeMs:"), value)
}
func (s SignpostSupportAnimationGraceTimeController) UserInteractiveGraceTimeMs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("userInteractiveGraceTimeMs"))
	return rv
}
func (s SignpostSupportAnimationGraceTimeController) SetUserInteractiveGraceTimeMs(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUserInteractiveGraceTimeMs:"), value)
}
