package coremlcompiler

import "unsafe"

// PredictInput is a named tensor input for CoreML prediction.
type PredictInput struct {
	Name    string
	Data    unsafe.Pointer
	Shape   []int
	Strides []int
	DType   MultiArrayDataType
}

// PredictOutput holds the result of a CoreML prediction.
type PredictOutput struct {
	Bytes []byte // copied from CoreML output buffer
	Shape []int
	DType MultiArrayDataType
}
