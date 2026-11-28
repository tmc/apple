// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTableElementScrollView] class.
var (
	_GanacheTableElementScrollViewClass     GanacheTableElementScrollViewClass
	_GanacheTableElementScrollViewClassOnce sync.Once
)

func getGanacheTableElementScrollViewClass() GanacheTableElementScrollViewClass {
	_GanacheTableElementScrollViewClassOnce.Do(func() {
		_GanacheTableElementScrollViewClass = GanacheTableElementScrollViewClass{class: objc.GetClass("_TtCC7Ganache19GanacheTableElementP33_EBDC2A639A0045C6C2F55459FAFDAA8310ScrollView")}
	})
	return _GanacheTableElementScrollViewClass
}

// GetGanacheTableElementScrollViewClass returns the class object for _TtCC7Ganache19GanacheTableElementP33_EBDC2A639A0045C6C2F55459FAFDAA8310ScrollView.
func GetGanacheTableElementScrollViewClass() GanacheTableElementScrollViewClass {
	return getGanacheTableElementScrollViewClass()
}

type GanacheTableElementScrollViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableElementScrollViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableElementScrollViewClass) Alloc() GanacheTableElementScrollView {
	rv := objc.SendIfResponds[GanacheTableElementScrollView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTableElementScrollView struct {
	appkit.NSScrollView
}

// GanacheTableElementScrollViewFromID constructs a [GanacheTableElementScrollView] from an objc.ID.
func GanacheTableElementScrollViewFromID(id objc.ID) GanacheTableElementScrollView {
	return GanacheTableElementScrollView{NSScrollView: appkit.NSScrollViewFromID(id)}
}

// Ensure GanacheTableElementScrollView implements IGanacheTableElementScrollView.
var _ IGanacheTableElementScrollView = GanacheTableElementScrollView{}

// An interface definition for the [GanacheTableElementScrollView] class.
type IGanacheTableElementScrollView interface {
	appkit.INSScrollView
}

// Init initializes the instance.
func (g GanacheTableElementScrollView) Init() GanacheTableElementScrollView {
	rv := objc.SendIfResponds[GanacheTableElementScrollView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableElementScrollView) Autorelease() GanacheTableElementScrollView {
	rv := objc.SendIfResponds[GanacheTableElementScrollView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTableElementScrollView creates a new GanacheTableElementScrollView instance.
func NewGanacheTableElementScrollView() GanacheTableElementScrollView {
	class := getGanacheTableElementScrollViewClass()
	rv := objc.SendIfResponds[GanacheTableElementScrollView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheTableElementScrollViewWithCoder(coder objectivec.IObject) GanacheTableElementScrollView {
	instance := getGanacheTableElementScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheTableElementScrollViewFromID(rv)
}

func NewGanacheTableElementScrollViewWithFrame(frame corefoundation.CGRect) GanacheTableElementScrollView {
	instance := getGanacheTableElementScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheTableElementScrollViewFromID(rv)
}
