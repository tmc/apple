// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"github.com/tmc/apple/objectivec"
)

// C struct types

// MTLSerializerFeatures
type MTLSerializerFeatures struct {
	SupportsGenerateResourceRefs           bool
	SupportsReflectionSerializationVersion bool
	SupportsSharedTextures                 bool
	SupportsScripts                        bool
	SupportsOpenGL                         bool
	SupportsIOSurfaceTextureWithRotation   bool
	SupportsCorrectBaseVertex              bool
	SupportsCorrectSwizzleChannels         bool
	SupportsAsyncWithReply                 bool
}

// MTLTensorSlice
type MTLTensorSlice struct {
	Field1 objectivec.Object
	Field2 objectivec.Object
}

// IOSurface
type IOSurface struct {
}
