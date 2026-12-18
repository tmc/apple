//go:build darwin

package glkit_test

import (
	"testing"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/glkit"
)

type customOpenGLContext struct {
	appkit.NSOpenGLContext
}

var (
	_ glkit.NSOpenGLContextInput = nil
	_ glkit.NSOpenGLContextInput = (*appkit.NSOpenGLContext)(nil)
	_ glkit.NSOpenGLContextInput = appkit.NSOpenGLContext{}
	_ glkit.NSOpenGLContextInput = customOpenGLContext{}
	_ glkit.NSOpenGLContextInput = (*customOpenGLContext)(nil)
)

func TestNSOpenGLContextInputCallersCompile(t *testing.T) {
	// Compile-only verification of nil, typed-nil, concrete, and subclass callers.
	_ = func(ctx appkit.NSOpenGLContext, ptr *appkit.NSOpenGLContext, sub customOpenGLContext) {
		var typedNil *appkit.NSOpenGLContext
		_ = glkit.NewGLKTextureLoaderWithShareContext(nil)
		_ = glkit.NewGLKTextureLoaderWithShareContext(typedNil)
		_ = glkit.NewGLKTextureLoaderWithShareContext(ctx)
		_ = glkit.NewGLKTextureLoaderWithShareContext(ptr)
		_ = glkit.NewGLKTextureLoaderWithShareContext(sub)
	}
}
