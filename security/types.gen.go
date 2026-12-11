// Code generated from Apple documentation for Security. DO NOT EDIT.

package security

import (
	"unsafe"

	"github.com/tmc/apple/corefoundation"
)

// C struct types

// AuthorizationCallbacks - The interface implemented by the Security Server.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/AuthorizationCallbacks
type AuthorizationCallbacks struct {
	Version uint32 // The engine callback version.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, enum AuthorizationResult)
	SetResult uintptr // Returns the result of an authorization operation.
	// C: int (*)(struct __OpaqueAuthorizationEngine *)
	RequestInterrupt uintptr // Requests the authorization engine to interrupt the currently active authorization mechanism.
	// C: int (*)(struct __OpaqueAuthorizationEngine *)
	DidDeactivate uintptr // Reports the successful deactivation of an authorization mechanism.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const char *, enum AuthorizationContextFlags *, const struct AuthorizationValue **)
	GetContextValue uintptr // Reads a value collected during authorization.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const char *, enum AuthorizationContextFlags, const struct AuthorizationValue *)
	SetContextValue uintptr // Stores data collected during authorization as a key-value pair.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const char *, const struct AuthorizationValue **)
	GetHintValue uintptr // Reads a value stored by the plug-in authorization mechanism.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const char *, const struct AuthorizationValue *)
	SetHintValue uintptr // Stores data needed during authorization as a key-value pair.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const struct AuthorizationValueVector **)
	GetArguments uintptr // Reads the arguments for this authorization mechanism from the authorization policy database.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, void **)
	GetSessionId uintptr // Reads the session ID.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const char *, const struct AuthorizationValue **)
	GetImmutableHintValue uintptr // Reads an immutable value stored by the plug-in authorization mechanism.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const void **)
	GetLAContext uintptr // Constructs a local authentication context.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const void *, const struct __CFArray **)
	GetTokenIdentities uintptr // Returns an array of identities available on tokens.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const void **)
	GetTKTokenWatcher uintptr // Constructs a token watcher.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const char *)
	RemoveHintValue uintptr // Removes a value stored by the plug-in authorization mechanism.
	// C: int (*)(struct __OpaqueAuthorizationEngine *, const char *)
	RemoveContextValue uintptr // Removes a value collected during authorization.

}

// AuthorizationExternalForm - The external representation of an authorization reference.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/AuthorizationExternalForm
type AuthorizationExternalForm struct {
	Bytes [32]int8 // An array of characters representing the external form of an authorization reference.

}

// AuthorizationItem - A structure containing information about an authorization right or the authorization environment.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/AuthorizationItem
type AuthorizationItem struct {
	Name        AuthorizationString // The required name of the authorization right or environment data.
	ValueLength uintptr             // The number of bytes in the value field.
	Value       unsafe.Pointer      // A pointer to information pertaining to the name field.
	Flags       uint32              // Reserved option bits.

}

// AuthorizationItemSet - A structure containing a set of authorization items.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/AuthorizationItemSet
type AuthorizationItemSet struct {
	Count uint32             // The number of elements in the `items` array.
	Items *AuthorizationItem // A pointer to an array of authorization items.

}

// AuthorizationPluginInterface - The interface that must be implemented by your plug-in.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/AuthorizationPluginInterface
type AuthorizationPluginInterface struct {
	Version uint32 // The plug-in interface version.
	// C: int (*)(void *)
	PluginDestroy uintptr // Notifies the plug-in that it is about to be unloaded.
	// C: int (*)(void *, struct __OpaqueAuthorizationEngine *, const char *, void **)
	MechanismCreate uintptr // Creates an authorization mechanism.
	// C: int (*)(void *)
	MechanismInvoke uintptr // Invokes an authorization mechanism to perform an authorization operation.
	// C: int (*)(void *)
	MechanismDeactivate uintptr // Deactivates an authorization mechanism.
	// C: int (*)(void *)
	MechanismDestroy uintptr // Destroys an authorization mechanism.

}

// AuthorizationValue - A structure used to pass data between the authorization engine and the plug-in mechanism.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/AuthorizationValue
type AuthorizationValue struct {
	Length uintptr
	Data   unsafe.Pointer
}

// AuthorizationValueVector - A structure used to pass arguments from the authorization policy database to the authorization mechanism.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/AuthorizationValueVector
type AuthorizationValueVector struct {
	Count  uint32
	Values *AuthorizationValue
}

// CE_AccessDescription
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_AccessDescription
type CE_AccessDescription struct {
	AccessMethod   [2]uint64
	AccessLocation CE_GeneralName
}

// CE_AuthorityInfoAccess
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_AuthorityInfoAccess
type CE_AuthorityInfoAccess struct {
	NumAccessDescriptions uint32
	AccessDescriptions    *CE_AccessDescription
}

// CE_AuthorityKeyID
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_AuthorityKeyID
type CE_AuthorityKeyID struct {
	KeyIdentifierPresent CSSM_BOOL
	KeyIdentifier        SecAsn1Item
	GeneralNamesPresent  CSSM_BOOL
	GeneralNames         *CE_GeneralNames
	SerialNumberPresent  CSSM_BOOL
	SerialNumber         SecAsn1Item
}

// CE_BasicConstraints
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_BasicConstraints
type CE_BasicConstraints struct {
	CA                       CSSM_BOOL
	PathLenConstraintPresent CSSM_BOOL
	PathLenConstraint        uint32
}

// CE_CRLDistPointsSyntax
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_CRLDistPointsSyntax
type CE_CRLDistPointsSyntax struct {
	NumDistPoints uint32
	DistPoints    *CE_CRLDistributionPoint
}

// CE_CRLDistributionPoint
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_CRLDistributionPoint
type CE_CRLDistributionPoint struct {
	DistPointName  *CE_DistributionPointName
	ReasonsPresent CSSM_BOOL
	Reasons        CE_CrlDistReasonFlags
	CrlIssuer      *CE_GeneralNames
}

// CE_CertPolicies
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_CertPolicies
type CE_CertPolicies struct {
	NumPolicies uint32
	Policies    *CE_PolicyInformation
}

// CE_Data is a C union type.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_Data
type CE_Data [8]uint64

// AuthorityKeyID returns the union interpreted as *CE_AuthorityKeyID.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) AuthorityKeyID() *CE_AuthorityKeyID {
	return (*CE_AuthorityKeyID)(unsafe.Pointer(u))
}

// SubjectKeyID returns the union interpreted as *CE_SubjectKeyID.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) SubjectKeyID() *CE_SubjectKeyID {
	return (*CE_SubjectKeyID)(unsafe.Pointer(u))
}

// KeyUsage returns the union interpreted as *CE_KeyUsage.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) KeyUsage() *CE_KeyUsage {
	return (*CE_KeyUsage)(unsafe.Pointer(u))
}

// SubjectAltName returns the union interpreted as *CE_GeneralNames.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) SubjectAltName() *CE_GeneralNames {
	return (*CE_GeneralNames)(unsafe.Pointer(u))
}

// IssuerAltName returns the union interpreted as *CE_GeneralNames.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) IssuerAltName() *CE_GeneralNames {
	return (*CE_GeneralNames)(unsafe.Pointer(u))
}

// ExtendedKeyUsage returns the union interpreted as *CE_ExtendedKeyUsage.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) ExtendedKeyUsage() *CE_ExtendedKeyUsage {
	return (*CE_ExtendedKeyUsage)(unsafe.Pointer(u))
}

// BasicConstraints returns the union interpreted as *CE_BasicConstraints.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) BasicConstraints() *CE_BasicConstraints {
	return (*CE_BasicConstraints)(unsafe.Pointer(u))
}

// CertPolicies returns the union interpreted as *CE_CertPolicies.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) CertPolicies() *CE_CertPolicies {
	return (*CE_CertPolicies)(unsafe.Pointer(u))
}

// NetscapeCertType returns the union interpreted as *CE_NetscapeCertType.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) NetscapeCertType() *CE_NetscapeCertType {
	return (*CE_NetscapeCertType)(unsafe.Pointer(u))
}

// CrlNumber returns the union interpreted as *CE_CrlNumber.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) CrlNumber() *CE_CrlNumber {
	return (*CE_CrlNumber)(unsafe.Pointer(u))
}

// DeltaCrl returns the union interpreted as *CE_DeltaCrl.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) DeltaCrl() *CE_DeltaCrl {
	return (*CE_DeltaCrl)(unsafe.Pointer(u))
}

// CrlReason returns the union interpreted as *CE_CrlReason.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) CrlReason() *CE_CrlReason {
	return (*CE_CrlReason)(unsafe.Pointer(u))
}

// CrlDistPoints returns the union interpreted as *CE_CRLDistPointsSyntax.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) CrlDistPoints() *CE_CRLDistPointsSyntax {
	return (*CE_CRLDistPointsSyntax)(unsafe.Pointer(u))
}

// IssuingDistPoint returns the union interpreted as *CE_IssuingDistributionPoint.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) IssuingDistPoint() *CE_IssuingDistributionPoint {
	return (*CE_IssuingDistributionPoint)(unsafe.Pointer(u))
}

// AuthorityInfoAccess returns the union interpreted as *CE_AuthorityInfoAccess.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) AuthorityInfoAccess() *CE_AuthorityInfoAccess {
	return (*CE_AuthorityInfoAccess)(unsafe.Pointer(u))
}

// QualifiedCertStatements returns the union interpreted as *CE_QC_Statements.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) QualifiedCertStatements() *CE_QC_Statements {
	return (*CE_QC_Statements)(unsafe.Pointer(u))
}

// NameConstraints returns the union interpreted as *CE_NameConstraints.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) NameConstraints() *CE_NameConstraints {
	return (*CE_NameConstraints)(unsafe.Pointer(u))
}

// PolicyMappings returns the union interpreted as *CE_PolicyMappings.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) PolicyMappings() *CE_PolicyMappings {
	return (*CE_PolicyMappings)(unsafe.Pointer(u))
}

// PolicyConstraints returns the union interpreted as *CE_PolicyConstraints.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) PolicyConstraints() *CE_PolicyConstraints {
	return (*CE_PolicyConstraints)(unsafe.Pointer(u))
}

// InhibitAnyPolicy returns the union interpreted as *CE_InhibitAnyPolicy.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) InhibitAnyPolicy() *CE_InhibitAnyPolicy {
	return (*CE_InhibitAnyPolicy)(unsafe.Pointer(u))
}

// RawData returns the union interpreted as *SecAsn1Item.
// The returned pointer aliases the receiver's memory.
func (u *CE_Data) RawData() *SecAsn1Item {
	return (*SecAsn1Item)(unsafe.Pointer(u))
}

// CE_DataAndType
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_DataAndType
type CE_DataAndType struct {
	Type      CE_DataType
	Extension CE_Data
	Critical  CSSM_BOOL
}

// CE_DistributionPointName
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_DistributionPointName
type CE_DistributionPointName struct {
	NameType CE_CrlDistributionPointNameType
	Dpn      [1]uint64
}

// CE_ExtendedKeyUsage
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_ExtendedKeyUsage-c.struct
type CE_ExtendedKeyUsage struct {
	NumPurposes uint32
	Purposes    CSSM_OID_PTR
}

// CE_GeneralName
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_GeneralName
type CE_GeneralName struct {
	NameType   CE_GeneralNameType
	BerEncoded CSSM_BOOL
	Name       SecAsn1Item
}

// CE_GeneralNames
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_GeneralNames
type CE_GeneralNames struct {
	NumNames    uint32
	GeneralName *CE_GeneralName
}

// CE_GeneralSubtree
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_GeneralSubtree
type CE_GeneralSubtree struct {
	Base           *CE_GeneralNames
	Minimum        uint32
	MaximumPresent CSSM_BOOL
	Maximum        uint32
}

// CE_GeneralSubtrees
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_GeneralSubtrees
type CE_GeneralSubtrees struct {
	NumSubtrees uint32
	Subtrees    *CE_GeneralSubtree
}

// CE_IssuingDistributionPoint
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_IssuingDistributionPoint
type CE_IssuingDistributionPoint struct {
	DistPointName          *CE_DistributionPointName
	OnlyUserCertsPresent   CSSM_BOOL
	OnlyUserCerts          CSSM_BOOL
	OnlyCACertsPresent     CSSM_BOOL
	OnlyCACerts            CSSM_BOOL
	OnlySomeReasonsPresent CSSM_BOOL
	OnlySomeReasons        CE_CrlDistReasonFlags
	IndirectCrlPresent     CSSM_BOOL
	IndirectCrl            CSSM_BOOL
}

// CE_NameConstraints
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_NameConstraints
type CE_NameConstraints struct {
	Permitted *CE_GeneralSubtrees
	Excluded  *CE_GeneralSubtrees
}

// CE_OtherName
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_OtherName
type CE_OtherName struct {
	TypeId [2]uint64
	Value  SecAsn1Item
}

// CE_PolicyConstraints
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_PolicyConstraints
type CE_PolicyConstraints struct {
	RequireExplicitPolicyPresent CSSM_BOOL
	RequireExplicitPolicy        uint32
	InhibitPolicyMappingPresent  CSSM_BOOL
	InhibitPolicyMapping         uint32
}

// CE_PolicyInformation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_PolicyInformation
type CE_PolicyInformation struct {
	CertPolicyId        [2]uint64
	NumPolicyQualifiers uint32
	PolicyQualifiers    *CE_PolicyQualifierInfo
}

// CE_PolicyMapping
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_PolicyMapping
type CE_PolicyMapping struct {
	IssuerDomainPolicy  [2]uint64
	SubjectDomainPolicy [2]uint64
}

// CE_PolicyMappings
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_PolicyMappings
type CE_PolicyMappings struct {
	NumPolicyMappings uint32
	PolicyMappings    *CE_PolicyMapping
}

// CE_PolicyQualifierInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_PolicyQualifierInfo
type CE_PolicyQualifierInfo struct {
	PolicyQualifierId [2]uint64
	Qualifier         SecAsn1Item
}

// CE_QC_Statement
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_QC_Statement
type CE_QC_Statement struct {
	StatementId   [2]uint64
	SemanticsInfo *CE_SemanticsInformation
	OtherInfo     unsafe.Pointer
}

// CE_QC_Statements
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_QC_Statements
type CE_QC_Statements struct {
	NumQCStatements uint32
	QcStatements    *CE_QC_Statement
}

// CE_SemanticsInformation
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CE_SemanticsInformation
type CE_SemanticsInformation struct {
	SemanticsIdentifier         unsafe.Pointer
	NameRegistrationAuthorities unsafe.Pointer
}

// CSSM_APPLE_CL_CSR_REQUEST
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_APPLE_CL_CSR_REQUEST
type CSSM_APPLE_CL_CSR_REQUEST struct {
	SubjectNameX509   unsafe.Pointer
	SignatureAlg      CSSM_ALGORITHMS
	SignatureOid      [2]uint64
	CspHand           CSSM_CSP_HANDLE
	SubjectPublicKey  unsafe.Pointer
	SubjectPrivateKey unsafe.Pointer
	ChallengeString   *byte
}

// CSSM_APPLE_TP_ACTION_DATA
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_ACTION_DATA
type CSSM_APPLE_TP_ACTION_DATA struct {
	Version     uint32
	ActionFlags CSSM_APPLE_TP_ACTION_FLAGS
}

// CSSM_APPLE_TP_CERT_REQUEST
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_CERT_REQUEST
type CSSM_APPLE_TP_CERT_REQUEST struct {
	CspHand          CSSM_CSP_HANDLE
	ClHand           CSSM_CL_HANDLE
	SerialNumber     uint32
	NumSubjectNames  uint32
	SubjectNames     *CSSM_APPLE_TP_NAME_OID
	NumIssuerNames   uint32
	IssuerNames      *CSSM_APPLE_TP_NAME_OID
	IssuerNameX509   unsafe.Pointer
	CertPublicKey    unsafe.Pointer
	IssuerPrivateKey unsafe.Pointer
	SignatureAlg     CSSM_ALGORITHMS
	SignatureOid     [2]uint64
	NotBefore        uint32
	NotAfter         uint32
	NumExtensions    uint32
	Extensions       *CE_DataAndType
	ChallengeString  *byte
}

// CSSM_APPLE_TP_CRL_OPTIONS
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_CRL_OPTIONS
type CSSM_APPLE_TP_CRL_OPTIONS struct {
	Version  uint32
	CrlFlags CSSM_APPLE_TP_CRL_OPT_FLAGS
	CrlStore unsafe.Pointer
}

// CSSM_APPLE_TP_NAME_OID
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_NAME_OID
type CSSM_APPLE_TP_NAME_OID struct {
	String *byte
	Oid    unsafe.Pointer
}

// CSSM_APPLE_TP_SMIME_OPTIONS
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_SMIME_OPTIONS
type CSSM_APPLE_TP_SMIME_OPTIONS struct {
	Version        uint32
	IntendedUsage  CE_KeyUsage
	SenderEmailLen uint32
	SenderEmail    *byte
}

// CSSM_APPLE_TP_SSL_OPTIONS
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_SSL_OPTIONS
type CSSM_APPLE_TP_SSL_OPTIONS struct {
	Version       uint32
	ServerNameLen uint32
	ServerName    *byte
	Flags         uint32
}

// CSSM_TP_APPLE_EVIDENCE_HEADER
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_TP_APPLE_EVIDENCE_HEADER
type CSSM_TP_APPLE_EVIDENCE_HEADER struct {
	Version uint32
}

// CSSM_TP_APPLE_EVIDENCE_INFO
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_TP_APPLE_EVIDENCE_INFO
type CSSM_TP_APPLE_EVIDENCE_INFO struct {
	StatusBits     CSSM_TP_APPLE_CERT_STATUS
	NumStatusCodes uint32
	StatusCodes    unsafe.Pointer
	Index          uint32
	DlDbHandle     struct {
		DLHandle uint64
		DBHandle uint64
	}
	UniqueRecord CSSM_DB_UNIQUE_RECORD_PTR
	CrlReason    int32
}

// CSSM_TUPLE
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/CSSM_TUPLE
type CSSM_TUPLE struct {
	Issuer           CSSM_LIST
	Subject          CSSM_LIST
	Delegate         CSSM_BOOL
	AuthorizationTag CSSM_LIST
	ValidityPeriod   CSSM_LIST
}

// SecAsn1AlgId - A structure identifying an ASN.1 algorithm by its OID, and its corresponding parameters.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecAsn1AlgId
type SecAsn1AlgId struct {
	Algorithm  [2]uint64
	Parameters SecAsn1Item
}

// SecAsn1PubKeyInfo - A structure containing a public key and its associated algorithm.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecAsn1PubKeyInfo
type SecAsn1PubKeyInfo struct {
	Algorithm        SecAsn1AlgId
	SubjectPublicKey SecAsn1Item
}

// SecAsn1Template_struct - A structure that defines one element of a BER or DER encoding.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecAsn1Template_struct
type SecAsn1Template_struct struct {
	Kind   uint32
	Offset uint32
	Sub    unsafe.Pointer
	Size   uint32
}

// SecItemImportExportKeyParameters - The import/export parameter structure.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecItemImportExportKeyParameters
type SecItemImportExportKeyParameters struct {
	Version       uint32                     // The version of this structure.
	Flags         SecKeyImportExportFlags    // The bitwise [OR] of zero or more key import/export flags.
	Passphrase    corefoundation.CFTypeRef   // The password to use during key import or export.
	AlertTitle    corefoundation.CFStringRef // The title to display in the secure passphrase alert panel.
	AlertPrompt   corefoundation.CFStringRef // The prompt to display in the secure passphrase alert panel.
	AccessRef     SecAccessRef               // Specifies the initial access controls of imported private keys.
	KeyUsage      corefoundation.CFArrayRef  // An array containing usage attributes applied to a key on import.
	KeyAttributes corefoundation.CFArrayRef  // An array containing zero or more key attributes for an imported key.

}

// SecKeyImportExportParameters - The legacy import/export parameter structure.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecKeyImportExportParameters
type SecKeyImportExportParameters struct {
	Version       uint32                     // The version of this structure.
	Flags         SecKeyImportExportFlags    // The bitwise [OR] of zero or more key import/export flags.
	Passphrase    corefoundation.CFTypeRef   // The password to use during key import or export.
	AlertTitle    corefoundation.CFStringRef // The title to display in the secure passphrase alert panel.
	AlertPrompt   corefoundation.CFStringRef // The prompt to display in the secure passphrase alert panel.
	AccessRef     SecAccessRef               // Specifies the initial access controls of imported private keys.
	KeyUsage      CSSM_KEYUSE                // A word of bits constituting the low-level use flags for imported keys.
	KeyAttributes CSSM_KEYATTR_FLAGS         // A word of bits constituting the low-level attribute flags for imported keys.

}

// SecKeychainAttribute - A structure that holds a single keychain attribute.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecKeychainAttribute
type SecKeychainAttribute struct {
	Tag    SecKeychainAttrType // A 4-byte attribute tag.
	Length uint32              // The length of the buffer pointed to by data.
	Data   unsafe.Pointer      // A pointer to the attribute data.

}

// SecKeychainAttributeInfo - A structure that represents an attribute.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecKeychainAttributeInfo
type SecKeychainAttributeInfo struct {
	Count  uint32  // The number of tag-format pairs in the respective arrays.
	Tag    *uint32 // A pointer to the first attribute tag in the array.
	Format *uint32 // A pointer to the first attribute format in the array.

}

// SecKeychainAttributeList - A list of keychain attributes.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecKeychainAttributeList
type SecKeychainAttributeList struct {
	Count uint32                // The number of keychain attributes in the array.
	Attr  *SecKeychainAttribute // A pointer to the first keychain attribute in the array.

}

// SecKeychainCallbackInfo - Information about a keychain event that keychain services deliver to your app via a callback function.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecKeychainCallbackInfo
type SecKeychainCallbackInfo struct {
	Version  uint32             // The version of this structure.
	Item     SecKeychainItemRef // A reference to the keychain item in which the event occurred. If the event did not involve an item, this field is not valid.
	Keychain SecKeychainRef     // A reference to the keychain in which the event occurred. If the event did not involve a keychain, this field is not valid.
	Pid      int32              // The ID of the process that generated this event.

}

// SecKeychainSettings - A structure that contains information about keychain settings.
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/SecKeychainSettings
type SecKeychainSettings struct {
	Version         uint32 // The keychain version.
	LockOnSleep     bool   // A Boolean value indicating whether the keychain locks when the system sleeps.
	UseLockInterval bool   // A Boolean value indicating whether the keychain automatically locks after a certain period of time.
	LockInterval    uint32 // The number of seconds to wait before the keychain locks.

}

// Cssm_access_credentials
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_access_credentials-c.struct
type Cssm_access_credentials struct {
	EntryTag  CSSM_STRING
	BaseCerts CSSM_BASE_CERTS
	Samples   CSSM_SAMPLEGROUP
	// C: CSSM_CHALLENGE_CALLBACK (int (*)(const struct cssm_list *, struct cssm_samplegroup *, void *, const struct cssm_memory_funcs *))
	Callback  uintptr
	CallerCtx unsafe.Pointer
}

// Cssm_acl_edit
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_edit-c.struct
type Cssm_acl_edit struct {
	EditMode       CSSM_ACL_EDIT_MODE
	OldEntryHandle CSSM_ACL_HANDLE
	NewEntry       unsafe.Pointer
}

// Cssm_acl_entry_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_entry_info-c.struct
type Cssm_acl_entry_info struct {
	EntryPublicInfo CSSM_ACL_ENTRY_PROTOTYPE
	EntryHandle     CSSM_ACL_HANDLE
}

// Cssm_acl_entry_input
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_entry_input-c.struct
type Cssm_acl_entry_input struct {
	Prototype CSSM_ACL_ENTRY_PROTOTYPE
	// C: CSSM_ACL_SUBJECT_CALLBACK (int (*)(const struct cssm_list *, struct cssm_list *, void *, const struct cssm_memory_funcs *))
	Callback      uintptr
	CallerContext unsafe.Pointer
}

// Cssm_acl_entry_prototype
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_entry_prototype-c.struct
type Cssm_acl_entry_prototype struct {
	TypedSubject  CSSM_LIST
	Delegate      CSSM_BOOL
	Authorization CSSM_AUTHORIZATIONGROUP
	TimeRange     CSSM_ACL_VALIDITY_PERIOD
	EntryTag      CSSM_STRING
}

// Cssm_acl_keychain_prompt_selector
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_keychain_prompt_selector-swift.struct
type Cssm_acl_keychain_prompt_selector struct {
	Version uint16
	Flags   uint16
}

// Cssm_acl_owner_prototype
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_owner_prototype-c.struct
type Cssm_acl_owner_prototype struct {
	TypedSubject CSSM_LIST
	Delegate     CSSM_BOOL
}

// Cssm_acl_process_subject_selector
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_process_subject_selector-swift.struct
type Cssm_acl_process_subject_selector struct {
	Version uint16
	Mask    uint16
	Uid     uint32
	Gid     uint32
}

// Cssm_acl_validity_period
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_acl_validity_period-c.struct
type Cssm_acl_validity_period struct {
	StartDate SecAsn1Item
	EndDate   SecAsn1Item
}

// Cssm_applecspdl_db_change_password_parameters
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_applecspdl_db_change_password_parameters-swift.struct
type Cssm_applecspdl_db_change_password_parameters struct {
	AccessCredentials unsafe.Pointer
}

// Cssm_applecspdl_db_is_locked_parameters
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_applecspdl_db_is_locked_parameters-swift.struct
type Cssm_applecspdl_db_is_locked_parameters struct {
	IsLocked uint8
}

// Cssm_applecspdl_db_settings_parameters
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_applecspdl_db_settings_parameters-swift.struct
type Cssm_applecspdl_db_settings_parameters struct {
	IdleTimeout uint32
	LockOnSleep uint8
}

// Cssm_appledl_open_parameters
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_appledl_open_parameters-swift.struct
type Cssm_appledl_open_parameters struct {
	Length     uint32
	Version    uint32
	AutoCommit CSSM_BOOL
	Mask       uint32
	Mode       uint16
}

// Cssm_authorizationgroup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_authorizationgroup-swift.struct
type Cssm_authorizationgroup struct {
	NumberOfAuthTags uint32
	AuthTags         unsafe.Pointer
}

// Cssm_base_certs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_base_certs-c.struct
type Cssm_base_certs struct {
	TPHandle CSSM_TP_HANDLE
	CLHandle CSSM_CL_HANDLE
	Certs    CSSM_CERTGROUP
}

// Cssm_cert_bundle
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_cert_bundle-c.struct
type Cssm_cert_bundle struct {
	BundleHeader CSSM_CERT_BUNDLE_HEADER
	Bundle       SecAsn1Item
}

// Cssm_cert_bundle_header
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_cert_bundle_header-c.struct
type Cssm_cert_bundle_header struct {
	BundleType     CSSM_CERT_BUNDLE_TYPE
	BundleEncoding CSSM_CERT_BUNDLE_ENCODING
}

// Cssm_cert_pair
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_cert_pair-c.struct
type Cssm_cert_pair struct {
	EncodedCert CSSM_ENCODED_CERT
	ParsedCert  CSSM_PARSED_CERT
}

// Cssm_certgroup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_certgroup-c.struct
type Cssm_certgroup struct {
	CertEncoding    CSSM_CERT_ENCODING
	CertGroupType   CSSM_CERTGROUP_TYPE
	CertType        CSSM_CERT_TYPE
	GroupList       unsafe.Pointer
	NumCerts        uint32
	Reserved        unsafe.Pointer
	PairCertList    CSSM_CERT_PAIR_PTR
	CertList        CSSM_DATA_PTR
	EncodedCertList CSSM_ENCODED_CERT_PTR
	ParsedCertList  CSSM_PARSED_CERT_PTR
}

// Cssm_context
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_context-c.struct
type Cssm_context struct {
	ContextType          CSSM_CONTEXT_TYPE
	AlgorithmType        CSSM_ALGORITHMS
	NumberOfAttributes   uint32
	ContextAttributes    CSSM_CONTEXT_ATTRIBUTE_PTR
	CSPHandle            CSSM_CSP_HANDLE
	Privileged           CSSM_BOOL
	EncryptionProhibited uint32
	WorkFactor           uint32
	Reserved             uint32
}

// Cssm_context_attribute
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_context_attribute-c.struct
type Cssm_context_attribute struct {
	AttributeType   CSSM_ATTRIBUTE_TYPE
	AttributeLength uint32
	Attribute       unsafe.Pointer
}

// Cssm_crl_pair
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_crl_pair-c.struct
type Cssm_crl_pair struct {
	EncodedCrl CSSM_ENCODED_CRL
	ParsedCrl  CSSM_PARSED_CRL
}

// Cssm_crlgroup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_crlgroup-c.struct
type Cssm_crlgroup struct {
	CrlEncoding    CSSM_CRL_ENCODING
	CrlGroupType   CSSM_CRLGROUP_TYPE
	CrlType        CSSM_CRL_TYPE
	GroupCrlList   unsafe.Pointer
	NumberOfCrls   uint32
	CrlList        CSSM_DATA_PTR
	EncodedCrlList CSSM_ENCODED_CRL_PTR
	PairCrlList    CSSM_CRL_PAIR_PTR
	ParsedCrlList  CSSM_PARSED_CRL_PTR
}

// Cssm_crypto_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_crypto_data-c.struct
type Cssm_crypto_data struct {
	Param SecAsn1Item
	// C: CSSM_CALLBACK (int (*)(struct cssm_data *, void *))
	Callback  uintptr
	CallerCtx unsafe.Pointer
}

// Cssm_csp_operational_statistics
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_csp_operational_statistics-swift.struct
type Cssm_csp_operational_statistics struct {
	UserAuthenticated         CSSM_BOOL
	DeviceFlags               CSSM_CSP_FLAGS
	TokenMaxSessionCount      uint32
	TokenOpenedSessionCount   uint32
	TokenMaxRWSessionCount    uint32
	TokenOpenedRWSessionCount uint32
	TokenTotalPublicMem       uint32
	TokenFreePublicMem        uint32
	TokenTotalPrivateMem      uint32
	TokenFreePrivateMem       uint32
}

// Cssm_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_data-swift.struct
type Cssm_data struct {
	Length uintptr
	Data   *uint8
}

// Cssm_date
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_date-swift.struct
type Cssm_date struct {
	Year  [4]uint8
	Month [2]uint8
	Day   [2]uint8
}

// Cssm_db_attribute_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_attribute_data-c.struct
type Cssm_db_attribute_data struct {
	Info           CSSM_DB_ATTRIBUTE_INFO
	NumberOfValues uint32
	Value          CSSM_DATA_PTR
}

// Cssm_db_attribute_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_attribute_info-c.struct
type Cssm_db_attribute_info struct {
	AttributeNameFormat CSSM_DB_ATTRIBUTE_NAME_FORMAT
	Label               unsafe.Pointer
	AttributeFormat     CSSM_DB_ATTRIBUTE_FORMAT
}

// Cssm_db_index_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_index_info-c.struct
type Cssm_db_index_info struct {
	IndexType           CSSM_DB_INDEX_TYPE
	IndexedDataLocation CSSM_DB_INDEXED_DATA_LOCATION
	Info                CSSM_DB_ATTRIBUTE_INFO
}

// Cssm_db_parsing_module_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_parsing_module_info-c.struct
type Cssm_db_parsing_module_info struct {
	RecordType          CSSM_DB_RECORDTYPE
	ModuleSubserviceUid CSSM_SUBSERVICE_UID
}

// Cssm_db_record_attribute_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_record_attribute_data-c.struct
type Cssm_db_record_attribute_data struct {
	DataRecordType      CSSM_DB_RECORDTYPE
	SemanticInformation uint32
	NumberOfAttributes  uint32
	AttributeData       CSSM_DB_ATTRIBUTE_DATA_PTR
}

// Cssm_db_record_attribute_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_record_attribute_info-c.struct
type Cssm_db_record_attribute_info struct {
	DataRecordType     CSSM_DB_RECORDTYPE
	NumberOfAttributes uint32
	AttributeInfo      CSSM_DB_ATTRIBUTE_INFO_PTR
}

// Cssm_db_record_index_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_record_index_info-c.struct
type Cssm_db_record_index_info struct {
	DataRecordType  CSSM_DB_RECORDTYPE
	NumberOfIndexes uint32
	IndexInfo       CSSM_DB_INDEX_INFO_PTR
}

// Cssm_db_schema_attribute_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_schema_attribute_info-c.struct
type Cssm_db_schema_attribute_info struct {
	AttributeId     uint32
	AttributeName   *byte
	AttributeNameID [2]uint64
	DataType        CSSM_DB_ATTRIBUTE_FORMAT
}

// Cssm_db_schema_index_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_schema_index_info-swift.struct
type Cssm_db_schema_index_info struct {
	AttributeId         uint32
	IndexId             uint32
	IndexType           CSSM_DB_INDEX_TYPE
	IndexedDataLocation CSSM_DB_INDEXED_DATA_LOCATION
}

// Cssm_db_unique_record
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_db_unique_record-c.struct
type Cssm_db_unique_record struct {
	RecordLocator    CSSM_DB_INDEX_INFO
	RecordIdentifier SecAsn1Item
}

// Cssm_dbinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_dbinfo-c.struct
type Cssm_dbinfo struct {
	NumberOfRecordTypes   uint32
	DefaultParsingModules CSSM_DB_PARSING_MODULE_INFO_PTR
	RecordAttributeNames  CSSM_DB_RECORD_ATTRIBUTE_INFO_PTR
	RecordIndexes         CSSM_DB_RECORD_INDEX_INFO_PTR
	IsLocal               CSSM_BOOL
	AccessPath            *byte
	Reserved              unsafe.Pointer
}

// Cssm_dl_db_handle
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_dl_db_handle-swift.struct
type Cssm_dl_db_handle struct {
	DLHandle CSSM_DL_HANDLE
	DBHandle CSSM_DB_HANDLE
}

// Cssm_dl_db_list
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_dl_db_list-c.struct
type Cssm_dl_db_list struct {
	NumHandles uint32
	DLDBHandle unsafe.Pointer
}

// Cssm_dl_pkcs11_attributes
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_dl_pkcs11_attributes
type Cssm_dl_pkcs11_attributes struct {
	DeviceAccessFlags uint32
}

// Cssm_encoded_cert
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_encoded_cert-c.struct
type Cssm_encoded_cert struct {
	CertType     CSSM_CERT_TYPE
	CertEncoding CSSM_CERT_ENCODING
	CertBlob     SecAsn1Item
}

// Cssm_encoded_crl
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_encoded_crl-c.struct
type Cssm_encoded_crl struct {
	CrlType     CSSM_CRL_TYPE
	CrlEncoding CSSM_CRL_ENCODING
	CrlBlob     SecAsn1Item
}

// Cssm_evidence
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_evidence-c.struct
type Cssm_evidence struct {
	EvidenceForm CSSM_EVIDENCE_FORM
	Evidence     unsafe.Pointer
}

// Cssm_field
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_field-c.struct
type Cssm_field struct {
	FieldOid   [2]uint64
	FieldValue SecAsn1Item
}

// Cssm_fieldgroup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_fieldgroup-c.struct
type Cssm_fieldgroup struct {
	NumberOfFields int32
	Fields         CSSM_FIELD_PTR
}

// Cssm_func_name_addr
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_func_name_addr-swift.struct
type Cssm_func_name_addr struct {
	Name CSSM_STRING
	// C: CSSM_PROC_ADDR (void (*)(void))
	Address uintptr
}

// Cssm_guid
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_guid-swift.struct
type Cssm_guid struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]uint8
}

// Cssm_kea_derive_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_kea_derive_params-c.struct
type Cssm_kea_derive_params struct {
	Rb SecAsn1Item
	Yb SecAsn1Item
}

// Cssm_key
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_key-c.struct
type Cssm_key struct {
	KeyHeader CSSM_KEYHEADER
	KeyData   SecAsn1Item
}

// Cssm_key_size
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_key_size-swift.struct
type Cssm_key_size struct {
	LogicalKeySizeInBits   uint32
	EffectiveKeySizeInBits uint32
}

// Cssm_keyheader
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_keyheader-c.struct
type Cssm_keyheader struct {
	HeaderVersion        CSSM_HEADERVERSION
	CspId                CSSM_GUID
	BlobType             CSSM_KEYBLOB_TYPE
	Format               CSSM_KEYBLOB_FORMAT
	AlgorithmId          CSSM_ALGORITHMS
	KeyClass             CSSM_KEYCLASS
	LogicalKeySizeInBits uint32
	KeyAttr              CSSM_KEYATTR_FLAGS
	KeyUsage             CSSM_KEYUSE
	StartDate            CSSM_DATE
	EndDate              CSSM_DATE
	WrapAlgorithmId      CSSM_ALGORITHMS
	WrapMode             CSSM_ENCRYPT_MODE
	Reserved             uint32
}

// Cssm_kr_name
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_kr_name-swift.struct
type Cssm_kr_name struct {
	Type   uint8
	Length uint8
	Name   *byte
}

// Cssm_kr_policy_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_kr_policy_info-c.struct
type Cssm_kr_policy_info struct {
	KrbNotAllowed   CSSM_BOOL
	NumberOfEntries uint32
	PolicyEntry     unsafe.Pointer
}

// Cssm_kr_policy_list_item
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_kr_policy_list_item-c.struct
type Cssm_kr_policy_list_item struct {
	Next         unsafe.Pointer
	AlgorithmId  CSSM_ALGORITHMS
	Mode         CSSM_ENCRYPT_MODE
	MaxKeyLength uint32
	MaxRounds    uint32
	WorkFactor   uint8
	PolicyFlags  CSSM_KR_POLICY_FLAGS
	AlgClass     CSSM_CONTEXT_TYPE
}

// Cssm_kr_profile
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_kr_profile-c.struct
type Cssm_kr_profile struct {
	UserName                 CSSM_KR_NAME
	UserCertificate          CSSM_CERTGROUP_PTR
	KRSCertChain             CSSM_CERTGROUP_PTR
	LE_KRANum                uint8
	LE_KRACertChainList      CSSM_CERTGROUP_PTR
	ENT_KRANum               uint8
	ENT_KRACertChainList     CSSM_CERTGROUP_PTR
	INDIV_KRANum             uint8
	INDIV_KRACertChainList   CSSM_CERTGROUP_PTR
	INDIV_AuthenticationInfo CSSM_DATA_PTR
	KRSPFlags                uint32
	KRSPExtensions           CSSM_DATA_PTR
}

// Cssm_kr_wrappedproductinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_kr_wrappedproductinfo
type Cssm_kr_wrappedproductinfo struct {
	StandardVersion     CSSM_VERSION
	StandardDescription CSSM_STRING
	ProductVersion      CSSM_VERSION
	ProductDescription  CSSM_STRING
	ProductVendor       CSSM_STRING
	ProductFlags        uint32
}

// Cssm_krsubservice
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_krsubservice-c.struct
type Cssm_krsubservice struct {
	SubServiceId   uint32
	Description    *byte
	WrappedProduct CSSM_KR_WRAPPEDPRODUCT_INFO
}

// Cssm_list
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_list-swift.struct
type Cssm_list struct {
	ListType CSSM_LIST_TYPE
	Head     CSSM_LIST_ELEMENT_PTR
	Tail     CSSM_LIST_ELEMENT_PTR
}

// Cssm_list_element
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_list_element-c.struct
type Cssm_list_element struct {
	Element     unsafe.Pointer
	ElementType CSSM_LIST_ELEMENT_TYPE
	NextElement *Cssm_list_element
	WordID      CSSM_WORDID_TYPE
	Sublist     CSSM_LIST
	Word        SecAsn1Item
}

// Cssm_manager_event_notification
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_manager_event_notification-c.struct
type Cssm_manager_event_notification struct {
	DestinationModuleManagerType CSSM_SERVICE_MASK
	SourceModuleManagerType      CSSM_SERVICE_MASK
	Event                        CSSM_MANAGER_EVENT_TYPES
	EventId                      uint32
	EventData                    SecAsn1Item
}

// Cssm_manager_registration_info
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_manager_registration_info-c.struct
type Cssm_manager_registration_info struct {
	// C: int (*)(unsigned int, unsigned int)
	Initialize uintptr
	// C: int (*)(void)
	Terminate uintptr
	// C: int (*)(struct cssm_state_funcs *)
	RegisterDispatchTable uintptr
	// C: int (*)(void)
	DeregisterDispatchTable uintptr
	// C: int (*)(const struct cssm_manager_event_notification *)
	EventNotifyManager uintptr
	// C: int (*)(struct cssm_func_name_addr *, unsigned int)
	RefreshFunctionTable uintptr
}

// Cssm_memory_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_memory_funcs-swift.struct
type Cssm_memory_funcs struct {
	// C: CSSM_MALLOC (void *(*)(unsigned long, void *))
	Malloc_func uintptr
	// C: CSSM_FREE (void (*)(void *, void *))
	Free_func uintptr
	// C: CSSM_REALLOC (void *(*)(void *, unsigned long, void *))
	Realloc_func uintptr
	// C: CSSM_CALLOC (void *(*)(unsigned int, unsigned long, void *))
	Calloc_func uintptr
	AllocRef    unsafe.Pointer
}

// Cssm_module_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_module_funcs-c.struct
type Cssm_module_funcs struct {
	ServiceType          CSSM_SERVICE_TYPE
	NumberOfServiceFuncs uint32
	ServiceFuncs         unsafe.Pointer
}

// Cssm_name_list
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_name_list-swift.struct
type Cssm_name_list struct {
	NumStrings uint32
	String     **byte
}

// Cssm_net_address
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_net_address-c.struct
type Cssm_net_address struct {
	AddressType CSSM_NET_ADDRESS_TYPE
	Address     SecAsn1Item
}

// Cssm_parsed_cert
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_parsed_cert-swift.struct
type Cssm_parsed_cert struct {
	CertType         CSSM_CERT_TYPE
	ParsedCertFormat CSSM_CERT_PARSE_FORMAT
	ParsedCert       unsafe.Pointer
}

// Cssm_parsed_crl
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_parsed_crl-swift.struct
type Cssm_parsed_crl struct {
	CrlType         CSSM_CRL_TYPE
	ParsedCrlFormat CSSM_CRL_PARSE_FORMAT
	ParsedCrl       unsafe.Pointer
}

// Cssm_pkcs1_oaep_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_pkcs1_oaep_params-c.struct
type Cssm_pkcs1_oaep_params struct {
	HashAlgorithm uint32
	HashParams    SecAsn1Item
	MGF           CSSM_PKCS_OAEP_MGF
	MGFParams     SecAsn1Item
	PSource       CSSM_PKCS_OAEP_PSOURCE
	PSourceParams SecAsn1Item
}

// Cssm_pkcs5_pbkdf1_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_pkcs5_pbkdf1_params-c.struct
type Cssm_pkcs5_pbkdf1_params struct {
	Passphrase SecAsn1Item
	InitVector SecAsn1Item
}

// Cssm_pkcs5_pbkdf2_params
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_pkcs5_pbkdf2_params-c.struct
type Cssm_pkcs5_pbkdf2_params struct {
	Passphrase           SecAsn1Item
	PseudoRandomFunction CSSM_PKCS5_PBKDF2_PRF
}

// Cssm_query
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_query-c.struct
type Cssm_query struct {
	RecordType             CSSM_DB_RECORDTYPE
	Conjunctive            CSSM_DB_CONJUNCTIVE
	NumSelectionPredicates uint32
	SelectionPredicate     CSSM_SELECTION_PREDICATE_PTR
	QueryLimits            CSSM_QUERY_LIMITS
	QueryFlags             CSSM_QUERY_FLAGS
}

// Cssm_query_limits
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_query_limits-c.struct
type Cssm_query_limits struct {
	TimeLimit uint32
	SizeLimit uint32
}

// Cssm_query_size_data
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_query_size_data-swift.struct
type Cssm_query_size_data struct {
	SizeInputBlock  uint32
	SizeOutputBlock uint32
}

// Cssm_range
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_range-swift.struct
type Cssm_range struct {
	Min uint32
	Max uint32
}

// Cssm_resource_control_context
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_resource_control_context-c.struct
type Cssm_resource_control_context struct {
	AccessCred      CSSM_ACCESS_CREDENTIALS_PTR
	InitialAclEntry CSSM_ACL_ENTRY_INPUT
}

// Cssm_sample
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_sample-c.struct
type Cssm_sample struct {
	TypedSample CSSM_LIST
	Verifier    unsafe.Pointer
}

// Cssm_samplegroup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_samplegroup-c.struct
type Cssm_samplegroup struct {
	NumberOfSamples uint32
	Samples         unsafe.Pointer
}

// Cssm_selection_predicate
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_selection_predicate-c.struct
type Cssm_selection_predicate struct {
	DbOperator CSSM_DB_OPERATOR
	Attribute  CSSM_DB_ATTRIBUTE_DATA
}

// Cssm_spi_ac_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_spi_ac_funcs-c.struct
type Cssm_spi_ac_funcs struct {
	// C: int (*)(long, const struct cssm_tuplegroup *, const struct cssm_tuplegroup *, unsigned int, const struct cssm_list *, const struct cssm_list *, const struct cssm_list *, struct cssm_tuplegroup *)
	AuthCompute uintptr
	// C: int (*)(long, long, long, unsigned long long, const struct cssm_dl_db_list *, unsigned int, const void *, void **)
	PassThrough uintptr
}

// Cssm_spi_cl_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_spi_cl_funcs-c.struct
type Cssm_spi_cl_funcs struct {
	// C: int (*)(long, unsigned int, const struct cssm_field *, struct cssm_data *)
	CertCreateTemplate uintptr
	// C: int (*)(long, const struct cssm_data *, unsigned int *, struct cssm_field **)
	CertGetAllTemplateFields uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, const struct cssm_field *, unsigned int, struct cssm_data *)
	CertSign uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, const struct cssm_data *, const struct cssm_field *, unsigned int)
	CertVerify uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *)
	CertVerifyWithKey uintptr
	// C: int (*)(long, const struct cssm_data *, const struct cssm_data *, long *, unsigned int *, struct cssm_data **)
	CertGetFirstFieldValue uintptr
	// C: int (*)(long, long, struct cssm_data **)
	CertGetNextFieldValue uintptr
	// C: int (*)(long, long)
	CertAbortQuery uintptr
	// C: int (*)(long, const struct cssm_data *, struct cssm_key **)
	CertGetKeyInfo uintptr
	// C: int (*)(long, const struct cssm_data *, unsigned int *, struct cssm_field **)
	CertGetAllFields uintptr
	// C: int (*)(long, unsigned int, struct cssm_field **)
	FreeFields uintptr
	// C: int (*)(long, const struct cssm_data *, struct cssm_data *)
	FreeFieldValue uintptr
	// C: int (*)(long, const struct cssm_data *, long *)
	CertCache uintptr
	// C: int (*)(long, long, const struct cssm_data *, long *, unsigned int *, struct cssm_data **)
	CertGetFirstCachedFieldValue uintptr
	// C: int (*)(long, long, struct cssm_data **)
	CertGetNextCachedFieldValue uintptr
	// C: int (*)(long, long)
	CertAbortCache uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_certgroup *, const struct cssm_cert_bundle_header *, struct cssm_data *)
	CertGroupToSignedBundle uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_cert_bundle *, const struct cssm_data *, struct cssm_certgroup **)
	CertGroupFromVerifiedBundle uintptr
	// C: int (*)(long, unsigned int *, struct cssm_data **)
	CertDescribeFormat uintptr
	// C: int (*)(long, unsigned int, const struct cssm_field *, struct cssm_data *)
	CrlCreateTemplate uintptr
	// C: int (*)(long, unsigned int, const struct cssm_field *, const struct cssm_data *, struct cssm_data *)
	CrlSetFields uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int, const struct cssm_field *, const struct cssm_data *, struct cssm_data *)
	CrlAddCert uintptr
	// C: int (*)(long, const struct cssm_data *, const struct cssm_data *, struct cssm_data *)
	CrlRemoveCert uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, const struct cssm_field *, unsigned int, struct cssm_data *)
	CrlSign uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, const struct cssm_data *, const struct cssm_field *, unsigned int)
	CrlVerify uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *)
	CrlVerifyWithKey uintptr
	// C: int (*)(long, const struct cssm_data *, const struct cssm_data *, int *)
	IsCertInCrl uintptr
	// C: int (*)(long, const struct cssm_data *, const struct cssm_data *, long *, unsigned int *, struct cssm_data **)
	CrlGetFirstFieldValue uintptr
	// C: int (*)(long, long, struct cssm_data **)
	CrlGetNextFieldValue uintptr
	// C: int (*)(long, long)
	CrlAbortQuery uintptr
	// C: int (*)(long, const struct cssm_data *, unsigned int *, struct cssm_field **)
	CrlGetAllFields uintptr
	// C: int (*)(long, const struct cssm_data *, long *)
	CrlCache uintptr
	// C: int (*)(long, const struct cssm_data *, long, int *, struct cssm_data *)
	IsCertInCachedCrl uintptr
	// C: int (*)(long, long, const struct cssm_data *, const struct cssm_data *, long *, unsigned int *, struct cssm_data **)
	CrlGetFirstCachedFieldValue uintptr
	// C: int (*)(long, long, struct cssm_data **)
	CrlGetNextCachedFieldValue uintptr
	// C: int (*)(long, long, const struct cssm_data *, unsigned int *, struct cssm_field **)
	CrlGetAllCachedRecordFields uintptr
	// C: int (*)(long, long)
	CrlAbortCache uintptr
	// C: int (*)(long, unsigned int *, struct cssm_data **)
	CrlDescribeFormat uintptr
	// C: int (*)(long, unsigned long long, unsigned int, const void *, void **)
	PassThrough uintptr
}

// Cssm_spi_csp_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_spi_csp_funcs-c.struct
type Cssm_spi_csp_funcs struct {
	// C: int (*)(long, const struct cssm_access_credentials *, const struct cssm_acl_edit *, const struct cssm_key *)
	ChangeKeyAcl uintptr
	// C: int (*)(long, const struct cssm_access_credentials *, const struct cssm_key *, const struct cssm_acl_owner_prototype *)
	ChangeKeyOwner uintptr
	// C: int (*)(long, const struct cssm_access_credentials *, const struct cssm_acl_edit *)
	ChangeLoginAcl uintptr
	// C: int (*)(long, const struct cssm_access_credentials *, const struct cssm_acl_owner_prototype *)
	ChangeLoginOwner uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, struct cssm_data *, unsigned int, unsigned long *, struct cssm_data *, unsigned long long)
	DecryptData uintptr
	// C: int (*)(long, unsigned long long, struct cssm_data *)
	DecryptDataFinal uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, unsigned long long)
	DecryptDataInit uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int, struct cssm_data *, unsigned int, unsigned long *)
	DecryptDataUpdate uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, struct cssm_data *, unsigned int, unsigned int, const struct cssm_data *, const struct cssm_resource_control_context *, struct cssm_key *)
	DeriveKey uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, struct cssm_data *)
	DigestData uintptr
	// C: int (*)(long, unsigned long long, unsigned long long)
	DigestDataClone uintptr
	// C: int (*)(long, unsigned long long, struct cssm_data *)
	DigestDataFinal uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *)
	DigestDataInit uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int)
	DigestDataUpdate uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, struct cssm_data *, unsigned int, unsigned long *, struct cssm_data *, unsigned long long)
	EncryptData uintptr
	// C: int (*)(long, unsigned long long, struct cssm_data *)
	EncryptDataFinal uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, unsigned long long)
	EncryptDataInit uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int, struct cssm_data *, unsigned int, unsigned long *)
	EncryptDataUpdate uintptr
	// C: int (*)(long, unsigned int, unsigned long long, const struct cssm_context *)
	EventNotify uintptr
	// C: int (*)(long, const struct cssm_access_credentials *, struct cssm_key *, int)
	FreeKey uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, unsigned int, struct cssm_data *, unsigned int *, struct cssm_context_attribute **)
	GenerateAlgorithmParams uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, unsigned int, unsigned int, const struct cssm_data *, const struct cssm_resource_control_context *, struct cssm_key *, unsigned long long)
	GenerateKey uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, unsigned int, unsigned int, const struct cssm_data *, struct cssm_key *, unsigned int, unsigned int, const struct cssm_data *, const struct cssm_resource_control_context *, struct cssm_key *, unsigned long long)
	GenerateKeyPair uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, struct cssm_data *)
	GenerateMac uintptr
	// C: int (*)(long, unsigned long long, struct cssm_data *)
	GenerateMacFinal uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *)
	GenerateMacInit uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int)
	GenerateMacUpdate uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, struct cssm_data *)
	GenerateRandom uintptr
	// C: int (*)(long, const struct cssm_key *, struct cssm_acl_owner_prototype *)
	GetKeyOwner uintptr
	// C: int (*)(long, struct cssm_acl_owner_prototype *)
	GetLoginOwner uintptr
	// C: int (*)(long, struct cssm_csp_operational_statistics *)
	GetOperationalStatistics uintptr
	// C: int (*)(long, unsigned int, struct cssm_data *)
	GetTimeValue uintptr
	// C: int (*)(long, const struct cssm_access_credentials *, const struct cssm_data *, const void *)
	Login uintptr
	// C: int (*)(long)
	Logout uintptr
	// C: int (*)(long, const struct cssm_key *, struct cssm_key *)
	ObtainPrivateKeyFromPublicKey uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, unsigned int, const void *, void **)
	PassThrough uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_key *, struct cssm_key_size *)
	QueryKeySizeInBits uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, int, unsigned int, struct cssm_query_size_data *)
	QuerySize uintptr
	// C: int (*)(long, struct cssm_data *)
	RetrieveCounter uintptr
	// C: int (*)(long, struct cssm_data *)
	RetrieveUniqueId uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, unsigned int, struct cssm_data *)
	SignData uintptr
	// C: int (*)(long, unsigned long long, struct cssm_data *)
	SignDataFinal uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *)
	SignDataInit uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int)
	SignDataUpdate uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_key *, const struct cssm_key *, unsigned int, unsigned int, const struct cssm_data *, const struct cssm_resource_control_context *, struct cssm_key *, struct cssm_data *, unsigned long long)
	UnwrapKey uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, unsigned int, const struct cssm_data *)
	VerifyData uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *)
	VerifyDataFinal uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *)
	VerifyDataInit uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int)
	VerifyDataUpdate uintptr
	// C: int (*)(long, const struct cssm_data *)
	VerifyDevice uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, const struct cssm_data *)
	VerifyMac uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *)
	VerifyMacFinal uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *)
	VerifyMacInit uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_data *, unsigned int)
	VerifyMacUpdate uintptr
	// C: int (*)(long, unsigned long long, const struct cssm_context *, const struct cssm_access_credentials *, const struct cssm_key *, const struct cssm_data *, struct cssm_key *, unsigned long long)
	WrapKey uintptr
}

// Cssm_spi_dl_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_spi_dl_funcs-c.struct
type Cssm_spi_dl_funcs struct {
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, const struct cssm_access_credentials *)
	Authenticate uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_access_credentials *, const struct cssm_acl_edit *)
	ChangeDbAcl uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_access_credentials *, const struct cssm_acl_owner_prototype *)
	ChangeDbOwner uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, const char *, unsigned int, const struct cssm_db_schema_attribute_info *, unsigned int, const struct cssm_db_schema_index_info *)
	CreateRelation uintptr
	// C: int (*)(struct cssm_dl_db_handle, long)
	DataAbortQuery uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_db_unique_record *)
	DataDelete uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_query *, long *, struct cssm_db_record_attribute_data *, struct cssm_data *, struct cssm_db_unique_record **)
	DataGetFirst uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_db_unique_record *, struct cssm_db_record_attribute_data *, struct cssm_data *)
	DataGetFromUniqueRecordId uintptr
	// C: int (*)(struct cssm_dl_db_handle, long, struct cssm_db_record_attribute_data *, struct cssm_data *, struct cssm_db_unique_record **)
	DataGetNext uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, const struct cssm_db_record_attribute_data *, const struct cssm_data *, struct cssm_db_unique_record **)
	DataInsert uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, struct cssm_db_unique_record *, const struct cssm_db_record_attribute_data *, const struct cssm_data *, unsigned int)
	DataModify uintptr
	// C: int (*)(struct cssm_dl_db_handle)
	DbClose uintptr
	// C: int (*)(long, const char *, const struct cssm_net_address *, const struct cssm_dbinfo *, unsigned int, const struct cssm_resource_control_context *, const void *, long *)
	DbCreate uintptr
	// C: int (*)(long, const char *, const struct cssm_net_address *, const struct cssm_access_credentials *)
	DbDelete uintptr
	// C: int (*)(long, const char *, const struct cssm_net_address *, unsigned int, const struct cssm_access_credentials *, const void *, long *)
	DbOpen uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int)
	DestroyRelation uintptr
	// C: int (*)(long, struct cssm_name_list *)
	FreeNameList uintptr
	// C: int (*)(struct cssm_dl_db_handle, struct cssm_db_unique_record *)
	FreeUniqueRecord uintptr
	// C: int (*)(struct cssm_dl_db_handle, char **)
	GetDbNameFromHandle uintptr
	// C: int (*)(long, struct cssm_name_list **)
	GetDbNames uintptr
	// C: int (*)(struct cssm_dl_db_handle, struct cssm_acl_owner_prototype *)
	GetDbOwner uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, const void *, void **)
	PassThrough uintptr
}

// Cssm_spi_kr_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_spi_kr_funcs-c.struct
type Cssm_spi_kr_funcs struct {
	// C: int (*)(unsigned int, unsigned long long, const struct cssm_context *, const struct cssm_data *, const struct cssm_access_credentials *, unsigned int, int *, long *)
	RegistrationRequest uintptr
	// C: int (*)(unsigned int, long, int *, struct cssm_kr_profile *)
	RegistrationRetrieve uintptr
	// C: int (*)(unsigned int, unsigned long long, const struct cssm_context *, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, struct cssm_data *)
	GenerateRecoveryFields uintptr
	// C: int (*)(unsigned int, unsigned long long, const struct cssm_context *, unsigned long long, const struct cssm_context *, const struct cssm_data *, unsigned int, const struct cssm_data *)
	ProcessRecoveryFields uintptr
	// C: int (*)(unsigned int, unsigned long long, const struct cssm_context *, const struct cssm_data *, const struct cssm_access_credentials *, int *, long *)
	RecoveryRequest uintptr
	// C: int (*)(unsigned int, long, int *, long *, unsigned int *)
	RecoveryRetrieve uintptr
	// C: int (*)(unsigned int, long, unsigned int, long, const struct cssm_resource_control_context *, unsigned int, struct cssm_key *, struct cssm_data *)
	GetRecoveredObject uintptr
	// C: int (*)(unsigned int, long)
	RecoveryRequestAbort uintptr
	// C: int (*)(unsigned int, unsigned long long, const struct cssm_context *, unsigned long long, const struct cssm_context *, unsigned int, const void *, void **)
	PassThrough uintptr
}

// Cssm_spi_tp_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_spi_tp_funcs-c.struct
type Cssm_spi_tp_funcs struct {
	// C: int (*)(long, const struct cssm_tp_authority_id *, unsigned int, const struct cssm_tp_request_set *, const struct cssm_tp_callerauth_context *, int *, struct cssm_data *)
	SubmitCredRequest uintptr
	// C: int (*)(long, const struct cssm_data *, const struct cssm_tp_callerauth_context *, int *, int *, struct cssm_tp_result_set **)
	RetrieveCredResult uintptr
	// C: int (*)(long, const struct cssm_data *, const struct cssm_tp_callerauth_context *, const struct cssm_tp_confirm_response *, const struct cssm_tp_authority_id *)
	ConfirmCredResult uintptr
	// C: int (*)(long, const struct cssm_data *, struct cssm_tp_confirm_response **, int *)
	ReceiveConfirmation uintptr
	// C: int (*)(long, const struct cssm_certgroup *, unsigned int, unsigned long long, long, const struct cssm_resource_control_context *)
	CertReclaimKey uintptr
	// C: int (*)(long, unsigned long long)
	CertReclaimAbort uintptr
	// C: int (*)(long, const struct cssm_tp_authority_id *, unsigned int, struct cssm_data *)
	FormRequest uintptr
	// C: int (*)(long, unsigned int, const struct cssm_data *, const struct cssm_tp_authority_id *, const struct cssm_tp_authority_id *, struct cssm_access_credentials *)
	FormSubmit uintptr
	// C: int (*)(long, long, long, const struct cssm_certgroup *, const struct cssm_tp_verify_context *, struct cssm_tp_verify_context_result *)
	CertGroupVerify uintptr
	// C: int (*)(long, long, unsigned int, const struct cssm_field *, struct cssm_data *)
	CertCreateTemplate uintptr
	// C: int (*)(long, long, const struct cssm_data *, unsigned int *, struct cssm_field **)
	CertGetAllTemplateFields uintptr
	// C: int (*)(long, long, unsigned long long, const struct cssm_data *, const struct cssm_certgroup *, const struct cssm_tp_verify_context *, struct cssm_tp_verify_context_result *, struct cssm_data *)
	CertSign uintptr
	// C: int (*)(long, long, long, const struct cssm_encoded_crl *, const struct cssm_certgroup *, const struct cssm_tp_verify_context *, struct cssm_tp_verify_context_result *)
	CrlVerify uintptr
	// C: int (*)(long, long, unsigned int, const struct cssm_field *, struct cssm_data *)
	CrlCreateTemplate uintptr
	// C: int (*)(long, long, long, const struct cssm_data *, const struct cssm_certgroup *, const struct cssm_certgroup *, const struct cssm_tp_verify_context *, struct cssm_tp_verify_context_result *, unsigned int, struct cssm_data *)
	CertRevoke uintptr
	// C: int (*)(long, long, long, const struct cssm_data *, const struct cssm_certgroup *, const struct cssm_certgroup *, const struct cssm_tp_verify_context *, struct cssm_tp_verify_context_result *, struct cssm_data *)
	CertRemoveFromCrlTemplate uintptr
	// C: int (*)(long, long, unsigned long long, const struct cssm_encoded_crl *, const struct cssm_certgroup *, const struct cssm_tp_verify_context *, struct cssm_tp_verify_context_result *, struct cssm_data *)
	CrlSign uintptr
	// C: int (*)(long, long, long, const struct cssm_encoded_crl *, const struct cssm_certgroup *, const struct cssm_tp_verify_context *, struct cssm_tp_verify_context_result *)
	ApplyCrlToDb uintptr
	// C: int (*)(long, long, long, const struct cssm_dl_db_list *, const void *, const struct cssm_certgroup *, struct cssm_certgroup **)
	CertGroupConstruct uintptr
	// C: int (*)(long, long, const struct cssm_dl_db_list *, const struct cssm_certgroup *, struct cssm_certgroup **)
	CertGroupPrune uintptr
	// C: int (*)(long, long, const struct cssm_certgroup *, struct cssm_tuplegroup **)
	CertGroupToTupleGroup uintptr
	// C: int (*)(long, long, const struct cssm_tuplegroup *, struct cssm_certgroup **)
	TupleGroupToCertGroup uintptr
	// C: int (*)(long, long, unsigned long long, const struct cssm_dl_db_list *, unsigned int, const void *, void **)
	PassThrough uintptr
}

// Cssm_state_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_state_funcs-c.struct
type Cssm_state_funcs struct {
	// C: int (*)(long, unsigned int, void **, struct cssm_guid *, int *)
	Cssm_GetAttachFunctions uintptr
	// C: int (*)(long)
	Cssm_ReleaseAttachFunctions uintptr
	// C: int (*)(long, struct cssm_upcalls *)
	Cssm_GetAppMemoryFunctions uintptr
	// C: int (*)(long, void (*)(void), void (*)(void), unsigned long long, unsigned long long *, unsigned int, int *)
	Cssm_IsFuncCallValid uintptr
	// C: int (*)(const struct cssm_guid *)
	Cssm_DeregisterManagerServices uintptr
	// C: int (*)(const struct cssm_manager_event_notification *)
	Cssm_DeliverModuleManagerEvent uintptr
}

// Cssm_subservice_uid
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_subservice_uid-c.struct
type Cssm_subservice_uid struct {
	Guid           CSSM_GUID
	Version        CSSM_VERSION
	SubserviceId   uint32
	SubserviceType CSSM_SERVICE_TYPE
}

// Cssm_tp_authority_id
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_authority_id-c.struct
type Cssm_tp_authority_id struct {
	AuthorityCert     unsafe.Pointer
	AuthorityLocation CSSM_NET_ADDRESS_PTR
}

// Cssm_tp_callerauth_context
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_callerauth_context-c.struct
type Cssm_tp_callerauth_context struct {
	Policy              CSSM_TP_POLICYINFO
	VerifyTime          CSSM_TIMESTRING
	VerificationAbortOn CSSM_TP_STOP_ON
	// C: CSSM_TP_VERIFICATION_RESULTS_CALLBACK (int (*)(long, void *, struct cssm_data *))
	CallbackWithVerifiedCert uintptr
	NumberOfAnchorCerts      uint32
	AnchorCerts              CSSM_DATA_PTR
	DBList                   CSSM_DL_DB_LIST_PTR
	CallerCredentials        CSSM_ACCESS_CREDENTIALS_PTR
}

// Cssm_tp_certchange_input
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certchange_input-c.struct
type Cssm_tp_certchange_input struct {
	Action            CSSM_TP_CERTCHANGE_ACTION
	Reason            CSSM_TP_CERTCHANGE_REASON
	CLHandle          CSSM_CL_HANDLE
	Cert              CSSM_DATA_PTR
	ChangeInfo        CSSM_FIELD_PTR
	StartTime         CSSM_TIMESTRING
	CallerCredentials CSSM_ACCESS_CREDENTIALS_PTR
}

// Cssm_tp_certchange_output
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certchange_output-c.struct
type Cssm_tp_certchange_output struct {
	ActionStatus CSSM_TP_CERTCHANGE_STATUS
	RevokeInfo   CSSM_FIELD
}

// Cssm_tp_certissue_input
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certissue_input-c.struct
type Cssm_tp_certissue_input struct {
	CSPSubserviceUid        CSSM_SUBSERVICE_UID
	CLHandle                CSSM_CL_HANDLE
	NumberOfTemplateFields  uint32
	SubjectCertFields       CSSM_FIELD_PTR
	MoreServiceRequests     CSSM_TP_SERVICES
	NumberOfServiceControls uint32
	ServiceControls         CSSM_FIELD_PTR
	UserCredentials         CSSM_ACCESS_CREDENTIALS_PTR
}

// Cssm_tp_certissue_output
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certissue_output-c.struct
type Cssm_tp_certissue_output struct {
	IssueStatus              CSSM_TP_CERTISSUE_STATUS
	CertGroup                CSSM_CERTGROUP_PTR
	PerformedServiceRequests CSSM_TP_SERVICES
}

// Cssm_tp_certnotarize_input
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certnotarize_input-c.struct
type Cssm_tp_certnotarize_input struct {
	CLHandle                CSSM_CL_HANDLE
	NumberOfFields          uint32
	MoreFields              CSSM_FIELD_PTR
	SignScope               CSSM_FIELD_PTR
	ScopeSize               uint32
	MoreServiceRequests     CSSM_TP_SERVICES
	NumberOfServiceControls uint32
	ServiceControls         CSSM_FIELD_PTR
	UserCredentials         CSSM_ACCESS_CREDENTIALS_PTR
}

// Cssm_tp_certnotarize_output
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certnotarize_output-c.struct
type Cssm_tp_certnotarize_output struct {
	NotarizeStatus           CSSM_TP_CERTNOTARIZE_STATUS
	NotarizedCertGroup       CSSM_CERTGROUP_PTR
	PerformedServiceRequests CSSM_TP_SERVICES
}

// Cssm_tp_certreclaim_input
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certreclaim_input-c.struct
type Cssm_tp_certreclaim_input struct {
	CLHandle                CSSM_CL_HANDLE
	NumberOfSelectionFields uint32
	SelectionFields         CSSM_FIELD_PTR
	UserCredentials         CSSM_ACCESS_CREDENTIALS_PTR
}

// Cssm_tp_certreclaim_output
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certreclaim_output-c.struct
type Cssm_tp_certreclaim_output struct {
	ReclaimStatus      CSSM_TP_CERTRECLAIM_STATUS
	ReclaimedCertGroup CSSM_CERTGROUP_PTR
	KeyCacheHandle     CSSM_LONG_HANDLE
}

// Cssm_tp_certverify_input
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certverify_input-c.struct
type Cssm_tp_certverify_input struct {
	CLHandle      CSSM_CL_HANDLE
	Cert          CSSM_DATA_PTR
	VerifyContext CSSM_TP_VERIFY_CONTEXT_PTR
}

// Cssm_tp_certverify_output
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_certverify_output-c.struct
type Cssm_tp_certverify_output struct {
	VerifyStatus     CSSM_TP_CERTVERIFY_STATUS
	NumberOfEvidence uint32
	Evidence         CSSM_EVIDENCE_PTR
}

// Cssm_tp_confirm_response
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_confirm_response-c.struct
type Cssm_tp_confirm_response struct {
	NumberOfResponses uint32
	Responses         CSSM_TP_CONFIRM_STATUS_PTR
}

// Cssm_tp_crlissue_input
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_crlissue_input-c.struct
type Cssm_tp_crlissue_input struct {
	CLHandle          CSSM_CL_HANDLE
	CrlIdentifier     uint32
	CrlThisTime       CSSM_TIMESTRING
	PolicyIdentifier  CSSM_FIELD_PTR
	CallerCredentials CSSM_ACCESS_CREDENTIALS_PTR
}

// Cssm_tp_crlissue_output
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_crlissue_output-c.struct
type Cssm_tp_crlissue_output struct {
	IssueStatus CSSM_TP_CRLISSUE_STATUS
	Crl         CSSM_ENCODED_CRL_PTR
	CrlNextTime CSSM_TIMESTRING
}

// Cssm_tp_policyinfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_policyinfo-c.struct
type Cssm_tp_policyinfo struct {
	NumberOfPolicyIds uint32
	PolicyIds         CSSM_FIELD_PTR
	PolicyControl     unsafe.Pointer
}

// Cssm_tp_request_set
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_request_set-c.struct
type Cssm_tp_request_set struct {
	NumberOfRequests uint32
	Requests         unsafe.Pointer
}

// Cssm_tp_result_set
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_result_set-swift.struct
type Cssm_tp_result_set struct {
	NumberOfResults uint32
	Results         unsafe.Pointer
}

// Cssm_tp_verify_context
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_verify_context-c.struct
type Cssm_tp_verify_context struct {
	Action     CSSM_TP_ACTION
	ActionData SecAsn1Item
	Crls       CSSM_CRLGROUP
	Cred       CSSM_TP_CALLERAUTH_CONTEXT_PTR
}

// Cssm_tp_verify_context_result
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tp_verify_context_result-c.struct
type Cssm_tp_verify_context_result struct {
	NumberOfEvidences uint32
	Evidence          CSSM_EVIDENCE_PTR
}

// Cssm_tuplegroup
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_tuplegroup-c.struct
type Cssm_tuplegroup struct {
	NumberOfTuples uint32
	Tuples         CSSM_TUPLE_PTR
}

// Cssm_upcalls
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_upcalls-c.struct
type Cssm_upcalls struct {
	// C: CSSM_UPCALLS_MALLOC (void *(*)(long, unsigned long))
	Malloc_func uintptr
	// C: CSSM_UPCALLS_FREE (void (*)(long, void *))
	Free_func uintptr
	// C: CSSM_UPCALLS_REALLOC (void *(*)(long, void *, unsigned long))
	Realloc_func uintptr
	// C: CSSM_UPCALLS_CALLOC (void *(*)(long, unsigned long, unsigned long))
	Calloc_func uintptr
	// C: int (*)(unsigned long long, long *)
	CcToHandle_func uintptr
	// C: int (*)(long, struct cssm_guid *, struct cssm_version *, unsigned int *, unsigned int *, unsigned int *, unsigned int *, struct cssm_memory_funcs *, struct cssm_func_name_addr *, unsigned int)
	GetModuleInfo_func uintptr
}

// Cssm_version
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_version-swift.struct
type Cssm_version struct {
	Major uint32
	Minor uint32
}

// Cssm_x509_extension
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_extension-c.struct
type Cssm_x509_extension struct {
	ExtnId   [2]uint64
	Critical CSSM_BOOL
	Format   CSSM_X509EXT_DATA_FORMAT
	Value    unsafe.Pointer
	BERvalue SecAsn1Item
}

// Cssm_x509_extensionTagAndValue
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_extensionTagAndValue
type Cssm_x509_extensionTagAndValue struct {
	Type  CSSM_BER_TAG
	Value SecAsn1Item
}

// Cssm_x509_extensions
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_extensions-c.struct
type Cssm_x509_extensions struct {
	NumberOfExtensions uint32
	Extensions         CSSM_X509_EXTENSION_PTR
}

// Cssm_x509_name
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_name-c.struct
type Cssm_x509_name struct {
	NumberOfRDNs              uint32
	RelativeDistinguishedName CSSM_X509_RDN_PTR
}

// Cssm_x509_rdn
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_rdn-c.struct
type Cssm_x509_rdn struct {
	NumberOfPairs         uint32
	AttributeTypeAndValue CSSM_X509_TYPE_VALUE_PAIR_PTR
}

// Cssm_x509_revoked_cert_entry
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_revoked_cert_entry-c.struct
type Cssm_x509_revoked_cert_entry struct {
	CertificateSerialNumber SecAsn1Item
	RevocationDate          CSSM_X509_TIME
	Extensions              CSSM_X509_EXTENSIONS
}

// Cssm_x509_revoked_cert_list
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_revoked_cert_list-c.struct
type Cssm_x509_revoked_cert_list struct {
	NumberOfRevokedCertEntries uint32
	RevokedCertEntry           CSSM_X509_REVOKED_CERT_ENTRY_PTR
}

// Cssm_x509_signature
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_signature-c.struct
type Cssm_x509_signature struct {
	AlgorithmIdentifier SecAsn1AlgId
	Encrypted           SecAsn1Item
}

// Cssm_x509_signed_certificate
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_signed_certificate-c.struct
type Cssm_x509_signed_certificate struct {
	Certificate CSSM_X509_TBS_CERTIFICATE
	Signature   CSSM_X509_SIGNATURE
}

// Cssm_x509_signed_crl
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_signed_crl-c.struct
type Cssm_x509_signed_crl struct {
	TbsCertList CSSM_X509_TBS_CERTLIST
	Signature   CSSM_X509_SIGNATURE
}

// Cssm_x509_tbs_certificate
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_tbs_certificate-c.struct
type Cssm_x509_tbs_certificate struct {
	Version                 SecAsn1Item
	SerialNumber            SecAsn1Item
	Signature               SecAsn1AlgId
	Issuer                  CSSM_X509_NAME
	Validity                CSSM_X509_VALIDITY
	Subject                 CSSM_X509_NAME
	SubjectPublicKeyInfo    SecAsn1PubKeyInfo
	IssuerUniqueIdentifier  SecAsn1Item
	SubjectUniqueIdentifier SecAsn1Item
	Extensions              CSSM_X509_EXTENSIONS
}

// Cssm_x509_tbs_certlist
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_tbs_certlist-c.struct
type Cssm_x509_tbs_certlist struct {
	Version             SecAsn1Item
	Signature           SecAsn1AlgId
	Issuer              CSSM_X509_NAME
	ThisUpdate          CSSM_X509_TIME
	NextUpdate          CSSM_X509_TIME
	RevokedCertificates CSSM_X509_REVOKED_CERT_LIST_PTR
	Extensions          CSSM_X509_EXTENSIONS
}

// Cssm_x509_time
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_time-c.struct
type Cssm_x509_time struct {
	TimeType CSSM_BER_TAG
	Time     SecAsn1Item
}

// Cssm_x509_type_value_pair
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509_type_value_pair-c.struct
type Cssm_x509_type_value_pair struct {
	Type      [2]uint64
	ValueType CSSM_BER_TAG
	Value     SecAsn1Item
}

// Cssm_x509ext_basicConstraints
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509ext_basicConstraints-c.struct
type Cssm_x509ext_basicConstraints struct {
	CA                       CSSM_BOOL
	PathLenConstraintPresent CSSM_X509_OPTION
	PathLenConstraint        uint32
}

// Cssm_x509ext_pair
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509ext_pair-c.struct
type Cssm_x509ext_pair struct {
	TagAndValue CSSM_X509EXT_TAGandVALUE
	ParsedValue unsafe.Pointer
}

// Cssm_x509ext_policyInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509ext_policyInfo-c.struct
type Cssm_x509ext_policyInfo struct {
	PolicyIdentifier [2]uint64
	PolicyQualifiers CSSM_X509EXT_POLICYQUALIFIERS
}

// Cssm_x509ext_policyQualifierInfo
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509ext_policyQualifierInfo-c.struct
type Cssm_x509ext_policyQualifierInfo struct {
	PolicyQualifierId [2]uint64
	Value             SecAsn1Item
}

// Cssm_x509ext_policyQualifiers
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/cssm_x509ext_policyQualifiers-c.struct
type Cssm_x509ext_policyQualifiers struct {
	NumberOfPolicyQualifiers uint32
	PolicyQualifier          unsafe.Pointer
}

// Mds_funcs
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/mds_funcs-c.struct
type Mds_funcs struct {
	// C: int (*)(long, const char *, const struct cssm_net_address *, unsigned int, const struct cssm_access_credentials *, const void *, long *)
	DbOpen uintptr
	// C: int (*)(struct cssm_dl_db_handle)
	DbClose uintptr
	// C: int (*)(long, struct cssm_name_list **)
	GetDbNames uintptr
	// C: int (*)(struct cssm_dl_db_handle, char **)
	GetDbNameFromHandle uintptr
	// C: int (*)(long, struct cssm_name_list *)
	FreeNameList uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, const struct cssm_db_record_attribute_data *, const struct cssm_data *, struct cssm_db_unique_record **)
	DataInsert uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_db_unique_record *)
	DataDelete uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, struct cssm_db_unique_record *, const struct cssm_db_record_attribute_data *, const struct cssm_data *, unsigned int)
	DataModify uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_query *, long *, struct cssm_db_record_attribute_data *, struct cssm_data *, struct cssm_db_unique_record **)
	DataGetFirst uintptr
	// C: int (*)(struct cssm_dl_db_handle, long, struct cssm_db_record_attribute_data *, struct cssm_data *, struct cssm_db_unique_record **)
	DataGetNext uintptr
	// C: int (*)(struct cssm_dl_db_handle, long)
	DataAbortQuery uintptr
	// C: int (*)(struct cssm_dl_db_handle, const struct cssm_db_unique_record *, struct cssm_db_record_attribute_data *, struct cssm_data *)
	DataGetFromUniqueRecordId uintptr
	// C: int (*)(struct cssm_dl_db_handle, struct cssm_db_unique_record *)
	FreeUniqueRecord uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int, const char *, unsigned int, const struct cssm_db_schema_attribute_info *, unsigned int, const struct cssm_db_schema_index_info *)
	CreateRelation uintptr
	// C: int (*)(struct cssm_dl_db_handle, unsigned int)
	DestroyRelation uintptr
}

// X509_validity
//
// [Full Topic]
// [Full Topic]: https://developer.apple.com/documentation/Security/x509_validity
type X509_validity struct {
	NotBefore CSSM_X509_TIME
	NotAfter  CSSM_X509_TIME
}
