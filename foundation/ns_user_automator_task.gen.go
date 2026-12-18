// Code generated from Apple documentation for Foundation. DO NOT EDIT.

package foundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NSUserAutomatorTask] class.
var (
	_NSUserAutomatorTaskClass     NSUserAutomatorTaskClass
	_NSUserAutomatorTaskClassOnce sync.Once
)

func getNSUserAutomatorTaskClass() NSUserAutomatorTaskClass {
	_NSUserAutomatorTaskClassOnce.Do(func() {
		_NSUserAutomatorTaskClass = NSUserAutomatorTaskClass{class: objc.GetClass("NSUserAutomatorTask")}
	})
	return _NSUserAutomatorTaskClass
}

// GetNSUserAutomatorTaskClass returns the class object for NSUserAutomatorTask.
func GetNSUserAutomatorTaskClass() NSUserAutomatorTaskClass {
	return getNSUserAutomatorTaskClass()
}

type NSUserAutomatorTaskClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NSUserAutomatorTaskClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NSUserAutomatorTaskClass) Alloc() NSUserAutomatorTask {
	rv := objc.Send[NSUserAutomatorTask](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object that executes Automator workflows.
//
// # Overview
//
// The [NSUserAutomatorTask] class is intended to run Automator workflows from
// your application. It is intended to execute user-supplied workflows, and
// will execute them outside of the application’s sandbox, if any.
//
// The class is not intended to execute scripts built into an application; for
// that, use one of the [NSTask] or [AMWorkflow] classes. If the application
// is sandboxed, then the script must be in the
// [NSApplicationScriptsDirectory] folder. A sandboxed application may read
// from, but not write to, this folder.
//
// If you simply need to execute scripts without regard to input or output,
// use [NSUserScriptTask], which can execute any of the specific types. If you
// need specific control over the input to or output from the workflow, use
// this class.
//
// # Executing Automator Tasks
//
//   - [NSUserAutomatorTask.ExecuteWithInputCompletionHandler]: Execute the Automator workflow by providing it as securely coded input.
//   - [NSUserAutomatorTask.Variables]: The variables required by the Automator workflow.
//   - [NSUserAutomatorTask.SetVariables]
//
// See: https://developer.apple.com/documentation/Foundation/NSUserAutomatorTask
//
// [AMWorkflow]: https://developer.apple.com/documentation/Automator/AMWorkflow
type NSUserAutomatorTask struct {
	NSUserScriptTask
}

// NSUserAutomatorTaskFromID constructs a [NSUserAutomatorTask] from an objc.ID.
//
// An object that executes Automator workflows.
func NSUserAutomatorTaskFromID(id objc.ID) NSUserAutomatorTask {
	return NSUserAutomatorTask{NSUserScriptTask: NSUserScriptTaskFromID(id)}
}

// NOTE: NSUserAutomatorTask adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NSUserAutomatorTask] class.
//
// # Executing Automator Tasks
//
//   - [INSUserAutomatorTask.ExecuteWithInputCompletionHandler]: Execute the Automator workflow by providing it as securely coded input.
//   - [INSUserAutomatorTask.Variables]: The variables required by the Automator workflow.
//   - [INSUserAutomatorTask.SetVariables]
//
// See: https://developer.apple.com/documentation/Foundation/NSUserAutomatorTask
type INSUserAutomatorTask interface {
	INSUserScriptTask

	// Topic: Executing Automator Tasks

	// Execute the Automator workflow by providing it as securely coded input.
	ExecuteWithInputCompletionHandler(input NSSecureCoding, handler ObjectErrorHandler)
	// The variables required by the Automator workflow.
	Variables() INSDictionary
	SetVariables(value INSDictionary)
}

// Init initializes the instance.
func (u NSUserAutomatorTask) Init() NSUserAutomatorTask {
	rv := objc.Send[NSUserAutomatorTask](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u NSUserAutomatorTask) Autorelease() NSUserAutomatorTask {
	rv := objc.Send[NSUserAutomatorTask](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewNSUserAutomatorTask creates a new NSUserAutomatorTask instance.
func NewNSUserAutomatorTask() NSUserAutomatorTask {
	class := getNSUserAutomatorTaskClass()
	rv := objc.Send[NSUserAutomatorTask](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNSUserAutomatorTask] instead.
//
//go:fix inline
func NewUserAutomatorTask() NSUserAutomatorTask {
	return NewNSUserAutomatorTask()
}

// Return a user script task instance given a URL for a script file.
//
// url: The script URL.
//
// # Return Value
//
// An instance of an [NSUserScriptTask] subclass or `nil` if the file does not
// appear to match any of the known types.
//
// # Discussion
//
// The returned object will be of one of the specific sub-classes
// ([NSUserUnixTask], [NSUserAppleScriptTask], and [NSUserAutomatorTask]), or
// `nil` if the file does not appear to match any of the known types.
//
// If invoked from a subclass, the result will be that class or `nil`.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserScriptTask/init(url:)
func NewNSUserAutomatorTaskWithURLError(url INSURL) (NSUserAutomatorTask, error) {
	var errorPtr objc.ID
	instance := getNSUserAutomatorTaskClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return NSUserAutomatorTask{}, NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return NSUserAutomatorTask{}, objc.ErrInitFailed
	}
	return NSUserAutomatorTaskFromID(rv), nil
}

// Deprecated: Use [NewNSUserAutomatorTaskWithURLError] instead.
//
//go:fix inline
func NewUserAutomatorTaskWithURLError(url INSURL) (NSUserAutomatorTask, error) {
	return NewNSUserAutomatorTaskWithURLError(url)
}

// Execute the Automator workflow by providing it as securely coded input.
//
// input: The automator task.
//
// handler: The completion handler Block that returns the result or an error. See
// [NSUserAutomatorTaskCompletionHandler].
//
// # Discussion
//
// The Automator workflow will execute using the
// [NSUserAutomatorTask.Variables] property values.
//
// This method should be invoked no more than once for a given instance of the
// class.
//
// If the script completed normally, the completion handler’s `error`
// parameter will be `nil`.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserAutomatorTask/execute(withInput:completionHandler:)
func (u NSUserAutomatorTask) ExecuteWithInputCompletionHandler(input NSSecureCoding, handler ObjectErrorHandler) {
	_block1, _cleanup1 := NewObjectErrorBlock(handler)
	defer _cleanup1()
	objc.Send[struct{}](u.ID, objc.Sel("executeWithInput:completionHandler:"), input, _block1)
}

// The variables required by the Automator workflow.
//
// See: https://developer.apple.com/documentation/Foundation/NSUserAutomatorTask/variables
func (u NSUserAutomatorTask) Variables() INSDictionary {
	rv := objc.Send[objc.ID](u.ID, objc.Sel("variables"))
	return NSDictionaryFromID(objc.ID(rv))
}
func (u NSUserAutomatorTask) SetVariables(value INSDictionary) {
	objc.Send[struct{}](u.ID, objc.Sel("setVariables:"), value)
}

// ExecuteWithInput is a synchronous wrapper around [NSUserAutomatorTask.ExecuteWithInputCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (u NSUserAutomatorTask) ExecuteWithInput(ctx context.Context, input NSSecureCoding) (objectivec.IObject, error) {
	type result struct {
		val objectivec.IObject
		err error
	}
	done := objcresult.New(func(r *result) {
		if rel, ok := any(r.val).(interface{ Release() }); ok {
			rel.Release()
		}
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	u.ExecuteWithInputCompletionHandler(input, func(val objectivec.IObject, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}
