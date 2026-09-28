// Code generated from Apple documentation for AppKit. DO NOT EDIT.

package appkit

import (
	"fmt"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

var _ = fmt.Sprintf

// A set of methods that enable the delegate of a path cell object to customize the Open panel or pop-up menu of a path whose style is set to [NSPathControl.Style.popUp](<https://developer.apple.com/documentation/AppKit/NSPathControl/Style/popUp>).
//
// See: https://developer.apple.com/documentation/AppKit/NSPathCellDelegate
type NSPathCellDelegate interface {
	objectivec.IObject
}

// NSPathCellDelegateObject wraps an existing Objective-C object that conforms to the NSPathCellDelegate protocol.
type NSPathCellDelegateObject struct {
	objectivec.Object
}

func (o NSPathCellDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSPathCellDelegateObjectFromID constructs a [NSPathCellDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSPathCellDelegateObjectFromID(id objc.ID) NSPathCellDelegateObject {
	return NSPathCellDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// Implement this method to customize the Open panel shown by a pop-up–style
// path.
//
// pathCell: The path cell that sent the message.
//
// openPanel: The Open panel to be displayed.
//
// # Discussion
//
// This method is called before the Open panel is shown but after its allowed
// file types are set to the cell’s allowed types. At this time, you can
// further customize the Open panel as required. This method is called only
// when the style is set to [NSPathStylePopUp].
//
// Implementation of this method is optional.
//
// See: https://developer.apple.com/documentation/AppKit/NSPathCellDelegate/pathCell(_:willDisplay:)
func (o NSPathCellDelegateObject) PathCellWillDisplayOpenPanel(pathCell INSPathCell, openPanel INSOpenPanel) {
	objc.Send[struct{}](o.ID, objc.Sel("pathCell:willDisplayOpenPanel:"), pathCell, openPanel)
}

// Implement this method to customize the menu of a pop-up–style path.
//
// pathCell: The path cell that sent the message.
//
// menu: The pop-up menu to be displayed.
//
// # Discussion
//
// This method is called before the pop-up menu is shown. At this time, you
// can further customize the menu as required, adding and removing items. This
// method is called only when the style is set to [NSPathStylePopUp].
//
// Implementation of this method is optional.
//
// See: https://developer.apple.com/documentation/AppKit/NSPathCellDelegate/pathCell(_:willPopUp:)
func (o NSPathCellDelegateObject) PathCellWillPopUpMenu(pathCell INSPathCell, menu INSMenu) {
	objc.Send[struct{}](o.ID, objc.Sel("pathCell:willPopUpMenu:"), pathCell, menu)
}

// NSPathCellDelegateConfig holds optional typed callbacks for [NSPathCellDelegate] methods.
// Set non-nil fields to register the corresponding Objective-C delegate method.
// Methods with nil callbacks are not registered, so [NSObject.RespondsToSelector]
// returns false for them — matching the Objective-C delegate pattern exactly.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nspathcelldelegate
type NSPathCellDelegateConfig struct {

	// Other Methods
	// PathCellWillDisplayOpenPanel — Implement this method to customize the Open panel shown by a pop-up–style path.
	PathCellWillDisplayOpenPanel func(pathCell NSPathCell, openPanel NSOpenPanel)
	// PathCellWillPopUpMenu — Implement this method to customize the menu of a pop-up–style path.
	PathCellWillPopUpMenu func(pathCell NSPathCell, menu NSMenu)
}

// NewNSPathCellDelegate creates an Objective-C object implementing the [NSPathCellDelegate] protocol.
//
// The object implements only the methods set in config, so
// [NSObject.RespondsToSelector] reports optional delegate methods
// accurately. Objects with the same set of methods share one Objective-C
// class, registered on first use, so creating many of them costs no
// class or callback registration. The caller owns the returned object;
// config is dropped when it deallocates.
//
// The returned [NSPathCellDelegateObject] satisfies the [NSPathCellDelegate] interface
// and can be passed directly to SetDelegate and similar methods.
//
// See [Apple Documentation] for protocol details.
//
// [Apple Documentation]: https://developer.apple.com/documentation/appkit/nspathcelldelegate
func NewNSPathCellDelegate(config NSPathCellDelegateConfig) NSPathCellDelegateObject {
	instance, err := delegateClassNSPathCellDelegate.New(&config, []bool{
		config.PathCellWillDisplayOpenPanel != nil,
		config.PathCellWillPopUpMenu != nil,
	})
	if err != nil {
		panic(fmt.Sprintf("NewNSPathCellDelegate: %v", err))
	}
	return NSPathCellDelegateObjectFromID(instance)
}

// delegateClassNSPathCellDelegate holds the Objective-C classes behind
// [NewNSPathCellDelegate]. Its methods are shared by every object and find the
// object's [NSPathCellDelegateConfig] with [objc.DelegateConfig].
var delegateClassNSPathCellDelegate = objc.NewDelegateClass("NSPathCellDelegate",
	objc.DelegateMethod{
		Selector: "pathCell:willDisplayOpenPanel:",
		Fn: func(self objc.ID, _cmd objc.SEL, pathCellID objc.ID, openPanelID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPathCellDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PathCellWillDisplayOpenPanel == nil {
				return
			}
			fn := _delegateConfig.PathCellWillDisplayOpenPanel
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPathCellDelegate", "pathCell:willDisplayOpenPanel:")
				}
			}()
			pathCell := NSPathCellFromID(pathCellID)
			openPanel := NSOpenPanelFromID(openPanelID)
			fn(pathCell, openPanel)
			_delegateDone = true
		},
	},
	objc.DelegateMethod{
		Selector: "pathCell:willPopUpMenu:",
		Fn: func(self objc.ID, _cmd objc.SEL, pathCellID objc.ID, menuID objc.ID) {
			_delegateConfig, _ := objc.DelegateConfig(self).(*NSPathCellDelegateConfig)
			if _delegateConfig == nil || _delegateConfig.PathCellWillPopUpMenu == nil {
				return
			}
			fn := _delegateConfig.PathCellWillPopUpMenu
			// Names which delegate was running if a panic unwinds out of
			// it. The frames between here and the Objective-C caller are
			// runtime and purego dispatch, so without this the traceback
			// never says which selector dispatched. Deliberately no
			// recover: see [objc.NoteDelegatePanic].
			_delegateDone := false
			defer func() {
				if !_delegateDone {
					objc.NoteDelegatePanic("NSPathCellDelegate", "pathCell:willPopUpMenu:")
				}
			}()
			pathCell := NSPathCellFromID(pathCellID)
			menu := NSMenuFromID(menuID)
			fn(pathCell, menu)
			_delegateDone = true
		},
	},
)
