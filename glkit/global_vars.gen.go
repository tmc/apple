// Code generated from Apple documentation. DO NOT EDIT.

package glkit

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
)

var (
	// GLKMatrix3Identity is a `3x3` identity matrix.
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKMatrix3Identity
	GLKMatrix3Identity GLKMatrix3
)

var (
	// GLKMatrix4Identity is a `4x4` identity matrix.
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKMatrix4Identity
	GLKMatrix4Identity GLKMatrix4
)

var (
	// GLKQuaternionIdentity is an identity quaternion.
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKQuaternionIdentity
	GLKQuaternionIdentity GLKQuaternion
)

var (
	// GLKTextureLoaderApplyPremultiplication is whether image data should be premultiplied before being loaded into the sharegroup.
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderApplyPremultiplication
	GLKTextureLoaderApplyPremultiplication string
	// GLKTextureLoaderErrorDomain is the error domain used by GLKit when returning texture loading errors.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGLES API deprecated. (Define GLES_SILENCE_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderErrorDomain
	GLKTextureLoaderErrorDomain string
	// GLKTextureLoaderErrorKey is a key used to retrieve an error string from an error object userinfo dictionary.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGLES API deprecated. (Define GLES_SILENCE_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderErrorKey
	GLKTextureLoaderErrorKey string
	// GLKTextureLoaderGLErrorKey is a key used to retrieve additional information from an error object’s userinfo dictionary.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGLES API deprecated. (Define GLES_SILENCE_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderGLErrorKey
	GLKTextureLoaderGLErrorKey string
	// GLKTextureLoaderGenerateMipmaps is whether or not to create mipmaps for a texture.
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderGenerateMipmaps
	GLKTextureLoaderGenerateMipmaps string
	// GLKTextureLoaderGrayscaleAsAlpha is whether or not to treat greyscale image data as alpha information.
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderGrayscaleAsAlpha
	GLKTextureLoaderGrayscaleAsAlpha string
	// GLKTextureLoaderOriginBottomLeft is whether or not to vertically flip image data to match OpenGL’s coordinate system.
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderOriginBottomLeft
	GLKTextureLoaderOriginBottomLeft string
	// GLKTextureLoaderSRGB is whether or not to treat texture image data as sRGB data.
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGLES API deprecated. (Define GLES_SILENCE_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/GLKit/GLKTextureLoaderSRGB
	GLKTextureLoaderSRGB string
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGLES API deprecated. (Define GLES_SILENCE_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/GLKit/kGLKModelErrorDomain
	KGLKModelErrorDomain string
	//
	// Deprecated: Deprecated since macOS 10.14. OpenGLES API deprecated. (Define GLES_SILENCE_DEPRECATION to silence these warnings)
	//
	// See: https://developer.apple.com/documentation/GLKit/kGLKModelErrorKey
	KGLKModelErrorKey string
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKMatrix3Identity"); err == nil && ptr != 0 {
		GLKMatrix3Identity = objc.ValueAt[GLKMatrix3](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKMatrix4Identity"); err == nil && ptr != 0 {
		GLKMatrix4Identity = objc.ValueAt[GLKMatrix4](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKQuaternionIdentity"); err == nil && ptr != 0 {
		GLKQuaternionIdentity = objc.ValueAt[GLKQuaternion](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderApplyPremultiplication"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderApplyPremultiplication = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderErrorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderErrorKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderGLErrorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderGLErrorKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderGenerateMipmaps"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderGenerateMipmaps = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderGrayscaleAsAlpha"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderGrayscaleAsAlpha = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderOriginBottomLeft"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderOriginBottomLeft = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "GLKTextureLoaderSRGB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				GLKTextureLoaderSRGB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kGLKModelErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KGLKModelErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kGLKModelErrorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KGLKModelErrorKey = objc.GoString(cstr)
			}
		}
	}

}
