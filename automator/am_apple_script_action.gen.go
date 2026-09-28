// Code generated from Apple documentation for Automator. DO NOT EDIT.

package automator

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [AMAppleScriptAction] class.
var (
	_AMAppleScriptActionClass     AMAppleScriptActionClass
	_AMAppleScriptActionClassOnce sync.Once
)

func getAMAppleScriptActionClass() AMAppleScriptActionClass {
	_AMAppleScriptActionClassOnce.Do(func() {
		_AMAppleScriptActionClass = AMAppleScriptActionClass{class: objc.GetClass("AMAppleScriptAction")}
	})
	return _AMAppleScriptActionClass
}

// GetAMAppleScriptActionClass returns the class object for AMAppleScriptAction.
func GetAMAppleScriptActionClass() AMAppleScriptActionClass {
	return getAMAppleScriptActionClass()
}

type AMAppleScriptActionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ac AMAppleScriptActionClass) Class() objc.Class {
	return ac.class
}

// Alloc allocates memory for a new instance of the class.
func (ac AMAppleScriptActionClass) Alloc() AMAppleScriptAction {
	rv := objc.Send[AMAppleScriptAction](objc.ID(ac.class), objc.Sel("alloc"))
	return rv
}

// An object that represents Automator actions whose runtime behavior is
// driven by an AppleScript script.
//
// # Overview
//
// An [AMAppleScriptAction] object holds the compiled script as an instance of
// the [OSAScript] class. By default, the [OSAScript] object is instantiated
// from the script in the Xcode project file `main.Applescript()`.
//
// When you create a Automator Applescript Action project in Xcode, the
// project template supplies an [AMAppleScriptAction] instance as File’s
// Owner of the action bundle. This ready-made instance provides a default
// implementation of the [AMAction] [AMAction.RunWithInputError] method that
// uses the logic defined in the script. You can substitute your own subclass
// of [AMAppleScriptAction] for File’s Owner if you need to.
//
// # Accessing the script
//
//   - [AMAppleScriptAction.Script]: An [OSAScript] object representing the receiver’s script containing the `on run` command handler.
//   - [AMAppleScriptAction.SetScript]
//
// See: https://developer.apple.com/documentation/Automator/AMAppleScriptAction
type AMAppleScriptAction struct {
	AMBundleAction
}

// AMAppleScriptActionFromID constructs a [AMAppleScriptAction] from an objc.ID.
//
// An object that represents Automator actions whose runtime behavior is
// driven by an AppleScript script.
func AMAppleScriptActionFromID(id objc.ID) AMAppleScriptAction {
	return AMAppleScriptAction{AMBundleAction: AMBundleActionFromID(id)}
}

// NOTE: AMAppleScriptAction adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [AMAppleScriptAction] class.
//
// # Accessing the script
//
//   - [IAMAppleScriptAction.Script]: An [OSAScript] object representing the receiver’s script containing the `on run` command handler.
//   - [IAMAppleScriptAction.SetScript]
//
// See: https://developer.apple.com/documentation/Automator/AMAppleScriptAction
type IAMAppleScriptAction interface {
	IAMBundleAction

	// Topic: Accessing the script

	// An [OSAScript] object representing the receiver’s script containing the `on run` command handler.
	Script() unsafe.Pointer
	SetScript(value unsafe.Pointer)
}

// Init initializes the instance.
func (a AMAppleScriptAction) Init() AMAppleScriptAction {
	rv := objc.Send[AMAppleScriptAction](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a AMAppleScriptAction) Autorelease() AMAppleScriptAction {
	rv := objc.Send[AMAppleScriptAction](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewAMAppleScriptAction creates a new AMAppleScriptAction instance.
func NewAMAppleScriptAction() AMAppleScriptAction {
	class := getAMAppleScriptActionClass()
	rv := objc.Send[AMAppleScriptAction](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// See: https://developer.apple.com/documentation/Automator/AMBundleAction/init(coder:)
func NewAMAppleScriptActionWithCoder(coder foundation.INSCoder) AMAppleScriptAction {
	instance := getAMAppleScriptActionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return AMAppleScriptActionFromID(rv)
}

// Loads an Automator action from a file URL.
//
// fileURL: URL that specifies the location of an action file.
//
// # Return Value
//
// The initialized action.
//
// # Discussion
//
// This method is typically invoked by app that use the [AMWorkflow] class to
// embed Automator workflows. It is used to allow creation of actions for a
// workflow.
//
// See: https://developer.apple.com/documentation/Automator/AMAction/init(contentsOf:)
func NewAMAppleScriptActionWithContentsOfURLError(fileURL foundation.NSURL) (AMAppleScriptAction, error) {
	var errorPtr objc.ID
	instance := getAMAppleScriptActionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithContentsOfURL:error:"), fileURL, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return AMAppleScriptAction{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return AMAppleScriptAction{}, objc.ErrInitFailed
	}
	return AMAppleScriptActionFromID(rv), nil
}

// Initializes the action with the specified definition.
//
// dict: A dictionary that describes the action, including any custom definition
// properties.
//
// archived: If the action is being unarchived, true; otherwise, false.
//
// # Return Value
//
// The initialized action.
//
// # Discussion
//
// This is the primary initializer for all Automator classes. The Automator
// app sends this message to instances of [AMAction] both when it loads
// actions bundles and when it unarchives them.
//
// The [AMAction] object being instantiated should perform whatever
// initializations are necessary after invoking `super`’s implementation of
// this method. It can then examine the values in `dict`, particularly if the
// action had been archived with custom definition properties.
//
// See: https://developer.apple.com/documentation/Automator/AMAction/init(definition:fromArchive:)
func NewAMAppleScriptActionWithDefinitionFromArchive(dict foundation.INSDictionary, archived bool) AMAppleScriptAction {
	instance := getAMAppleScriptActionClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDefinition:fromArchive:"), dict, archived)
	return AMAppleScriptActionFromID(rv)
}

// An [OSAScript] object representing the receiver’s script containing the
// `on run` command handler.
//
// # Discussion
//
// By default, `script` is `main.Applescript()`, which is stored in the action
// bundle. You can use “ to set the receiver’s script to `newScript`, where
// `newScript` must be an [OSAScript] object that could be instantiated from a
// script in the action bundle. `script` must contain the `on run` command
// handler.
//
// See: https://developer.apple.com/documentation/Automator/AMAppleScriptAction/script
func (a AMAppleScriptAction) Script() unsafe.Pointer {
	rv := objc.Send[unsafe.Pointer](a.ID, objc.Sel("script"))
	return rv
}
func (a AMAppleScriptAction) SetScript(value unsafe.Pointer) {
	objc.Send[struct{}](a.ID, objc.Sel("setScript:"), value)
}
