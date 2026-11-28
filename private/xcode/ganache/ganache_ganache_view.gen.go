// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheView] class.
var (
	_GanacheGanacheViewClass     GanacheGanacheViewClass
	_GanacheGanacheViewClassOnce sync.Once
)

func getGanacheGanacheViewClass() GanacheGanacheViewClass {
	_GanacheGanacheViewClassOnce.Do(func() {
		_GanacheGanacheViewClass = GanacheGanacheViewClass{class: objc.GetClass("Ganache.GanacheView")}
	})
	return _GanacheGanacheViewClass
}

// GetGanacheGanacheViewClass returns the class object for Ganache.GanacheView.
func GetGanacheGanacheViewClass() GanacheGanacheViewClass {
	return getGanacheGanacheViewClass()
}

type GanacheGanacheViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheViewClass) Alloc() GanacheGanacheView {
	rv := objc.SendIfResponds[GanacheGanacheView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheGanacheView.ApplicationDidChangeScreenParameters]
//   - [GanacheGanacheView.Copy]
//   - [GanacheGanacheView.DraggingSessionEndedAtPointOperation]
//   - [GanacheGanacheView.DraggingSessionMovedToPoint]
//   - [GanacheGanacheView.DraggingSessionSourceOperationMaskForDraggingContext]
//   - [GanacheGanacheView.DraggingSessionWillBeginAtPoint]
//   - [GanacheGanacheView.EnclosingScrollViewBoundsDidChange]
//   - [GanacheGanacheView.GestureRecognizerShouldAttemptToRecognizeWithEvent]
//   - [GanacheGanacheView.HandleClickGesture]
//   - [GanacheGanacheView.HandleMagnificationGesture]
//   - [GanacheGanacheView.HandlePanGesture]
//   - [GanacheGanacheView.HandlePressGesture]
//   - [GanacheGanacheView.WindowDidBecomeKey]
//   - [GanacheGanacheView.WindowDidChangeScreen]
//   - [GanacheGanacheView.WindowDidEnterFullScreen]
//   - [GanacheGanacheView.WindowDidExitFullScreen]
//   - [GanacheGanacheView.WindowDidOrderOnScreen]
//   - [GanacheGanacheView.WindowDidResignKey]
//   - [GanacheGanacheView.WindowWillClose]
//   - [GanacheGanacheView.WindowWillEnterFullScreen]
//   - [GanacheGanacheView.WindowWillExitFullScreen]
//   - [GanacheGanacheView.WorkspaceAccessibilityDisplayOptionsDidChange]
type GanacheGanacheView struct {
	GanacheGanacheBaseView
}

// GanacheGanacheViewFromID constructs a [GanacheGanacheView] from an objc.ID.
func GanacheGanacheViewFromID(id objc.ID) GanacheGanacheView {
	return GanacheGanacheView{GanacheGanacheBaseView: GanacheGanacheBaseViewFromID(id)}
}

// Ensure GanacheGanacheView implements IGanacheGanacheView.
var _ IGanacheGanacheView = GanacheGanacheView{}

// An interface definition for the [GanacheGanacheView] class.
//
// # Methods
//
//   - [IGanacheGanacheView.ApplicationDidChangeScreenParameters]
//   - [IGanacheGanacheView.Copy]
//   - [IGanacheGanacheView.DraggingSessionEndedAtPointOperation]
//   - [IGanacheGanacheView.DraggingSessionMovedToPoint]
//   - [IGanacheGanacheView.DraggingSessionSourceOperationMaskForDraggingContext]
//   - [IGanacheGanacheView.DraggingSessionWillBeginAtPoint]
//   - [IGanacheGanacheView.EnclosingScrollViewBoundsDidChange]
//   - [IGanacheGanacheView.GestureRecognizerShouldAttemptToRecognizeWithEvent]
//   - [IGanacheGanacheView.HandleClickGesture]
//   - [IGanacheGanacheView.HandleMagnificationGesture]
//   - [IGanacheGanacheView.HandlePanGesture]
//   - [IGanacheGanacheView.HandlePressGesture]
//   - [IGanacheGanacheView.WindowDidBecomeKey]
//   - [IGanacheGanacheView.WindowDidChangeScreen]
//   - [IGanacheGanacheView.WindowDidEnterFullScreen]
//   - [IGanacheGanacheView.WindowDidExitFullScreen]
//   - [IGanacheGanacheView.WindowDidOrderOnScreen]
//   - [IGanacheGanacheView.WindowDidResignKey]
//   - [IGanacheGanacheView.WindowWillClose]
//   - [IGanacheGanacheView.WindowWillEnterFullScreen]
//   - [IGanacheGanacheView.WindowWillExitFullScreen]
//   - [IGanacheGanacheView.WorkspaceAccessibilityDisplayOptionsDidChange]
type IGanacheGanacheView interface {
	IGanacheGanacheBaseView

	// Topic: Methods

	ApplicationDidChangeScreenParameters(parameters objectivec.IObject)
	Copy(copy_ objectivec.IObject)
	DraggingSessionEndedAtPointOperation(session objectivec.IObject, point corefoundation.CGPoint, operation uint64)
	DraggingSessionMovedToPoint(session objectivec.IObject, point corefoundation.CGPoint)
	DraggingSessionSourceOperationMaskForDraggingContext(session objectivec.IObject, context int64) uint64
	DraggingSessionWillBeginAtPoint(session objectivec.IObject, point corefoundation.CGPoint)
	EnclosingScrollViewBoundsDidChange(change objectivec.IObject)
	GestureRecognizerShouldAttemptToRecognizeWithEvent(recognizer objectivec.IObject, event objectivec.IObject) bool
	HandleClickGesture(gesture objectivec.IObject)
	HandleMagnificationGesture(gesture objectivec.IObject)
	HandlePanGesture(gesture objectivec.IObject)
	HandlePressGesture(gesture objectivec.IObject)
	WindowDidBecomeKey(key objectivec.IObject)
	WindowDidChangeScreen(screen objectivec.IObject)
	WindowDidEnterFullScreen(screen objectivec.IObject)
	WindowDidExitFullScreen(screen objectivec.IObject)
	WindowDidOrderOnScreen(screen objectivec.IObject)
	WindowDidResignKey(key objectivec.IObject)
	WindowWillClose(close_ objectivec.IObject)
	WindowWillEnterFullScreen(screen objectivec.IObject)
	WindowWillExitFullScreen(screen objectivec.IObject)
	WorkspaceAccessibilityDisplayOptionsDidChange(change objectivec.IObject)
}

// Init initializes the instance.
func (g GanacheGanacheView) Init() GanacheGanacheView {
	rv := objc.SendIfResponds[GanacheGanacheView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheView) Autorelease() GanacheGanacheView {
	rv := objc.SendIfResponds[GanacheGanacheView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanacheView creates a new GanacheGanacheView instance.
func NewGanacheGanacheView() GanacheGanacheView {
	class := getGanacheGanacheViewClass()
	rv := objc.SendIfResponds[GanacheGanacheView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheGanacheViewWithCoder(coder objectivec.IObject) GanacheGanacheView {
	instance := getGanacheGanacheViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheGanacheViewFromID(rv)
}

func NewGanacheGanacheViewWithFrame(frame corefoundation.CGRect) GanacheGanacheView {
	instance := getGanacheGanacheViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheGanacheViewFromID(rv)
}

func (g GanacheGanacheView) ApplicationDidChangeScreenParameters(parameters objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("applicationDidChangeScreenParameters:"), parameters)
}
func (g GanacheGanacheView) Copy(copy_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("copy:"), copy_)
}
func (g GanacheGanacheView) DraggingSessionEndedAtPointOperation(session objectivec.IObject, point corefoundation.CGPoint, operation uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("draggingSession:endedAtPoint:operation:"), session, point, operation)
}
func (g GanacheGanacheView) DraggingSessionMovedToPoint(session objectivec.IObject, point corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("draggingSession:movedToPoint:"), session, point)
}
func (g GanacheGanacheView) DraggingSessionSourceOperationMaskForDraggingContext(session objectivec.IObject, context int64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("draggingSession:sourceOperationMaskForDraggingContext:"), session, context)
	return rv
}
func (g GanacheGanacheView) DraggingSessionWillBeginAtPoint(session objectivec.IObject, point corefoundation.CGPoint) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("draggingSession:willBeginAtPoint:"), session, point)
}
func (g GanacheGanacheView) EnclosingScrollViewBoundsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("enclosingScrollViewBoundsDidChange:"), change)
}
func (g GanacheGanacheView) GestureRecognizerShouldAttemptToRecognizeWithEvent(recognizer objectivec.IObject, event objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("gestureRecognizer:shouldAttemptToRecognizeWithEvent:"), recognizer, event)
	return rv
}
func (g GanacheGanacheView) HandleClickGesture(gesture objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handleClickGesture:"), gesture)
}
func (g GanacheGanacheView) HandleMagnificationGesture(gesture objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handleMagnificationGesture:"), gesture)
}
func (g GanacheGanacheView) HandlePanGesture(gesture objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handlePanGesture:"), gesture)
}
func (g GanacheGanacheView) HandlePressGesture(gesture objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handlePressGesture:"), gesture)
}
func (g GanacheGanacheView) WindowDidBecomeKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowDidBecomeKey:"), key)
}
func (g GanacheGanacheView) WindowDidChangeScreen(screen objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowDidChangeScreen:"), screen)
}
func (g GanacheGanacheView) WindowDidEnterFullScreen(screen objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowDidEnterFullScreen:"), screen)
}
func (g GanacheGanacheView) WindowDidExitFullScreen(screen objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowDidExitFullScreen:"), screen)
}
func (g GanacheGanacheView) WindowDidOrderOnScreen(screen objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowDidOrderOnScreen:"), screen)
}
func (g GanacheGanacheView) WindowDidResignKey(key objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowDidResignKey:"), key)
}
func (g GanacheGanacheView) WindowWillClose(close_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowWillClose:"), close_)
}
func (g GanacheGanacheView) WindowWillEnterFullScreen(screen objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowWillEnterFullScreen:"), screen)
}
func (g GanacheGanacheView) WindowWillExitFullScreen(screen objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("windowWillExitFullScreen:"), screen)
}
func (g GanacheGanacheView) WorkspaceAccessibilityDisplayOptionsDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("workspaceAccessibilityDisplayOptionsDidChange:"), change)
}
