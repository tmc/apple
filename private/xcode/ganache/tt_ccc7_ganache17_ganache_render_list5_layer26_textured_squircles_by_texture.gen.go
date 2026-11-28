// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [TexturedSquirclesByTexture] class.
var (
	_TexturedSquirclesByTextureClass     TexturedSquirclesByTextureClass
	_TexturedSquirclesByTextureClassOnce sync.Once
)

func getTexturedSquirclesByTextureClass() TexturedSquirclesByTextureClass {
	_TexturedSquirclesByTextureClassOnce.Do(func() {
		_TexturedSquirclesByTextureClass = TexturedSquirclesByTextureClass{class: objc.GetClass("_TtCCC7Ganache17GanacheRenderList5Layer26TexturedSquirclesByTexture")}
	})
	return _TexturedSquirclesByTextureClass
}

// GetTexturedSquirclesByTextureClass returns the class object for _TtCCC7Ganache17GanacheRenderList5Layer26TexturedSquirclesByTexture.
func GetTexturedSquirclesByTextureClass() TexturedSquirclesByTextureClass {
	return getTexturedSquirclesByTextureClass()
}

type TexturedSquirclesByTextureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (tc TexturedSquirclesByTextureClass) Class() objc.Class {
	return tc.class
}

// Alloc allocates memory for a new instance of the class.
func (tc TexturedSquirclesByTextureClass) Alloc() TexturedSquirclesByTexture {
	rv := objc.SendIfResponds[TexturedSquirclesByTexture](objc.ID(tc.class), objc.Sel("alloc"))
	return rv
}

type TexturedSquirclesByTexture struct {
	objectivec.Object
}

// TexturedSquirclesByTextureFromID constructs a [TexturedSquirclesByTexture] from an objc.ID.
func TexturedSquirclesByTextureFromID(id objc.ID) TexturedSquirclesByTexture {
	return TexturedSquirclesByTexture{objectivec.Object{ID: id}}
}

// Ensure TexturedSquirclesByTexture implements ITexturedSquirclesByTexture.
var _ ITexturedSquirclesByTexture = TexturedSquirclesByTexture{}

// An interface definition for the [TexturedSquirclesByTexture] class.
type ITexturedSquirclesByTexture interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (t TexturedSquirclesByTexture) Autorelease() TexturedSquirclesByTexture {
	rv := objc.SendIfResponds[TexturedSquirclesByTexture](t.ID, objc.Sel("autorelease"))
	return rv
}
