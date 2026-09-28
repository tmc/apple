// Code generated from Apple documentation. DO NOT EDIT.

package corewlan

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/objc"
)

var (
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWBSSIDDidChangeNotification
	CWBSSIDDidChangeNotification string
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWCountryCodeDidChangeNotification
	CWCountryCodeDidChangeNotification string
	// See: https://developer.apple.com/documentation/CoreWLAN/CWErrorDomain
	CWErrorDomain string
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWLinkDidChangeNotification
	CWLinkDidChangeNotification string
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWLinkQualityDidChangeNotification
	CWLinkQualityDidChangeNotification string
	//
	// Deprecated: Deprecated since macOS 10.10. Use -[CWWiFiClient startMonitoringEventWithType:error:] with the CWEventTypeLinkQualityDidChange event type
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWLinkQualityNotificationRSSIKey
	CWLinkQualityNotificationRSSIKey string
	//
	// Deprecated: Deprecated since macOS 10.10. Use -[CWWiFiClient startMonitoringEventWithType:error:] with the CWEventTypeLinkQualityDidChange event type
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWLinkQualityNotificationTransmitRateKey
	CWLinkQualityNotificationTransmitRateKey string
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWModeDidChangeNotification
	CWModeDidChangeNotification string
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWPowerDidChangeNotification
	CWPowerDidChangeNotification string
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWSSIDDidChangeNotification
	CWSSIDDidChangeNotification string
	//
	// Deprecated: Deprecated since macOS 10.10.
	//
	// See: https://developer.apple.com/documentation/CoreWLAN/CWScanCacheDidUpdateNotification
	CWScanCacheDidUpdateNotification string
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWBSSIDDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWBSSIDDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWCountryCodeDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWCountryCodeDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWLinkDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWLinkDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWLinkQualityDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWLinkQualityDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWLinkQualityNotificationRSSIKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWLinkQualityNotificationRSSIKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWLinkQualityNotificationTransmitRateKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWLinkQualityNotificationTransmitRateKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWModeDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWModeDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWPowerDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWPowerDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWSSIDDidChangeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWSSIDDidChangeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CWScanCacheDidUpdateNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				CWScanCacheDidUpdateNotification = objc.GoString(cstr)
			}
		}
	}

}
