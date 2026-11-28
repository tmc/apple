// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerInfoViewController] class.
var (
	_GanacheImageViewerGanacheImageViewerInfoViewControllerClass     GanacheImageViewerGanacheImageViewerInfoViewControllerClass
	_GanacheImageViewerGanacheImageViewerInfoViewControllerClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerInfoViewControllerClass() GanacheImageViewerGanacheImageViewerInfoViewControllerClass {
	_GanacheImageViewerGanacheImageViewerInfoViewControllerClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerInfoViewControllerClass = GanacheImageViewerGanacheImageViewerInfoViewControllerClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerInfoViewController")}
	})
	return _GanacheImageViewerGanacheImageViewerInfoViewControllerClass
}

// GetGanacheImageViewerGanacheImageViewerInfoViewControllerClass returns the class object for GanacheImageViewer.GanacheImageViewerInfoViewController.
func GetGanacheImageViewerGanacheImageViewerInfoViewControllerClass() GanacheImageViewerGanacheImageViewerInfoViewControllerClass {
	return getGanacheImageViewerGanacheImageViewerInfoViewControllerClass()
}

type GanacheImageViewerGanacheImageViewerInfoViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerInfoViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerInfoViewControllerClass) Alloc() GanacheImageViewerGanacheImageViewerInfoViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerInfoViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerInfoViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerGanacheImageViewerInfoViewControllerFromID constructs a [GanacheImageViewerGanacheImageViewerInfoViewController] from an objc.ID.
func GanacheImageViewerGanacheImageViewerInfoViewControllerFromID(id objc.ID) GanacheImageViewerGanacheImageViewerInfoViewController {
	return GanacheImageViewerGanacheImageViewerInfoViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerInfoViewController implements IGanacheImageViewerGanacheImageViewerInfoViewController.
var _ IGanacheImageViewerGanacheImageViewerInfoViewController = GanacheImageViewerGanacheImageViewerInfoViewController{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerInfoViewController] class.
type IGanacheImageViewerGanacheImageViewerInfoViewController interface {
	appkit.INSViewController
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerInfoViewController) Init() GanacheImageViewerGanacheImageViewerInfoViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerInfoViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerInfoViewController) Autorelease() GanacheImageViewerGanacheImageViewerInfoViewController {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerInfoViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerInfoViewController creates a new GanacheImageViewerGanacheImageViewerInfoViewController instance.
func NewGanacheImageViewerGanacheImageViewerInfoViewController() GanacheImageViewerGanacheImageViewerInfoViewController {
	class := getGanacheImageViewerGanacheImageViewerInfoViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerInfoViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerInfoViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerInfoViewController {
	instance := getGanacheImageViewerGanacheImageViewerInfoViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerInfoViewControllerFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerInfoViewControllerWithNibNameBundle(name objectivec.IObject, bundle objectivec.IObject) GanacheImageViewerGanacheImageViewerInfoViewController {
	instance := getGanacheImageViewerGanacheImageViewerInfoViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithNibName:bundle:"), name, bundle)
	return GanacheImageViewerGanacheImageViewerInfoViewControllerFromID(rv)
}
