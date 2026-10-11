// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerExportViewController] class.
var (
	_GanacheImageViewerExportViewControllerClass     GanacheImageViewerExportViewControllerClass
	_GanacheImageViewerExportViewControllerClassOnce sync.Once
)

func getGanacheImageViewerExportViewControllerClass() GanacheImageViewerExportViewControllerClass {
	_GanacheImageViewerExportViewControllerClassOnce.Do(func() {
		_GanacheImageViewerExportViewControllerClass = GanacheImageViewerExportViewControllerClass{class: objc.GetClass("_TtC18GanacheImageViewer38GanacheImageViewerExportViewController")}
	})
	return _GanacheImageViewerExportViewControllerClass
}

// GetGanacheImageViewerExportViewControllerClass returns the class object for _TtC18GanacheImageViewer38GanacheImageViewerExportViewController.
func GetGanacheImageViewerExportViewControllerClass() GanacheImageViewerExportViewControllerClass {
	return getGanacheImageViewerExportViewControllerClass()
}

type GanacheImageViewerExportViewControllerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerExportViewControllerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerExportViewControllerClass) Alloc() GanacheImageViewerExportViewController {
	rv := objc.SendIfResponds[GanacheImageViewerExportViewController](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerExportViewController.ExportView]
//   - [GanacheImageViewerExportViewController.SetExportView]
type GanacheImageViewerExportViewController struct {
	appkit.NSViewController
}

// GanacheImageViewerExportViewControllerFromID constructs a [GanacheImageViewerExportViewController] from an objc.ID.
func GanacheImageViewerExportViewControllerFromID(id objc.ID) GanacheImageViewerExportViewController {
	return GanacheImageViewerExportViewController{NSViewController: appkit.NSViewControllerFromID(id)}
}

// Ensure GanacheImageViewerExportViewController implements IGanacheImageViewerExportViewController.
var _ IGanacheImageViewerExportViewController = GanacheImageViewerExportViewController{}

// An interface definition for the [GanacheImageViewerExportViewController] class.
//
// # Methods
//
//   - [IGanacheImageViewerExportViewController.ExportView]
//   - [IGanacheImageViewerExportViewController.SetExportView]
type IGanacheImageViewerExportViewController interface {
	appkit.INSViewController

	// Topic: Methods

	ExportView() IGanacheImageViewerExportView
	SetExportView(value IGanacheImageViewerExportView)
}

// Init initializes the instance.
func (g GanacheImageViewerExportViewController) Init() GanacheImageViewerExportViewController {
	rv := objc.SendIfResponds[GanacheImageViewerExportViewController](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerExportViewController) Autorelease() GanacheImageViewerExportViewController {
	rv := objc.SendIfResponds[GanacheImageViewerExportViewController](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerExportViewController creates a new GanacheImageViewerExportViewController instance.
func NewGanacheImageViewerExportViewController() GanacheImageViewerExportViewController {
	class := getGanacheImageViewerExportViewControllerClass()
	rv := objc.SendIfResponds[GanacheImageViewerExportViewController](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer38GanacheImageViewerExportViewControllerWithCoder(coder objectivec.IObject) GanacheImageViewerExportViewController {
	instance := getGanacheImageViewerExportViewControllerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerExportViewControllerFromID(rv)
}

func (g GanacheImageViewerExportViewController) ExportView() IGanacheImageViewerExportView {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("exportView"))
	return GanacheImageViewerExportViewFromID(objc.ID(rv))
}
func (g GanacheImageViewerExportViewController) SetExportView(value IGanacheImageViewerExportView) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setExportView:"), value)
}
