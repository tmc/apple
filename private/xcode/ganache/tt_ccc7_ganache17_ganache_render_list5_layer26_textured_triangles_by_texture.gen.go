// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TexturedTrianglesByTexture] class.
var (
	_TexturedTrianglesByTextureClass     TexturedTrianglesByTextureClass
	_TexturedTrianglesByTextureClassOnce sync.Once
)

func getTexturedTrianglesByTextureClass() TexturedTrianglesByTextureClass {
	_TexturedTrianglesByTextureClassOnce.Do(func() {
		_TexturedTrianglesByTextureClass = TexturedTrianglesByTextureClass{class: objc.GetClass("_TtCCC7Ganache17GanacheRenderList5Layer26TexturedTrianglesByTexture")}
	})
	return _TexturedTrianglesByTextureClass
}

// GetTexturedTrianglesByTextureClass returns the class object for _TtCCC7Ganache17GanacheRenderList5Layer26TexturedTrianglesByTexture.
func GetTexturedTrianglesByTextureClass() TexturedTrianglesByTextureClass {
	return getTexturedTrianglesByTextureClass()
}

type TexturedTrianglesByTextureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TexturedTrianglesByTextureClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TexturedTrianglesByTextureClass) Alloc() TexturedTrianglesByTexture {
	rv := objc.SendIfResponds[TexturedTrianglesByTexture](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TexturedTrianglesByTexture struct {
	objectivec.Object
}

// TexturedTrianglesByTextureFromID constructs a [TexturedTrianglesByTexture] from an objc.ID.
func TexturedTrianglesByTextureFromID(id objc.ID) TexturedTrianglesByTexture {
	return TexturedTrianglesByTexture{objectivec.Object{ID: id}}
}

// Ensure TexturedTrianglesByTexture implements ITexturedTrianglesByTexture.
var _ ITexturedTrianglesByTexture = TexturedTrianglesByTexture{}

// An interface definition for the [TexturedTrianglesByTexture] class.
type ITexturedTrianglesByTexture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TexturedTrianglesByTexture) Autorelease() TexturedTrianglesByTexture {
	rv := objc.SendIfResponds[TexturedTrianglesByTexture](t.ID, objc.Sel("autorelease"))
	return rv
}
