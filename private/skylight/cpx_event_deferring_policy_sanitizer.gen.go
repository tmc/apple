// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXEventDeferringPolicySanitizer] class.
var (
	_CPXEventDeferringPolicySanitizerClass     CPXEventDeferringPolicySanitizerClass
	_CPXEventDeferringPolicySanitizerClassOnce sync.Once
)

func getCPXEventDeferringPolicySanitizerClass() CPXEventDeferringPolicySanitizerClass {
	_CPXEventDeferringPolicySanitizerClassOnce.Do(func() {
		_CPXEventDeferringPolicySanitizerClass = CPXEventDeferringPolicySanitizerClass{class: objc.GetClass("CPXEventDeferringPolicySanitizer")}
	})
	return _CPXEventDeferringPolicySanitizerClass
}

// GetCPXEventDeferringPolicySanitizerClass returns the class object for CPXEventDeferringPolicySanitizer.
func GetCPXEventDeferringPolicySanitizerClass() CPXEventDeferringPolicySanitizerClass {
	return getCPXEventDeferringPolicySanitizerClass()
}

type CPXEventDeferringPolicySanitizerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXEventDeferringPolicySanitizerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXEventDeferringPolicySanitizerClass) Alloc() CPXEventDeferringPolicySanitizer {
	rv := objc.SendIfResponds[CPXEventDeferringPolicySanitizer](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXEventDeferringPolicySanitizer._isValidProcessAuditHistoryDebugProcessType]
//   - [CPXEventDeferringPolicySanitizer._sanitizeFrontmost]
//   - [CPXEventDeferringPolicySanitizer._sanitizeKeyThief]
//   - [CPXEventDeferringPolicySanitizer.Sanitize]
//   - [CPXEventDeferringPolicySanitizer.InitWithFocusManagerDataSourceProcessManager]
type CPXEventDeferringPolicySanitizer struct {
	objectivec.Object
}

// CPXEventDeferringPolicySanitizerFromID constructs a [CPXEventDeferringPolicySanitizer] from an objc.ID.
func CPXEventDeferringPolicySanitizerFromID(id objc.ID) CPXEventDeferringPolicySanitizer {
	return CPXEventDeferringPolicySanitizer{objectivec.Object{ID: id}}
}

// Ensure CPXEventDeferringPolicySanitizer implements ICPXEventDeferringPolicySanitizer.
var _ ICPXEventDeferringPolicySanitizer = CPXEventDeferringPolicySanitizer{}

// An interface definition for the [CPXEventDeferringPolicySanitizer] class.
//
// # Methods
//
//   - [ICPXEventDeferringPolicySanitizer._isValidProcessAuditHistoryDebugProcessType]
//   - [ICPXEventDeferringPolicySanitizer._sanitizeFrontmost]
//   - [ICPXEventDeferringPolicySanitizer._sanitizeKeyThief]
//   - [ICPXEventDeferringPolicySanitizer.Sanitize]
//   - [ICPXEventDeferringPolicySanitizer.InitWithFocusManagerDataSourceProcessManager]
type ICPXEventDeferringPolicySanitizer interface {
	objectivec.IObject

	// Topic: Methods

	_isValidProcessAuditHistoryDebugProcessType(process *CPSProcessRec, history objectivec.IObject, type_ objectivec.IObject) bool
	_sanitizeFrontmost(frontmost objectivec.IObject)
	_sanitizeKeyThief(thief objectivec.IObject)
	Sanitize(sanitize objectivec.IObject) objectivec.IObject
	InitWithFocusManagerDataSourceProcessManager(source objectivec.IObject, manager objectivec.IObject) CPXEventDeferringPolicySanitizer
}

// Init initializes the instance.
func (c CPXEventDeferringPolicySanitizer) Init() CPXEventDeferringPolicySanitizer {
	rv := objc.SendIfResponds[CPXEventDeferringPolicySanitizer](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXEventDeferringPolicySanitizer) Autorelease() CPXEventDeferringPolicySanitizer {
	rv := objc.SendIfResponds[CPXEventDeferringPolicySanitizer](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXEventDeferringPolicySanitizer creates a new CPXEventDeferringPolicySanitizer instance.
func NewCPXEventDeferringPolicySanitizer() CPXEventDeferringPolicySanitizer {
	class := getCPXEventDeferringPolicySanitizerClass()
	rv := objc.SendIfResponds[CPXEventDeferringPolicySanitizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXEventDeferringPolicySanitizerWithFocusManagerDataSourceProcessManager(source objectivec.IObject, manager objectivec.IObject) CPXEventDeferringPolicySanitizer {
	instance := getCPXEventDeferringPolicySanitizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFocusManagerDataSource:processManager:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXEventDeferringPolicySanitizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFocusManagerDataSource:processManager:"), source, manager)
	return CPXEventDeferringPolicySanitizerFromID(rv)
}

func (c CPXEventDeferringPolicySanitizer) _isValidProcessAuditHistoryDebugProcessType(process *CPSProcessRec, history objectivec.IObject, type_ objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](c.ID, objc.Sel("_isValidProcess:auditHistory:debugProcessType:"), unsafe.Pointer(process), history, type_)
	return rv
}

// IsValidProcessAuditHistoryDebugProcessType is an exported wrapper for the private method _isValidProcessAuditHistoryDebugProcessType.
func (c CPXEventDeferringPolicySanitizer) IsValidProcessAuditHistoryDebugProcessType(process *CPSProcessRec, history objectivec.IObject, type_ objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_isValidProcess:auditHistory:debugProcessType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_isValidProcess:auditHistory:debugProcessType:"}
		return false, err
	}
	return c._isValidProcessAuditHistoryDebugProcessType(process, history, type_), nil
}

// CanIsValidProcessAuditHistoryDebugProcessType reports whether the receiver responds to the private selector _isValidProcess:auditHistory:debugProcessType:.
func (c CPXEventDeferringPolicySanitizer) CanIsValidProcessAuditHistoryDebugProcessType() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_isValidProcess:auditHistory:debugProcessType:"))
}
func (c CPXEventDeferringPolicySanitizer) _sanitizeFrontmost(frontmost objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_sanitizeFrontmost:"), frontmost)
}

// SanitizeFrontmost is an exported wrapper for the private method _sanitizeFrontmost.
func (c CPXEventDeferringPolicySanitizer) SanitizeFrontmost(frontmost objectivec.IObject) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_sanitizeFrontmost:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sanitizeFrontmost:"}
		return err
	}
	c._sanitizeFrontmost(frontmost)
	return nil
}

// CanSanitizeFrontmost reports whether the receiver responds to the private selector _sanitizeFrontmost:.
func (c CPXEventDeferringPolicySanitizer) CanSanitizeFrontmost() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_sanitizeFrontmost:"))
}
func (c CPXEventDeferringPolicySanitizer) _sanitizeKeyThief(thief objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("_sanitizeKeyThief:"), thief)
}

// SanitizeKeyThief is an exported wrapper for the private method _sanitizeKeyThief.
func (c CPXEventDeferringPolicySanitizer) SanitizeKeyThief(thief objectivec.IObject) error {
	if !objc.RespondsToSelector(c.ID, objc.Sel("_sanitizeKeyThief:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sanitizeKeyThief:"}
		return err
	}
	c._sanitizeKeyThief(thief)
	return nil
}

// CanSanitizeKeyThief reports whether the receiver responds to the private selector _sanitizeKeyThief:.
func (c CPXEventDeferringPolicySanitizer) CanSanitizeKeyThief() bool {
	return objc.RespondsToSelector(c.ID, objc.Sel("_sanitizeKeyThief:"))
}
func (c CPXEventDeferringPolicySanitizer) Sanitize(sanitize objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("sanitize:"), sanitize)
	return objectivec.Object{ID: rv}
}
func (c CPXEventDeferringPolicySanitizer) InitWithFocusManagerDataSourceProcessManager(source objectivec.IObject, manager objectivec.IObject) CPXEventDeferringPolicySanitizer {
	rv := objc.SendIfResponds[CPXEventDeferringPolicySanitizer](c.ID, objc.Sel("initWithFocusManagerDataSource:processManager:"), source, manager)
	return rv
}
