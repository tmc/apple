// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerInfoViewController] class.
var (
	_GanacheImageViewerInfoViewControllerClass     GanacheImageViewerInfoViewControllerClass
	_GanacheImageViewerInfoViewControllerClassOnce sync.Once
)

func getGanacheImageViewerInfoViewControllerClass() GanacheImageViewerInfoViewControllerClass {
	_GanacheImageViewerInfoViewControllerClassOnce.Do(func() {
		_GanacheImageViewerInfoViewControllerClass = GanacheImageViewerInfoViewControllerClass{class: objc.GetClass("_TtC18GanacheImageViewer36GanacheImageViewerInfoViewController")}
	})
	return _GanacheImageViewerInfoViewControllerClass
}

// GetGanacheImageViewerInfoViewControllerClass returns the class object for _TtC18GanacheImageViewer36GanacheImageViewerInfoViewController.
func GetGanacheImageViewerInfoViewControllerClass() GanacheImageViewerInfoViewControllerClass {
	return getGanacheImageViewerInfoViewControllerClass()
}

type GanacheImageViewerInfoViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerInfoViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerInfoViewControllerClass) Alloc() GanacheImageViewerInfoViewController {
	rv := objc.SendIfResponds[GanacheImageViewerInfoViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerInfoViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerInfoViewControllerFromID constructs a [GanacheImageViewerInfoViewController] from an objc.ID.
func GanacheImageViewerInfoViewControllerFromID(id objc.ID) GanacheImageViewerInfoViewController {
	return GanacheImageViewerInfoViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerInfoViewController implements IGanacheImageViewerInfoViewController.
var _ IGanacheImageViewerInfoViewController = GanacheImageViewerInfoViewController{}

// An interface definition for the [GanacheImageViewerInfoViewController] class.
type IGanacheImageViewerInfoViewController interface {
	appkit.INSViewController
}

// Init initializes the instance.
func (g GanacheImageViewerInfoViewController) Init() GanacheImageViewerInfoViewController {
	rv := objc.SendIfResponds[GanacheImageViewerInfoViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerInfoViewController) Autorelease() GanacheImageViewerInfoViewController {
	rv := objc.SendIfResponds[GanacheImageViewerInfoViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerInfoViewController creates a new GanacheImageViewerInfoViewController instance.
func NewGanacheImageViewerInfoViewController() GanacheImageViewerInfoViewController {
	class := getGanacheImageViewerInfoViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerInfoViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer36GanacheImageViewerInfoViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerInfoViewController {
	instance := getGanacheImageViewerInfoViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerInfoViewControllerFromID(rv)
}

func (g GanacheImageViewerInfoViewController) RepresentedObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("representedObject"))
	return objectivec.Object{ID: rv}
}
func (g GanacheImageViewerInfoViewController) SetRepresentedObject(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRepresentedObject:"), value)
}
