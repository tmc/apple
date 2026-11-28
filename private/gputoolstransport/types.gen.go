// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

// C struct types

// GTDataVersion
type GTDataVersion struct {
	Field1 [2]uint32
	Field2 uint64
}

// GTMTLTensorExtents
type GTMTLTensorExtents struct {
	Field1 uint64
	Field2 [16]uint64
}

// GTMTLTensorSlice
type GTMTLTensorSlice struct {
	Field1 GTMTLTensorExtents
	Field2 GTMTLTensorExtents
}

// GTPoint2D
type GTPoint2D struct {
	Field1 uint64
	Field2 uint64
}

// GTPoint3D
type GTPoint3D struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
}

// GTRange
type GTRange struct {
	Field1 uint64
	Field2 uint64
}

// GTRegion
type GTRegion struct {
	Field1 GTPoint3D
	Field2 GTSize
}

// GTSize
type GTSize struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
}

// GTTpacketStream
type GTTpacketStream struct {
}

// MessageRemoteRoutingInfo
type MessageRemoteRoutingInfo struct {
	Field1 uint64
	Field2 uint64
	Field3 uint64
	Field4 bool
	Field5 [7]int8
}

// NSZone
type NSZone struct {
}
