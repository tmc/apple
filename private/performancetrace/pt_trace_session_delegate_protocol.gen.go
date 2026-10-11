// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// PTTraceSessionDelegate protocol.
type PTTraceSessionDelegate interface {
	objectivec.IObject

	// PerformanceTraceDidCompleteWithTokenWithError protocol.
	PerformanceTraceDidCompleteWithTokenWithError(complete objectivec.IObject, token objectivec.IObject, error_ objectivec.IObject)

	// PerformanceTraceDidStart protocol.
	PerformanceTraceDidStart(start objectivec.IObject)

	// PerformanceTraceDidStop protocol.
	PerformanceTraceDidStop(stop objectivec.IObject)
}

// PTTraceSessionDelegateObject wraps an existing Objective-C object that conforms to the PTTraceSessionDelegate protocol.
type PTTraceSessionDelegateObject struct {
	objectivec.Object
}

func (o PTTraceSessionDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// PTTraceSessionDelegateObjectFromID constructs a [PTTraceSessionDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PTTraceSessionDelegateObjectFromID(id objc.ID) PTTraceSessionDelegateObject {
	return PTTraceSessionDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PTTraceSessionDelegateObject) PerformanceTraceDidCompleteWithTokenWithError(complete objectivec.IObject, token objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("performanceTraceDidComplete:withToken:withError:"), complete, token, error_)
}
func (o PTTraceSessionDelegateObject) PerformanceTraceDidStart(start objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("performanceTraceDidStart:"), start)
}
func (o PTTraceSessionDelegateObject) PerformanceTraceDidStop(stop objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("performanceTraceDidStop:"), stop)
}
