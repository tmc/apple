// Code generated from Apple documentation for iokit. DO NOT EDIT.

package iokit

import (
	"fmt"
)

// See: https://developer.apple.com/documentation/iokit/iourlerror
type IOURLError int32

const (
	KIOURLImproperArgumentsError       IOURLError = -15
	KIOURLPropertyKeyUnavailableError  IOURLError = -17
	KIOURLRemoteHostUnavailableError   IOURLError = -14
	KIOURLResourceAccessViolationError IOURLError = -13
	KIOURLResourceNotFoundError        IOURLError = -12
	KIOURLTimeoutError                 IOURLError = -18
	KIOURLUnknownError                 IOURLError = -10
	KIOURLUnknownPropertyKeyError      IOURLError = -16
	KIOURLUnknownSchemeError           IOURLError = -11
)

func (e IOURLError) String() string {
	switch e {
	case KIOURLImproperArgumentsError:
		return "KIOURLImproperArgumentsError"
	case KIOURLPropertyKeyUnavailableError:
		return "KIOURLPropertyKeyUnavailableError"
	case KIOURLRemoteHostUnavailableError:
		return "KIOURLRemoteHostUnavailableError"
	case KIOURLResourceAccessViolationError:
		return "KIOURLResourceAccessViolationError"
	case KIOURLResourceNotFoundError:
		return "KIOURLResourceNotFoundError"
	case KIOURLTimeoutError:
		return "KIOURLTimeoutError"
	case KIOURLUnknownError:
		return "KIOURLUnknownError"
	case KIOURLUnknownPropertyKeyError:
		return "KIOURLUnknownPropertyKeyError"
	case KIOURLUnknownSchemeError:
		return "KIOURLUnknownSchemeError"
	default:
		return fmt.Sprintf("IOURLError(%d)", e)
	}
}

type KDisplayVendorID uint32

const (
	KDisplayProductIDGeneric KDisplayVendorID = 1815
	KDisplayVendorIDUnknown  KDisplayVendorID = 'u'<<24 | 'n'<<16 | 'k'<<8 | 'n' // 'unkn'
)

func (e KDisplayVendorID) String() string {
	switch e {
	case KDisplayProductIDGeneric:
		return "KDisplayProductIDGeneric"
	case KDisplayVendorIDUnknown:
		return "KDisplayVendorIDUnknown"
	default:
		return fmt.Sprintf("KDisplayVendorID(%d)", e)
	}
}

type KFirstIOKitNotificationTypeConstants uint32

const (
	KFirstIOKitNotificationType          KFirstIOKitNotificationTypeConstants = 100
	KIOAsyncCompletionNotificationType   KFirstIOKitNotificationTypeConstants = 150
	KIOKitNoticationMsgSizeMask          KFirstIOKitNotificationTypeConstants = 3
	KIOKitNoticationTypeMask             KFirstIOKitNotificationTypeConstants = 0xfff
	KIOKitNoticationTypeSizeAdjShift     KFirstIOKitNotificationTypeConstants = 30
	KIOServiceMatchedNotificationType    KFirstIOKitNotificationTypeConstants = 101
	KIOServiceMessageNotificationType    KFirstIOKitNotificationTypeConstants = 160
	KIOServicePublishNotificationType    KFirstIOKitNotificationTypeConstants = 100
	KIOServiceTerminatedNotificationType KFirstIOKitNotificationTypeConstants = 102
	KLastIOKitNotificationType           KFirstIOKitNotificationTypeConstants = 199
)

func (e KFirstIOKitNotificationTypeConstants) String() string {
	switch e {
	case KFirstIOKitNotificationType:
		return "KFirstIOKitNotificationType"
	case KIOAsyncCompletionNotificationType:
		return "KIOAsyncCompletionNotificationType"
	case KIOKitNoticationMsgSizeMask:
		return "KIOKitNoticationMsgSizeMask"
	case KIOKitNoticationTypeMask:
		return "KIOKitNoticationTypeMask"
	case KIOKitNoticationTypeSizeAdjShift:
		return "KIOKitNoticationTypeSizeAdjShift"
	case KIOServiceMatchedNotificationType:
		return "KIOServiceMatchedNotificationType"
	case KIOServiceMessageNotificationType:
		return "KIOServiceMessageNotificationType"
	case KIOServiceTerminatedNotificationType:
		return "KIOServiceTerminatedNotificationType"
	case KLastIOKitNotificationType:
		return "KLastIOKitNotificationType"
	default:
		return fmt.Sprintf("KFirstIOKitNotificationTypeConstants(%d)", e)
	}
}

type KIOAsyncReservedIndexConstants uint32

const (
	KIOAsyncCalloutCount           KIOAsyncReservedIndexConstants = 3
	KIOAsyncCalloutFuncIndex       KIOAsyncReservedIndexConstants = 1
	KIOAsyncCalloutRefconIndex     KIOAsyncReservedIndexConstants = 2
	KIOAsyncReservedCount          KIOAsyncReservedIndexConstants = 1
	KIOAsyncReservedIndex          KIOAsyncReservedIndexConstants = 0
	KIOInterestCalloutCount        KIOAsyncReservedIndexConstants = 4
	KIOInterestCalloutFuncIndex    KIOAsyncReservedIndexConstants = 1
	KIOInterestCalloutRefconIndex  KIOAsyncReservedIndexConstants = 2
	KIOInterestCalloutServiceIndex KIOAsyncReservedIndexConstants = 3
	KIOMatchingCalloutCount        KIOAsyncReservedIndexConstants = 3
	KIOMatchingCalloutFuncIndex    KIOAsyncReservedIndexConstants = 1
	KIOMatchingCalloutRefconIndex  KIOAsyncReservedIndexConstants = 2
)

func (e KIOAsyncReservedIndexConstants) String() string {
	switch e {
	case KIOAsyncCalloutCount:
		return "KIOAsyncCalloutCount"
	case KIOAsyncCalloutFuncIndex:
		return "KIOAsyncCalloutFuncIndex"
	case KIOAsyncCalloutRefconIndex:
		return "KIOAsyncCalloutRefconIndex"
	case KIOAsyncReservedIndex:
		return "KIOAsyncReservedIndex"
	case KIOInterestCalloutCount:
		return "KIOInterestCalloutCount"
	default:
		return fmt.Sprintf("KIOAsyncReservedIndexConstants(%d)", e)
	}
}

type KIOCFSerializeTo uint32

const (
	KIOCFSerializeToBinary KIOCFSerializeTo = 1
)

func (e KIOCFSerializeTo) String() string {
	switch e {
	case KIOCFSerializeToBinary:
		return "KIOCFSerializeToBinary"
	default:
		return fmt.Sprintf("KIOCFSerializeTo(%d)", e)
	}
}

type KIOConnectMethodVarOutput int32

const (
	KIOConnectMethodVarOutputSize KIOConnectMethodVarOutput = -3
)

func (e KIOConnectMethodVarOutput) String() string {
	switch e {
	case KIOConnectMethodVarOutputSize:
		return "KIOConnectMethodVarOutputSize"
	default:
		return fmt.Sprintf("KIOConnectMethodVarOutput(%d)", e)
	}
}

type KIODefaultCacheConstants uint32

const (
	KIOCopybackCache           KIODefaultCacheConstants = 3
	KIOCopybackInnerCache      KIODefaultCacheConstants = 5
	KIODefaultCache            KIODefaultCacheConstants = 0
	KIOInhibitCache            KIODefaultCacheConstants = 1
	KIOPostedCombinedReordered KIODefaultCacheConstants = 9
	KIOPostedReordered         KIODefaultCacheConstants = 8
	KIOPostedWrite             KIODefaultCacheConstants = 6
	KIORealTimeCache           KIODefaultCacheConstants = 7
	KIOWriteCombineCache       KIODefaultCacheConstants = 4
	KIOWriteThruCache          KIODefaultCacheConstants = 2
)

func (e KIODefaultCacheConstants) String() string {
	switch e {
	case KIOCopybackCache:
		return "KIOCopybackCache"
	case KIOCopybackInnerCache:
		return "KIOCopybackInnerCache"
	case KIODefaultCache:
		return "KIODefaultCache"
	case KIOInhibitCache:
		return "KIOInhibitCache"
	case KIOPostedCombinedReordered:
		return "KIOPostedCombinedReordered"
	case KIOPostedReordered:
		return "KIOPostedReordered"
	case KIOPostedWrite:
		return "KIOPostedWrite"
	case KIORealTimeCache:
		return "KIORealTimeCache"
	case KIOWriteCombineCache:
		return "KIOWriteCombineCache"
	case KIOWriteThruCache:
		return "KIOWriteThruCache"
	default:
		return fmt.Sprintf("KIODefaultCacheConstants(%d)", e)
	}
}

type KIODefaultMemory uint32

const (
	KIODefaultMemoryType KIODefaultMemory = 0
)

func (e KIODefaultMemory) String() string {
	switch e {
	case KIODefaultMemoryType:
		return "KIODefaultMemoryType"
	default:
		return fmt.Sprintf("KIODefaultMemory(%d)", e)
	}
}

type KIOMap uint32

const (
	KIOMapAnywhere                KIOMap = 0x1
	KIOMapCacheMask               KIOMap = 0xf00
	KIOMapCacheShift              KIOMap = 8
	KIOMapCopybackCache           KIOMap = 768
	KIOMapCopybackInnerCache      KIOMap = 1280
	KIOMapDefaultCache            KIOMap = 0
	KIOMapGuardedLarge            KIOMap = 2147483648
	KIOMapGuardedMask             KIOMap = 3221225472
	KIOMapGuardedSmall            KIOMap = 1073741824
	KIOMapInhibitCache            KIOMap = 256
	KIOMapOverwrite               KIOMap = 0x20000000
	KIOMapPostedCombinedReordered KIOMap = 2304
	KIOMapPostedReordered         KIOMap = 2048
	KIOMapPostedWrite             KIOMap = 1536
	KIOMapPrefault                KIOMap = 0x10000000
	KIOMapReadOnly                KIOMap = 0x1000
	KIOMapRealTimeCache           KIOMap = 1792
	KIOMapReference               KIOMap = 0x2000000
	KIOMapStatic                  KIOMap = 0x1000000
	KIOMapUnique                  KIOMap = 0x4000000
	KIOMapUserOptionsMask         KIOMap = 0xfff
	KIOMapWriteCombineCache       KIOMap = 1024
	KIOMapWriteThruCache          KIOMap = 512
)

func (e KIOMap) String() string {
	switch e {
	case KIOMapAnywhere:
		return "KIOMapAnywhere"
	case KIOMapCacheMask:
		return "KIOMapCacheMask"
	case KIOMapCacheShift:
		return "KIOMapCacheShift"
	case KIOMapCopybackCache:
		return "KIOMapCopybackCache"
	case KIOMapCopybackInnerCache:
		return "KIOMapCopybackInnerCache"
	case KIOMapDefaultCache:
		return "KIOMapDefaultCache"
	case KIOMapGuardedLarge:
		return "KIOMapGuardedLarge"
	case KIOMapGuardedMask:
		return "KIOMapGuardedMask"
	case KIOMapGuardedSmall:
		return "KIOMapGuardedSmall"
	case KIOMapInhibitCache:
		return "KIOMapInhibitCache"
	case KIOMapOverwrite:
		return "KIOMapOverwrite"
	case KIOMapPostedCombinedReordered:
		return "KIOMapPostedCombinedReordered"
	case KIOMapPostedReordered:
		return "KIOMapPostedReordered"
	case KIOMapPostedWrite:
		return "KIOMapPostedWrite"
	case KIOMapPrefault:
		return "KIOMapPrefault"
	case KIOMapReadOnly:
		return "KIOMapReadOnly"
	case KIOMapRealTimeCache:
		return "KIOMapRealTimeCache"
	case KIOMapReference:
		return "KIOMapReference"
	case KIOMapStatic:
		return "KIOMapStatic"
	case KIOMapUnique:
		return "KIOMapUnique"
	case KIOMapUserOptionsMask:
		return "KIOMapUserOptionsMask"
	case KIOMapWriteCombineCache:
		return "KIOMapWriteCombineCache"
	case KIOMapWriteThruCache:
		return "KIOMapWriteThruCache"
	default:
		return fmt.Sprintf("KIOMap(%d)", e)
	}
}

type KIORegistryIterate uint32

const (
	KIORegistryIterateParents     KIORegistryIterate = 0x2
	KIORegistryIterateRecursively KIORegistryIterate = 0x1
)

func (e KIORegistryIterate) String() string {
	switch e {
	case KIORegistryIterateParents:
		return "KIORegistryIterateParents"
	case KIORegistryIterateRecursively:
		return "KIORegistryIterateRecursively"
	default:
		return fmt.Sprintf("KIORegistryIterate(%d)", e)
	}
}

type KIOServiceInteraction uint32

const (
	KIOServiceInteractionAllowed KIOServiceInteraction = 0x1
)

func (e KIOServiceInteraction) String() string {
	switch e {
	case KIOServiceInteractionAllowed:
		return "KIOServiceInteractionAllowed"
	default:
		return fmt.Sprintf("KIOServiceInteraction(%d)", e)
	}
}

type KNanosecondScaleConstants uint32

const (
	// KMicrosecondScale: # Discussion
	KMicrosecondScale KNanosecondScaleConstants = 1000
	// KMillisecondScale: # Discussion
	KMillisecondScale KNanosecondScaleConstants = 1000000
	// KNanosecondScale: # Discussion
	KNanosecondScale KNanosecondScaleConstants = 1
	// KSecondScale: # Discussion
	KSecondScale KNanosecondScaleConstants = 1000000000
	// KTickScale: # Discussion
	KTickScale KNanosecondScaleConstants = 10000000
)

func (e KNanosecondScaleConstants) String() string {
	switch e {
	case KMicrosecondScale:
		return "KMicrosecondScale"
	case KMillisecondScale:
		return "KMillisecondScale"
	case KNanosecondScale:
		return "KNanosecondScale"
	case KSecondScale:
		return "KSecondScale"
	case KTickScale:
		return "KTickScale"
	default:
		return fmt.Sprintf("KNanosecondScaleConstants(%d)", e)
	}
}

type KOSAsyncRef uint32

const (
	KOSAsyncRefCount KOSAsyncRef = 8
	KOSAsyncRefSize  KOSAsyncRef = 32
)

func (e KOSAsyncRef) String() string {
	switch e {
	case KOSAsyncRefCount:
		return "KOSAsyncRefCount"
	case KOSAsyncRefSize:
		return "KOSAsyncRefSize"
	default:
		return fmt.Sprintf("KOSAsyncRef(%d)", e)
	}
}

type KOSAsyncRef64 uint32

const (
	KOSAsyncRef64Count KOSAsyncRef64 = 8
	KOSAsyncRef64Size  KOSAsyncRef64 = 64
)

func (e KOSAsyncRef64) String() string {
	switch e {
	case KOSAsyncRef64Count:
		return "KOSAsyncRef64Count"
	case KOSAsyncRef64Size:
		return "KOSAsyncRef64Size"
	default:
		return fmt.Sprintf("KOSAsyncRef64(%d)", e)
	}
}

type KOSNotificationMessageIDConstants uint32

const (
	KMaxAsyncArgs             KOSNotificationMessageIDConstants = 16
	KOSAsyncCompleteMessageID KOSNotificationMessageIDConstants = 57
	KOSNotificationMessageID  KOSNotificationMessageIDConstants = 53
)

func (e KOSNotificationMessageIDConstants) String() string {
	switch e {
	case KMaxAsyncArgs:
		return "KMaxAsyncArgs"
	case KOSAsyncCompleteMessageID:
		return "KOSAsyncCompleteMessageID"
	case KOSNotificationMessageID:
		return "KOSNotificationMessageID"
	default:
		return fmt.Sprintf("KOSNotificationMessageIDConstants(%d)", e)
	}
}
