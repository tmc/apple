// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [Diagnostics] class.
var (
	_DiagnosticsClass     DiagnosticsClass
	_DiagnosticsClassOnce sync.Once
)

func getDiagnosticsClass() DiagnosticsClass {
	_DiagnosticsClassOnce.Do(func() {
		_DiagnosticsClass = DiagnosticsClass{class: objc.GetClass("_TtCC6ktrace9Recording11Diagnostics")}
	})
	return _DiagnosticsClass
}

// GetDiagnosticsClass returns the class object for _TtCC6ktrace9Recording11Diagnostics.
func GetDiagnosticsClass() DiagnosticsClass {
	return getDiagnosticsClass()
}

type DiagnosticsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DiagnosticsClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DiagnosticsClass) Alloc() Diagnostics {
	rv := objc.SendIfResponds[Diagnostics](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

type Diagnostics struct {
	objectivec.Object
}

// DiagnosticsFromID constructs a [Diagnostics] from an objc.ID.
func DiagnosticsFromID(id objc.ID) Diagnostics {
	return Diagnostics{objectivec.Object{ID: id}}
}

// NOTE: Diagnostics struct embeds objectivec.Object (parent type unavailable) but
// IDiagnostics embeds the parent interface; skip compile-time assertion.

// An interface definition for the [Diagnostics] class.
type IDiagnostics interface {
	objectivec.IObject
}

// Init initializes the instance.
func (d Diagnostics) Init() Diagnostics {
	rv := objc.SendIfResponds[Diagnostics](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d Diagnostics) Autorelease() Diagnostics {
	rv := objc.SendIfResponds[Diagnostics](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDiagnostics creates a new Diagnostics instance.
func NewDiagnostics() Diagnostics {
	class := getDiagnosticsClass()
	rv := objc.SendIfResponds[Diagnostics](objc.ID(class.class), objc.Sel("new"))
	return rv
}
