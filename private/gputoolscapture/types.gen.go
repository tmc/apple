// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

// C struct types

// AprArrayHeader
type AprArrayHeader struct {
	Pool    uintptr
	EltSize int32
	Nelts   int32
	Nalloc  int32
	Elts    *byte
}

// Apr_array_header_t is a type alias for AprArrayHeader for use in objc.Send[T] calls.
type Apr_array_header_t = AprArrayHeader
