// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSSpaceWindowManager] class.
var (
	_SLSSpaceWindowManagerClass     SLSSpaceWindowManagerClass
	_SLSSpaceWindowManagerClassOnce sync.Once
)

func getSLSSpaceWindowManagerClass() SLSSpaceWindowManagerClass {
	_SLSSpaceWindowManagerClassOnce.Do(func() {
		_SLSSpaceWindowManagerClass = SLSSpaceWindowManagerClass{class: objc.GetClass("SLSSpaceWindowManager")}
	})
	return _SLSSpaceWindowManagerClass
}

// GetSLSSpaceWindowManagerClass returns the class object for SLSSpaceWindowManager.
func GetSLSSpaceWindowManagerClass() SLSSpaceWindowManagerClass {
	return getSLSSpaceWindowManagerClass()
}

type SLSSpaceWindowManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSSpaceWindowManagerClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSSpaceWindowManagerClass) Alloc() SLSSpaceWindowManager {
	rv := objc.SendIfResponds[SLSSpaceWindowManager](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSSpaceWindowManager._beginBatch]
//   - [SLSSpaceWindowManager._checkDisplayState]
//   - [SLSSpaceWindowManager._checkSpaceMovedToDisplayDisplayUUID]
//   - [SLSSpaceWindowManager._endBatch]
//   - [SLSSpaceWindowManager._fullRebuildSpaceChange]
//   - [SLSSpaceWindowManager._fullRebuildSpacesChanged]
//   - [SLSSpaceWindowManager._getDisplayUUIDForSpace]
//   - [SLSSpaceWindowManager._loadFullscreenTilesForSpaceWithID]
//   - [SLSSpaceWindowManager._loadFullscreenTilesFromTilingData]
//   - [SLSSpaceWindowManager._loadTileWindowIDForSubspace]
//   - [SLSSpaceWindowManager._performBatchingCallouts]
//   - [SLSSpaceWindowManager._postActiveDisplayChange]
//   - [SLSSpaceWindowManager._removeSpace]
//   - [SLSSpaceWindowManager._spaceAddWindow]
//   - [SLSSpaceWindowManager._spaceRemoveWindow]
//   - [SLSSpaceWindowManager._spaceChangedDisplay]
//   - [SLSSpaceWindowManager._spaceWithIDCreateIfNeeded]
//   - [SLSSpaceWindowManager._updateSpaceWithData]
//   - [SLSSpaceWindowManager._updateSpaceWithTilingData]
//   - [SLSSpaceWindowManager.Activate]
//   - [SLSSpaceWindowManager.AddWindowsToSpacesRemovingFromTransaction]
//   - [SLSSpaceWindowManager.BatchedDelegate]
//   - [SLSSpaceWindowManager.BeganBatch]
//   - [SLSSpaceWindowManager.SetBeganBatch]
//   - [SLSSpaceWindowManager.Capabilities]
//   - [SLSSpaceWindowManager.SetCapabilities]
//   - [SLSSpaceWindowManager.ConnectionID]
//   - [SLSSpaceWindowManager.SetConnectionID]
//   - [SLSSpaceWindowManager.Delegate]
//   - [SLSSpaceWindowManager.SetDelegate]
//   - [SLSSpaceWindowManager.DisplayCurrentSpaces]
//   - [SLSSpaceWindowManager.SetDisplayCurrentSpaces]
//   - [SLSSpaceWindowManager.DisplaySpaceList]
//   - [SLSSpaceWindowManager.SetDisplaySpaceList]
//   - [SLSSpaceWindowManager.DisplaysHaveSeparateSpaces]
//   - [SLSSpaceWindowManager.SetDisplaysHaveSeparateSpaces]
//   - [SLSSpaceWindowManager.Invalidate]
//   - [SLSSpaceWindowManager.IsWindowPresentOnUnmanagedSpaces]
//   - [SLSSpaceWindowManager.MoveDraggedWindowToPointMouseLocationTimestampTransaction]
//   - [SLSSpaceWindowManager.NestedCalloutCount]
//   - [SLSSpaceWindowManager.SetNestedCalloutCount]
//   - [SLSSpaceWindowManager.RebuildMenuBarOnSpaceFrontConnectionTransaction]
//   - [SLSSpaceWindowManager.RequestSpaceSwitchForWindowTransaction]
//   - [SLSSpaceWindowManager.SetGlobalWindowVisibilityListTransaction]
//   - [SLSSpaceWindowManager.SpaceWithID]
//   - [SLSSpaceWindowManager.Spaces]
//   - [SLSSpaceWindowManager.SetSpaces]
//   - [SLSSpaceWindowManager.Synchronize]
//   - [SLSSpaceWindowManager.Valid]
//   - [SLSSpaceWindowManager.SetValid]
//   - [SLSSpaceWindowManager.InitWithConnectionIDDelegateCapabilities]
type SLSSpaceWindowManager struct {
	objectivec.Object
}

// SLSSpaceWindowManagerFromID constructs a [SLSSpaceWindowManager] from an objc.ID.
func SLSSpaceWindowManagerFromID(id objc.ID) SLSSpaceWindowManager {
	return SLSSpaceWindowManager{objectivec.Object{ID: id}}
}

// Ensure SLSSpaceWindowManager implements ISLSSpaceWindowManager.
var _ ISLSSpaceWindowManager = SLSSpaceWindowManager{}

// An interface definition for the [SLSSpaceWindowManager] class.
//
// # Methods
//
//   - [ISLSSpaceWindowManager._beginBatch]
//   - [ISLSSpaceWindowManager._checkDisplayState]
//   - [ISLSSpaceWindowManager._checkSpaceMovedToDisplayDisplayUUID]
//   - [ISLSSpaceWindowManager._endBatch]
//   - [ISLSSpaceWindowManager._fullRebuildSpaceChange]
//   - [ISLSSpaceWindowManager._fullRebuildSpacesChanged]
//   - [ISLSSpaceWindowManager._getDisplayUUIDForSpace]
//   - [ISLSSpaceWindowManager._loadFullscreenTilesForSpaceWithID]
//   - [ISLSSpaceWindowManager._loadFullscreenTilesFromTilingData]
//   - [ISLSSpaceWindowManager._loadTileWindowIDForSubspace]
//   - [ISLSSpaceWindowManager._performBatchingCallouts]
//   - [ISLSSpaceWindowManager._postActiveDisplayChange]
//   - [ISLSSpaceWindowManager._removeSpace]
//   - [ISLSSpaceWindowManager._spaceAddWindow]
//   - [ISLSSpaceWindowManager._spaceRemoveWindow]
//   - [ISLSSpaceWindowManager._spaceChangedDisplay]
//   - [ISLSSpaceWindowManager._spaceWithIDCreateIfNeeded]
//   - [ISLSSpaceWindowManager._updateSpaceWithData]
//   - [ISLSSpaceWindowManager._updateSpaceWithTilingData]
//   - [ISLSSpaceWindowManager.Activate]
//   - [ISLSSpaceWindowManager.AddWindowsToSpacesRemovingFromTransaction]
//   - [ISLSSpaceWindowManager.BatchedDelegate]
//   - [ISLSSpaceWindowManager.BeganBatch]
//   - [ISLSSpaceWindowManager.SetBeganBatch]
//   - [ISLSSpaceWindowManager.Capabilities]
//   - [ISLSSpaceWindowManager.SetCapabilities]
//   - [ISLSSpaceWindowManager.ConnectionID]
//   - [ISLSSpaceWindowManager.SetConnectionID]
//   - [ISLSSpaceWindowManager.Delegate]
//   - [ISLSSpaceWindowManager.SetDelegate]
//   - [ISLSSpaceWindowManager.DisplayCurrentSpaces]
//   - [ISLSSpaceWindowManager.SetDisplayCurrentSpaces]
//   - [ISLSSpaceWindowManager.DisplaySpaceList]
//   - [ISLSSpaceWindowManager.SetDisplaySpaceList]
//   - [ISLSSpaceWindowManager.DisplaysHaveSeparateSpaces]
//   - [ISLSSpaceWindowManager.SetDisplaysHaveSeparateSpaces]
//   - [ISLSSpaceWindowManager.Invalidate]
//   - [ISLSSpaceWindowManager.IsWindowPresentOnUnmanagedSpaces]
//   - [ISLSSpaceWindowManager.MoveDraggedWindowToPointMouseLocationTimestampTransaction]
//   - [ISLSSpaceWindowManager.NestedCalloutCount]
//   - [ISLSSpaceWindowManager.SetNestedCalloutCount]
//   - [ISLSSpaceWindowManager.RebuildMenuBarOnSpaceFrontConnectionTransaction]
//   - [ISLSSpaceWindowManager.RequestSpaceSwitchForWindowTransaction]
//   - [ISLSSpaceWindowManager.SetGlobalWindowVisibilityListTransaction]
//   - [ISLSSpaceWindowManager.SpaceWithID]
//   - [ISLSSpaceWindowManager.Spaces]
//   - [ISLSSpaceWindowManager.SetSpaces]
//   - [ISLSSpaceWindowManager.Synchronize]
//   - [ISLSSpaceWindowManager.Valid]
//   - [ISLSSpaceWindowManager.SetValid]
//   - [ISLSSpaceWindowManager.InitWithConnectionIDDelegateCapabilities]
type ISLSSpaceWindowManager interface {
	objectivec.IObject

	// Topic: Methods

	_beginBatch()
	_checkDisplayState(state objectivec.IObject)
	_checkSpaceMovedToDisplayDisplayUUID(display objectivec.IObject, uuid objectivec.IObject)
	_endBatch()
	_fullRebuildSpaceChange(change uint64)
	_fullRebuildSpacesChanged()
	_getDisplayUUIDForSpace(space uint64) objectivec.IObject
	_loadFullscreenTilesForSpaceWithID(id uint64) objectivec.IObject
	_loadFullscreenTilesFromTilingData(data unsafe.Pointer) objectivec.IObject
	_loadTileWindowIDForSubspace(subspace uint64) uint32
	_performBatchingCallouts(callouts VoidHandler)
	_postActiveDisplayChange()
	_removeSpace(space uint64)
	_spaceAddWindow(_space uint64, window uint32)
	_spaceRemoveWindow(_space uint64, window uint32)
	_spaceChangedDisplay(display uint64)
	_spaceWithIDCreateIfNeeded(id uint64, needed bool) objectivec.IObject
	_updateSpaceWithData(data unsafe.Pointer)
	_updateSpaceWithTilingData(data unsafe.Pointer)
	Activate()
	AddWindowsToSpacesRemovingFromTransaction(windows objectivec.IObject, spaces objectivec.IObject, from uint32, transaction SLSTransactionRef)
	BatchedDelegate() objectivec.IObject
	BeganBatch() bool
	SetBeganBatch(value bool)
	Capabilities() uint64
	SetCapabilities(value uint64)
	ConnectionID() uint32
	SetConnectionID(value uint32)
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DisplayCurrentSpaces() foundation.INSDictionary
	SetDisplayCurrentSpaces(value foundation.INSDictionary)
	DisplaySpaceList() foundation.INSDictionary
	SetDisplaySpaceList(value foundation.INSDictionary)
	DisplaysHaveSeparateSpaces() bool
	SetDisplaysHaveSeparateSpaces(value bool)
	Invalidate()
	IsWindowPresentOnUnmanagedSpaces(spaces uint32) bool
	MoveDraggedWindowToPointMouseLocationTimestampTransaction(window uint32, point corefoundation.CGPoint, location corefoundation.CGPoint, timestamp uint64, transaction SLSTransactionRef)
	NestedCalloutCount() int64
	SetNestedCalloutCount(value int64)
	RebuildMenuBarOnSpaceFrontConnectionTransaction(space uint64, connection uint32, transaction SLSTransactionRef)
	RequestSpaceSwitchForWindowTransaction(window uint32, transaction SLSTransactionRef)
	SetGlobalWindowVisibilityListTransaction(list objectivec.IObject, transaction SLSTransactionRef)
	SpaceWithID(id uint64) objectivec.IObject
	Spaces() foundation.INSDictionary
	SetSpaces(value foundation.INSDictionary)
	Synchronize()
	Valid() bool
	SetValid(value bool)
	InitWithConnectionIDDelegateCapabilities(id uint32, delegate objectivec.IObject, capabilities uint64) SLSSpaceWindowManager
}

// Init initializes the instance.
func (s SLSSpaceWindowManager) Init() SLSSpaceWindowManager {
	rv := objc.SendIfResponds[SLSSpaceWindowManager](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSSpaceWindowManager) Autorelease() SLSSpaceWindowManager {
	rv := objc.SendIfResponds[SLSSpaceWindowManager](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSSpaceWindowManager creates a new SLSSpaceWindowManager instance.
func NewSLSSpaceWindowManager() SLSSpaceWindowManager {
	class := getSLSSpaceWindowManagerClass()
	rv := objc.SendIfResponds[SLSSpaceWindowManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSSpaceWindowManagerWithConnectionIDDelegateCapabilities(id uint32, delegate objectivec.IObject, capabilities uint64) SLSSpaceWindowManager {
	instance := getSLSSpaceWindowManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnectionID:delegate:capabilities:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSSpaceWindowManager{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnectionID:delegate:capabilities:"), id, delegate, capabilities)
	return SLSSpaceWindowManagerFromID(rv)
}

func (s SLSSpaceWindowManager) _beginBatch() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_beginBatch"))
}

// BeginBatch is an exported wrapper for the private method _beginBatch.
func (s SLSSpaceWindowManager) BeginBatch() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_beginBatch")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_beginBatch"}
		return err
	}
	s._beginBatch()
	return nil
}

// CanBeginBatch reports whether the receiver responds to the private selector _beginBatch.
func (s SLSSpaceWindowManager) CanBeginBatch() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_beginBatch"))
}
func (s SLSSpaceWindowManager) _checkDisplayState(state objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_checkDisplayState:"), state)
}

// CheckDisplayState is an exported wrapper for the private method _checkDisplayState.
func (s SLSSpaceWindowManager) CheckDisplayState(state objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkDisplayState:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkDisplayState:"}
		return err
	}
	s._checkDisplayState(state)
	return nil
}

// CanCheckDisplayState reports whether the receiver responds to the private selector _checkDisplayState:.
func (s SLSSpaceWindowManager) CanCheckDisplayState() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkDisplayState:"))
}
func (s SLSSpaceWindowManager) _checkSpaceMovedToDisplayDisplayUUID(display objectivec.IObject, uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_checkSpaceMovedToDisplay:displayUUID:"), display, uuid)
}

// CheckSpaceMovedToDisplayDisplayUUID is an exported wrapper for the private method _checkSpaceMovedToDisplayDisplayUUID.
func (s SLSSpaceWindowManager) CheckSpaceMovedToDisplayDisplayUUID(display objectivec.IObject, uuid objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkSpaceMovedToDisplay:displayUUID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkSpaceMovedToDisplay:displayUUID:"}
		return err
	}
	s._checkSpaceMovedToDisplayDisplayUUID(display, uuid)
	return nil
}

// CanCheckSpaceMovedToDisplayDisplayUUID reports whether the receiver responds to the private selector _checkSpaceMovedToDisplay:displayUUID:.
func (s SLSSpaceWindowManager) CanCheckSpaceMovedToDisplayDisplayUUID() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkSpaceMovedToDisplay:displayUUID:"))
}
func (s SLSSpaceWindowManager) _endBatch() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_endBatch"))
}

// EndBatch is an exported wrapper for the private method _endBatch.
func (s SLSSpaceWindowManager) EndBatch() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_endBatch")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_endBatch"}
		return err
	}
	s._endBatch()
	return nil
}

// CanEndBatch reports whether the receiver responds to the private selector _endBatch.
func (s SLSSpaceWindowManager) CanEndBatch() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_endBatch"))
}
func (s SLSSpaceWindowManager) _fullRebuildSpaceChange(change uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_fullRebuildSpaceChange:"), change)
}

// FullRebuildSpaceChange is an exported wrapper for the private method _fullRebuildSpaceChange.
func (s SLSSpaceWindowManager) FullRebuildSpaceChange(change uint64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_fullRebuildSpaceChange:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fullRebuildSpaceChange:"}
		return err
	}
	s._fullRebuildSpaceChange(change)
	return nil
}

// CanFullRebuildSpaceChange reports whether the receiver responds to the private selector _fullRebuildSpaceChange:.
func (s SLSSpaceWindowManager) CanFullRebuildSpaceChange() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_fullRebuildSpaceChange:"))
}
func (s SLSSpaceWindowManager) _fullRebuildSpacesChanged() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_fullRebuildSpacesChanged"))
}

// FullRebuildSpacesChanged is an exported wrapper for the private method _fullRebuildSpacesChanged.
func (s SLSSpaceWindowManager) FullRebuildSpacesChanged() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_fullRebuildSpacesChanged")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fullRebuildSpacesChanged"}
		return err
	}
	s._fullRebuildSpacesChanged()
	return nil
}

// CanFullRebuildSpacesChanged reports whether the receiver responds to the private selector _fullRebuildSpacesChanged.
func (s SLSSpaceWindowManager) CanFullRebuildSpacesChanged() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_fullRebuildSpacesChanged"))
}
func (s SLSSpaceWindowManager) _getDisplayUUIDForSpace(space uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_getDisplayUUIDForSpace:"), space)
	return objectivec.Object{ID: rv}
}

// GetDisplayUUIDForSpace is an exported wrapper for the private method _getDisplayUUIDForSpace.
func (s SLSSpaceWindowManager) GetDisplayUUIDForSpace(space uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_getDisplayUUIDForSpace:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_getDisplayUUIDForSpace:"}
		return nil, err
	}
	return s._getDisplayUUIDForSpace(space), nil
}

// CanGetDisplayUUIDForSpace reports whether the receiver responds to the private selector _getDisplayUUIDForSpace:.
func (s SLSSpaceWindowManager) CanGetDisplayUUIDForSpace() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_getDisplayUUIDForSpace:"))
}
func (s SLSSpaceWindowManager) _loadFullscreenTilesForSpaceWithID(id uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_loadFullscreenTilesForSpaceWithID:"), id)
	return objectivec.Object{ID: rv}
}

// LoadFullscreenTilesForSpaceWithID is an exported wrapper for the private method _loadFullscreenTilesForSpaceWithID.
func (s SLSSpaceWindowManager) LoadFullscreenTilesForSpaceWithID(id uint64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_loadFullscreenTilesForSpaceWithID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadFullscreenTilesForSpaceWithID:"}
		return nil, err
	}
	return s._loadFullscreenTilesForSpaceWithID(id), nil
}

// CanLoadFullscreenTilesForSpaceWithID reports whether the receiver responds to the private selector _loadFullscreenTilesForSpaceWithID:.
func (s SLSSpaceWindowManager) CanLoadFullscreenTilesForSpaceWithID() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_loadFullscreenTilesForSpaceWithID:"))
}
func (s SLSSpaceWindowManager) _loadFullscreenTilesFromTilingData(data unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_loadFullscreenTilesFromTilingData:"), data)
	return objectivec.Object{ID: rv}
}

// LoadFullscreenTilesFromTilingData is an exported wrapper for the private method _loadFullscreenTilesFromTilingData.
func (s SLSSpaceWindowManager) LoadFullscreenTilesFromTilingData(data unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_loadFullscreenTilesFromTilingData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadFullscreenTilesFromTilingData:"}
		return nil, err
	}
	return s._loadFullscreenTilesFromTilingData(data), nil
}

// CanLoadFullscreenTilesFromTilingData reports whether the receiver responds to the private selector _loadFullscreenTilesFromTilingData:.
func (s SLSSpaceWindowManager) CanLoadFullscreenTilesFromTilingData() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_loadFullscreenTilesFromTilingData:"))
}
func (s SLSSpaceWindowManager) _loadTileWindowIDForSubspace(subspace uint64) uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("_loadTileWindowIDForSubspace:"), subspace)
	return rv
}

// LoadTileWindowIDForSubspace is an exported wrapper for the private method _loadTileWindowIDForSubspace.
func (s SLSSpaceWindowManager) LoadTileWindowIDForSubspace(subspace uint64) (uint32, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_loadTileWindowIDForSubspace:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadTileWindowIDForSubspace:"}
		return 0, err
	}
	return s._loadTileWindowIDForSubspace(subspace), nil
}

// CanLoadTileWindowIDForSubspace reports whether the receiver responds to the private selector _loadTileWindowIDForSubspace:.
func (s SLSSpaceWindowManager) CanLoadTileWindowIDForSubspace() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_loadTileWindowIDForSubspace:"))
}
func (s SLSSpaceWindowManager) _performBatchingCallouts(callouts VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(callouts)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_performBatchingCallouts:"), _block0)
}

// PerformBatchingCallouts is an exported wrapper for the private method _performBatchingCallouts.
func (s SLSSpaceWindowManager) PerformBatchingCallouts(callouts VoidHandler) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_performBatchingCallouts:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_performBatchingCallouts:"}
		return err
	}
	s._performBatchingCallouts(callouts)
	return nil
}

// CanPerformBatchingCallouts reports whether the receiver responds to the private selector _performBatchingCallouts:.
func (s SLSSpaceWindowManager) CanPerformBatchingCallouts() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_performBatchingCallouts:"))
}
func (s SLSSpaceWindowManager) _postActiveDisplayChange() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_postActiveDisplayChange"))
}

// PostActiveDisplayChange is an exported wrapper for the private method _postActiveDisplayChange.
func (s SLSSpaceWindowManager) PostActiveDisplayChange() error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_postActiveDisplayChange")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_postActiveDisplayChange"}
		return err
	}
	s._postActiveDisplayChange()
	return nil
}

// CanPostActiveDisplayChange reports whether the receiver responds to the private selector _postActiveDisplayChange.
func (s SLSSpaceWindowManager) CanPostActiveDisplayChange() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_postActiveDisplayChange"))
}
func (s SLSSpaceWindowManager) _removeSpace(space uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_removeSpace:"), space)
}

// RemoveSpace is an exported wrapper for the private method _removeSpace.
func (s SLSSpaceWindowManager) RemoveSpace(space uint64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_removeSpace:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_removeSpace:"}
		return err
	}
	s._removeSpace(space)
	return nil
}

// CanRemoveSpace reports whether the receiver responds to the private selector _removeSpace:.
func (s SLSSpaceWindowManager) CanRemoveSpace() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_removeSpace:"))
}
func (s SLSSpaceWindowManager) _spaceAddWindow(_space uint64, window uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_space:addWindow:"), _space, window)
}

// SpaceAddWindow is an exported wrapper for the private method _spaceAddWindow.
func (s SLSSpaceWindowManager) SpaceAddWindow(_space uint64, window uint32) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_space:addWindow:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_space:addWindow:"}
		return err
	}
	s._spaceAddWindow(_space, window)
	return nil
}

// CanSpaceAddWindow reports whether the receiver responds to the private selector _space:addWindow:.
func (s SLSSpaceWindowManager) CanSpaceAddWindow() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_space:addWindow:"))
}
func (s SLSSpaceWindowManager) _spaceRemoveWindow(_space uint64, window uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_space:removeWindow:"), _space, window)
}

// SpaceRemoveWindow is an exported wrapper for the private method _spaceRemoveWindow.
func (s SLSSpaceWindowManager) SpaceRemoveWindow(_space uint64, window uint32) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_space:removeWindow:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_space:removeWindow:"}
		return err
	}
	s._spaceRemoveWindow(_space, window)
	return nil
}

// CanSpaceRemoveWindow reports whether the receiver responds to the private selector _space:removeWindow:.
func (s SLSSpaceWindowManager) CanSpaceRemoveWindow() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_space:removeWindow:"))
}
func (s SLSSpaceWindowManager) _spaceChangedDisplay(display uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_spaceChangedDisplay:"), display)
}

// SpaceChangedDisplay is an exported wrapper for the private method _spaceChangedDisplay.
func (s SLSSpaceWindowManager) SpaceChangedDisplay(display uint64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_spaceChangedDisplay:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_spaceChangedDisplay:"}
		return err
	}
	s._spaceChangedDisplay(display)
	return nil
}

// CanSpaceChangedDisplay reports whether the receiver responds to the private selector _spaceChangedDisplay:.
func (s SLSSpaceWindowManager) CanSpaceChangedDisplay() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_spaceChangedDisplay:"))
}
func (s SLSSpaceWindowManager) _spaceWithIDCreateIfNeeded(id uint64, needed bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_spaceWithID:createIfNeeded:"), id, needed)
	return objectivec.Object{ID: rv}
}

// SpaceWithIDCreateIfNeeded is an exported wrapper for the private method _spaceWithIDCreateIfNeeded.
func (s SLSSpaceWindowManager) SpaceWithIDCreateIfNeeded(id uint64, needed bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_spaceWithID:createIfNeeded:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_spaceWithID:createIfNeeded:"}
		return nil, err
	}
	return s._spaceWithIDCreateIfNeeded(id, needed), nil
}

// CanSpaceWithIDCreateIfNeeded reports whether the receiver responds to the private selector _spaceWithID:createIfNeeded:.
func (s SLSSpaceWindowManager) CanSpaceWithIDCreateIfNeeded() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_spaceWithID:createIfNeeded:"))
}
func (s SLSSpaceWindowManager) _updateSpaceWithData(data unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_updateSpaceWithData:"), data)
}

// UpdateSpaceWithData is an exported wrapper for the private method _updateSpaceWithData.
func (s SLSSpaceWindowManager) UpdateSpaceWithData(data unsafe.Pointer) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_updateSpaceWithData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateSpaceWithData:"}
		return err
	}
	s._updateSpaceWithData(data)
	return nil
}

// CanUpdateSpaceWithData reports whether the receiver responds to the private selector _updateSpaceWithData:.
func (s SLSSpaceWindowManager) CanUpdateSpaceWithData() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_updateSpaceWithData:"))
}
func (s SLSSpaceWindowManager) _updateSpaceWithTilingData(data unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_updateSpaceWithTilingData:"), data)
}

// UpdateSpaceWithTilingData is an exported wrapper for the private method _updateSpaceWithTilingData.
func (s SLSSpaceWindowManager) UpdateSpaceWithTilingData(data unsafe.Pointer) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_updateSpaceWithTilingData:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateSpaceWithTilingData:"}
		return err
	}
	s._updateSpaceWithTilingData(data)
	return nil
}

// CanUpdateSpaceWithTilingData reports whether the receiver responds to the private selector _updateSpaceWithTilingData:.
func (s SLSSpaceWindowManager) CanUpdateSpaceWithTilingData() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_updateSpaceWithTilingData:"))
}
func (s SLSSpaceWindowManager) Activate() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("activate"))
}
func (s SLSSpaceWindowManager) AddWindowsToSpacesRemovingFromTransaction(windows objectivec.IObject, spaces objectivec.IObject, from uint32, transaction SLSTransactionRef) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addWindows:toSpaces:removingFrom:transaction:"), windows, spaces, from, transaction)
}
func (s SLSSpaceWindowManager) BatchedDelegate() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("batchedDelegate"))
	return objectivec.Object{ID: rv}
}
func (s SLSSpaceWindowManager) Invalidate() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("invalidate"))
}
func (s SLSSpaceWindowManager) IsWindowPresentOnUnmanagedSpaces(spaces uint32) bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isWindowPresentOnUnmanagedSpaces:"), spaces)
	return rv
}
func (s SLSSpaceWindowManager) MoveDraggedWindowToPointMouseLocationTimestampTransaction(window uint32, point corefoundation.CGPoint, location corefoundation.CGPoint, timestamp uint64, transaction SLSTransactionRef) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("moveDraggedWindow:toPoint:mouseLocation:timestamp:transaction:"), window, point, location, timestamp, transaction)
}
func (s SLSSpaceWindowManager) RebuildMenuBarOnSpaceFrontConnectionTransaction(space uint64, connection uint32, transaction SLSTransactionRef) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("rebuildMenuBarOnSpace:frontConnection:transaction:"), space, connection, transaction)
}
func (s SLSSpaceWindowManager) RequestSpaceSwitchForWindowTransaction(window uint32, transaction SLSTransactionRef) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("requestSpaceSwitchForWindow:transaction:"), window, transaction)
}
func (s SLSSpaceWindowManager) SetGlobalWindowVisibilityListTransaction(list objectivec.IObject, transaction SLSTransactionRef) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGlobalWindowVisibilityList:transaction:"), list, transaction)
}
func (s SLSSpaceWindowManager) SpaceWithID(id uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("spaceWithID:"), id)
	return objectivec.Object{ID: rv}
}
func (s SLSSpaceWindowManager) Synchronize() {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("synchronize"))
}
func (s SLSSpaceWindowManager) InitWithConnectionIDDelegateCapabilities(id uint32, delegate objectivec.IObject, capabilities uint64) SLSSpaceWindowManager {
	rv := objc.SendIfResponds[SLSSpaceWindowManager](s.ID, objc.Sel("initWithConnectionID:delegate:capabilities:"), id, delegate, capabilities)
	return rv
}

func (s SLSSpaceWindowManager) BeganBatch() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("beganBatch"))
	return rv
}
func (s SLSSpaceWindowManager) SetBeganBatch(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setBeganBatch:"), value)
}
func (s SLSSpaceWindowManager) Capabilities() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("capabilities"))
	return rv
}
func (s SLSSpaceWindowManager) SetCapabilities(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCapabilities:"), value)
}
func (s SLSSpaceWindowManager) ConnectionID() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("connectionID"))
	return rv
}
func (s SLSSpaceWindowManager) SetConnectionID(value uint32) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setConnectionID:"), value)
}
func (s SLSSpaceWindowManager) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](s.ID, objc.Sel("delegate"))
	return rv
}
func (s SLSSpaceWindowManager) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDelegate:"), value)
}
func (s SLSSpaceWindowManager) DisplayCurrentSpaces() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("displayCurrentSpaces"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SLSSpaceWindowManager) SetDisplayCurrentSpaces(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisplayCurrentSpaces:"), value)
}
func (s SLSSpaceWindowManager) DisplaySpaceList() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("displaySpaceList"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SLSSpaceWindowManager) SetDisplaySpaceList(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisplaySpaceList:"), value)
}
func (s SLSSpaceWindowManager) DisplaysHaveSeparateSpaces() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("displaysHaveSeparateSpaces"))
	return rv
}
func (s SLSSpaceWindowManager) SetDisplaysHaveSeparateSpaces(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDisplaysHaveSeparateSpaces:"), value)
}
func (s SLSSpaceWindowManager) NestedCalloutCount() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("nestedCalloutCount"))
	return rv
}
func (s SLSSpaceWindowManager) SetNestedCalloutCount(value int64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setNestedCalloutCount:"), value)
}
func (s SLSSpaceWindowManager) Spaces() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("spaces"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SLSSpaceWindowManager) SetSpaces(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSpaces:"), value)
}
func (s SLSSpaceWindowManager) Valid() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("valid"))
	return rv
}
func (s SLSSpaceWindowManager) SetValid(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setValid:"), value)
}

// _performBatchingCalloutsSync is a synchronous wrapper around [SLSSpaceWindowManager._performBatchingCallouts].
// It blocks until the completion handler fires or the context is cancelled.
func (s SLSSpaceWindowManager) _performBatchingCalloutsSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s._performBatchingCallouts(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
