// Code generated from Apple documentation for Metal. DO NOT EDIT.

package metal

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLArgument] class.
var (
	_MTLArgumentClass     MTLArgumentClass
	_MTLArgumentClassOnce sync.Once
)

func getMTLArgumentClass() MTLArgumentClass {
	_MTLArgumentClassOnce.Do(func() {
		_MTLArgumentClass = MTLArgumentClass{class: objc.GetClass("MTLArgument")}
	})
	return _MTLArgumentClass
}

// GetMTLArgumentClass returns the class object for MTLArgument.
func GetMTLArgumentClass() MTLArgumentClass {
	return getMTLArgumentClass()
}

type MTLArgumentClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLArgumentClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLArgumentClass) Alloc() MTLArgument {
	rv := objc.Send[MTLArgument](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// Information about an argument of a graphics or compute function.
//
// # Overview
//
// An [MTLArgument] instance describes a single argument to a Metal function.
// Your app uses the [MTLArgument] properties to read details about a function
// argument as it was defined in the Metal Shading Language. You can determine
// the argument’s data type, access restrictions, and its associated
// resource type. For buffer, texture, and threadgroup memory arguments,
// additional properties can be read to determine more details about the
// argument.
//
// Your app does not create an [MTLArgument] instance directly. Creating an
// [MTLRenderPipelineState] or [MTLComputePipelineState] instance can generate
// a reflection instance ([MTLRenderPipelineReflection] or
// [MTLComputePipelineReflection]) that contains [MTLArgument] instances.
//
// # Describing the argument
//
//   - [MTLArgument.Name]: The name of the argument.
//   - [MTLArgument.IsActive]: A Boolean that indicates whether the compiled function uses the argument.
//   - [MTLArgument.Index]: The index in the argument table that corresponds to the function argument.
//   - [MTLArgument.Type]: The argument’s resource type.
//   - [MTLArgument.Access]: The argument’s read and/or write access.
//
// # Describing a buffer argument
//
//   - [MTLArgument.BufferAlignment]: The required byte alignment in memory for the buffer data.
//   - [MTLArgument.BufferDataSize]: The size, in bytes, of the buffer data.
//   - [MTLArgument.BufferDataType]: The data type of the buffer data.
//   - [MTLArgument.BufferStructType]: A description of the structure data of a buffer argument.
//   - [MTLArgument.BufferPointerType]: A description of the pointer to a buffer argument.
//
// # Describing a texture argument
//
//   - [MTLArgument.TextureDataType]: The data type of a texture argument.
//   - [MTLArgument.TextureType]: The texture type of a texture argument.
//   - [MTLArgument.IsDepthTexture]: A Boolean value that indicates whether the texture is a depth texture.
//
// # Describing an array argument
//
//   - [MTLArgument.ArrayLength]: The number of elements, if the argument is an array.
//
// # Describing a threadgroup memory argument
//
//   - [MTLArgument.ThreadgroupMemoryAlignment]: The required byte alignment in memory for the threadgroup data.
//   - [MTLArgument.ThreadgroupMemoryDataSize]: The size, in bytes, of the threadgroup data.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument
type MTLArgument struct {
	objectivec.Object
}

// MTLArgumentFromID constructs a [MTLArgument] from an objc.ID.
//
// Information about an argument of a graphics or compute function.
func MTLArgumentFromID(id objc.ID) MTLArgument {
	return MTLArgument{objectivec.Object{ID: id}}
}

// NOTE: MTLArgument adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MTLArgument] class.
//
// # Describing the argument
//
//   - [IMTLArgument.Name]: The name of the argument.
//   - [IMTLArgument.IsActive]: A Boolean that indicates whether the compiled function uses the argument.
//   - [IMTLArgument.Index]: The index in the argument table that corresponds to the function argument.
//   - [IMTLArgument.Type]: The argument’s resource type.
//   - [IMTLArgument.Access]: The argument’s read and/or write access.
//
// # Describing a buffer argument
//
//   - [IMTLArgument.BufferAlignment]: The required byte alignment in memory for the buffer data.
//   - [IMTLArgument.BufferDataSize]: The size, in bytes, of the buffer data.
//   - [IMTLArgument.BufferDataType]: The data type of the buffer data.
//   - [IMTLArgument.BufferStructType]: A description of the structure data of a buffer argument.
//   - [IMTLArgument.BufferPointerType]: A description of the pointer to a buffer argument.
//
// # Describing a texture argument
//
//   - [IMTLArgument.TextureDataType]: The data type of a texture argument.
//   - [IMTLArgument.TextureType]: The texture type of a texture argument.
//   - [IMTLArgument.IsDepthTexture]: A Boolean value that indicates whether the texture is a depth texture.
//
// # Describing an array argument
//
//   - [IMTLArgument.ArrayLength]: The number of elements, if the argument is an array.
//
// # Describing a threadgroup memory argument
//
//   - [IMTLArgument.ThreadgroupMemoryAlignment]: The required byte alignment in memory for the threadgroup data.
//   - [IMTLArgument.ThreadgroupMemoryDataSize]: The size, in bytes, of the threadgroup data.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument
type IMTLArgument interface {
	objectivec.IObject

	// Topic: Describing the argument

	// The name of the argument.
	Name() string
	// A Boolean that indicates whether the compiled function uses the argument.
	IsActive() bool
	// The index in the argument table that corresponds to the function argument.
	Index() uint
	// The argument’s resource type.
	Type() MTLArgumentType
	// The argument’s read and/or write access.
	Access() MTLBindingAccess

	// Topic: Describing a buffer argument

	// The required byte alignment in memory for the buffer data.
	BufferAlignment() uint
	// The size, in bytes, of the buffer data.
	BufferDataSize() uint
	// The data type of the buffer data.
	BufferDataType() MTLDataType
	// A description of the structure data of a buffer argument.
	BufferStructType() IMTLStructType
	// A description of the pointer to a buffer argument.
	BufferPointerType() IMTLPointerType

	// Topic: Describing a texture argument

	// The data type of a texture argument.
	TextureDataType() MTLDataType
	// The texture type of a texture argument.
	TextureType() MTLTextureType
	// A Boolean value that indicates whether the texture is a depth texture.
	IsDepthTexture() bool

	// Topic: Describing an array argument

	// The number of elements, if the argument is an array.
	ArrayLength() uint

	// Topic: Describing a threadgroup memory argument

	// The required byte alignment in memory for the threadgroup data.
	ThreadgroupMemoryAlignment() uint
	// The size, in bytes, of the threadgroup data.
	ThreadgroupMemoryDataSize() uint
}

// Init initializes the instance.
func (a MTLArgument) Init() MTLArgument {
	rv := objc.Send[MTLArgument](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a MTLArgument) Autorelease() MTLArgument {
	rv := objc.Send[MTLArgument](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLArgument creates a new MTLArgument instance.
func NewMTLArgument() MTLArgument {
	class := getMTLArgumentClass()
	rv := objc.Send[MTLArgument](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMTLArgument] instead.
//
//go:fix inline
func NewArgument() MTLArgument {
	return NewMTLArgument()
}

// The name of the argument.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/name
func (a MTLArgument) Name() string {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// A Boolean that indicates whether the compiled function uses the argument.
//
// # Discussion
//
// When you create the [MTLFunction] object, Metal statically determines
// whether the function uses the argument. If true, you need to provide a
// value for this argument when you encode a command that calls this function.
// If false, the function doesn’t use the argument, and you can ignore it.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/isActive
func (a MTLArgument) IsActive() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isActive"))
	return rv
}

// The index in the argument table that corresponds to the function argument.
//
// # Discussion
//
// A command encoder ([MTLComputeCommandEncoder] or [MTLRenderCommandEncoder])
// specifies the index in the corresponding argument table. For example, an
// app can call the [SetTextureAtIndex] method of [MTLComputeCommandEncoder]
// to specify an index in the texture argument table for an [MTLTexture]
// instance that is used as an argument of a compute function.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/index
func (a MTLArgument) Index() uint {
	rv := objc.Send[uint](a.ID, objc.Sel("index"))
	return rv
}

// The argument’s resource type.
//
// # Discussion
//
// This property indicates which type of resource is used (buffer, texture,
// sampler, or threadgroup memory) in the shading language code. For
// information on possible values, see [MTLArgumentType].
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/type
//
// [MTLArgumentType]: https://developer.apple.com/documentation/Metal/MTLArgumentType
func (a MTLArgument) Type() MTLArgumentType {
	rv := objc.Send[MTLArgumentType](a.ID, objc.Sel("type"))
	return MTLArgumentType(rv)
}

// The argument’s read and/or write access.
//
// # Discussion
//
// This property indicates the type of access qualifiers (read-only,
// write-only, or read-write) used in the Metal shading language code. For
// information on possible values, see [MTLArgumentAccess].
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/access
func (a MTLArgument) Access() MTLBindingAccess {
	rv := objc.Send[MTLBindingAccess](a.ID, objc.Sel("access"))
	return MTLBindingAccess(rv)
}

// The required byte alignment in memory for the buffer data.
//
// # Discussion
//
// If the argument is not a buffer, querying this property is a fatal error.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/bufferAlignment
func (a MTLArgument) BufferAlignment() uint {
	rv := objc.Send[uint](a.ID, objc.Sel("bufferAlignment"))
	return rv
}

// The size, in bytes, of the buffer data.
//
// # Discussion
//
// If the argument is not a buffer, querying this property is a fatal error.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/bufferDataSize
func (a MTLArgument) BufferDataSize() uint {
	rv := objc.Send[uint](a.ID, objc.Sel("bufferDataSize"))
	return rv
}

// The data type of the buffer data.
//
// # Discussion
//
// If the argument is not a buffer, querying this property is a fatal error.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/bufferDataType
func (a MTLArgument) BufferDataType() MTLDataType {
	rv := objc.Send[MTLDataType](a.ID, objc.Sel("bufferDataType"))
	return MTLDataType(rv)
}

// A description of the structure data of a buffer argument.
//
// # Discussion
//
// If the buffer data type is [MTLDataTypeStruct], this property describes the
// type of the struct; otherwise, this property is `nil`.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/bufferStructType
func (a MTLArgument) BufferStructType() IMTLStructType {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("bufferStructType"))
	return MTLStructTypeFromID(objc.ID(rv))
}

// A description of the pointer to a buffer argument.
//
// # Discussion
//
// This property describes the type of the pointer to the buffer.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/bufferPointerType
func (a MTLArgument) BufferPointerType() IMTLPointerType {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("bufferPointerType"))
	return MTLPointerTypeFromID(objc.ID(rv))
}

// The data type of a texture argument.
//
// # Discussion
//
// For information on possible values, see [MTLDataType]. If the argument is
// not a texture, querying this property is a fatal error.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/textureDataType
//
// [MTLDataType]: https://developer.apple.com/documentation/Metal/MTLDataType
func (a MTLArgument) TextureDataType() MTLDataType {
	rv := objc.Send[MTLDataType](a.ID, objc.Sel("textureDataType"))
	return MTLDataType(rv)
}

// The texture type of a texture argument.
//
// # Discussion
//
// For information on possible values, see [MTLTextureType]. If the argument
// is not a texture, querying this property is a fatal error.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/textureType
//
// [MTLTextureType]: https://developer.apple.com/documentation/Metal/MTLTextureType
func (a MTLArgument) TextureType() MTLTextureType {
	rv := objc.Send[MTLTextureType](a.ID, objc.Sel("textureType"))
	return MTLTextureType(rv)
}

// A Boolean value that indicates whether the texture is a depth texture.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/isDepthTexture
func (a MTLArgument) IsDepthTexture() bool {
	rv := objc.Send[bool](a.ID, objc.Sel("isDepthTexture"))
	return rv
}

// The number of elements, if the argument is an array.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/arrayLength
func (a MTLArgument) ArrayLength() uint {
	rv := objc.Send[uint](a.ID, objc.Sel("arrayLength"))
	return rv
}

// The required byte alignment in memory for the threadgroup data.
//
// # Discussion
//
// If the argument is not a threadgroup, querying this property is a fatal
// error. The Metal device determines this value.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/threadgroupMemoryAlignment
func (a MTLArgument) ThreadgroupMemoryAlignment() uint {
	rv := objc.Send[uint](a.ID, objc.Sel("threadgroupMemoryAlignment"))
	return rv
}

// The size, in bytes, of the threadgroup data.
//
// # Discussion
//
// If the argument is not a threadgroup, querying this property is a fatal
// error. The Metal device determines this value.
//
// See: https://developer.apple.com/documentation/Metal/MTLArgument/threadgroupMemoryDataSize
func (a MTLArgument) ThreadgroupMemoryDataSize() uint {
	rv := objc.Send[uint](a.ID, objc.Sel("threadgroupMemoryDataSize"))
	return rv
}
