// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageUtil] class.
var (
	_GanacheImageUtilClass     GanacheImageUtilClass
	_GanacheImageUtilClassOnce sync.Once
)

func getGanacheImageUtilClass() GanacheImageUtilClass {
	_GanacheImageUtilClassOnce.Do(func() {
		_GanacheImageUtilClass = GanacheImageUtilClass{class: objc.GetClass("_TtC21GanacheImageProcessor16GanacheImageUtil")}
	})
	return _GanacheImageUtilClass
}

// GetGanacheImageUtilClass returns the class object for _TtC21GanacheImageProcessor16GanacheImageUtil.
func GetGanacheImageUtilClass() GanacheImageUtilClass {
	return getGanacheImageUtilClass()
}

type GanacheImageUtilClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageUtilClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageUtilClass) Alloc() GanacheImageUtil {
	rv := objc.SendIfResponds[GanacheImageUtil](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageUtil struct {
	objectivec.Object
}

// GanacheImageUtilFromID constructs a [GanacheImageUtil] from an objc.ID.
func GanacheImageUtilFromID(id objc.ID) GanacheImageUtil {
	return GanacheImageUtil{objectivec.Object{ID: id}}
}

// NOTE: GanacheImageUtil struct embeds objectivec.Object (parent type unavailable) but
// IGanacheImageUtil embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheImageUtil] class.
type IGanacheImageUtil interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheImageUtil) Init() GanacheImageUtil {
	rv := objc.SendIfResponds[GanacheImageUtil](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageUtil) Autorelease() GanacheImageUtil {
	rv := objc.SendIfResponds[GanacheImageUtil](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageUtil creates a new GanacheImageUtil instance.
func NewGanacheImageUtil() GanacheImageUtil {
	class := getGanacheImageUtilClass()
	rv := objc.SendIfResponds[GanacheImageUtil](objc.ID(class.class), objc.Sel("new"))
	return rv
}
