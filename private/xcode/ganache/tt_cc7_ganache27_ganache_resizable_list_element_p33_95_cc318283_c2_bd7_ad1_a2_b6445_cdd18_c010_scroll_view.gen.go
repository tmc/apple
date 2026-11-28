// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheResizableListElementScrollView] class.
var (
	_GanacheResizableListElementScrollViewClass     GanacheResizableListElementScrollViewClass
	_GanacheResizableListElementScrollViewClassOnce sync.Once
)

func getGanacheResizableListElementScrollViewClass() GanacheResizableListElementScrollViewClass {
	_GanacheResizableListElementScrollViewClassOnce.Do(func() {
		_GanacheResizableListElementScrollViewClass = GanacheResizableListElementScrollViewClass{class: objc.GetClass("_TtCC7Ganache27GanacheResizableListElementP33_95CC318283C2BD7AD1A2B6445CDD18C010ScrollView")}
	})
	return _GanacheResizableListElementScrollViewClass
}

// GetGanacheResizableListElementScrollViewClass returns the class object for _TtCC7Ganache27GanacheResizableListElementP33_95CC318283C2BD7AD1A2B6445CDD18C010ScrollView.
func GetGanacheResizableListElementScrollViewClass() GanacheResizableListElementScrollViewClass {
	return getGanacheResizableListElementScrollViewClass()
}

type GanacheResizableListElementScrollViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheResizableListElementScrollViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheResizableListElementScrollViewClass) Alloc() GanacheResizableListElementScrollView {
	rv := objc.SendIfResponds[GanacheResizableListElementScrollView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheResizableListElementScrollView struct {
	appkit.NSScrollView
}

// GanacheResizableListElementScrollViewFromID constructs a [GanacheResizableListElementScrollView] from an objc.ID.
func GanacheResizableListElementScrollViewFromID(id objc.ID) GanacheResizableListElementScrollView {
	return GanacheResizableListElementScrollView{NSScrollView: appkit.NSScrollViewFromID(id)}
}

// Ensure GanacheResizableListElementScrollView implements IGanacheResizableListElementScrollView.
var _ IGanacheResizableListElementScrollView = GanacheResizableListElementScrollView{}

// An interface definition for the [GanacheResizableListElementScrollView] class.
type IGanacheResizableListElementScrollView interface {
	appkit.INSScrollView
}

// Init initializes the instance.
func (g GanacheResizableListElementScrollView) Init() GanacheResizableListElementScrollView {
	rv := objc.SendIfResponds[GanacheResizableListElementScrollView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheResizableListElementScrollView) Autorelease() GanacheResizableListElementScrollView {
	rv := objc.SendIfResponds[GanacheResizableListElementScrollView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheResizableListElementScrollView creates a new GanacheResizableListElementScrollView instance.
func NewGanacheResizableListElementScrollView() GanacheResizableListElementScrollView {
	class := getGanacheResizableListElementScrollViewClass()
	rv := objc.SendIfResponds[GanacheResizableListElementScrollView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheResizableListElementScrollViewWithCoder(coder objectivec.IObject) GanacheResizableListElementScrollView {
	instance := getGanacheResizableListElementScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheResizableListElementScrollViewFromID(rv)
}

func NewGanacheResizableListElementScrollViewWithFrame(frame corefoundation.CGRect) GanacheResizableListElementScrollView {
	instance := getGanacheResizableListElementScrollViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheResizableListElementScrollViewFromID(rv)
}
