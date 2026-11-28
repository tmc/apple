//go:build darwin

package nwquic

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/dispatch"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/security"
)

// oidPSKProof is a private X.509 extension OID carrying the HMAC-SHA256 proof
// binding an ephemeral TLS 1.3 certificate's public key to Config.PSK and Config.Identity.
var oidPSKProof = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 55555, 1, 1}

var (
	secVerifyOnce     sync.Once
	secVerifyErr      error
	secSetVerifyBlock func(options security.Sec_protocol_options_t, block uintptr, queue uintptr)
)

// ptrFromUintptr converts a C/CoreFoundation handle to unsafe.Pointer without
// triggering go vet's unsafeptr check on non-Go memory addresses.
func ptrFromUintptr(p uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&p))
}

func cfRelease(ref uintptr) {
	if ref != 0 {
		corefoundation.CFRelease(corefoundation.CFTypeRef(ptrFromUintptr(ref)))
	}
}

func initSecVerifyBlock() error {
	secVerifyOnce.Do(func() {
		h, err := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			secVerifyErr = fmt.Errorf("nwquic: dlopen Security.framework: %w", err)
			return
		}
		purego.RegisterLibFunc(&secSetVerifyBlock, h, "sec_protocol_options_set_verify_block")
	})
	return secVerifyErr
}

// computePSKProof computes HMAC-SHA256(psk, "nwquic-psk-v1\x00" || identity || "\x00" || spkiDER).
func computePSKProof(psk, identity, spkiDER []byte) []byte {
	mac := hmac.New(sha256.New, psk)
	mac.Write([]byte("nwquic-psk-v1\x00"))
	mac.Write(identity)
	mac.Write([]byte{0})
	mac.Write(spkiDER)
	return mac.Sum(nil)
}

// newInMemoryPSKIdentity generates an ephemeral ECDSA P-256 keypair and
// self-signed X.509 certificate carrying the PSK proof extension, and wraps
// them into a Security.framework Sec_identity_t purely in memory without
// touching any macOS Keychain.
func newInMemoryPSKIdentity(psk, identity []byte) (security.Sec_identity_t, error) {
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return security.Sec_identity_t{}, fmt.Errorf("nwquic: generate ephemeral key: %w", err)
	}
	spkiDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return security.Sec_identity_t{}, fmt.Errorf("nwquic: marshal public key: %w", err)
	}
	proof := computePSKProof(psk, identity, spkiDER)

	serialLimit := new(big.Int).Lsh(big.NewInt(1), 128)
	serial, err := rand.Int(rand.Reader, serialLimit)
	if err != nil {
		return security.Sec_identity_t{}, fmt.Errorf("nwquic: generate serial: %w", err)
	}

	now := time.Now()
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject:      pkix.Name{CommonName: "nwquic-psk"},
		NotBefore:    now.Add(-5 * time.Minute),
		NotAfter:     now.Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		ExtraExtensions: []pkix.Extension{
			{
				Id:    oidPSKProof,
				Value: proof,
			},
		},
	}
	certDER, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		return security.Sec_identity_t{}, fmt.Errorf("nwquic: create certificate: %w", err)
	}

	// X9.63 uncompressed private key layout expected by SecKeyCreateWithData:
	// 0x04 || X (32 bytes) || Y (32 bytes) || D (32 bytes).
	rawKey := make([]byte, 1+32+32+32)
	rawKey[0] = 0x04
	priv.X.FillBytes(rawKey[1:33])
	priv.Y.FillBytes(rawKey[33:65])
	priv.D.FillBytes(rawKey[65:97])

	keyData := corefoundation.CFDataCreate(0, rawKey, corefoundation.CFIndex(len(rawKey)))
	if keyData == 0 {
		return security.Sec_identity_t{}, errors.New("nwquic: CFDataCreate for key returned nil")
	}
	defer cfRelease(uintptr(keyData))

	attrs := foundation.NewMutableDictionary()
	attrs.SetObjectForKey(
		foundation.NewStringWithString(security.KSecAttrKeyTypeECSECPrimeRandom),
		foundation.NewStringWithString(security.KSecAttrKeyType),
	)
	attrs.SetObjectForKey(
		foundation.NewStringWithString(security.KSecAttrKeyClassPrivate),
		foundation.NewStringWithString(security.KSecAttrKeyClass),
	)
	attrs.SetObjectForKey(
		foundation.NewNumberWithInt(256),
		foundation.NewStringWithString(security.KSecAttrKeySizeInBits),
	)

	var cfErr corefoundation.CFErrorRef
	secKey := security.SecKeyCreateWithData(keyData, corefoundation.CFDictionaryRef(attrs.GetID()), &cfErr)
	if secKey == 0 {
		cfRelease(uintptr(cfErr))
		return security.Sec_identity_t{}, errors.New("nwquic: SecKeyCreateWithData failed")
	}
	defer cfRelease(uintptr(secKey))

	certData := corefoundation.CFDataCreate(0, certDER, corefoundation.CFIndex(len(certDER)))
	if certData == 0 {
		return security.Sec_identity_t{}, errors.New("nwquic: CFDataCreate for certificate returned nil")
	}
	defer cfRelease(uintptr(certData))

	secCert := security.SecCertificateCreateWithData(0, certData)
	if secCert == 0 {
		return security.Sec_identity_t{}, errors.New("nwquic: SecCertificateCreateWithData failed")
	}
	defer cfRelease(uintptr(secCert))

	secIdentRef := security.SecIdentityCreate(0, secCert, secKey)
	if secIdentRef == 0 {
		return security.Sec_identity_t{}, errors.New("nwquic: SecIdentityCreate failed")
	}
	defer cfRelease(uintptr(secIdentRef))

	secIdent := security.Sec_identity_create(secIdentRef)
	if secIdent.ID == 0 {
		return security.Sec_identity_t{}, errors.New("nwquic: sec_identity_create failed")
	}
	return secIdent, nil
}

// verifyPeerPSKProof verifies that the leaf certificate in trustObj contains a
// valid HMAC-SHA256 PSK proof matching psk and identity.
func verifyPeerPSKProof(trustObj objectivec.Object, psk, identity []byte) bool {
	trustRef := security.Sec_trust_copy_ref(trustObj)
	if trustRef == 0 {
		return false
	}
	defer cfRelease(uintptr(trustRef))

	chain := security.SecTrustCopyCertificateChain(trustRef)
	if chain == 0 {
		return false
	}
	defer cfRelease(uintptr(chain))

	if corefoundation.CFArrayGetCount(chain) == 0 {
		return false
	}
	certRef := security.SecCertificateRef(corefoundation.CFArrayGetValueAtIndex(chain, 0))
	if certRef == 0 {
		return false
	}
	certData := security.SecCertificateCopyData(certRef)
	if certData == 0 {
		return false
	}
	defer cfRelease(uintptr(certData))

	n := corefoundation.CFDataGetLength(certData)
	ptr := corefoundation.CFDataGetBytePtr(certData)
	if n <= 0 || ptr == nil {
		return false
	}
	der := make([]byte, int(n))
	copy(der, unsafe.Slice(ptr, int(n)))

	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return false
	}
	want := computePSKProof(psk, identity, cert.RawSubjectPublicKeyInfo)
	for _, ext := range cert.Extensions {
		if ext.Id.Equal(oidPSKProof) {
			return hmac.Equal(ext.Value, want)
		}
	}
	return false
}

// newPSKVerifyBlock allocates an Objective-C sec_protocol_verify_t block that
// verifies the peer's PSK proof extension. The caller owns the returned block
// and must Release it once the associated listener or connection is closed.
func newPSKVerifyBlock(psk, identity []byte) (objc.Block, error) {
	if err := initSecVerifyBlock(); err != nil {
		return 0, err
	}
	pskCopy := append([]byte(nil), psk...)
	idCopy := append([]byte(nil), identity...)
	blk := objc.NewBlock(func(_ objc.Block, _ objc.ID, trustID objc.ID, completeBlock uintptr) {
		var ok uintptr
		if verifyPeerPSKProof(objectivec.ObjectFromID(trustID), pskCopy, idCopy) {
			ok = 1
		}
		if completeBlock != 0 {
			// Invoke the ObjC block void (^sec_protocol_verify_complete_t)(bool).
			// Block_layout.invoke is at offset 16 on 64-bit Darwin.
			invoke := *(*uintptr)(ptrFromUintptr(completeBlock + 16))
			purego.SyscallN(invoke, completeBlock, ok)
		}
	})
	return blk, nil
}

func attachPSKVerifyBlock(secOpts security.Sec_protocol_options_t, blk objc.Block, q dispatch.Queue) {
	secSetVerifyBlock(secOpts, uintptr(blk), uintptr(q.Handle()))
}
