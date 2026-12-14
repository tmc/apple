// Code generated from Apple documentation. DO NOT EDIT.

package security

import (
	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
var (
	KSecAttrKeySizeMLDSA65 string
	// KSecAttrKeySizeMLDSA65Ref is the borrowed native CFStringRef for [KSecAttrKeySizeMLDSA65].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeySizeMLDSA65Ref corefoundation.CFStringRef
	KSecAttrKeySizeMLDSA87    string
	// KSecAttrKeySizeMLDSA87Ref is the borrowed native CFStringRef for [KSecAttrKeySizeMLDSA87].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeySizeMLDSA87Ref corefoundation.CFStringRef
	KSecAttrKeySizeMLKEM1024  string
	// KSecAttrKeySizeMLKEM1024Ref is the borrowed native CFStringRef for [KSecAttrKeySizeMLKEM1024].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeySizeMLKEM1024Ref corefoundation.CFStringRef
	KSecAttrKeySizeMLKEM768     string
	// KSecAttrKeySizeMLKEM768Ref is the borrowed native CFStringRef for [KSecAttrKeySizeMLKEM768].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeySizeMLKEM768Ref corefoundation.CFStringRef
	KSecAttrKeyTypeEd25519     string
	// KSecAttrKeyTypeEd25519Ref is the borrowed native CFStringRef for [KSecAttrKeyTypeEd25519].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeEd25519Ref corefoundation.CFStringRef
	KSecAttrKeyTypeMLDSA      string
	// KSecAttrKeyTypeMLDSARef is the borrowed native CFStringRef for [KSecAttrKeyTypeMLDSA].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeMLDSARef corefoundation.CFStringRef
	KSecAttrKeyTypeMLKEM    string
	// KSecAttrKeyTypeMLKEMRef is the borrowed native CFStringRef for [KSecAttrKeyTypeMLKEM].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeMLKEMRef corefoundation.CFStringRef
	KSecAttrKeyTypeX25519   string
	// KSecAttrKeyTypeX25519Ref is the borrowed native CFStringRef for [KSecAttrKeyTypeX25519].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeX25519Ref                              corefoundation.CFStringRef
	KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512 string
	// KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512Ref is the borrowed native CFStringRef for [KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512Ref corefoundation.CFStringRef
	KSecKeyAlgorithmKEMMLKEM                                 string
	// KSecKeyAlgorithmKEMMLKEMRef is the borrowed native CFStringRef for [KSecKeyAlgorithmKEMMLKEM].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecKeyAlgorithmKEMMLKEMRef           corefoundation.CFStringRef
	KSecKeyAlgorithmMLDSASignatureMessage string
	// KSecKeyAlgorithmMLDSASignatureMessageRef is the borrowed native CFStringRef for [KSecKeyAlgorithmMLDSASignatureMessage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecKeyAlgorithmMLDSASignatureMessageRef corefoundation.CFStringRef
	KSecKeySignatureParameterContext         string
	// KSecKeySignatureParameterContextRef is the borrowed native CFStringRef for [KSecKeySignatureParameterContext].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecKeySignatureParameterContextRef corefoundation.CFStringRef
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeySizeMLDSA65"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeySizeMLDSA65Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeySizeMLDSA65 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeySizeMLDSA87"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeySizeMLDSA87Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeySizeMLDSA87 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeySizeMLKEM1024"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeySizeMLKEM1024Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeySizeMLKEM1024 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeySizeMLKEM768"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeySizeMLKEM768Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeySizeMLKEM768 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeEd25519"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeEd25519Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeEd25519 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeMLDSA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeMLDSARef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeMLDSA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeMLKEM"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeMLKEMRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeMLKEM = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeX25519"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeX25519Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeX25519 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecKeyAlgorithmEdDSASignatureMessageCurve25519SHA512 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmKEMMLKEM"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecKeyAlgorithmKEMMLKEMRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecKeyAlgorithmKEMMLKEM = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmMLDSASignatureMessage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecKeyAlgorithmMLDSASignatureMessageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecKeyAlgorithmMLDSASignatureMessage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeySignatureParameterContext"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecKeySignatureParameterContextRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecKeySignatureParameterContext = objc.GoString(cstr)
			}
		}
	}

}
