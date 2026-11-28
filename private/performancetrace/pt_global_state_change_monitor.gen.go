// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PTGlobalStateChangeMonitor] class.
var (
	_PTGlobalStateChangeMonitorClass     PTGlobalStateChangeMonitorClass
	_PTGlobalStateChangeMonitorClassOnce sync.Once
)

func getPTGlobalStateChangeMonitorClass() PTGlobalStateChangeMonitorClass {
	_PTGlobalStateChangeMonitorClassOnce.Do(func() {
		_PTGlobalStateChangeMonitorClass = PTGlobalStateChangeMonitorClass{class: objc.GetClass("PTGlobalStateChangeMonitor")}
	})
	return _PTGlobalStateChangeMonitorClass
}

// GetPTGlobalStateChangeMonitorClass returns the class object for PTGlobalStateChangeMonitor.
func GetPTGlobalStateChangeMonitorClass() PTGlobalStateChangeMonitorClass {
	return getPTGlobalStateChangeMonitorClass()
}

type PTGlobalStateChangeMonitorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PTGlobalStateChangeMonitorClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PTGlobalStateChangeMonitorClass) Alloc() PTGlobalStateChangeMonitor {
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PTGlobalStateChangeMonitor.Notify_token]
//   - [PTGlobalStateChangeMonitor.StateChangeBlock]
//   - [PTGlobalStateChangeMonitor.TargetQueue]
//   - [PTGlobalStateChangeMonitor.InitWithQueueStateChangeBlock]
type PTGlobalStateChangeMonitor struct {
	objectivec.Object
}

// PTGlobalStateChangeMonitorFromID constructs a [PTGlobalStateChangeMonitor] from an objc.ID.
func PTGlobalStateChangeMonitorFromID(id objc.ID) PTGlobalStateChangeMonitor {
	return PTGlobalStateChangeMonitor{objectivec.Object{ID: id}}
}

// Ensure PTGlobalStateChangeMonitor implements IPTGlobalStateChangeMonitor.
var _ IPTGlobalStateChangeMonitor = PTGlobalStateChangeMonitor{}

// An interface definition for the [PTGlobalStateChangeMonitor] class.
//
// # Methods
//
//   - [IPTGlobalStateChangeMonitor.Notify_token]
//   - [IPTGlobalStateChangeMonitor.StateChangeBlock]
//   - [IPTGlobalStateChangeMonitor.TargetQueue]
//   - [IPTGlobalStateChangeMonitor.InitWithQueueStateChangeBlock]
type IPTGlobalStateChangeMonitor interface {
	objectivec.IObject

	// Topic: Methods

	Notify_token() foundation.NSNumber
	StateChangeBlock() VoidHandler
	TargetQueue() objectivec.Object
	InitWithQueueStateChangeBlock(queue objectivec.IObject, block VoidHandler) PTGlobalStateChangeMonitor
}

// Init initializes the instance.
func (p PTGlobalStateChangeMonitor) Init() PTGlobalStateChangeMonitor {
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PTGlobalStateChangeMonitor) Autorelease() PTGlobalStateChangeMonitor {
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPTGlobalStateChangeMonitor creates a new PTGlobalStateChangeMonitor instance.
func NewPTGlobalStateChangeMonitor() PTGlobalStateChangeMonitor {
	class := getPTGlobalStateChangeMonitorClass()
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PTGlobalStateChangeMonitor) InitWithQueueStateChangeBlock(queue objectivec.IObject, block VoidHandler) PTGlobalStateChangeMonitor {
	_block1, _ := NewVoidBlock(block)
	rv := objc.SendIfResponds[PTGlobalStateChangeMonitor](p.ID, objc.Sel("initWithQueue:stateChangeBlock:"), queue, _block1)
	return rv
}

func (p PTGlobalStateChangeMonitor) Notify_token() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("notify_token"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (p PTGlobalStateChangeMonitor) StateChangeBlock() VoidHandler {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stateChangeBlock"))
	_ = rv
	return nil
}
func (p PTGlobalStateChangeMonitor) TargetQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("targetQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// InitWithQueueStateChangeBlockSync is a synchronous wrapper around [PTGlobalStateChangeMonitor.InitWithQueueStateChangeBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PTGlobalStateChangeMonitor) InitWithQueueStateChangeBlockSync(ctx context.Context, queue objectivec.IObject) error {
	done := make(chan struct{}, 1)
	p.InitWithQueueStateChangeBlock(queue, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
