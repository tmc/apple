// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLNetworkUtilities] class.
var (
	_PLNetworkUtilitiesClass     PLNetworkUtilitiesClass
	_PLNetworkUtilitiesClassOnce sync.Once
)

func getPLNetworkUtilitiesClass() PLNetworkUtilitiesClass {
	_PLNetworkUtilitiesClassOnce.Do(func() {
		_PLNetworkUtilitiesClass = PLNetworkUtilitiesClass{class: objc.GetClass("PLNetworkUtilities")}
	})
	return _PLNetworkUtilitiesClass
}

// GetPLNetworkUtilitiesClass returns the class object for PLNetworkUtilities.
func GetPLNetworkUtilitiesClass() PLNetworkUtilitiesClass {
	return getPLNetworkUtilitiesClass()
}

type PLNetworkUtilitiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLNetworkUtilitiesClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLNetworkUtilitiesClass) Alloc() PLNetworkUtilities {
	rv := objc.SendIfResponds[PLNetworkUtilities](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PLNetworkUtilities struct {
	objectivec.Object
}

// PLNetworkUtilitiesFromID constructs a [PLNetworkUtilities] from an objc.ID.
func PLNetworkUtilitiesFromID(id objc.ID) PLNetworkUtilities {
	return PLNetworkUtilities{objectivec.Object{ID: id}}
}

// Ensure PLNetworkUtilities implements IPLNetworkUtilities.
var _ IPLNetworkUtilities = PLNetworkUtilities{}

// An interface definition for the [PLNetworkUtilities] class.
type IPLNetworkUtilities interface {
	objectivec.IObject
}

// Init initializes the instance.
func (p PLNetworkUtilities) Init() PLNetworkUtilities {
	rv := objc.SendIfResponds[PLNetworkUtilities](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLNetworkUtilities) Autorelease() PLNetworkUtilities {
	rv := objc.SendIfResponds[PLNetworkUtilities](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLNetworkUtilities creates a new PLNetworkUtilities instance.
func NewPLNetworkUtilities() PLNetworkUtilities {
	class := getPLNetworkUtilitiesClass()
	rv := objc.SendIfResponds[PLNetworkUtilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) DecodeEtherType(type_ uint16) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("decodeEtherType:"), type_)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) DecodeIPPacketEncryptedPath(iPPacket objectivec.IObject, path bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("decodeIPPacket:encryptedPath:"), iPPacket, path)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) GetCompanionLink(link *NpiIfInfo) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("getCompanionLink:"), unsafe.Pointer(link))
	return rv
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) GetIPAddressWithAddressFamily(iPAddress *InAddr46, family int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("getIPAddress:withAddressFamily:"), iPAddress, family)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) GetInterfaceTypeWithPktIFNameWithPktIFInfoWithPktPhyIFInfo(type_ string, iFName string, iFInfo *NpiIfInfo, iFInfo2 *NpiIfInfo) int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("getInterfaceType:withPktIFName:withPktIFInfo:withPktPhyIFInfo:"), unsafe.Pointer(unsafe.StringData(type_+"\x00")), unsafe.Pointer(unsafe.StringData(iFName+"\x00")), unsafe.Pointer(iFInfo), unsafe.Pointer(iFInfo2))
	return rv
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) GetNetworkWakeInfo(info *KernEventMsg) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("getNetworkWakeInfo:"), unsafe.Pointer(info))
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) GetNormalizedIPV6Address(iPV6Address objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("getNormalizedIPV6Address:"), iPV6Address)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) GetSeqNoAndSPIOffset(spi corefoundation.CFDataRef, offset byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("getSeqNoAndSPI:offset:"), spi, offset)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) GetUnattributedWakeInfo(info *KernEventMsg) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("getUnattributedWakeInfo:"), unsafe.Pointer(info))
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) HandlePowerWakeEvent(event int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("handlePowerWakeEvent:"), event)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) InterfaceNameForIndex(index objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("interfaceNameForIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) IsESPPacketOffset(eSPPacket corefoundation.CFDataRef, offset byte) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("isESPPacket:offset:"), eSPPacket, offset)
	return rv
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) SockaddrToNSDictionary(nSDictionary string) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("sockaddrToNSDictionary:"), unsafe.Pointer(unsafe.StringData(nSDictionary+"\x00")))
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) StringFromTrafficClass(class uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("stringFromTrafficClass:"), class)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) TcpParseOffset(parse corefoundation.CFDataRef, offset byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("tcpParse:offset:"), parse, offset)
	return objectivec.Object{ID: rv}
}
func (_PLNetworkUtilitiesClass PLNetworkUtilitiesClass) UdpParseOffset(parse corefoundation.CFDataRef, offset byte) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLNetworkUtilitiesClass.class), objc.Sel("udpParse:offset:"), parse, offset)
	return objectivec.Object{ID: rv}
}
