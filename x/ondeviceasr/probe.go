//go:build darwin

package ondeviceasr

import (
	"fmt"
	"runtime"
	"sort"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/speech"
)

func withAutoreleasePool(fn func()) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := foundation.NewNSAutoreleasePool()
	defer pool.Drain()
	fn()
}

// AuthStatus reports the macOS Speech Recognition TCC authorization state
// without triggering an interactive permission prompt.
type AuthStatus int

const (
	AuthNotDetermined AuthStatus = iota
	AuthDenied
	AuthRestricted
	AuthAuthorized
)

// String returns a human-readable name for s.
func (s AuthStatus) String() string {
	switch s {
	case AuthNotDetermined:
		return "not_determined"
	case AuthDenied:
		return "denied"
	case AuthRestricted:
		return "restricted"
	case AuthAuthorized:
		return "authorized"
	default:
		return fmt.Sprintf("AuthStatus(%d)", int(s))
	}
}

// Capabilities describes the Speech framework capabilities for a locale on the
// current host.
type Capabilities struct {
	// Locale is the resolved locale identifier (for example "en-US").
	Locale string
	// Available reports SFSpeechRecognizer.isAvailable.
	Available bool
	// SupportsOnDevice reports SFSpeechRecognizer.supportsOnDeviceRecognition.
	SupportsOnDevice bool
	// AuthStatus reports SFSpeechRecognizer.authorizationStatus without prompting.
	AuthStatus AuthStatus
	// SupportedLocales is the sorted list of locale identifiers supported by
	// SFSpeechRecognizer on this host.
	SupportedLocales []string
	// NativeSampleRate is the preferred sample rate reported by
	// SFSpeechAudioBufferRecognitionRequest.nativeAudioFormat, or 0 if unavailable.
	NativeSampleRate float64
}

// AuthorizationStatus returns the current Speech Recognition TCC authorization
// status without triggering a system permission modal.
func AuthorizationStatus() AuthStatus {
	status := speech.GetSFSpeechRecognizerClass().AuthorizationStatus()
	return authStatusFromSF(status)
}

func authStatusFromSF(status speech.SFSpeechRecognizerAuthorizationStatus) AuthStatus {
	switch status {
	case speech.SFSpeechRecognizerAuthorizationStatusAuthorized:
		return AuthAuthorized
	case speech.SFSpeechRecognizerAuthorizationStatusDenied:
		return AuthDenied
	case speech.SFSpeechRecognizerAuthorizationStatusRestricted:
		return AuthRestricted
	default:
		return AuthNotDetermined
	}
}

// SupportedLocales returns the sorted list of locale identifiers supported by
// SFSpeechRecognizer on this host.
func SupportedLocales() []string {
	var locales []string
	withAutoreleasePool(func() {
		set := speech.GetSFSpeechRecognizerClass().SupportedLocales()
		if set == nil || set.GetID() == 0 {
			return
		}
		objs := set.AllObjects()
		locales = make([]string, 0, len(objs))
		for _, obj := range objs {
			if obj == nil || obj.GetID() == 0 {
				continue
			}
			id := foundation.NSLocaleFromID(obj.GetID()).LocaleIdentifier()
			if id != "" {
				locales = append(locales, id)
			}
		}
	})
	sort.Strings(locales)
	return locales
}

// Probe inspects SFSpeechRecognizer capabilities for locale without prompting
// for TCC permission. If locale is empty, the system default locale is probed.
func Probe(locale string) Capabilities {
	caps := Capabilities{
		Locale:           locale,
		AuthStatus:       AuthorizationStatus(),
		SupportedLocales: SupportedLocales(),
	}

	withAutoreleasePool(func() {
		var rec speech.SFSpeechRecognizer
		if locale == "" {
			rec = speech.NewSFSpeechRecognizer()
		} else {
			nsLoc := foundation.NewLocaleWithLocaleIdentifier(locale)
			if nsLoc.ID != 0 {
				rec = speech.NewSpeechRecognizerWithLocale(nsLoc)
				nsLoc.Release()
			}
		}
		if rec.ID != 0 {
			if loc := rec.Locale(); loc.ID != 0 {
				if id := loc.LocaleIdentifier(); id != "" {
					caps.Locale = id
				}
			}
			caps.Available = rec.IsAvailable()
			caps.SupportsOnDevice = rec.SupportsOnDeviceRecognition()
			rec.Release()
		}

		req := speech.NewSFSpeechAudioBufferRecognitionRequest()
		if req.ID != 0 {
			if fmtObj := req.NativeAudioFormat(); fmtObj.ID != 0 {
				caps.NativeSampleRate = fmtObj.SampleRate()
			}
			req.Release()
		}
	})

	return caps
}
