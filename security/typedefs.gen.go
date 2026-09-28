// Code generated from Apple documentation. DO NOT EDIT.

package security

import (
	"unsafe"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// AuthorizationAsyncCallback is a block used as a callback for the asynchronous version of copying authorization rights.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationAsyncCallback
type AuthorizationAsyncCallback = func(err int32, blockAuthorizedRights *AuthorizationItemSet)

// AuthorizationEngineRef is handle passed from the authorization engine to an instance of a mechanism in a plug-in.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationEngineRef
type AuthorizationEngineRef uintptr

// AuthorizationEnvironment is an authorization item set designated to hold environment information relevant to authorization decisions.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationEnvironment
type AuthorizationEnvironment = AuthorizationItemSet

// AuthorizationMechanismId is the mechanism ID specified in the authorization policy database is passed to the plug-in to create the appropriate mechanism.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationMechanismId
type AuthorizationMechanismId = unsafe.Pointer

// AuthorizationMechanismRef is a handle passed by the plug-in to the authorization engine when creating an instance of a mechanism.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationMechanismRef
type AuthorizationMechanismRef = unsafe.Pointer

// AuthorizationPluginId is an unused identifier for a plug-in.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationPluginId
type AuthorizationPluginId = unsafe.Pointer

// AuthorizationPluginRef is a handle passed by the plug-in to the authorization engine when the plug-in is initiated.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationPluginRef
type AuthorizationPluginRef = unsafe.Pointer

// AuthorizationRef is a pointer to an opaque authorization reference structure.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationRef
type AuthorizationRef uintptr

// AuthorizationRights is an authorization item set designated to represent a set of rights.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationRights
type AuthorizationRights = AuthorizationItemSet

// AuthorizationSessionId is a unique value for an authorization session, provided by the authorization engine.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationSessionId
type AuthorizationSessionId = unsafe.Pointer

// AuthorizationString is a zero-terminated string in UTF-8 encoding.
//
// See: https://developer.apple.com/documentation/Security/AuthorizationString
type AuthorizationString = *byte

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CE_CrlDistReasonFlags
type CE_CrlDistReasonFlags = uint8

// See: https://developer.apple.com/documentation/Security/CE_CrlNumber
type CE_CrlNumber = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CE_CrlReason
type CE_CrlReason = uint32

// See: https://developer.apple.com/documentation/Security/CE_DeltaCrl
type CE_DeltaCrl = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CE_InhibitAnyPolicy
type CE_InhibitAnyPolicy = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CE_KeyUsage
type CE_KeyUsage = uint16

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CE_NameRegistrationAuthorities
type CE_NameRegistrationAuthorities = CE_GeneralNames

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CE_NetscapeCertType
type CE_NetscapeCertType = uint16

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CE_SubjectKeyID
type CE_SubjectKeyID = Cssm_data

// CMSDecoderRef is an opaque reference to a CMS decoder object.
//
// See: https://developer.apple.com/documentation/Security/CMSDecoder
type CMSDecoderRef uintptr

// CMSEncoderRef is opaque reference to a CMS encoder object.
//
// See: https://developer.apple.com/documentation/Security/CMSEncoder
type CMSEncoderRef uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACCESS_CREDENTIALS-c.typealias
type CSSM_ACCESS_CREDENTIALS = Cssm_access_credentials

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACCESS_CREDENTIALS_PTR
type CSSM_ACCESS_CREDENTIALS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_ACL_AUTHORIZATION_TAG
type CSSM_ACL_AUTHORIZATION_TAG = int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_EDIT-c.typealias
type CSSM_ACL_EDIT = Cssm_acl_edit

// See: https://developer.apple.com/documentation/Security/CSSM_ACL_EDIT_MODE
type CSSM_ACL_EDIT_MODE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_EDIT_PTR
type CSSM_ACL_EDIT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_ENTRY_INFO-c.typealias
type CSSM_ACL_ENTRY_INFO = Cssm_acl_entry_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_ENTRY_INFO_PTR
type CSSM_ACL_ENTRY_INFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_ENTRY_INPUT-c.typealias
type CSSM_ACL_ENTRY_INPUT = Cssm_acl_entry_input

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_ENTRY_INPUT_PTR
type CSSM_ACL_ENTRY_INPUT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_ENTRY_PROTOTYPE-c.typealias
type CSSM_ACL_ENTRY_PROTOTYPE = Cssm_acl_entry_prototype

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_ENTRY_PROTOTYPE_PTR
type CSSM_ACL_ENTRY_PROTOTYPE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_ACL_HANDLE
type CSSM_ACL_HANDLE = int

// See: https://developer.apple.com/documentation/Security/CSSM_ACL_KEYCHAIN_PROMPT_SELECTOR-swift.typealias
type CSSM_ACL_KEYCHAIN_PROMPT_SELECTOR = Cssm_acl_keychain_prompt_selector

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_OWNER_PROTOTYPE-c.typealias
type CSSM_ACL_OWNER_PROTOTYPE = Cssm_acl_owner_prototype

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_OWNER_PROTOTYPE_PTR
type CSSM_ACL_OWNER_PROTOTYPE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_ACL_PREAUTH_TRACKING_STATE
type CSSM_ACL_PREAUTH_TRACKING_STATE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_ACL_PROCESS_SUBJECT_SELECTOR-swift.typealias
type CSSM_ACL_PROCESS_SUBJECT_SELECTOR = Cssm_acl_process_subject_selector

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_SUBJECT_CALLBACK
type CSSM_ACL_SUBJECT_CALLBACK = func(CSSM_LIST_PTR, CSSM_LIST_PTR, unsafe.Pointer, CSSM_MEMORY_FUNCS_PTR) int32

// See: https://developer.apple.com/documentation/Security/CSSM_ACL_SUBJECT_TYPE
type CSSM_ACL_SUBJECT_TYPE = int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_VALIDITY_PERIOD-c.typealias
type CSSM_ACL_VALIDITY_PERIOD = Cssm_acl_validity_period

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ACL_VALIDITY_PERIOD_PTR
type CSSM_ACL_VALIDITY_PERIOD_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_AC_HANDLE
type CSSM_AC_HANDLE = int

// See: https://developer.apple.com/documentation/Security/CSSM_ALGORITHMS
type CSSM_ALGORITHMS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_API_MEMORY_FUNCS
// CSSM_API_MEMORY_FUNCS is opaque storage with the size and alignment C gives CSSM_API_MEMORY_FUNCS:
// 40 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 40 into.
type CSSM_API_MEMORY_FUNCS [5]uint64

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_API_MEMORY_FUNCS_PTR
type CSSM_API_MEMORY_FUNCS_PTR = unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_API_ModuleEventHandler
type CSSM_API_ModuleEventHandler = func(CSSM_GUID_PTR, unsafe.Pointer, uint32, uint32, uint32) int32

// See: https://developer.apple.com/documentation/Security/CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS-swift.typealias
type CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS = Cssm_applecspdl_db_change_password_parameters

// See: https://developer.apple.com/documentation/Security/CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS_PTR
type CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS-swift.typealias
type CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS = Cssm_applecspdl_db_is_locked_parameters

// See: https://developer.apple.com/documentation/Security/CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS_PTR
type CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS-swift.typealias
type CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS = Cssm_applecspdl_db_settings_parameters

// See: https://developer.apple.com/documentation/Security/CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS_PTR
type CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_APPLEDL_OPEN_PARAMETERS-swift.typealias
type CSSM_APPLEDL_OPEN_PARAMETERS = Cssm_appledl_open_parameters

// See: https://developer.apple.com/documentation/Security/CSSM_APPLEDL_OPEN_PARAMETERS_PTR
type CSSM_APPLEDL_OPEN_PARAMETERS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_ACTION_FLAGS
type CSSM_APPLE_TP_ACTION_FLAGS = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_APPLE_TP_CRL_OPT_FLAGS
type CSSM_APPLE_TP_CRL_OPT_FLAGS = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_ATTACH_FLAGS
type CSSM_ATTACH_FLAGS = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_ATTRIBUTE_TYPE
type CSSM_ATTRIBUTE_TYPE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_AUTHORIZATIONGROUP-c.typealias
type CSSM_AUTHORIZATIONGROUP = Cssm_authorizationgroup

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_AUTHORIZATIONGROUP_PTR
type CSSM_AUTHORIZATIONGROUP_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_BASE_CERTS-c.typealias
type CSSM_BASE_CERTS = Cssm_base_certs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_BASE_CERTS_PTR
type CSSM_BASE_CERTS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_BER_TAG
type CSSM_BER_TAG = uint8

// See: https://developer.apple.com/documentation/Security/CSSM_BITMASK
type CSSM_BITMASK = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_BOOL
type CSSM_BOOL = int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CALLBACK
type CSSM_CALLBACK = func(uintptr, unsafe.Pointer) int32

// See: https://developer.apple.com/documentation/Security/CSSM_CALLOC
type CSSM_CALLOC = func(uint32, uint, unsafe.Pointer) unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_CC_HANDLE
type CSSM_CC_HANDLE = uint64

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERTGROUP-c.typealias
type CSSM_CERTGROUP = Cssm_certgroup

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERTGROUP_PTR
type CSSM_CERTGROUP_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CERTGROUP_TYPE
type CSSM_CERTGROUP_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CERTGROUP_TYPE_PTR
type CSSM_CERTGROUP_TYPE_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERT_BUNDLE-c.typealias
type CSSM_CERT_BUNDLE = Cssm_cert_bundle

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_BUNDLE_ENCODING
type CSSM_CERT_BUNDLE_ENCODING = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERT_BUNDLE_HEADER-c.typealias
type CSSM_CERT_BUNDLE_HEADER = Cssm_cert_bundle_header

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERT_BUNDLE_HEADER_PTR
type CSSM_CERT_BUNDLE_HEADER_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERT_BUNDLE_PTR
type CSSM_CERT_BUNDLE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_BUNDLE_TYPE
type CSSM_CERT_BUNDLE_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_ENCODING
type CSSM_CERT_ENCODING = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_ENCODING_PTR
type CSSM_CERT_ENCODING_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERT_PAIR-c.typealias
type CSSM_CERT_PAIR = Cssm_cert_pair

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CERT_PAIR_PTR
type CSSM_CERT_PAIR_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_PARSE_FORMAT
type CSSM_CERT_PARSE_FORMAT = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_PARSE_FORMAT_PTR
type CSSM_CERT_PARSE_FORMAT_PTR = *uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_TYPE
type CSSM_CERT_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CERT_TYPE_PTR
type CSSM_CERT_TYPE_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CHALLENGE_CALLBACK
type CSSM_CHALLENGE_CALLBACK = func(CSSM_LIST_PTR, CSSM_SAMPLEGROUP_PTR, unsafe.Pointer, CSSM_MEMORY_FUNCS_PTR) int32

// See: https://developer.apple.com/documentation/Security/CSSM_CL_HANDLE
type CSSM_CL_HANDLE = int

// See: https://developer.apple.com/documentation/Security/CSSM_CL_TEMPLATE_TYPE
type CSSM_CL_TEMPLATE_TYPE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CONTEXT-c.typealias
type CSSM_CONTEXT = Cssm_context

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CONTEXT_ATTRIBUTE-c.typealias
type CSSM_CONTEXT_ATTRIBUTE = Cssm_context_attribute

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CONTEXT_ATTRIBUTE_PTR
type CSSM_CONTEXT_ATTRIBUTE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CONTEXT_EVENT
type CSSM_CONTEXT_EVENT = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CONTEXT_PTR
type CSSM_CONTEXT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CONTEXT_TYPE
type CSSM_CONTEXT_TYPE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CRLGROUP-c.typealias
type CSSM_CRLGROUP = Cssm_crlgroup

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CRLGROUP_PTR
type CSSM_CRLGROUP_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CRLGROUP_TYPE
type CSSM_CRLGROUP_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CRLGROUP_TYPE_PTR
type CSSM_CRLGROUP_TYPE_PTR = *uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CRL_ENCODING
type CSSM_CRL_ENCODING = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CRL_ENCODING_PTR
type CSSM_CRL_ENCODING_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CRL_PAIR-c.typealias
type CSSM_CRL_PAIR = Cssm_crl_pair

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CRL_PAIR_PTR
type CSSM_CRL_PAIR_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CRL_PARSE_FORMAT
type CSSM_CRL_PARSE_FORMAT = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CRL_PARSE_FORMAT_PTR
type CSSM_CRL_PARSE_FORMAT_PTR = *uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CRL_TYPE
type CSSM_CRL_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CRL_TYPE_PTR
type CSSM_CRL_TYPE_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CRYPTO_DATA-c.typealias
type CSSM_CRYPTO_DATA = Cssm_crypto_data

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CRYPTO_DATA_PTR
type CSSM_CRYPTO_DATA_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CSPTYPE
type CSSM_CSPTYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CSP_FLAGS
type CSSM_CSP_FLAGS = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_CSP_HANDLE
type CSSM_CSP_HANDLE = int

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CSP_OPERATIONAL_STATISTICS-c.typealias
type CSSM_CSP_OPERATIONAL_STATISTICS = Cssm_csp_operational_statistics

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_CSP_OPERATIONAL_STATISTICS_PTR
type CSSM_CSP_OPERATIONAL_STATISTICS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_CSP_READER_FLAGS
type CSSM_CSP_READER_FLAGS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DATA_PTR
type CSSM_DATA_PTR = unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DATE-c.typealias
type CSSM_DATE = Cssm_date

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DATE_PTR
type CSSM_DATE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DBINFO-c.typealias
type CSSM_DBINFO = Cssm_dbinfo

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DBINFO_PTR
type CSSM_DBINFO_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DB_ACCESS_TYPE
type CSSM_DB_ACCESS_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_ACCESS_TYPE_PTR
type CSSM_DB_ACCESS_TYPE_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_DATA-c.typealias
type CSSM_DB_ATTRIBUTE_DATA = Cssm_db_attribute_data

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_DATA_PTR
type CSSM_DB_ATTRIBUTE_DATA_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_FORMAT
type CSSM_DB_ATTRIBUTE_FORMAT = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_FORMAT_PTR
type CSSM_DB_ATTRIBUTE_FORMAT_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_INFO-c.typealias
type CSSM_DB_ATTRIBUTE_INFO = Cssm_db_attribute_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_INFO_PTR
type CSSM_DB_ATTRIBUTE_INFO_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_NAME_FORMAT
type CSSM_DB_ATTRIBUTE_NAME_FORMAT = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_ATTRIBUTE_NAME_FORMAT_PTR
type CSSM_DB_ATTRIBUTE_NAME_FORMAT_PTR = *uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_CONJUNCTIVE
type CSSM_DB_CONJUNCTIVE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_CONJUNCTIVE_PTR
type CSSM_DB_CONJUNCTIVE_PTR = *uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_HANDLE
type CSSM_DB_HANDLE = int

// See: https://developer.apple.com/documentation/Security/CSSM_DB_INDEXED_DATA_LOCATION
type CSSM_DB_INDEXED_DATA_LOCATION = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_INDEX_INFO-c.typealias
type CSSM_DB_INDEX_INFO = Cssm_db_index_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_INDEX_INFO_PTR
type CSSM_DB_INDEX_INFO_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DB_INDEX_TYPE
type CSSM_DB_INDEX_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_MODIFY_MODE
type CSSM_DB_MODIFY_MODE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_OPERATOR
type CSSM_DB_OPERATOR = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DB_OPERATOR_PTR
type CSSM_DB_OPERATOR_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_PARSING_MODULE_INFO-c.typealias
type CSSM_DB_PARSING_MODULE_INFO = Cssm_db_parsing_module_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_PARSING_MODULE_INFO_PTR
type CSSM_DB_PARSING_MODULE_INFO_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DB_RECORDTYPE
type CSSM_DB_RECORDTYPE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_RECORD_ATTRIBUTE_DATA-c.typealias
type CSSM_DB_RECORD_ATTRIBUTE_DATA = Cssm_db_record_attribute_data

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_RECORD_ATTRIBUTE_DATA_PTR
type CSSM_DB_RECORD_ATTRIBUTE_DATA_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_RECORD_ATTRIBUTE_INFO-c.typealias
type CSSM_DB_RECORD_ATTRIBUTE_INFO = Cssm_db_record_attribute_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_RECORD_ATTRIBUTE_INFO_PTR
type CSSM_DB_RECORD_ATTRIBUTE_INFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_RECORD_INDEX_INFO-c.typealias
type CSSM_DB_RECORD_INDEX_INFO = Cssm_db_record_index_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_RECORD_INDEX_INFO_PTR
type CSSM_DB_RECORD_INDEX_INFO_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DB_RETRIEVAL_MODES
type CSSM_DB_RETRIEVAL_MODES = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_SCHEMA_ATTRIBUTE_INFO-c.typealias
type CSSM_DB_SCHEMA_ATTRIBUTE_INFO = Cssm_db_schema_attribute_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_SCHEMA_ATTRIBUTE_INFO_PTR
type CSSM_DB_SCHEMA_ATTRIBUTE_INFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_SCHEMA_INDEX_INFO-c.typealias
type CSSM_DB_SCHEMA_INDEX_INFO = Cssm_db_schema_index_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_SCHEMA_INDEX_INFO_PTR
type CSSM_DB_SCHEMA_INDEX_INFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_UNIQUE_RECORD-c.typealias
type CSSM_DB_UNIQUE_RECORD = Cssm_db_unique_record

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DB_UNIQUE_RECORD_PTR
type CSSM_DB_UNIQUE_RECORD_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DLTYPE
type CSSM_DLTYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DLTYPE_PTR
type CSSM_DLTYPE_PTR = *uint32

// See: https://developer.apple.com/documentation/Security/CSSM_DL_CUSTOM_ATTRIBUTES
type CSSM_DL_CUSTOM_ATTRIBUTES = unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DL_DB_HANDLE-c.typealias
type CSSM_DL_DB_HANDLE = Cssm_dl_db_handle

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DL_DB_HANDLE_PTR
// CSSM_DL_DB_HANDLE_PTR is an unresolved C aggregate typedef.
type CSSM_DL_DB_HANDLE_PTR unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DL_DB_LIST-c.typealias
type CSSM_DL_DB_LIST = Cssm_dl_db_list

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_DL_DB_LIST_PTR
type CSSM_DL_DB_LIST_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DL_FFS_ATTRIBUTES
type CSSM_DL_FFS_ATTRIBUTES = unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_DL_HANDLE
type CSSM_DL_HANDLE = int

// See: https://developer.apple.com/documentation/Security/CSSM_DL_LDAP_ATTRIBUTES
type CSSM_DL_LDAP_ATTRIBUTES = unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_DL_ODBC_ATTRIBUTES
type CSSM_DL_ODBC_ATTRIBUTES = unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_DL_PKCS11_ATTRIBUTE
type CSSM_DL_PKCS11_ATTRIBUTE = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_DL_PKCS11_ATTRIBUTE_PTR
type CSSM_DL_PKCS11_ATTRIBUTE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ENCODED_CERT-c.typealias
type CSSM_ENCODED_CERT = Cssm_encoded_cert

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ENCODED_CERT_PTR
type CSSM_ENCODED_CERT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ENCODED_CRL-c.typealias
type CSSM_ENCODED_CRL = Cssm_encoded_crl

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_ENCODED_CRL_PTR
type CSSM_ENCODED_CRL_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_ENCRYPT_MODE
type CSSM_ENCRYPT_MODE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_EVIDENCE-c.typealias
type CSSM_EVIDENCE = Cssm_evidence

// See: https://developer.apple.com/documentation/Security/CSSM_EVIDENCE_FORM
type CSSM_EVIDENCE_FORM = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_EVIDENCE_PTR
type CSSM_EVIDENCE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_FIELD-c.typealias
type CSSM_FIELD = Cssm_field

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_FIELDGROUP-c.typealias
type CSSM_FIELDGROUP = Cssm_fieldgroup

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_FIELDGROUP_PTR
type CSSM_FIELDGROUP_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_FIELD_PTR
type CSSM_FIELD_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_FREE
type CSSM_FREE = func(unsafe.Pointer, unsafe.Pointer)

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_FUNC_NAME_ADDR-c.typealias
type CSSM_FUNC_NAME_ADDR = Cssm_func_name_addr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_FUNC_NAME_ADDR_PTR
type CSSM_FUNC_NAME_ADDR_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_GUID-c.typealias
type CSSM_GUID = Cssm_guid

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_GUID_PTR
type CSSM_GUID_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_HANDLE
type CSSM_HANDLE = int

// See: https://developer.apple.com/documentation/Security/CSSM_HANDLE_PTR
type CSSM_HANDLE_PTR = unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_HEADERVERSION
type CSSM_HEADERVERSION = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_INTPTR
type CSSM_INTPTR = int

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEA_DERIVE_PARAMS-c.typealias
type CSSM_KEA_DERIVE_PARAMS = Cssm_kea_derive_params

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEA_DERIVE_PARAMS_PTR
type CSSM_KEA_DERIVE_PARAMS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEY-c.typealias
type CSSM_KEY = Cssm_key

// See: https://developer.apple.com/documentation/Security/CSSM_KEYATTR_FLAGS
type CSSM_KEYATTR_FLAGS = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_KEYBLOB_FORMAT
type CSSM_KEYBLOB_FORMAT = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_KEYBLOB_TYPE
type CSSM_KEYBLOB_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_KEYCLASS
type CSSM_KEYCLASS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEYHEADER-c.typealias
type CSSM_KEYHEADER = Cssm_keyheader

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEYHEADER_PTR
type CSSM_KEYHEADER_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_KEYUSE
type CSSM_KEYUSE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_KEY_HIERARCHY
type CSSM_KEY_HIERARCHY = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEY_PTR
// CSSM_KEY_PTR is an unresolved C aggregate typedef.
type CSSM_KEY_PTR unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEY_SIZE-c.typealias
type CSSM_KEY_SIZE = Cssm_key_size

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KEY_SIZE_PTR
type CSSM_KEY_SIZE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_KEY_TYPE
type CSSM_KEY_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_KRSP_HANDLE
type CSSM_KRSP_HANDLE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KRSUBSERVICE-c.typealias
type CSSM_KRSUBSERVICE = Cssm_krsubservice

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KRSUBSERVICE_PTR
type CSSM_KRSUBSERVICE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_NAME-c.typealias
type CSSM_KR_NAME = Cssm_kr_name

// See: https://developer.apple.com/documentation/Security/CSSM_KR_POLICY_FLAGS
type CSSM_KR_POLICY_FLAGS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_POLICY_INFO-c.typealias
type CSSM_KR_POLICY_INFO = Cssm_kr_policy_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_POLICY_INFO_PTR
type CSSM_KR_POLICY_INFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_POLICY_LIST_ITEM-c.typealias
type CSSM_KR_POLICY_LIST_ITEM = Cssm_kr_policy_list_item

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_POLICY_LIST_ITEM_PTR
type CSSM_KR_POLICY_LIST_ITEM_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_KR_POLICY_TYPE
type CSSM_KR_POLICY_TYPE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_PROFILE-c.typealias
type CSSM_KR_PROFILE = Cssm_kr_profile

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_PROFILE_PTR
type CSSM_KR_PROFILE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_WRAPPEDPRODUCT_INFO
type CSSM_KR_WRAPPEDPRODUCT_INFO = Cssm_kr_wrappedproductinfo

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_KR_WRAPPEDPRODUCT_INFO_PTR
type CSSM_KR_WRAPPEDPRODUCT_INFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_LIST-c.typealias
type CSSM_LIST = Cssm_list

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_LIST_ELEMENT-c.typealias
type CSSM_LIST_ELEMENT = Cssm_list_element

// See: https://developer.apple.com/documentation/Security/CSSM_LIST_ELEMENT_PTR
type CSSM_LIST_ELEMENT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_LIST_ELEMENT_TYPE
type CSSM_LIST_ELEMENT_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_LIST_ELEMENT_TYPE_PTR
type CSSM_LIST_ELEMENT_TYPE_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_LIST_PTR
type CSSM_LIST_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_LIST_TYPE
type CSSM_LIST_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_LIST_TYPE_PTR
type CSSM_LIST_TYPE_PTR = *uint32

// See: https://developer.apple.com/documentation/Security/CSSM_LONG_HANDLE
type CSSM_LONG_HANDLE = uint64

// See: https://developer.apple.com/documentation/Security/CSSM_LONG_HANDLE_PTR
type CSSM_LONG_HANDLE_PTR = *uint64

// See: https://developer.apple.com/documentation/Security/CSSM_MALLOC
type CSSM_MALLOC = func(uint, unsafe.Pointer) unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MANAGER_EVENT_NOTIFICATION-c.typealias
type CSSM_MANAGER_EVENT_NOTIFICATION = Cssm_manager_event_notification

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MANAGER_EVENT_NOTIFICATION_PTR
type CSSM_MANAGER_EVENT_NOTIFICATION_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_MANAGER_EVENT_TYPES
type CSSM_MANAGER_EVENT_TYPES = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MANAGER_REGISTRATION_INFO-c.typealias
type CSSM_MANAGER_REGISTRATION_INFO = Cssm_manager_registration_info

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MANAGER_REGISTRATION_INFO_PTR
type CSSM_MANAGER_REGISTRATION_INFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MEMORY_FUNCS-c.typealias
type CSSM_MEMORY_FUNCS = Cssm_memory_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MEMORY_FUNCS_PTR
type CSSM_MEMORY_FUNCS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_MODULE_EVENT
type CSSM_MODULE_EVENT = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_MODULE_EVENT_PTR
type CSSM_MODULE_EVENT_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MODULE_FUNCS-c.typealias
type CSSM_MODULE_FUNCS = Cssm_module_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_MODULE_FUNCS_PTR
type CSSM_MODULE_FUNCS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_MODULE_HANDLE
type CSSM_MODULE_HANDLE = int

// See: https://developer.apple.com/documentation/Security/CSSM_MODULE_HANDLE_PTR
type CSSM_MODULE_HANDLE_PTR = unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_NAME_LIST-c.typealias
type CSSM_NAME_LIST = Cssm_name_list

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_NAME_LIST_PTR
type CSSM_NAME_LIST_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_NET_ADDRESS-c.typealias
type CSSM_NET_ADDRESS = Cssm_net_address

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_NET_ADDRESS_PTR
type CSSM_NET_ADDRESS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_NET_ADDRESS_TYPE
type CSSM_NET_ADDRESS_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_NET_PROTOCOL
type CSSM_NET_PROTOCOL = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_OID_PTR
type CSSM_OID_PTR = unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_PADDING
type CSSM_PADDING = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PARSED_CERT-c.typealias
type CSSM_PARSED_CERT = Cssm_parsed_cert

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PARSED_CERT_PTR
type CSSM_PARSED_CERT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PARSED_CRL-c.typealias
type CSSM_PARSED_CRL = Cssm_parsed_crl

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PARSED_CRL_PTR
type CSSM_PARSED_CRL_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PKCS1_OAEP_PARAMS-c.typealias
type CSSM_PKCS1_OAEP_PARAMS = Cssm_pkcs1_oaep_params

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PKCS1_OAEP_PARAMS_PTR
type CSSM_PKCS1_OAEP_PARAMS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PKCS5_PBKDF1_PARAMS-c.typealias
type CSSM_PKCS5_PBKDF1_PARAMS = Cssm_pkcs5_pbkdf1_params

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PKCS5_PBKDF1_PARAMS_PTR
type CSSM_PKCS5_PBKDF1_PARAMS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PKCS5_PBKDF2_PARAMS-c.typealias
type CSSM_PKCS5_PBKDF2_PARAMS = Cssm_pkcs5_pbkdf2_params

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_PKCS5_PBKDF2_PARAMS_PTR
type CSSM_PKCS5_PBKDF2_PARAMS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_PKCS5_PBKDF2_PRF
type CSSM_PKCS5_PBKDF2_PRF = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_PKCS_OAEP_MGF
type CSSM_PKCS_OAEP_MGF = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_PKCS_OAEP_PSOURCE
type CSSM_PKCS_OAEP_PSOURCE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_PRIVILEGE
type CSSM_PRIVILEGE = uint64

// See: https://developer.apple.com/documentation/Security/CSSM_PRIVILEGE_SCOPE
type CSSM_PRIVILEGE_SCOPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_PROC_ADDR
type CSSM_PROC_ADDR = func()

// See: https://developer.apple.com/documentation/Security/CSSM_PROC_ADDR_PTR
type CSSM_PROC_ADDR_PTR = unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_PVC_MODE
type CSSM_PVC_MODE = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_QUERY-c.typealias
type CSSM_QUERY = Cssm_query

// See: https://developer.apple.com/documentation/Security/CSSM_QUERY_FLAGS
type CSSM_QUERY_FLAGS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_QUERY_LIMITS-c.typealias
type CSSM_QUERY_LIMITS = Cssm_query_limits

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_QUERY_LIMITS_PTR
type CSSM_QUERY_LIMITS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_QUERY_PTR
type CSSM_QUERY_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_QUERY_SIZE_DATA-c.typealias
type CSSM_QUERY_SIZE_DATA = Cssm_query_size_data

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_QUERY_SIZE_DATA_PTR
type CSSM_QUERY_SIZE_DATA_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_RANGE-c.typealias
type CSSM_RANGE = Cssm_range

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_RANGE_PTR
type CSSM_RANGE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_REALLOC
type CSSM_REALLOC = func(unsafe.Pointer, uint, unsafe.Pointer) unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_RESOURCE_CONTROL_CONTEXT-c.typealias
type CSSM_RESOURCE_CONTROL_CONTEXT = Cssm_resource_control_context

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_RESOURCE_CONTROL_CONTEXT_PTR
type CSSM_RESOURCE_CONTROL_CONTEXT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_RETURN
type CSSM_RETURN = int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SAMPLE-c.typealias
type CSSM_SAMPLE = Cssm_sample

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SAMPLEGROUP-c.typealias
type CSSM_SAMPLEGROUP = Cssm_samplegroup

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SAMPLEGROUP_PTR
type CSSM_SAMPLEGROUP_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SAMPLE_PTR
type CSSM_SAMPLE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_SAMPLE_TYPE
type CSSM_SAMPLE_TYPE = int32

// See: https://developer.apple.com/documentation/Security/CSSM_SC_FLAGS
type CSSM_SC_FLAGS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SELECTION_PREDICATE-c.typealias
type CSSM_SELECTION_PREDICATE = Cssm_selection_predicate

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SELECTION_PREDICATE_PTR
type CSSM_SELECTION_PREDICATE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_SERVICE_MASK
type CSSM_SERVICE_MASK = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_SERVICE_TYPE
type CSSM_SERVICE_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_SIZE
type CSSM_SIZE = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_AC_FUNCS-c.typealias
type CSSM_SPI_AC_FUNCS = Cssm_spi_ac_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_AC_FUNCS_PTR
type CSSM_SPI_AC_FUNCS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_CL_FUNCS-c.typealias
type CSSM_SPI_CL_FUNCS = Cssm_spi_cl_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_CL_FUNCS_PTR
type CSSM_SPI_CL_FUNCS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_CSP_FUNCS-c.typealias
type CSSM_SPI_CSP_FUNCS = Cssm_spi_csp_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_CSP_FUNCS_PTR
type CSSM_SPI_CSP_FUNCS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_DL_FUNCS-c.typealias
type CSSM_SPI_DL_FUNCS = Cssm_spi_dl_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_DL_FUNCS_PTR
type CSSM_SPI_DL_FUNCS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_KR_FUNCS-c.typealias
type CSSM_SPI_KR_FUNCS = Cssm_spi_kr_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_KR_FUNCS_PTR
type CSSM_SPI_KR_FUNCS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_ModuleEventHandler
type CSSM_SPI_ModuleEventHandler = func(CSSM_GUID_PTR, unsafe.Pointer, uint32, uint32, uint32) int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_TP_FUNCS-c.typealias
type CSSM_SPI_TP_FUNCS = Cssm_spi_tp_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SPI_TP_FUNCS_PTR
type CSSM_SPI_TP_FUNCS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_STATE_FUNCS-c.typealias
type CSSM_STATE_FUNCS = Cssm_state_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_STATE_FUNCS_PTR
type CSSM_STATE_FUNCS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_STRING
type CSSM_STRING = [68]int8

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SUBSERVICE_UID-c.typealias
type CSSM_SUBSERVICE_UID = Cssm_subservice_uid

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_SUBSERVICE_UID_PTR
type CSSM_SUBSERVICE_UID_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TIMESTRING
type CSSM_TIMESTRING = *byte

// See: https://developer.apple.com/documentation/Security/CSSM_TP_ACTION
type CSSM_TP_ACTION = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_TP_APPLE_CERT_STATUS
type CSSM_TP_APPLE_CERT_STATUS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_AUTHORITY_ID-c.typealias
type CSSM_TP_AUTHORITY_ID = Cssm_tp_authority_id

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_AUTHORITY_ID_PTR
type CSSM_TP_AUTHORITY_ID_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_AUTHORITY_REQUEST_TYPE
type CSSM_TP_AUTHORITY_REQUEST_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_TP_AUTHORITY_REQUEST_TYPE_PTR
type CSSM_TP_AUTHORITY_REQUEST_TYPE_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CALLERAUTH_CONTEXT-c.typealias
type CSSM_TP_CALLERAUTH_CONTEXT = Cssm_tp_callerauth_context

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CALLERAUTH_CONTEXT_PTR
type CSSM_TP_CALLERAUTH_CONTEXT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTCHANGE_ACTION
type CSSM_TP_CERTCHANGE_ACTION = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTCHANGE_INPUT-c.typealias
type CSSM_TP_CERTCHANGE_INPUT = Cssm_tp_certchange_input

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTCHANGE_INPUT_PTR
type CSSM_TP_CERTCHANGE_INPUT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTCHANGE_OUTPUT-c.typealias
type CSSM_TP_CERTCHANGE_OUTPUT = Cssm_tp_certchange_output

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTCHANGE_OUTPUT_PTR
type CSSM_TP_CERTCHANGE_OUTPUT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTCHANGE_REASON
type CSSM_TP_CERTCHANGE_REASON = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTCHANGE_STATUS
type CSSM_TP_CERTCHANGE_STATUS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTISSUE_INPUT-c.typealias
type CSSM_TP_CERTISSUE_INPUT = Cssm_tp_certissue_input

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTISSUE_INPUT_PTR
type CSSM_TP_CERTISSUE_INPUT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTISSUE_OUTPUT-c.typealias
type CSSM_TP_CERTISSUE_OUTPUT = Cssm_tp_certissue_output

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTISSUE_OUTPUT_PTR
type CSSM_TP_CERTISSUE_OUTPUT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTISSUE_STATUS
type CSSM_TP_CERTISSUE_STATUS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTNOTARIZE_INPUT-c.typealias
type CSSM_TP_CERTNOTARIZE_INPUT = Cssm_tp_certnotarize_input

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTNOTARIZE_INPUT_PTR
type CSSM_TP_CERTNOTARIZE_INPUT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTNOTARIZE_OUTPUT-c.typealias
type CSSM_TP_CERTNOTARIZE_OUTPUT = Cssm_tp_certnotarize_output

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTNOTARIZE_OUTPUT_PTR
type CSSM_TP_CERTNOTARIZE_OUTPUT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTNOTARIZE_STATUS
type CSSM_TP_CERTNOTARIZE_STATUS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTRECLAIM_INPUT-c.typealias
type CSSM_TP_CERTRECLAIM_INPUT = Cssm_tp_certreclaim_input

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTRECLAIM_INPUT_PTR
type CSSM_TP_CERTRECLAIM_INPUT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTRECLAIM_OUTPUT-c.typealias
type CSSM_TP_CERTRECLAIM_OUTPUT = Cssm_tp_certreclaim_output

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTRECLAIM_OUTPUT_PTR
type CSSM_TP_CERTRECLAIM_OUTPUT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTRECLAIM_STATUS
type CSSM_TP_CERTRECLAIM_STATUS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTVERIFY_INPUT-c.typealias
type CSSM_TP_CERTVERIFY_INPUT = Cssm_tp_certverify_input

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTVERIFY_INPUT_PTR
type CSSM_TP_CERTVERIFY_INPUT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTVERIFY_OUTPUT-c.typealias
type CSSM_TP_CERTVERIFY_OUTPUT = Cssm_tp_certverify_output

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTVERIFY_OUTPUT_PTR
type CSSM_TP_CERTVERIFY_OUTPUT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CERTVERIFY_STATUS
type CSSM_TP_CERTVERIFY_STATUS = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CONFIRM_RESPONSE-c.typealias
type CSSM_TP_CONFIRM_RESPONSE = Cssm_tp_confirm_response

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CONFIRM_RESPONSE_PTR
type CSSM_TP_CONFIRM_RESPONSE_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CONFIRM_STATUS
type CSSM_TP_CONFIRM_STATUS = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CONFIRM_STATUS_PTR
type CSSM_TP_CONFIRM_STATUS_PTR = *uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CRLISSUE_INPUT-c.typealias
type CSSM_TP_CRLISSUE_INPUT = Cssm_tp_crlissue_input

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CRLISSUE_INPUT_PTR
type CSSM_TP_CRLISSUE_INPUT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CRLISSUE_OUTPUT-c.typealias
type CSSM_TP_CRLISSUE_OUTPUT = Cssm_tp_crlissue_output

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_CRLISSUE_OUTPUT_PTR
type CSSM_TP_CRLISSUE_OUTPUT_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_CRLISSUE_STATUS
type CSSM_TP_CRLISSUE_STATUS = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_TP_FORM_TYPE
type CSSM_TP_FORM_TYPE = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_TP_HANDLE
type CSSM_TP_HANDLE = int

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_POLICYINFO-c.typealias
type CSSM_TP_POLICYINFO = Cssm_tp_policyinfo

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_POLICYINFO_PTR
type CSSM_TP_POLICYINFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_REQUEST_SET-c.typealias
type CSSM_TP_REQUEST_SET = Cssm_tp_request_set

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_REQUEST_SET_PTR
type CSSM_TP_REQUEST_SET_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_RESULT_SET-c.typealias
type CSSM_TP_RESULT_SET = Cssm_tp_result_set

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_RESULT_SET_PTR
type CSSM_TP_RESULT_SET_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_TP_SERVICES
type CSSM_TP_SERVICES = uint32

// See: https://developer.apple.com/documentation/Security/CSSM_TP_STOP_ON
type CSSM_TP_STOP_ON = uint32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_VERIFICATION_RESULTS_CALLBACK
type CSSM_TP_VERIFICATION_RESULTS_CALLBACK = func(int, unsafe.Pointer, uintptr) int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_VERIFY_CONTEXT-c.typealias
type CSSM_TP_VERIFY_CONTEXT = Cssm_tp_verify_context

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_VERIFY_CONTEXT_PTR
type CSSM_TP_VERIFY_CONTEXT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_VERIFY_CONTEXT_RESULT-c.typealias
type CSSM_TP_VERIFY_CONTEXT_RESULT = Cssm_tp_verify_context_result

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TP_VERIFY_CONTEXT_RESULT_PTR
type CSSM_TP_VERIFY_CONTEXT_RESULT_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TUPLEGROUP-c.typealias
type CSSM_TUPLEGROUP = Cssm_tuplegroup

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TUPLEGROUP_PTR
type CSSM_TUPLEGROUP_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_TUPLE_PTR
type CSSM_TUPLE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_UPCALLS-c.typealias
type CSSM_UPCALLS = Cssm_upcalls

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_UPCALLS_CALLOC
type CSSM_UPCALLS_CALLOC = func(int, uint, uint) unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_UPCALLS_FREE
type CSSM_UPCALLS_FREE = func(int, unsafe.Pointer)

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_UPCALLS_MALLOC
type CSSM_UPCALLS_MALLOC = func(int, uint) unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_UPCALLS_PTR
type CSSM_UPCALLS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_UPCALLS_REALLOC
type CSSM_UPCALLS_REALLOC = func(int, unsafe.Pointer, uint) unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_USEE_TAG
type CSSM_USEE_TAG = uint64

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_VERSION-c.typealias
type CSSM_VERSION = Cssm_version

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_VERSION_PTR
type CSSM_VERSION_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_WORDID_TYPE
type CSSM_WORDID_TYPE = int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_WRAP_KEY
// CSSM_WRAP_KEY is opaque storage with the size and alignment C gives CSSM_WRAP_KEY:
// 96 bytes. C declares a record here, not a handle, so a
// pointer-width rendering would hand the framework eight bytes to write
// 96 into.
type CSSM_WRAP_KEY [12]uint64

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_WRAP_KEY_PTR
type CSSM_WRAP_KEY_PTR = unsafe.Pointer

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_BASICCONSTRAINTS-c.typealias
type CSSM_X509EXT_BASICCONSTRAINTS = Cssm_x509ext_basicConstraints

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_BASICCONSTRAINTS_PTR
type CSSM_X509EXT_BASICCONSTRAINTS_PTR = uintptr

// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_DATA_FORMAT
type CSSM_X509EXT_DATA_FORMAT = Extension_data_format

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_PAIR-c.typealias
type CSSM_X509EXT_PAIR = Cssm_x509ext_pair

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_PAIR_PTR
type CSSM_X509EXT_PAIR_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_POLICYINFO-c.typealias
type CSSM_X509EXT_POLICYINFO = Cssm_x509ext_policyInfo

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_POLICYINFO_PTR
type CSSM_X509EXT_POLICYINFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_POLICYQUALIFIERINFO-c.typealias
type CSSM_X509EXT_POLICYQUALIFIERINFO = Cssm_x509ext_policyQualifierInfo

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_POLICYQUALIFIERINFO_PTR
type CSSM_X509EXT_POLICYQUALIFIERINFO_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_POLICYQUALIFIERS-c.typealias
type CSSM_X509EXT_POLICYQUALIFIERS = Cssm_x509ext_policyQualifiers

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_POLICYQUALIFIERS_PTR
type CSSM_X509EXT_POLICYQUALIFIERS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_TAGandVALUE
type CSSM_X509EXT_TAGandVALUE = Cssm_x509_extensionTagAndValue

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509EXT_TAGandVALUE_PTR
type CSSM_X509EXT_TAGandVALUE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_ALGORITHM_IDENTIFIER_PTR
type CSSM_X509_ALGORITHM_IDENTIFIER_PTR = *SecAsn1AlgId

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_EXTENSION-c.typealias
type CSSM_X509_EXTENSION = Cssm_x509_extension

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_EXTENSIONS-c.typealias
type CSSM_X509_EXTENSIONS = Cssm_x509_extensions

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_EXTENSIONS_PTR
type CSSM_X509_EXTENSIONS_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_EXTENSION_PTR
type CSSM_X509_EXTENSION_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_NAME-c.typealias
type CSSM_X509_NAME = Cssm_x509_name

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_NAME_PTR
// CSSM_X509_NAME_PTR is an unresolved C aggregate typedef.
type CSSM_X509_NAME_PTR unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/CSSM_X509_OPTION
type CSSM_X509_OPTION = int32

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_RDN-c.typealias
type CSSM_X509_RDN = Cssm_x509_rdn

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_RDN_PTR
type CSSM_X509_RDN_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_REVOKED_CERT_ENTRY-c.typealias
type CSSM_X509_REVOKED_CERT_ENTRY = Cssm_x509_revoked_cert_entry

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_REVOKED_CERT_ENTRY_PTR
type CSSM_X509_REVOKED_CERT_ENTRY_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_REVOKED_CERT_LIST-c.typealias
type CSSM_X509_REVOKED_CERT_LIST = Cssm_x509_revoked_cert_list

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_REVOKED_CERT_LIST_PTR
type CSSM_X509_REVOKED_CERT_LIST_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_SIGNATURE-c.typealias
type CSSM_X509_SIGNATURE = Cssm_x509_signature

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_SIGNATURE_PTR
type CSSM_X509_SIGNATURE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_SIGNED_CERTIFICATE-c.typealias
type CSSM_X509_SIGNED_CERTIFICATE = Cssm_x509_signed_certificate

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_SIGNED_CERTIFICATE_PTR
type CSSM_X509_SIGNED_CERTIFICATE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_SIGNED_CRL-c.typealias
type CSSM_X509_SIGNED_CRL = Cssm_x509_signed_crl

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_SIGNED_CRL_PTR
type CSSM_X509_SIGNED_CRL_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_SUBJECT_PUBLIC_KEY_INFO_PTR
type CSSM_X509_SUBJECT_PUBLIC_KEY_INFO_PTR = *SecAsn1PubKeyInfo

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TBS_CERTIFICATE-c.typealias
type CSSM_X509_TBS_CERTIFICATE = Cssm_x509_tbs_certificate

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TBS_CERTIFICATE_PTR
type CSSM_X509_TBS_CERTIFICATE_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TBS_CERTLIST-c.typealias
type CSSM_X509_TBS_CERTLIST = Cssm_x509_tbs_certlist

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TBS_CERTLIST_PTR
type CSSM_X509_TBS_CERTLIST_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TIME-c.typealias
type CSSM_X509_TIME = Cssm_x509_time

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TIME_PTR
type CSSM_X509_TIME_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TYPE_VALUE_PAIR-c.typealias
type CSSM_X509_TYPE_VALUE_PAIR = Cssm_x509_type_value_pair

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_TYPE_VALUE_PAIR_PTR
type CSSM_X509_TYPE_VALUE_PAIR_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_VALIDITY
type CSSM_X509_VALIDITY = X509_validity

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/CSSM_X509_VALIDITY_PTR
type CSSM_X509_VALIDITY_PTR = uintptr

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/MDS_DB_HANDLE
type MDS_DB_HANDLE = [2]uint64

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/MDS_FUNCS-c.typealias
type MDS_FUNCS = Mds_funcs

// Deprecated: Deprecated since macOS 10.7.
//
// See: https://developer.apple.com/documentation/Security/MDS_FUNCS_PTR
// MDS_FUNCS_PTR is an unresolved C aggregate typedef.
type MDS_FUNCS_PTR unsafe.Pointer

// See: https://developer.apple.com/documentation/Security/MDS_HANDLE
type MDS_HANDLE = int

// See: https://developer.apple.com/documentation/Security/OpaqueSecAccessRef
type OpaqueSecAccessRef uintptr

// See: https://developer.apple.com/documentation/Security/OpaqueSecCertificateRef
type OpaqueSecCertificateRef uintptr

// See: https://developer.apple.com/documentation/Security/OpaqueSecIdentityRef
type OpaqueSecIdentityRef uintptr

// See: https://developer.apple.com/documentation/Security/OpaqueSecKeyRef
type OpaqueSecKeyRef = string

// SSLCipherSuite is a type for storing cipher suite values.
//
// See: https://developer.apple.com/documentation/Security/SSLCipherSuite
type SSLCipherSuite = uint16

// SSLConnectionRef is a pointer to an opaque I/O connection object.
//
// See: https://developer.apple.com/documentation/Security/SSLConnectionRef
type SSLConnectionRef = unsafe.Pointer

// SSLContextRef is an opaque type that represents an SSL session context object.
//
// See: https://developer.apple.com/documentation/Security/SSLContext
type SSLContextRef uintptr

// SSLReadFunc is a pointer to a customized read function that secure transport calls to read data from the connection.
//
// See: https://developer.apple.com/documentation/Security/SSLReadFunc
type SSLReadFunc = func(connection unsafe.Pointer, data unsafe.Pointer, dataLength *uint) int32

// SSLWriteFunc is a pointer to a customized write function that secure transport calls to write data to the connection.
//
// See: https://developer.apple.com/documentation/Security/SSLWriteFunc
type SSLWriteFunc = func(connection unsafe.Pointer, data unsafe.Pointer, dataLength *uint) int32

// SecACLRef is an opaque type that represents information about an ACL entry.
//
// See: https://developer.apple.com/documentation/Security/SecACL
type SecACLRef uintptr

// SecAFPServerSignature is represents a 16-byte Apple File Protocol server signature block.
//
// See: https://developer.apple.com/documentation/Security/SecAFPServerSignature
type SecAFPServerSignature = [16]uint8

// SecAccessControlRef is an opaque type that contains information about how a keychain item may be used.
//
// See: https://developer.apple.com/documentation/Security/SecAccessControl
type SecAccessControlRef uintptr

// SecAccessOwnerType is a type for flags that enable you to configure ACL ownership.
//
// See: https://developer.apple.com/documentation/Security/SecAccessOwnerType
type SecAccessOwnerType = uint32

// SecAccessRef is an opaque type that identifies a keychain item’s access information.
//
// See: https://developer.apple.com/documentation/Security/SecAccess
type SecAccessRef uintptr

// SecAsn1CoderRef is an object that represents an ASN.1 coder.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/Security/SecAsn1CoderRef
type SecAsn1CoderRef uintptr

// SecAsn1Item is a structure holding DER encoded data.
//
// Deprecated: Deprecated since macOS 12.0. SecAsn1 is not supported
//
// See: https://developer.apple.com/documentation/Security/SecAsn1Item
type SecAsn1Item = Cssm_data

// SecAsn1Oid is an object identifier.
//
// Deprecated: Deprecated since macOS 12.0. SecAsn1 is not supported
//
// See: https://developer.apple.com/documentation/Security/SecAsn1Oid
type SecAsn1Oid = Cssm_data

// SecAsn1Template is a structure that defines one element of a BER or DER encoding.
//
// Deprecated: Deprecated since macOS 12.0. SecAsn1 is not supported
//
// See: https://developer.apple.com/documentation/Security/SecAsn1Template
type SecAsn1Template = SecAsn1Template_struct

// SecAsn1TemplateChooser is dynamically provides the sub-template to use during encode or decode.
//
// Deprecated: Deprecated since macOS 12.0. SecAsn1 is not supported
//
// See: https://developer.apple.com/documentation/Security/SecAsn1TemplateChooser
type SecAsn1TemplateChooser = *byte

// SecAsn1TemplateChooserPtr is a pointer to the template chooser function.
//
// Deprecated: Deprecated since macOS 12.0. SecAsn1 is not supported
//
// See: https://developer.apple.com/documentation/Security/SecAsn1TemplateChooserPtr
type SecAsn1TemplateChooserPtr = func(unsafe.Pointer, uint8, AuthorizationString, uint, unsafe.Pointer) uintptr

// SecCertificateRef is an abstract Core Foundation-type object representing an X.509 certificate.
//
// See: https://developer.apple.com/documentation/Security/SecCertificate
type SecCertificateRef uintptr

// SecCodeRef is a code object representing signed code running on the system.
//
// See: https://developer.apple.com/documentation/Security/SecCode
type SecCodeRef uintptr

// SecGroupTransformRef is a Core Foundation type that represents a container holding a group of transforms.
//
// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
//
// See: https://developer.apple.com/documentation/Security/SecGroupTransform
type SecGroupTransformRef = corefoundation.CFTypeRef

// SecGuestRef is a reference to a guest object, which identifies a particular block of guest code in the context of its code signing host.
//
// See: https://developer.apple.com/documentation/Security/SecGuestRef
type SecGuestRef = uint32

// SecIdentityRef is an abstract Core Foundation-type object representing an identity.
//
// See: https://developer.apple.com/documentation/Security/SecIdentity
type SecIdentityRef uintptr

// SecIdentitySearchRef is contains information about an identity search.
//
// See: https://developer.apple.com/documentation/Security/SecIdentitySearch
type SecIdentitySearchRef uintptr

// SecKeyAlgorithm is the algorithms that cryptographic keys enable.
//
// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm
type SecKeyAlgorithm = corefoundation.CFStringRef

// SecKeyGeneratePairBlock is a block called with the results of a call to [SecKeyGeneratePairAsync(_:_:_:)].
//
// See: https://developer.apple.com/documentation/Security/SecKeyGeneratePairBlock
type SecKeyGeneratePairBlock = func(string, string, corefoundation.CFErrorRef)

// SecKeyKeyExchangeParameter is the dictionary keys used to specify Diffie-Hellman key exchange parameters.
//
// See: https://developer.apple.com/documentation/Security/SecKeyKeyExchangeParameter
type SecKeyKeyExchangeParameter = corefoundation.CFStringRef

// SecKeyRef is an object that represents a cryptographic key.
//
// See: https://developer.apple.com/documentation/Security/SecKey
type SecKeyRef uintptr

// SecKeychainAttrType is the keychain attribute type.
//
// See: https://developer.apple.com/documentation/Security/SecKeychainAttrType
type SecKeychainAttrType = uint32

// SecKeychainAttributePtr is a pointer to a keychain attribute structure.
//
// See: https://developer.apple.com/documentation/Security/SecKeychainAttributePtr
type SecKeychainAttributePtr = *SecKeychainAttribute

// SecKeychainCallback is a customized callback function that keychain services call when a keychain event has occurred.
//
// Deprecated: Deprecated since macOS 10.10. SecKeychain is deprecated
//
// See: https://developer.apple.com/documentation/Security/SecKeychainCallback
type SecKeychainCallback = func(keychainEvent SecKeychainEvent, info uintptr, context unsafe.Pointer) int32

// SecKeychainItemRef is an opaque type that represents a keychain item.
//
// See: https://developer.apple.com/documentation/Security/SecKeychainItem
type SecKeychainItemRef uintptr

// SecKeychainRef is an opaque type that represents a keychain.
//
// See: https://developer.apple.com/documentation/Security/SecKeychain
type SecKeychainRef uintptr

// SecKeychainSearchRef is an opaque type that contains information about a keychain search.
//
// See: https://developer.apple.com/documentation/Security/SecKeychainSearch
type SecKeychainSearchRef uintptr

// SecKeychainStatus is a value that defines the current status of a keychain.
//
// See: https://developer.apple.com/documentation/Security/SecKeychainStatus
type SecKeychainStatus = uint32

// SecMessageBlock is a block that delivers messages during asynchronous operations.
//
// See: https://developer.apple.com/documentation/Security/SecMessageBlock
type SecMessageBlock = func(message unsafe.Pointer, error_ corefoundation.CFErrorRef, isFinal byte)

// SecPasswordRef is contains information about a password.
//
// See: https://developer.apple.com/documentation/Security/SecPassword
type SecPasswordRef uintptr

// SecPolicyRef is an object that represents a trust policy.
//
// See: https://developer.apple.com/documentation/Security/SecPolicy
type SecPolicyRef uintptr

// SecPolicySearchRef is an object that contains information about a policy search.
//
// See: https://developer.apple.com/documentation/Security/SecPolicySearch
type SecPolicySearchRef uintptr

// SecPublicKeyHash is a container for a 20-byte public key hash.
//
// See: https://developer.apple.com/documentation/Security/SecPublicKeyHash
type SecPublicKeyHash = [20]uint8

// SecRandomRef is an abstract Core Foundation-type object containing information about a random number generator.
//
// See: https://developer.apple.com/documentation/Security/SecRandomRef
type SecRandomRef uintptr

// SecRequirementRef is a code requirement object.
//
// See: https://developer.apple.com/documentation/Security/SecRequirement
type SecRequirementRef uintptr

// SecStaticCodeRef is a static code object representing signed code on disk.
//
// See: https://developer.apple.com/documentation/Security/SecStaticCode
type SecStaticCodeRef uintptr

// SecTaskRef is the Core Foundation type representing a task.
//
// See: https://developer.apple.com/documentation/Security/SecTask
type SecTaskRef uintptr

// SecTransformActionBlock is a block that overrides the default behavior of a custom transform.
//
// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
//
// See: https://developer.apple.com/documentation/Security/SecTransformActionBlock
type SecTransformActionBlock = func() unsafe.Pointer

// SecTransformAttributeActionBlock is a block used to override the default attribute handling for when an attribute is set.
//
// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
//
// See: https://developer.apple.com/documentation/Security/SecTransformAttributeActionBlock
type SecTransformAttributeActionBlock = func(attribute unsafe.Pointer, value unsafe.Pointer) unsafe.Pointer

// SecTransformAttributeRef is a direct reference to a security transform attribute.
//
// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
//
// See: https://developer.apple.com/documentation/Security/SecTransformAttribute
type SecTransformAttributeRef = corefoundation.CFTypeRef

// SecTransformDataBlock is a block used to override the default data handling for a transform.
//
// See: https://developer.apple.com/documentation/Security/SecTransformDataBlock
type SecTransformDataBlock = func(data unsafe.Pointer) unsafe.Pointer

// SecTransformImplementationRef is an opaque pointer to a block that implements an instance of a transform.
//
// See: https://developer.apple.com/documentation/Security/SecTransformImplementationRef
type SecTransformImplementationRef uintptr

// SecTransformInstanceBlock is a block that you return from a transform creation function.
//
// See: https://developer.apple.com/documentation/Security/SecTransformInstanceBlock
type SecTransformInstanceBlock = func() corefoundation.CFErrorRef

// SecTransformRef is a Core Foundation type that represents a security transform.
//
// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
//
// See: https://developer.apple.com/documentation/Security/SecTransform
type SecTransformRef = corefoundation.CFTypeRef

// SecTransformStringOrAttributeRef is a type that may be either a string or an attribute reference.
//
// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
//
// See: https://developer.apple.com/documentation/Security/SecTransformStringOrAttribute
type SecTransformStringOrAttributeRef = corefoundation.CFTypeRef

// SecTrustCallback is a block called with the results of an asynchronous trust evaluation.
//
// See: https://developer.apple.com/documentation/Security/SecTrustCallback
type SecTrustCallback = func(trustRef *SecTrustRef, trustResult SecTrustResultType)

// SecTrustRef is an object used to evaluate trust.
//
// See: https://developer.apple.com/documentation/Security/SecTrust
type SecTrustRef uintptr

// SecTrustUserSetting is represents user-specified trust settings.
//
// Deprecated: Deprecated since macOS 10.9.
//
// See: https://developer.apple.com/documentation/Security/SecTrustUserSetting
type SecTrustUserSetting = SecTrustResultType

// SecTrustWithErrorCallback is a block called with the results of an asynchronous trust evaluation.
//
// See: https://developer.apple.com/documentation/Security/SecTrustWithErrorCallback
type SecTrustWithErrorCallback = func(trustRef *SecTrustRef, result bool, error_ corefoundation.CFErrorRef)

// SecTrustedApplicationRef is an opaque type that contains information about a trusted app.
//
// See: https://developer.apple.com/documentation/Security/SecTrustedApplication
type SecTrustedApplicationRef uintptr

// SecureDownloadRef is an opaque type representing a secure download object.
//
// See: https://developer.apple.com/documentation/Security/SecureDownloadRef
type SecureDownloadRef uintptr

// SecureDownloadTrustEvaluateCallback is optionally queries the user how to handle a failed trust evaluation.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/Security/SecureDownloadTrustEvaluateCallback
type SecureDownloadTrustEvaluateCallback = SecTrustResultType

// SecureDownloadTrustSetupCallback is determines whether trust for a particular signer should be evaluated.
//
// Deprecated: Deprecated since macOS 12.0.
//
// See: https://developer.apple.com/documentation/Security/SecureDownloadTrustSetupCallback
type SecureDownloadTrustSetupCallback = SecureDownloadTrustCallbackResult

// SecuritySessionId is a type that contains an authorization session identifier.
//
// See: https://developer.apple.com/documentation/Security/SecuritySessionId
type SecuritySessionId = uint32

// See: https://developer.apple.com/documentation/Security/sec_certificate_t
type Sec_certificate_t = objectivec.Object

// Sec_certificate_tFromID constructs a [Sec_certificate_t] from an objc.ID.
func Sec_certificate_tFromID(id objc.ID) Sec_certificate_t {
	return Sec_certificate_t{ID: id}
}

// See: https://developer.apple.com/documentation/Security/sec_identity_t
type Sec_identity_t = objectivec.Object

// Sec_identity_tFromID constructs a [Sec_identity_t] from an objc.ID.
func Sec_identity_tFromID(id objc.ID) Sec_identity_t {
	return Sec_identity_t{ID: id}
}

// Sec_object_t is a `sec_object` is a generic, ARC-able type wrapper for common CoreFoundation Security types.
//
// See: https://developer.apple.com/documentation/Security/sec_object_t
type Sec_object_t = objectivec.Object

// Sec_object_tFromID constructs a [Sec_object_t] from an objc.ID.
func Sec_object_tFromID(id objc.ID) Sec_object_t {
	return Sec_object_t{ID: id}
}

// See: https://developer.apple.com/documentation/Security/sec_protocol_challenge_complete_t
type Sec_protocol_challenge_complete_t = func(identity objectivec.Object)

// See: https://developer.apple.com/documentation/Security/sec_protocol_challenge_t
type Sec_protocol_challenge_t = func(metadata objectivec.Object, complete func(*objectivec.Object))

// See: https://developer.apple.com/documentation/Security/sec_protocol_key_update_complete_t
type Sec_protocol_key_update_complete_t = func()

// See: https://developer.apple.com/documentation/Security/sec_protocol_key_update_t
type Sec_protocol_key_update_t = func(metadata objectivec.Object, complete func())

// Sec_protocol_metadata_t is a `sec_protocol_metadata` instance conatins read-only properties of a connected and configured security protocol. Clients use this object to read information about a protocol instance. Properties include, for example, the negotiated TLS version, ciphersuite, and peer certificates.
//
// See: https://developer.apple.com/documentation/Security/sec_protocol_metadata_t
type Sec_protocol_metadata_t = objectivec.Object

// Sec_protocol_metadata_tFromID constructs a [Sec_protocol_metadata_t] from an objc.ID.
func Sec_protocol_metadata_tFromID(id objc.ID) Sec_protocol_metadata_t {
	return Sec_protocol_metadata_t{ID: id}
}

// Sec_protocol_options_t is a `sec_protocol_options` instance is a container of options for security protocol instances, such as TLS. Protocol options are used to configure security protocols in the network stack. For example, clients may set the maximum and minimum allowed TLS versions through protocol options.
//
// See: https://developer.apple.com/documentation/Security/sec_protocol_options_t
type Sec_protocol_options_t = objectivec.Object

// Sec_protocol_options_tFromID constructs a [Sec_protocol_options_t] from an objc.ID.
func Sec_protocol_options_tFromID(id objc.ID) Sec_protocol_options_t {
	return Sec_protocol_options_t{ID: id}
}

// See: https://developer.apple.com/documentation/Security/sec_protocol_pre_shared_key_selection_complete_t
type Sec_protocol_pre_shared_key_selection_complete_t = func(psk_identity objectivec.Object)

// See: https://developer.apple.com/documentation/Security/sec_protocol_pre_shared_key_selection_t
type Sec_protocol_pre_shared_key_selection_t = func(metadata objectivec.Object, psk_identity_hint objectivec.Object, complete func(*objectivec.Object))

// See: https://developer.apple.com/documentation/Security/sec_protocol_verify_complete_t
type Sec_protocol_verify_complete_t = func(result bool)

// See: https://developer.apple.com/documentation/Security/sec_protocol_verify_t
type Sec_protocol_verify_t = func(metadata objectivec.Object, trust_ref objectivec.Object, complete func(bool))

// Sec_trust_t is these are os_object compatible and ARC-able wrappers around existing CoreFoundation Security types, including: SecTrustRef, SecIdentityRef, and SecCertificateRef. They allow clients to use these types in os_object-type APIs and data structures. The underlying CoreFoundation types may be extracted and used by clients as needed.
//
// See: https://developer.apple.com/documentation/Security/sec_trust_t
type Sec_trust_t = objectivec.Object

// Sec_trust_tFromID constructs a [Sec_trust_t] from an objc.ID.
func Sec_trust_tFromID(id objc.ID) Sec_trust_t {
	return Sec_trust_t{ID: id}
}

// See: https://developer.apple.com/documentation/Security/sint16
type Sint16 = int16

// See: https://developer.apple.com/documentation/Security/sint32
type Sint32 = int32

// See: https://developer.apple.com/documentation/Security/sint64
type Sint64 = int64

// See: https://developer.apple.com/documentation/Security/sint8
type Sint8 = int8

// See: https://developer.apple.com/documentation/Security/uint32
type Uint32 = uint32

// CeCrlDistReasonFlags is a Go-name alias for CE_CrlDistReasonFlags.
type CeCrlDistReasonFlags = CE_CrlDistReasonFlags

// CeCrlNumber is a Go-name alias for CE_CrlNumber.
type CeCrlNumber = CE_CrlNumber

// CeCrlReason is a Go-name alias for CE_CrlReason.
type CeCrlReason = CE_CrlReason

// CeDeltaCrl is a Go-name alias for CE_DeltaCrl.
type CeDeltaCrl = CE_DeltaCrl

// CeInhibitAnyPolicy is a Go-name alias for CE_InhibitAnyPolicy.
type CeInhibitAnyPolicy = CE_InhibitAnyPolicy

// CeKeyUsage is a Go-name alias for CE_KeyUsage.
type CeKeyUsage = CE_KeyUsage

// CeNameRegistrationAuthorities is a Go-name alias for CE_NameRegistrationAuthorities.
type CeNameRegistrationAuthorities = CE_NameRegistrationAuthorities

// CeNetscapeCertType is a Go-name alias for CE_NetscapeCertType.
type CeNetscapeCertType = CE_NetscapeCertType

// CeSubjectKeyID is a Go-name alias for CE_SubjectKeyID.
type CeSubjectKeyID = CE_SubjectKeyID

// CssmAccessCredentials is a Go-name alias for CSSM_ACCESS_CREDENTIALS.
type CssmAccessCredentials = CSSM_ACCESS_CREDENTIALS

// CssmAccessCredentialsPtr is a Go-name alias for CSSM_ACCESS_CREDENTIALS_PTR.
type CssmAccessCredentialsPtr = CSSM_ACCESS_CREDENTIALS_PTR

// CssmAclAuthorizationTag is a Go-name alias for CSSM_ACL_AUTHORIZATION_TAG.
type CssmAclAuthorizationTag = CSSM_ACL_AUTHORIZATION_TAG

// CssmAclEdit is a Go-name alias for CSSM_ACL_EDIT.
type CssmAclEdit = CSSM_ACL_EDIT

// CssmAclEditPtr is a Go-name alias for CSSM_ACL_EDIT_PTR.
type CssmAclEditPtr = CSSM_ACL_EDIT_PTR

// CssmAclEntryInfo is a Go-name alias for CSSM_ACL_ENTRY_INFO.
type CssmAclEntryInfo = CSSM_ACL_ENTRY_INFO

// CssmAclEntryInfoPtr is a Go-name alias for CSSM_ACL_ENTRY_INFO_PTR.
type CssmAclEntryInfoPtr = CSSM_ACL_ENTRY_INFO_PTR

// CssmAclEntryInput is a Go-name alias for CSSM_ACL_ENTRY_INPUT.
type CssmAclEntryInput = CSSM_ACL_ENTRY_INPUT

// CssmAclEntryInputPtr is a Go-name alias for CSSM_ACL_ENTRY_INPUT_PTR.
type CssmAclEntryInputPtr = CSSM_ACL_ENTRY_INPUT_PTR

// CssmAclEntryPrototype is a Go-name alias for CSSM_ACL_ENTRY_PROTOTYPE.
type CssmAclEntryPrototype = CSSM_ACL_ENTRY_PROTOTYPE

// CssmAclEntryPrototypePtr is a Go-name alias for CSSM_ACL_ENTRY_PROTOTYPE_PTR.
type CssmAclEntryPrototypePtr = CSSM_ACL_ENTRY_PROTOTYPE_PTR

// CssmAclHandle is a Go-name alias for CSSM_ACL_HANDLE.
type CssmAclHandle = CSSM_ACL_HANDLE

// CssmAclKeychainPromptSelector is a Go-name alias for CSSM_ACL_KEYCHAIN_PROMPT_SELECTOR.
type CssmAclKeychainPromptSelector = CSSM_ACL_KEYCHAIN_PROMPT_SELECTOR

// CssmAclOwnerPrototype is a Go-name alias for CSSM_ACL_OWNER_PROTOTYPE.
type CssmAclOwnerPrototype = CSSM_ACL_OWNER_PROTOTYPE

// CssmAclOwnerPrototypePtr is a Go-name alias for CSSM_ACL_OWNER_PROTOTYPE_PTR.
type CssmAclOwnerPrototypePtr = CSSM_ACL_OWNER_PROTOTYPE_PTR

// CssmAclPreauthTrackingState is a Go-name alias for CSSM_ACL_PREAUTH_TRACKING_STATE.
type CssmAclPreauthTrackingState = CSSM_ACL_PREAUTH_TRACKING_STATE

// CssmAclProcessSubjectSelector is a Go-name alias for CSSM_ACL_PROCESS_SUBJECT_SELECTOR.
type CssmAclProcessSubjectSelector = CSSM_ACL_PROCESS_SUBJECT_SELECTOR

// CssmAclSubjectCallback is a Go-name alias for CSSM_ACL_SUBJECT_CALLBACK.
type CssmAclSubjectCallback = CSSM_ACL_SUBJECT_CALLBACK

// CssmAclSubjectType is a Go-name alias for CSSM_ACL_SUBJECT_TYPE.
type CssmAclSubjectType = CSSM_ACL_SUBJECT_TYPE

// CssmAclValidityPeriod is a Go-name alias for CSSM_ACL_VALIDITY_PERIOD.
type CssmAclValidityPeriod = CSSM_ACL_VALIDITY_PERIOD

// CssmAclValidityPeriodPtr is a Go-name alias for CSSM_ACL_VALIDITY_PERIOD_PTR.
type CssmAclValidityPeriodPtr = CSSM_ACL_VALIDITY_PERIOD_PTR

// CssmAcHandle is a Go-name alias for CSSM_AC_HANDLE.
type CssmAcHandle = CSSM_AC_HANDLE

// CssmAlgorithms is a Go-name alias for CSSM_ALGORITHMS.
type CssmAlgorithms = CSSM_ALGORITHMS

// CssmAPIMemoryFuncs is a Go-name alias for CSSM_API_MEMORY_FUNCS.
type CssmAPIMemoryFuncs = CSSM_API_MEMORY_FUNCS

// CssmAPIMemoryFuncsPtr is a Go-name alias for CSSM_API_MEMORY_FUNCS_PTR.
type CssmAPIMemoryFuncsPtr = CSSM_API_MEMORY_FUNCS_PTR

// CssmAPIModuleEventHandler is a Go-name alias for CSSM_API_ModuleEventHandler.
type CssmAPIModuleEventHandler = CSSM_API_ModuleEventHandler

// CssmApplecspdlDbChangePasswordParameters is a Go-name alias for CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS.
type CssmApplecspdlDbChangePasswordParameters = CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS

// CssmApplecspdlDbChangePasswordParametersPtr is a Go-name alias for CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS_PTR.
type CssmApplecspdlDbChangePasswordParametersPtr = CSSM_APPLECSPDL_DB_CHANGE_PASSWORD_PARAMETERS_PTR

// CssmApplecspdlDbIsLockedParameters is a Go-name alias for CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS.
type CssmApplecspdlDbIsLockedParameters = CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS

// CssmApplecspdlDbIsLockedParametersPtr is a Go-name alias for CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS_PTR.
type CssmApplecspdlDbIsLockedParametersPtr = CSSM_APPLECSPDL_DB_IS_LOCKED_PARAMETERS_PTR

// CssmApplecspdlDbSettingsParameters is a Go-name alias for CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS.
type CssmApplecspdlDbSettingsParameters = CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS

// CssmApplecspdlDbSettingsParametersPtr is a Go-name alias for CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS_PTR.
type CssmApplecspdlDbSettingsParametersPtr = CSSM_APPLECSPDL_DB_SETTINGS_PARAMETERS_PTR

// CssmAppledlOpenParametersPtr is a Go-name alias for CSSM_APPLEDL_OPEN_PARAMETERS_PTR.
type CssmAppledlOpenParametersPtr = CSSM_APPLEDL_OPEN_PARAMETERS_PTR

// CssmAppleTpActionFlags is a Go-name alias for CSSM_APPLE_TP_ACTION_FLAGS.
type CssmAppleTpActionFlags = CSSM_APPLE_TP_ACTION_FLAGS

// CssmAppleTpCrlOptFlags is a Go-name alias for CSSM_APPLE_TP_CRL_OPT_FLAGS.
type CssmAppleTpCrlOptFlags = CSSM_APPLE_TP_CRL_OPT_FLAGS

// CssmAttachFlags is a Go-name alias for CSSM_ATTACH_FLAGS.
type CssmAttachFlags = CSSM_ATTACH_FLAGS

// CssmAttributeType is a Go-name alias for CSSM_ATTRIBUTE_TYPE.
type CssmAttributeType = CSSM_ATTRIBUTE_TYPE

// CssmAuthorizationgroup is a Go-name alias for CSSM_AUTHORIZATIONGROUP.
type CssmAuthorizationgroup = CSSM_AUTHORIZATIONGROUP

// CssmAuthorizationgroupPtr is a Go-name alias for CSSM_AUTHORIZATIONGROUP_PTR.
type CssmAuthorizationgroupPtr = CSSM_AUTHORIZATIONGROUP_PTR

// CssmBaseCerts is a Go-name alias for CSSM_BASE_CERTS.
type CssmBaseCerts = CSSM_BASE_CERTS

// CssmBaseCertsPtr is a Go-name alias for CSSM_BASE_CERTS_PTR.
type CssmBaseCertsPtr = CSSM_BASE_CERTS_PTR

// CssmBerTag is a Go-name alias for CSSM_BER_TAG.
type CssmBerTag = CSSM_BER_TAG

// CssmBitmask is a Go-name alias for CSSM_BITMASK.
type CssmBitmask = CSSM_BITMASK

// CssmBool is a Go-name alias for CSSM_BOOL.
type CssmBool = CSSM_BOOL

// CssmCallback is a Go-name alias for CSSM_CALLBACK.
type CssmCallback = CSSM_CALLBACK

// CssmCalloc is a Go-name alias for CSSM_CALLOC.
type CssmCalloc = CSSM_CALLOC

// CssmCcHandle is a Go-name alias for CSSM_CC_HANDLE.
type CssmCcHandle = CSSM_CC_HANDLE

// CssmCertgroupPtr is a Go-name alias for CSSM_CERTGROUP_PTR.
type CssmCertgroupPtr = CSSM_CERTGROUP_PTR

// CssmCertgroupType is a Go-name alias for CSSM_CERTGROUP_TYPE.
type CssmCertgroupType = CSSM_CERTGROUP_TYPE

// CssmCertgroupTypePtr is a Go-name alias for CSSM_CERTGROUP_TYPE_PTR.
type CssmCertgroupTypePtr = CSSM_CERTGROUP_TYPE_PTR

// CssmCertBundle is a Go-name alias for CSSM_CERT_BUNDLE.
type CssmCertBundle = CSSM_CERT_BUNDLE

// CssmCertBundleHeader is a Go-name alias for CSSM_CERT_BUNDLE_HEADER.
type CssmCertBundleHeader = CSSM_CERT_BUNDLE_HEADER

// CssmCertBundleHeaderPtr is a Go-name alias for CSSM_CERT_BUNDLE_HEADER_PTR.
type CssmCertBundleHeaderPtr = CSSM_CERT_BUNDLE_HEADER_PTR

// CssmCertBundlePtr is a Go-name alias for CSSM_CERT_BUNDLE_PTR.
type CssmCertBundlePtr = CSSM_CERT_BUNDLE_PTR

// CssmCertBundleType is a Go-name alias for CSSM_CERT_BUNDLE_TYPE.
type CssmCertBundleType = CSSM_CERT_BUNDLE_TYPE

// CssmCertEncoding is a Go-name alias for CSSM_CERT_ENCODING.
type CssmCertEncoding = CSSM_CERT_ENCODING

// CssmCertEncodingPtr is a Go-name alias for CSSM_CERT_ENCODING_PTR.
type CssmCertEncodingPtr = CSSM_CERT_ENCODING_PTR

// CssmCertPair is a Go-name alias for CSSM_CERT_PAIR.
type CssmCertPair = CSSM_CERT_PAIR

// CssmCertPairPtr is a Go-name alias for CSSM_CERT_PAIR_PTR.
type CssmCertPairPtr = CSSM_CERT_PAIR_PTR

// CssmCertParseFormat is a Go-name alias for CSSM_CERT_PARSE_FORMAT.
type CssmCertParseFormat = CSSM_CERT_PARSE_FORMAT

// CssmCertParseFormatPtr is a Go-name alias for CSSM_CERT_PARSE_FORMAT_PTR.
type CssmCertParseFormatPtr = CSSM_CERT_PARSE_FORMAT_PTR

// CssmCertType is a Go-name alias for CSSM_CERT_TYPE.
type CssmCertType = CSSM_CERT_TYPE

// CssmCertTypePtr is a Go-name alias for CSSM_CERT_TYPE_PTR.
type CssmCertTypePtr = CSSM_CERT_TYPE_PTR

// CssmChallengeCallback is a Go-name alias for CSSM_CHALLENGE_CALLBACK.
type CssmChallengeCallback = CSSM_CHALLENGE_CALLBACK

// CssmClHandle is a Go-name alias for CSSM_CL_HANDLE.
type CssmClHandle = CSSM_CL_HANDLE

// CssmClTemplateType is a Go-name alias for CSSM_CL_TEMPLATE_TYPE.
type CssmClTemplateType = CSSM_CL_TEMPLATE_TYPE

// CssmContext is a Go-name alias for CSSM_CONTEXT.
type CssmContext = CSSM_CONTEXT

// CssmContextAttribute is a Go-name alias for CSSM_CONTEXT_ATTRIBUTE.
type CssmContextAttribute = CSSM_CONTEXT_ATTRIBUTE

// CssmContextAttributePtr is a Go-name alias for CSSM_CONTEXT_ATTRIBUTE_PTR.
type CssmContextAttributePtr = CSSM_CONTEXT_ATTRIBUTE_PTR

// CssmContextPtr is a Go-name alias for CSSM_CONTEXT_PTR.
type CssmContextPtr = CSSM_CONTEXT_PTR

// CssmContextType is a Go-name alias for CSSM_CONTEXT_TYPE.
type CssmContextType = CSSM_CONTEXT_TYPE

// CssmCrlgroupPtr is a Go-name alias for CSSM_CRLGROUP_PTR.
type CssmCrlgroupPtr = CSSM_CRLGROUP_PTR

// CssmCrlgroupType is a Go-name alias for CSSM_CRLGROUP_TYPE.
type CssmCrlgroupType = CSSM_CRLGROUP_TYPE

// CssmCrlgroupTypePtr is a Go-name alias for CSSM_CRLGROUP_TYPE_PTR.
type CssmCrlgroupTypePtr = CSSM_CRLGROUP_TYPE_PTR

// CssmCrlEncodingPtr is a Go-name alias for CSSM_CRL_ENCODING_PTR.
type CssmCrlEncodingPtr = CSSM_CRL_ENCODING_PTR

// CssmCrlPair is a Go-name alias for CSSM_CRL_PAIR.
type CssmCrlPair = CSSM_CRL_PAIR

// CssmCrlPairPtr is a Go-name alias for CSSM_CRL_PAIR_PTR.
type CssmCrlPairPtr = CSSM_CRL_PAIR_PTR

// CssmCrlParseFormat is a Go-name alias for CSSM_CRL_PARSE_FORMAT.
type CssmCrlParseFormat = CSSM_CRL_PARSE_FORMAT

// CssmCrlParseFormatPtr is a Go-name alias for CSSM_CRL_PARSE_FORMAT_PTR.
type CssmCrlParseFormatPtr = CSSM_CRL_PARSE_FORMAT_PTR

// CssmCrlTypePtr is a Go-name alias for CSSM_CRL_TYPE_PTR.
type CssmCrlTypePtr = CSSM_CRL_TYPE_PTR

// CssmCryptoData is a Go-name alias for CSSM_CRYPTO_DATA.
type CssmCryptoData = CSSM_CRYPTO_DATA

// CssmCryptoDataPtr is a Go-name alias for CSSM_CRYPTO_DATA_PTR.
type CssmCryptoDataPtr = CSSM_CRYPTO_DATA_PTR

// CssmCsptype is a Go-name alias for CSSM_CSPTYPE.
type CssmCsptype = CSSM_CSPTYPE

// CssmCspFlags is a Go-name alias for CSSM_CSP_FLAGS.
type CssmCspFlags = CSSM_CSP_FLAGS

// CssmCspHandle is a Go-name alias for CSSM_CSP_HANDLE.
type CssmCspHandle = CSSM_CSP_HANDLE

// CssmCspOperationalStatistics is a Go-name alias for CSSM_CSP_OPERATIONAL_STATISTICS.
type CssmCspOperationalStatistics = CSSM_CSP_OPERATIONAL_STATISTICS

// CssmCspOperationalStatisticsPtr is a Go-name alias for CSSM_CSP_OPERATIONAL_STATISTICS_PTR.
type CssmCspOperationalStatisticsPtr = CSSM_CSP_OPERATIONAL_STATISTICS_PTR

// CssmCspReaderFlags is a Go-name alias for CSSM_CSP_READER_FLAGS.
type CssmCspReaderFlags = CSSM_CSP_READER_FLAGS

// CssmDataPtr is a Go-name alias for CSSM_DATA_PTR.
type CssmDataPtr = CSSM_DATA_PTR

// CssmDate is a Go-name alias for CSSM_DATE.
type CssmDate = CSSM_DATE

// CssmDatePtr is a Go-name alias for CSSM_DATE_PTR.
type CssmDatePtr = CSSM_DATE_PTR

// CssmDbinfo is a Go-name alias for CSSM_DBINFO.
type CssmDbinfo = CSSM_DBINFO

// CssmDbinfoPtr is a Go-name alias for CSSM_DBINFO_PTR.
type CssmDbinfoPtr = CSSM_DBINFO_PTR

// CssmDbAccessType is a Go-name alias for CSSM_DB_ACCESS_TYPE.
type CssmDbAccessType = CSSM_DB_ACCESS_TYPE

// CssmDbAccessTypePtr is a Go-name alias for CSSM_DB_ACCESS_TYPE_PTR.
type CssmDbAccessTypePtr = CSSM_DB_ACCESS_TYPE_PTR

// CssmDbAttributeData is a Go-name alias for CSSM_DB_ATTRIBUTE_DATA.
type CssmDbAttributeData = CSSM_DB_ATTRIBUTE_DATA

// CssmDbAttributeDataPtr is a Go-name alias for CSSM_DB_ATTRIBUTE_DATA_PTR.
type CssmDbAttributeDataPtr = CSSM_DB_ATTRIBUTE_DATA_PTR

// CssmDbAttributeFormatPtr is a Go-name alias for CSSM_DB_ATTRIBUTE_FORMAT_PTR.
type CssmDbAttributeFormatPtr = CSSM_DB_ATTRIBUTE_FORMAT_PTR

// CssmDbAttributeInfo is a Go-name alias for CSSM_DB_ATTRIBUTE_INFO.
type CssmDbAttributeInfo = CSSM_DB_ATTRIBUTE_INFO

// CssmDbAttributeInfoPtr is a Go-name alias for CSSM_DB_ATTRIBUTE_INFO_PTR.
type CssmDbAttributeInfoPtr = CSSM_DB_ATTRIBUTE_INFO_PTR

// CssmDbAttributeNameFormat is a Go-name alias for CSSM_DB_ATTRIBUTE_NAME_FORMAT.
type CssmDbAttributeNameFormat = CSSM_DB_ATTRIBUTE_NAME_FORMAT

// CssmDbAttributeNameFormatPtr is a Go-name alias for CSSM_DB_ATTRIBUTE_NAME_FORMAT_PTR.
type CssmDbAttributeNameFormatPtr = CSSM_DB_ATTRIBUTE_NAME_FORMAT_PTR

// CssmDbConjunctive is a Go-name alias for CSSM_DB_CONJUNCTIVE.
type CssmDbConjunctive = CSSM_DB_CONJUNCTIVE

// CssmDbConjunctivePtr is a Go-name alias for CSSM_DB_CONJUNCTIVE_PTR.
type CssmDbConjunctivePtr = CSSM_DB_CONJUNCTIVE_PTR

// CssmDbHandle is a Go-name alias for CSSM_DB_HANDLE.
type CssmDbHandle = CSSM_DB_HANDLE

// CssmDbIndexedDataLocation is a Go-name alias for CSSM_DB_INDEXED_DATA_LOCATION.
type CssmDbIndexedDataLocation = CSSM_DB_INDEXED_DATA_LOCATION

// CssmDbIndexInfo is a Go-name alias for CSSM_DB_INDEX_INFO.
type CssmDbIndexInfo = CSSM_DB_INDEX_INFO

// CssmDbIndexInfoPtr is a Go-name alias for CSSM_DB_INDEX_INFO_PTR.
type CssmDbIndexInfoPtr = CSSM_DB_INDEX_INFO_PTR

// CssmDbIndexType is a Go-name alias for CSSM_DB_INDEX_TYPE.
type CssmDbIndexType = CSSM_DB_INDEX_TYPE

// CssmDbModifyMode is a Go-name alias for CSSM_DB_MODIFY_MODE.
type CssmDbModifyMode = CSSM_DB_MODIFY_MODE

// CssmDbOperator is a Go-name alias for CSSM_DB_OPERATOR.
type CssmDbOperator = CSSM_DB_OPERATOR

// CssmDbOperatorPtr is a Go-name alias for CSSM_DB_OPERATOR_PTR.
type CssmDbOperatorPtr = CSSM_DB_OPERATOR_PTR

// CssmDbParsingModuleInfo is a Go-name alias for CSSM_DB_PARSING_MODULE_INFO.
type CssmDbParsingModuleInfo = CSSM_DB_PARSING_MODULE_INFO

// CssmDbParsingModuleInfoPtr is a Go-name alias for CSSM_DB_PARSING_MODULE_INFO_PTR.
type CssmDbParsingModuleInfoPtr = CSSM_DB_PARSING_MODULE_INFO_PTR

// CssmDbRecordtype is a Go-name alias for CSSM_DB_RECORDTYPE.
type CssmDbRecordtype = CSSM_DB_RECORDTYPE

// CssmDbRecordAttributeData is a Go-name alias for CSSM_DB_RECORD_ATTRIBUTE_DATA.
type CssmDbRecordAttributeData = CSSM_DB_RECORD_ATTRIBUTE_DATA

// CssmDbRecordAttributeDataPtr is a Go-name alias for CSSM_DB_RECORD_ATTRIBUTE_DATA_PTR.
type CssmDbRecordAttributeDataPtr = CSSM_DB_RECORD_ATTRIBUTE_DATA_PTR

// CssmDbRecordAttributeInfo is a Go-name alias for CSSM_DB_RECORD_ATTRIBUTE_INFO.
type CssmDbRecordAttributeInfo = CSSM_DB_RECORD_ATTRIBUTE_INFO

// CssmDbRecordAttributeInfoPtr is a Go-name alias for CSSM_DB_RECORD_ATTRIBUTE_INFO_PTR.
type CssmDbRecordAttributeInfoPtr = CSSM_DB_RECORD_ATTRIBUTE_INFO_PTR

// CssmDbRecordIndexInfo is a Go-name alias for CSSM_DB_RECORD_INDEX_INFO.
type CssmDbRecordIndexInfo = CSSM_DB_RECORD_INDEX_INFO

// CssmDbRecordIndexInfoPtr is a Go-name alias for CSSM_DB_RECORD_INDEX_INFO_PTR.
type CssmDbRecordIndexInfoPtr = CSSM_DB_RECORD_INDEX_INFO_PTR

// CssmDbRetrievalModes is a Go-name alias for CSSM_DB_RETRIEVAL_MODES.
type CssmDbRetrievalModes = CSSM_DB_RETRIEVAL_MODES

// CssmDbSchemaAttributeInfo is a Go-name alias for CSSM_DB_SCHEMA_ATTRIBUTE_INFO.
type CssmDbSchemaAttributeInfo = CSSM_DB_SCHEMA_ATTRIBUTE_INFO

// CssmDbSchemaAttributeInfoPtr is a Go-name alias for CSSM_DB_SCHEMA_ATTRIBUTE_INFO_PTR.
type CssmDbSchemaAttributeInfoPtr = CSSM_DB_SCHEMA_ATTRIBUTE_INFO_PTR

// CssmDbSchemaIndexInfo is a Go-name alias for CSSM_DB_SCHEMA_INDEX_INFO.
type CssmDbSchemaIndexInfo = CSSM_DB_SCHEMA_INDEX_INFO

// CssmDbSchemaIndexInfoPtr is a Go-name alias for CSSM_DB_SCHEMA_INDEX_INFO_PTR.
type CssmDbSchemaIndexInfoPtr = CSSM_DB_SCHEMA_INDEX_INFO_PTR

// CssmDbUniqueRecord is a Go-name alias for CSSM_DB_UNIQUE_RECORD.
type CssmDbUniqueRecord = CSSM_DB_UNIQUE_RECORD

// CssmDbUniqueRecordPtr is a Go-name alias for CSSM_DB_UNIQUE_RECORD_PTR.
type CssmDbUniqueRecordPtr = CSSM_DB_UNIQUE_RECORD_PTR

// CssmDltype is a Go-name alias for CSSM_DLTYPE.
type CssmDltype = CSSM_DLTYPE

// CssmDltypePtr is a Go-name alias for CSSM_DLTYPE_PTR.
type CssmDltypePtr = CSSM_DLTYPE_PTR

// CssmDlCustomAttributes is a Go-name alias for CSSM_DL_CUSTOM_ATTRIBUTES.
type CssmDlCustomAttributes = CSSM_DL_CUSTOM_ATTRIBUTES

// CssmDlDbHandle is a Go-name alias for CSSM_DL_DB_HANDLE.
type CssmDlDbHandle = CSSM_DL_DB_HANDLE

// CssmDlDbHandlePtr is a Go-name alias for CSSM_DL_DB_HANDLE_PTR.
type CssmDlDbHandlePtr = CSSM_DL_DB_HANDLE_PTR

// CssmDlDbList is a Go-name alias for CSSM_DL_DB_LIST.
type CssmDlDbList = CSSM_DL_DB_LIST

// CssmDlDbListPtr is a Go-name alias for CSSM_DL_DB_LIST_PTR.
type CssmDlDbListPtr = CSSM_DL_DB_LIST_PTR

// CssmDlFfsAttributes is a Go-name alias for CSSM_DL_FFS_ATTRIBUTES.
type CssmDlFfsAttributes = CSSM_DL_FFS_ATTRIBUTES

// CssmDlHandle is a Go-name alias for CSSM_DL_HANDLE.
type CssmDlHandle = CSSM_DL_HANDLE

// CssmDlLdapAttributes is a Go-name alias for CSSM_DL_LDAP_ATTRIBUTES.
type CssmDlLdapAttributes = CSSM_DL_LDAP_ATTRIBUTES

// CssmDlOdbcAttributes is a Go-name alias for CSSM_DL_ODBC_ATTRIBUTES.
type CssmDlOdbcAttributes = CSSM_DL_ODBC_ATTRIBUTES

// CssmDlPkcs11Attribute is a Go-name alias for CSSM_DL_PKCS11_ATTRIBUTE.
type CssmDlPkcs11Attribute = CSSM_DL_PKCS11_ATTRIBUTE

// CssmDlPkcs11AttributePtr is a Go-name alias for CSSM_DL_PKCS11_ATTRIBUTE_PTR.
type CssmDlPkcs11AttributePtr = CSSM_DL_PKCS11_ATTRIBUTE_PTR

// CssmEncodedCert is a Go-name alias for CSSM_ENCODED_CERT.
type CssmEncodedCert = CSSM_ENCODED_CERT

// CssmEncodedCertPtr is a Go-name alias for CSSM_ENCODED_CERT_PTR.
type CssmEncodedCertPtr = CSSM_ENCODED_CERT_PTR

// CssmEncodedCrl is a Go-name alias for CSSM_ENCODED_CRL.
type CssmEncodedCrl = CSSM_ENCODED_CRL

// CssmEncodedCrlPtr is a Go-name alias for CSSM_ENCODED_CRL_PTR.
type CssmEncodedCrlPtr = CSSM_ENCODED_CRL_PTR

// CssmEncryptMode is a Go-name alias for CSSM_ENCRYPT_MODE.
type CssmEncryptMode = CSSM_ENCRYPT_MODE

// CssmEvidence is a Go-name alias for CSSM_EVIDENCE.
type CssmEvidence = CSSM_EVIDENCE

// CssmEvidencePtr is a Go-name alias for CSSM_EVIDENCE_PTR.
type CssmEvidencePtr = CSSM_EVIDENCE_PTR

// CssmField is a Go-name alias for CSSM_FIELD.
type CssmField = CSSM_FIELD

// CssmFieldgroup is a Go-name alias for CSSM_FIELDGROUP.
type CssmFieldgroup = CSSM_FIELDGROUP

// CssmFieldgroupPtr is a Go-name alias for CSSM_FIELDGROUP_PTR.
type CssmFieldgroupPtr = CSSM_FIELDGROUP_PTR

// CssmFieldPtr is a Go-name alias for CSSM_FIELD_PTR.
type CssmFieldPtr = CSSM_FIELD_PTR

// CssmFree is a Go-name alias for CSSM_FREE.
type CssmFree = CSSM_FREE

// CssmFuncNameAddr is a Go-name alias for CSSM_FUNC_NAME_ADDR.
type CssmFuncNameAddr = CSSM_FUNC_NAME_ADDR

// CssmFuncNameAddrPtr is a Go-name alias for CSSM_FUNC_NAME_ADDR_PTR.
type CssmFuncNameAddrPtr = CSSM_FUNC_NAME_ADDR_PTR

// CssmGuid is a Go-name alias for CSSM_GUID.
type CssmGuid = CSSM_GUID

// CssmGuidPtr is a Go-name alias for CSSM_GUID_PTR.
type CssmGuidPtr = CSSM_GUID_PTR

// CssmHandle is a Go-name alias for CSSM_HANDLE.
type CssmHandle = CSSM_HANDLE

// CssmHandlePtr is a Go-name alias for CSSM_HANDLE_PTR.
type CssmHandlePtr = CSSM_HANDLE_PTR

// CssmHeaderversion is a Go-name alias for CSSM_HEADERVERSION.
type CssmHeaderversion = CSSM_HEADERVERSION

// CssmIntptr is a Go-name alias for CSSM_INTPTR.
type CssmIntptr = CSSM_INTPTR

// CssmKeaDeriveParams is a Go-name alias for CSSM_KEA_DERIVE_PARAMS.
type CssmKeaDeriveParams = CSSM_KEA_DERIVE_PARAMS

// CssmKeaDeriveParamsPtr is a Go-name alias for CSSM_KEA_DERIVE_PARAMS_PTR.
type CssmKeaDeriveParamsPtr = CSSM_KEA_DERIVE_PARAMS_PTR

// CssmKey is a Go-name alias for CSSM_KEY.
type CssmKey = CSSM_KEY

// CssmKeyattrFlags is a Go-name alias for CSSM_KEYATTR_FLAGS.
type CssmKeyattrFlags = CSSM_KEYATTR_FLAGS

// CssmKeyblobFormat is a Go-name alias for CSSM_KEYBLOB_FORMAT.
type CssmKeyblobFormat = CSSM_KEYBLOB_FORMAT

// CssmKeyblobType is a Go-name alias for CSSM_KEYBLOB_TYPE.
type CssmKeyblobType = CSSM_KEYBLOB_TYPE

// CssmKeyheaderPtr is a Go-name alias for CSSM_KEYHEADER_PTR.
type CssmKeyheaderPtr = CSSM_KEYHEADER_PTR

// CssmKeyPtr is a Go-name alias for CSSM_KEY_PTR.
type CssmKeyPtr = CSSM_KEY_PTR

// CssmKeySize is a Go-name alias for CSSM_KEY_SIZE.
type CssmKeySize = CSSM_KEY_SIZE

// CssmKeySizePtr is a Go-name alias for CSSM_KEY_SIZE_PTR.
type CssmKeySizePtr = CSSM_KEY_SIZE_PTR

// CssmKeyType is a Go-name alias for CSSM_KEY_TYPE.
type CssmKeyType = CSSM_KEY_TYPE

// CssmKrspHandle is a Go-name alias for CSSM_KRSP_HANDLE.
type CssmKrspHandle = CSSM_KRSP_HANDLE

// CssmKrsubservice is a Go-name alias for CSSM_KRSUBSERVICE.
type CssmKrsubservice = CSSM_KRSUBSERVICE

// CssmKrsubservicePtr is a Go-name alias for CSSM_KRSUBSERVICE_PTR.
type CssmKrsubservicePtr = CSSM_KRSUBSERVICE_PTR

// CssmKrName is a Go-name alias for CSSM_KR_NAME.
type CssmKrName = CSSM_KR_NAME

// CssmKrPolicyFlags is a Go-name alias for CSSM_KR_POLICY_FLAGS.
type CssmKrPolicyFlags = CSSM_KR_POLICY_FLAGS

// CssmKrPolicyInfo is a Go-name alias for CSSM_KR_POLICY_INFO.
type CssmKrPolicyInfo = CSSM_KR_POLICY_INFO

// CssmKrPolicyInfoPtr is a Go-name alias for CSSM_KR_POLICY_INFO_PTR.
type CssmKrPolicyInfoPtr = CSSM_KR_POLICY_INFO_PTR

// CssmKrPolicyListItem is a Go-name alias for CSSM_KR_POLICY_LIST_ITEM.
type CssmKrPolicyListItem = CSSM_KR_POLICY_LIST_ITEM

// CssmKrPolicyListItemPtr is a Go-name alias for CSSM_KR_POLICY_LIST_ITEM_PTR.
type CssmKrPolicyListItemPtr = CSSM_KR_POLICY_LIST_ITEM_PTR

// CssmKrPolicyType is a Go-name alias for CSSM_KR_POLICY_TYPE.
type CssmKrPolicyType = CSSM_KR_POLICY_TYPE

// CssmKrProfile is a Go-name alias for CSSM_KR_PROFILE.
type CssmKrProfile = CSSM_KR_PROFILE

// CssmKrProfilePtr is a Go-name alias for CSSM_KR_PROFILE_PTR.
type CssmKrProfilePtr = CSSM_KR_PROFILE_PTR

// CssmKrWrappedproductInfo is a Go-name alias for CSSM_KR_WRAPPEDPRODUCT_INFO.
type CssmKrWrappedproductInfo = CSSM_KR_WRAPPEDPRODUCT_INFO

// CssmKrWrappedproductInfoPtr is a Go-name alias for CSSM_KR_WRAPPEDPRODUCT_INFO_PTR.
type CssmKrWrappedproductInfoPtr = CSSM_KR_WRAPPEDPRODUCT_INFO_PTR

// CssmList is a Go-name alias for CSSM_LIST.
type CssmList = CSSM_LIST

// CssmListElementPtr is a Go-name alias for CSSM_LIST_ELEMENT_PTR.
type CssmListElementPtr = CSSM_LIST_ELEMENT_PTR

// CssmListElementType is a Go-name alias for CSSM_LIST_ELEMENT_TYPE.
type CssmListElementType = CSSM_LIST_ELEMENT_TYPE

// CssmListElementTypePtr is a Go-name alias for CSSM_LIST_ELEMENT_TYPE_PTR.
type CssmListElementTypePtr = CSSM_LIST_ELEMENT_TYPE_PTR

// CssmListPtr is a Go-name alias for CSSM_LIST_PTR.
type CssmListPtr = CSSM_LIST_PTR

// CssmListTypePtr is a Go-name alias for CSSM_LIST_TYPE_PTR.
type CssmListTypePtr = CSSM_LIST_TYPE_PTR

// CssmLongHandle is a Go-name alias for CSSM_LONG_HANDLE.
type CssmLongHandle = CSSM_LONG_HANDLE

// CssmLongHandlePtr is a Go-name alias for CSSM_LONG_HANDLE_PTR.
type CssmLongHandlePtr = CSSM_LONG_HANDLE_PTR

// CssmMalloc is a Go-name alias for CSSM_MALLOC.
type CssmMalloc = CSSM_MALLOC

// CssmManagerEventNotification is a Go-name alias for CSSM_MANAGER_EVENT_NOTIFICATION.
type CssmManagerEventNotification = CSSM_MANAGER_EVENT_NOTIFICATION

// CssmManagerEventNotificationPtr is a Go-name alias for CSSM_MANAGER_EVENT_NOTIFICATION_PTR.
type CssmManagerEventNotificationPtr = CSSM_MANAGER_EVENT_NOTIFICATION_PTR

// CssmManagerEventTypes is a Go-name alias for CSSM_MANAGER_EVENT_TYPES.
type CssmManagerEventTypes = CSSM_MANAGER_EVENT_TYPES

// CssmManagerRegistrationInfo is a Go-name alias for CSSM_MANAGER_REGISTRATION_INFO.
type CssmManagerRegistrationInfo = CSSM_MANAGER_REGISTRATION_INFO

// CssmManagerRegistrationInfoPtr is a Go-name alias for CSSM_MANAGER_REGISTRATION_INFO_PTR.
type CssmManagerRegistrationInfoPtr = CSSM_MANAGER_REGISTRATION_INFO_PTR

// CssmMemoryFuncs is a Go-name alias for CSSM_MEMORY_FUNCS.
type CssmMemoryFuncs = CSSM_MEMORY_FUNCS

// CssmMemoryFuncsPtr is a Go-name alias for CSSM_MEMORY_FUNCS_PTR.
type CssmMemoryFuncsPtr = CSSM_MEMORY_FUNCS_PTR

// CssmModuleEvent is a Go-name alias for CSSM_MODULE_EVENT.
type CssmModuleEvent = CSSM_MODULE_EVENT

// CssmModuleEventPtr is a Go-name alias for CSSM_MODULE_EVENT_PTR.
type CssmModuleEventPtr = CSSM_MODULE_EVENT_PTR

// CssmModuleFuncs is a Go-name alias for CSSM_MODULE_FUNCS.
type CssmModuleFuncs = CSSM_MODULE_FUNCS

// CssmModuleFuncsPtr is a Go-name alias for CSSM_MODULE_FUNCS_PTR.
type CssmModuleFuncsPtr = CSSM_MODULE_FUNCS_PTR

// CssmModuleHandle is a Go-name alias for CSSM_MODULE_HANDLE.
type CssmModuleHandle = CSSM_MODULE_HANDLE

// CssmModuleHandlePtr is a Go-name alias for CSSM_MODULE_HANDLE_PTR.
type CssmModuleHandlePtr = CSSM_MODULE_HANDLE_PTR

// CssmNameList is a Go-name alias for CSSM_NAME_LIST.
type CssmNameList = CSSM_NAME_LIST

// CssmNameListPtr is a Go-name alias for CSSM_NAME_LIST_PTR.
type CssmNameListPtr = CSSM_NAME_LIST_PTR

// CssmNetAddress is a Go-name alias for CSSM_NET_ADDRESS.
type CssmNetAddress = CSSM_NET_ADDRESS

// CssmNetAddressPtr is a Go-name alias for CSSM_NET_ADDRESS_PTR.
type CssmNetAddressPtr = CSSM_NET_ADDRESS_PTR

// CssmNetAddressType is a Go-name alias for CSSM_NET_ADDRESS_TYPE.
type CssmNetAddressType = CSSM_NET_ADDRESS_TYPE

// CssmNetProtocol is a Go-name alias for CSSM_NET_PROTOCOL.
type CssmNetProtocol = CSSM_NET_PROTOCOL

// CssmOidPtr is a Go-name alias for CSSM_OID_PTR.
type CssmOidPtr = CSSM_OID_PTR

// CssmParsedCert is a Go-name alias for CSSM_PARSED_CERT.
type CssmParsedCert = CSSM_PARSED_CERT

// CssmParsedCertPtr is a Go-name alias for CSSM_PARSED_CERT_PTR.
type CssmParsedCertPtr = CSSM_PARSED_CERT_PTR

// CssmParsedCrl is a Go-name alias for CSSM_PARSED_CRL.
type CssmParsedCrl = CSSM_PARSED_CRL

// CssmParsedCrlPtr is a Go-name alias for CSSM_PARSED_CRL_PTR.
type CssmParsedCrlPtr = CSSM_PARSED_CRL_PTR

// CssmPkcs1OaepParams is a Go-name alias for CSSM_PKCS1_OAEP_PARAMS.
type CssmPkcs1OaepParams = CSSM_PKCS1_OAEP_PARAMS

// CssmPkcs1OaepParamsPtr is a Go-name alias for CSSM_PKCS1_OAEP_PARAMS_PTR.
type CssmPkcs1OaepParamsPtr = CSSM_PKCS1_OAEP_PARAMS_PTR

// CssmPkcs5Pbkdf1Params is a Go-name alias for CSSM_PKCS5_PBKDF1_PARAMS.
type CssmPkcs5Pbkdf1Params = CSSM_PKCS5_PBKDF1_PARAMS

// CssmPkcs5Pbkdf1ParamsPtr is a Go-name alias for CSSM_PKCS5_PBKDF1_PARAMS_PTR.
type CssmPkcs5Pbkdf1ParamsPtr = CSSM_PKCS5_PBKDF1_PARAMS_PTR

// CssmPkcs5Pbkdf2Params is a Go-name alias for CSSM_PKCS5_PBKDF2_PARAMS.
type CssmPkcs5Pbkdf2Params = CSSM_PKCS5_PBKDF2_PARAMS

// CssmPkcs5Pbkdf2ParamsPtr is a Go-name alias for CSSM_PKCS5_PBKDF2_PARAMS_PTR.
type CssmPkcs5Pbkdf2ParamsPtr = CSSM_PKCS5_PBKDF2_PARAMS_PTR

// CssmPkcs5Pbkdf2Prf is a Go-name alias for CSSM_PKCS5_PBKDF2_PRF.
type CssmPkcs5Pbkdf2Prf = CSSM_PKCS5_PBKDF2_PRF

// CssmPkcsOaepMgf is a Go-name alias for CSSM_PKCS_OAEP_MGF.
type CssmPkcsOaepMgf = CSSM_PKCS_OAEP_MGF

// CssmPrivilege is a Go-name alias for CSSM_PRIVILEGE.
type CssmPrivilege = CSSM_PRIVILEGE

// CssmProcAddr is a Go-name alias for CSSM_PROC_ADDR.
type CssmProcAddr = CSSM_PROC_ADDR

// CssmProcAddrPtr is a Go-name alias for CSSM_PROC_ADDR_PTR.
type CssmProcAddrPtr = CSSM_PROC_ADDR_PTR

// CssmPvcMode is a Go-name alias for CSSM_PVC_MODE.
type CssmPvcMode = CSSM_PVC_MODE

// CssmQuery is a Go-name alias for CSSM_QUERY.
type CssmQuery = CSSM_QUERY

// CssmQueryFlags is a Go-name alias for CSSM_QUERY_FLAGS.
type CssmQueryFlags = CSSM_QUERY_FLAGS

// CssmQueryLimits is a Go-name alias for CSSM_QUERY_LIMITS.
type CssmQueryLimits = CSSM_QUERY_LIMITS

// CssmQueryLimitsPtr is a Go-name alias for CSSM_QUERY_LIMITS_PTR.
type CssmQueryLimitsPtr = CSSM_QUERY_LIMITS_PTR

// CssmQueryPtr is a Go-name alias for CSSM_QUERY_PTR.
type CssmQueryPtr = CSSM_QUERY_PTR

// CssmQuerySizeData is a Go-name alias for CSSM_QUERY_SIZE_DATA.
type CssmQuerySizeData = CSSM_QUERY_SIZE_DATA

// CssmQuerySizeDataPtr is a Go-name alias for CSSM_QUERY_SIZE_DATA_PTR.
type CssmQuerySizeDataPtr = CSSM_QUERY_SIZE_DATA_PTR

// CssmRange is a Go-name alias for CSSM_RANGE.
type CssmRange = CSSM_RANGE

// CssmRangePtr is a Go-name alias for CSSM_RANGE_PTR.
type CssmRangePtr = CSSM_RANGE_PTR

// CssmRealloc is a Go-name alias for CSSM_REALLOC.
type CssmRealloc = CSSM_REALLOC

// CssmResourceControlContext is a Go-name alias for CSSM_RESOURCE_CONTROL_CONTEXT.
type CssmResourceControlContext = CSSM_RESOURCE_CONTROL_CONTEXT

// CssmResourceControlContextPtr is a Go-name alias for CSSM_RESOURCE_CONTROL_CONTEXT_PTR.
type CssmResourceControlContextPtr = CSSM_RESOURCE_CONTROL_CONTEXT_PTR

// CssmReturn is a Go-name alias for CSSM_RETURN.
type CssmReturn = CSSM_RETURN

// CssmSample is a Go-name alias for CSSM_SAMPLE.
type CssmSample = CSSM_SAMPLE

// CssmSamplegroup is a Go-name alias for CSSM_SAMPLEGROUP.
type CssmSamplegroup = CSSM_SAMPLEGROUP

// CssmSamplegroupPtr is a Go-name alias for CSSM_SAMPLEGROUP_PTR.
type CssmSamplegroupPtr = CSSM_SAMPLEGROUP_PTR

// CssmSamplePtr is a Go-name alias for CSSM_SAMPLE_PTR.
type CssmSamplePtr = CSSM_SAMPLE_PTR

// CssmSampleType is a Go-name alias for CSSM_SAMPLE_TYPE.
type CssmSampleType = CSSM_SAMPLE_TYPE

// CssmScFlags is a Go-name alias for CSSM_SC_FLAGS.
type CssmScFlags = CSSM_SC_FLAGS

// CssmSelectionPredicate is a Go-name alias for CSSM_SELECTION_PREDICATE.
type CssmSelectionPredicate = CSSM_SELECTION_PREDICATE

// CssmSelectionPredicatePtr is a Go-name alias for CSSM_SELECTION_PREDICATE_PTR.
type CssmSelectionPredicatePtr = CSSM_SELECTION_PREDICATE_PTR

// CssmServiceMask is a Go-name alias for CSSM_SERVICE_MASK.
type CssmServiceMask = CSSM_SERVICE_MASK

// CssmServiceType is a Go-name alias for CSSM_SERVICE_TYPE.
type CssmServiceType = CSSM_SERVICE_TYPE

// CssmSize is a Go-name alias for CSSM_SIZE.
type CssmSize = CSSM_SIZE

// CssmSpiAcFuncs is a Go-name alias for CSSM_SPI_AC_FUNCS.
type CssmSpiAcFuncs = CSSM_SPI_AC_FUNCS

// CssmSpiAcFuncsPtr is a Go-name alias for CSSM_SPI_AC_FUNCS_PTR.
type CssmSpiAcFuncsPtr = CSSM_SPI_AC_FUNCS_PTR

// CssmSpiClFuncs is a Go-name alias for CSSM_SPI_CL_FUNCS.
type CssmSpiClFuncs = CSSM_SPI_CL_FUNCS

// CssmSpiClFuncsPtr is a Go-name alias for CSSM_SPI_CL_FUNCS_PTR.
type CssmSpiClFuncsPtr = CSSM_SPI_CL_FUNCS_PTR

// CssmSpiCspFuncs is a Go-name alias for CSSM_SPI_CSP_FUNCS.
type CssmSpiCspFuncs = CSSM_SPI_CSP_FUNCS

// CssmSpiCspFuncsPtr is a Go-name alias for CSSM_SPI_CSP_FUNCS_PTR.
type CssmSpiCspFuncsPtr = CSSM_SPI_CSP_FUNCS_PTR

// CssmSpiDlFuncs is a Go-name alias for CSSM_SPI_DL_FUNCS.
type CssmSpiDlFuncs = CSSM_SPI_DL_FUNCS

// CssmSpiDlFuncsPtr is a Go-name alias for CSSM_SPI_DL_FUNCS_PTR.
type CssmSpiDlFuncsPtr = CSSM_SPI_DL_FUNCS_PTR

// CssmSpiKrFuncs is a Go-name alias for CSSM_SPI_KR_FUNCS.
type CssmSpiKrFuncs = CSSM_SPI_KR_FUNCS

// CssmSpiKrFuncsPtr is a Go-name alias for CSSM_SPI_KR_FUNCS_PTR.
type CssmSpiKrFuncsPtr = CSSM_SPI_KR_FUNCS_PTR

// CssmSpiModuleEventHandler is a Go-name alias for CSSM_SPI_ModuleEventHandler.
type CssmSpiModuleEventHandler = CSSM_SPI_ModuleEventHandler

// CssmSpiTpFuncs is a Go-name alias for CSSM_SPI_TP_FUNCS.
type CssmSpiTpFuncs = CSSM_SPI_TP_FUNCS

// CssmSpiTpFuncsPtr is a Go-name alias for CSSM_SPI_TP_FUNCS_PTR.
type CssmSpiTpFuncsPtr = CSSM_SPI_TP_FUNCS_PTR

// CssmStateFuncs is a Go-name alias for CSSM_STATE_FUNCS.
type CssmStateFuncs = CSSM_STATE_FUNCS

// CssmStateFuncsPtr is a Go-name alias for CSSM_STATE_FUNCS_PTR.
type CssmStateFuncsPtr = CSSM_STATE_FUNCS_PTR

// CssmString is a Go-name alias for CSSM_STRING.
type CssmString = CSSM_STRING

// CssmSubserviceUid is a Go-name alias for CSSM_SUBSERVICE_UID.
type CssmSubserviceUid = CSSM_SUBSERVICE_UID

// CssmSubserviceUidPtr is a Go-name alias for CSSM_SUBSERVICE_UID_PTR.
type CssmSubserviceUidPtr = CSSM_SUBSERVICE_UID_PTR

// CssmTimestring is a Go-name alias for CSSM_TIMESTRING.
type CssmTimestring = CSSM_TIMESTRING

// CssmTpAction is a Go-name alias for CSSM_TP_ACTION.
type CssmTpAction = CSSM_TP_ACTION

// CssmTpAppleCertStatus is a Go-name alias for CSSM_TP_APPLE_CERT_STATUS.
type CssmTpAppleCertStatus = CSSM_TP_APPLE_CERT_STATUS

// CssmTpAuthorityID is a Go-name alias for CSSM_TP_AUTHORITY_ID.
type CssmTpAuthorityID = CSSM_TP_AUTHORITY_ID

// CssmTpAuthorityIDPtr is a Go-name alias for CSSM_TP_AUTHORITY_ID_PTR.
type CssmTpAuthorityIDPtr = CSSM_TP_AUTHORITY_ID_PTR

// CssmTpAuthorityRequestType is a Go-name alias for CSSM_TP_AUTHORITY_REQUEST_TYPE.
type CssmTpAuthorityRequestType = CSSM_TP_AUTHORITY_REQUEST_TYPE

// CssmTpAuthorityRequestTypePtr is a Go-name alias for CSSM_TP_AUTHORITY_REQUEST_TYPE_PTR.
type CssmTpAuthorityRequestTypePtr = CSSM_TP_AUTHORITY_REQUEST_TYPE_PTR

// CssmTpCallerauthContext is a Go-name alias for CSSM_TP_CALLERAUTH_CONTEXT.
type CssmTpCallerauthContext = CSSM_TP_CALLERAUTH_CONTEXT

// CssmTpCallerauthContextPtr is a Go-name alias for CSSM_TP_CALLERAUTH_CONTEXT_PTR.
type CssmTpCallerauthContextPtr = CSSM_TP_CALLERAUTH_CONTEXT_PTR

// CssmTpCertchangeAction is a Go-name alias for CSSM_TP_CERTCHANGE_ACTION.
type CssmTpCertchangeAction = CSSM_TP_CERTCHANGE_ACTION

// CssmTpCertchangeInput is a Go-name alias for CSSM_TP_CERTCHANGE_INPUT.
type CssmTpCertchangeInput = CSSM_TP_CERTCHANGE_INPUT

// CssmTpCertchangeInputPtr is a Go-name alias for CSSM_TP_CERTCHANGE_INPUT_PTR.
type CssmTpCertchangeInputPtr = CSSM_TP_CERTCHANGE_INPUT_PTR

// CssmTpCertchangeOutput is a Go-name alias for CSSM_TP_CERTCHANGE_OUTPUT.
type CssmTpCertchangeOutput = CSSM_TP_CERTCHANGE_OUTPUT

// CssmTpCertchangeOutputPtr is a Go-name alias for CSSM_TP_CERTCHANGE_OUTPUT_PTR.
type CssmTpCertchangeOutputPtr = CSSM_TP_CERTCHANGE_OUTPUT_PTR

// CssmTpCertchangeStatus is a Go-name alias for CSSM_TP_CERTCHANGE_STATUS.
type CssmTpCertchangeStatus = CSSM_TP_CERTCHANGE_STATUS

// CssmTpCertissueInput is a Go-name alias for CSSM_TP_CERTISSUE_INPUT.
type CssmTpCertissueInput = CSSM_TP_CERTISSUE_INPUT

// CssmTpCertissueInputPtr is a Go-name alias for CSSM_TP_CERTISSUE_INPUT_PTR.
type CssmTpCertissueInputPtr = CSSM_TP_CERTISSUE_INPUT_PTR

// CssmTpCertissueOutput is a Go-name alias for CSSM_TP_CERTISSUE_OUTPUT.
type CssmTpCertissueOutput = CSSM_TP_CERTISSUE_OUTPUT

// CssmTpCertissueOutputPtr is a Go-name alias for CSSM_TP_CERTISSUE_OUTPUT_PTR.
type CssmTpCertissueOutputPtr = CSSM_TP_CERTISSUE_OUTPUT_PTR

// CssmTpCertissueStatus is a Go-name alias for CSSM_TP_CERTISSUE_STATUS.
type CssmTpCertissueStatus = CSSM_TP_CERTISSUE_STATUS

// CssmTpCertnotarizeInput is a Go-name alias for CSSM_TP_CERTNOTARIZE_INPUT.
type CssmTpCertnotarizeInput = CSSM_TP_CERTNOTARIZE_INPUT

// CssmTpCertnotarizeInputPtr is a Go-name alias for CSSM_TP_CERTNOTARIZE_INPUT_PTR.
type CssmTpCertnotarizeInputPtr = CSSM_TP_CERTNOTARIZE_INPUT_PTR

// CssmTpCertnotarizeOutput is a Go-name alias for CSSM_TP_CERTNOTARIZE_OUTPUT.
type CssmTpCertnotarizeOutput = CSSM_TP_CERTNOTARIZE_OUTPUT

// CssmTpCertnotarizeOutputPtr is a Go-name alias for CSSM_TP_CERTNOTARIZE_OUTPUT_PTR.
type CssmTpCertnotarizeOutputPtr = CSSM_TP_CERTNOTARIZE_OUTPUT_PTR

// CssmTpCertnotarizeStatus is a Go-name alias for CSSM_TP_CERTNOTARIZE_STATUS.
type CssmTpCertnotarizeStatus = CSSM_TP_CERTNOTARIZE_STATUS

// CssmTpCertreclaimInput is a Go-name alias for CSSM_TP_CERTRECLAIM_INPUT.
type CssmTpCertreclaimInput = CSSM_TP_CERTRECLAIM_INPUT

// CssmTpCertreclaimInputPtr is a Go-name alias for CSSM_TP_CERTRECLAIM_INPUT_PTR.
type CssmTpCertreclaimInputPtr = CSSM_TP_CERTRECLAIM_INPUT_PTR

// CssmTpCertreclaimOutput is a Go-name alias for CSSM_TP_CERTRECLAIM_OUTPUT.
type CssmTpCertreclaimOutput = CSSM_TP_CERTRECLAIM_OUTPUT

// CssmTpCertreclaimOutputPtr is a Go-name alias for CSSM_TP_CERTRECLAIM_OUTPUT_PTR.
type CssmTpCertreclaimOutputPtr = CSSM_TP_CERTRECLAIM_OUTPUT_PTR

// CssmTpCertreclaimStatus is a Go-name alias for CSSM_TP_CERTRECLAIM_STATUS.
type CssmTpCertreclaimStatus = CSSM_TP_CERTRECLAIM_STATUS

// CssmTpCertverifyInput is a Go-name alias for CSSM_TP_CERTVERIFY_INPUT.
type CssmTpCertverifyInput = CSSM_TP_CERTVERIFY_INPUT

// CssmTpCertverifyInputPtr is a Go-name alias for CSSM_TP_CERTVERIFY_INPUT_PTR.
type CssmTpCertverifyInputPtr = CSSM_TP_CERTVERIFY_INPUT_PTR

// CssmTpCertverifyOutput is a Go-name alias for CSSM_TP_CERTVERIFY_OUTPUT.
type CssmTpCertverifyOutput = CSSM_TP_CERTVERIFY_OUTPUT

// CssmTpCertverifyOutputPtr is a Go-name alias for CSSM_TP_CERTVERIFY_OUTPUT_PTR.
type CssmTpCertverifyOutputPtr = CSSM_TP_CERTVERIFY_OUTPUT_PTR

// CssmTpCertverifyStatus is a Go-name alias for CSSM_TP_CERTVERIFY_STATUS.
type CssmTpCertverifyStatus = CSSM_TP_CERTVERIFY_STATUS

// CssmTpConfirmResponse is a Go-name alias for CSSM_TP_CONFIRM_RESPONSE.
type CssmTpConfirmResponse = CSSM_TP_CONFIRM_RESPONSE

// CssmTpConfirmResponsePtr is a Go-name alias for CSSM_TP_CONFIRM_RESPONSE_PTR.
type CssmTpConfirmResponsePtr = CSSM_TP_CONFIRM_RESPONSE_PTR

// CssmTpConfirmStatus is a Go-name alias for CSSM_TP_CONFIRM_STATUS.
type CssmTpConfirmStatus = CSSM_TP_CONFIRM_STATUS

// CssmTpConfirmStatusPtr is a Go-name alias for CSSM_TP_CONFIRM_STATUS_PTR.
type CssmTpConfirmStatusPtr = CSSM_TP_CONFIRM_STATUS_PTR

// CssmTpCrlissueInput is a Go-name alias for CSSM_TP_CRLISSUE_INPUT.
type CssmTpCrlissueInput = CSSM_TP_CRLISSUE_INPUT

// CssmTpCrlissueInputPtr is a Go-name alias for CSSM_TP_CRLISSUE_INPUT_PTR.
type CssmTpCrlissueInputPtr = CSSM_TP_CRLISSUE_INPUT_PTR

// CssmTpCrlissueOutput is a Go-name alias for CSSM_TP_CRLISSUE_OUTPUT.
type CssmTpCrlissueOutput = CSSM_TP_CRLISSUE_OUTPUT

// CssmTpCrlissueOutputPtr is a Go-name alias for CSSM_TP_CRLISSUE_OUTPUT_PTR.
type CssmTpCrlissueOutputPtr = CSSM_TP_CRLISSUE_OUTPUT_PTR

// CssmTpCrlissueStatus is a Go-name alias for CSSM_TP_CRLISSUE_STATUS.
type CssmTpCrlissueStatus = CSSM_TP_CRLISSUE_STATUS

// CssmTpHandle is a Go-name alias for CSSM_TP_HANDLE.
type CssmTpHandle = CSSM_TP_HANDLE

// CssmTpPolicyinfo is a Go-name alias for CSSM_TP_POLICYINFO.
type CssmTpPolicyinfo = CSSM_TP_POLICYINFO

// CssmTpPolicyinfoPtr is a Go-name alias for CSSM_TP_POLICYINFO_PTR.
type CssmTpPolicyinfoPtr = CSSM_TP_POLICYINFO_PTR

// CssmTpRequestSet is a Go-name alias for CSSM_TP_REQUEST_SET.
type CssmTpRequestSet = CSSM_TP_REQUEST_SET

// CssmTpRequestSetPtr is a Go-name alias for CSSM_TP_REQUEST_SET_PTR.
type CssmTpRequestSetPtr = CSSM_TP_REQUEST_SET_PTR

// CssmTpResultSet is a Go-name alias for CSSM_TP_RESULT_SET.
type CssmTpResultSet = CSSM_TP_RESULT_SET

// CssmTpResultSetPtr is a Go-name alias for CSSM_TP_RESULT_SET_PTR.
type CssmTpResultSetPtr = CSSM_TP_RESULT_SET_PTR

// CssmTpServices is a Go-name alias for CSSM_TP_SERVICES.
type CssmTpServices = CSSM_TP_SERVICES

// CssmTpVerificationResultsCallback is a Go-name alias for CSSM_TP_VERIFICATION_RESULTS_CALLBACK.
type CssmTpVerificationResultsCallback = CSSM_TP_VERIFICATION_RESULTS_CALLBACK

// CssmTpVerifyContext is a Go-name alias for CSSM_TP_VERIFY_CONTEXT.
type CssmTpVerifyContext = CSSM_TP_VERIFY_CONTEXT

// CssmTpVerifyContextPtr is a Go-name alias for CSSM_TP_VERIFY_CONTEXT_PTR.
type CssmTpVerifyContextPtr = CSSM_TP_VERIFY_CONTEXT_PTR

// CssmTpVerifyContextResult is a Go-name alias for CSSM_TP_VERIFY_CONTEXT_RESULT.
type CssmTpVerifyContextResult = CSSM_TP_VERIFY_CONTEXT_RESULT

// CssmTpVerifyContextResultPtr is a Go-name alias for CSSM_TP_VERIFY_CONTEXT_RESULT_PTR.
type CssmTpVerifyContextResultPtr = CSSM_TP_VERIFY_CONTEXT_RESULT_PTR

// CssmTuplegroup is a Go-name alias for CSSM_TUPLEGROUP.
type CssmTuplegroup = CSSM_TUPLEGROUP

// CssmTuplegroupPtr is a Go-name alias for CSSM_TUPLEGROUP_PTR.
type CssmTuplegroupPtr = CSSM_TUPLEGROUP_PTR

// CssmTuplePtr is a Go-name alias for CSSM_TUPLE_PTR.
type CssmTuplePtr = CSSM_TUPLE_PTR

// CssmUpcalls is a Go-name alias for CSSM_UPCALLS.
type CssmUpcalls = CSSM_UPCALLS

// CssmUpcallsCalloc is a Go-name alias for CSSM_UPCALLS_CALLOC.
type CssmUpcallsCalloc = CSSM_UPCALLS_CALLOC

// CssmUpcallsFree is a Go-name alias for CSSM_UPCALLS_FREE.
type CssmUpcallsFree = CSSM_UPCALLS_FREE

// CssmUpcallsMalloc is a Go-name alias for CSSM_UPCALLS_MALLOC.
type CssmUpcallsMalloc = CSSM_UPCALLS_MALLOC

// CssmUpcallsPtr is a Go-name alias for CSSM_UPCALLS_PTR.
type CssmUpcallsPtr = CSSM_UPCALLS_PTR

// CssmUpcallsRealloc is a Go-name alias for CSSM_UPCALLS_REALLOC.
type CssmUpcallsRealloc = CSSM_UPCALLS_REALLOC

// CssmUseeTag is a Go-name alias for CSSM_USEE_TAG.
type CssmUseeTag = CSSM_USEE_TAG

// CssmVersion is a Go-name alias for CSSM_VERSION.
type CssmVersion = CSSM_VERSION

// CssmVersionPtr is a Go-name alias for CSSM_VERSION_PTR.
type CssmVersionPtr = CSSM_VERSION_PTR

// CssmWordidType is a Go-name alias for CSSM_WORDID_TYPE.
type CssmWordidType = CSSM_WORDID_TYPE

// CssmWrapKey is a Go-name alias for CSSM_WRAP_KEY.
type CssmWrapKey = CSSM_WRAP_KEY

// CssmWrapKeyPtr is a Go-name alias for CSSM_WRAP_KEY_PTR.
type CssmWrapKeyPtr = CSSM_WRAP_KEY_PTR

// CssmX509extBasicconstraints is a Go-name alias for CSSM_X509EXT_BASICCONSTRAINTS.
type CssmX509extBasicconstraints = CSSM_X509EXT_BASICCONSTRAINTS

// CssmX509extBasicconstraintsPtr is a Go-name alias for CSSM_X509EXT_BASICCONSTRAINTS_PTR.
type CssmX509extBasicconstraintsPtr = CSSM_X509EXT_BASICCONSTRAINTS_PTR

// CssmX509extDataFormat is a Go-name alias for CSSM_X509EXT_DATA_FORMAT.
type CssmX509extDataFormat = CSSM_X509EXT_DATA_FORMAT

// CssmX509extPair is a Go-name alias for CSSM_X509EXT_PAIR.
type CssmX509extPair = CSSM_X509EXT_PAIR

// CssmX509extPairPtr is a Go-name alias for CSSM_X509EXT_PAIR_PTR.
type CssmX509extPairPtr = CSSM_X509EXT_PAIR_PTR

// CssmX509extPolicyinfo is a Go-name alias for CSSM_X509EXT_POLICYINFO.
type CssmX509extPolicyinfo = CSSM_X509EXT_POLICYINFO

// CssmX509extPolicyinfoPtr is a Go-name alias for CSSM_X509EXT_POLICYINFO_PTR.
type CssmX509extPolicyinfoPtr = CSSM_X509EXT_POLICYINFO_PTR

// CssmX509extPolicyqualifierinfo is a Go-name alias for CSSM_X509EXT_POLICYQUALIFIERINFO.
type CssmX509extPolicyqualifierinfo = CSSM_X509EXT_POLICYQUALIFIERINFO

// CssmX509extPolicyqualifierinfoPtr is a Go-name alias for CSSM_X509EXT_POLICYQUALIFIERINFO_PTR.
type CssmX509extPolicyqualifierinfoPtr = CSSM_X509EXT_POLICYQUALIFIERINFO_PTR

// CssmX509extPolicyqualifiers is a Go-name alias for CSSM_X509EXT_POLICYQUALIFIERS.
type CssmX509extPolicyqualifiers = CSSM_X509EXT_POLICYQUALIFIERS

// CssmX509extPolicyqualifiersPtr is a Go-name alias for CSSM_X509EXT_POLICYQUALIFIERS_PTR.
type CssmX509extPolicyqualifiersPtr = CSSM_X509EXT_POLICYQUALIFIERS_PTR

// CssmX509extTAGandVALUE is a Go-name alias for CSSM_X509EXT_TAGandVALUE.
type CssmX509extTAGandVALUE = CSSM_X509EXT_TAGandVALUE

// CssmX509extTAGandVALUEPtr is a Go-name alias for CSSM_X509EXT_TAGandVALUE_PTR.
type CssmX509extTAGandVALUEPtr = CSSM_X509EXT_TAGandVALUE_PTR

// CssmX509AlgorithmIdentifierPtr is a Go-name alias for CSSM_X509_ALGORITHM_IDENTIFIER_PTR.
type CssmX509AlgorithmIdentifierPtr = CSSM_X509_ALGORITHM_IDENTIFIER_PTR

// CssmX509Extension is a Go-name alias for CSSM_X509_EXTENSION.
type CssmX509Extension = CSSM_X509_EXTENSION

// CssmX509Extensions is a Go-name alias for CSSM_X509_EXTENSIONS.
type CssmX509Extensions = CSSM_X509_EXTENSIONS

// CssmX509ExtensionsPtr is a Go-name alias for CSSM_X509_EXTENSIONS_PTR.
type CssmX509ExtensionsPtr = CSSM_X509_EXTENSIONS_PTR

// CssmX509ExtensionPtr is a Go-name alias for CSSM_X509_EXTENSION_PTR.
type CssmX509ExtensionPtr = CSSM_X509_EXTENSION_PTR

// CssmX509Name is a Go-name alias for CSSM_X509_NAME.
type CssmX509Name = CSSM_X509_NAME

// CssmX509NamePtr is a Go-name alias for CSSM_X509_NAME_PTR.
type CssmX509NamePtr = CSSM_X509_NAME_PTR

// CssmX509Option is a Go-name alias for CSSM_X509_OPTION.
type CssmX509Option = CSSM_X509_OPTION

// CssmX509Rdn is a Go-name alias for CSSM_X509_RDN.
type CssmX509Rdn = CSSM_X509_RDN

// CssmX509RdnPtr is a Go-name alias for CSSM_X509_RDN_PTR.
type CssmX509RdnPtr = CSSM_X509_RDN_PTR

// CssmX509RevokedCertEntry is a Go-name alias for CSSM_X509_REVOKED_CERT_ENTRY.
type CssmX509RevokedCertEntry = CSSM_X509_REVOKED_CERT_ENTRY

// CssmX509RevokedCertEntryPtr is a Go-name alias for CSSM_X509_REVOKED_CERT_ENTRY_PTR.
type CssmX509RevokedCertEntryPtr = CSSM_X509_REVOKED_CERT_ENTRY_PTR

// CssmX509RevokedCertList is a Go-name alias for CSSM_X509_REVOKED_CERT_LIST.
type CssmX509RevokedCertList = CSSM_X509_REVOKED_CERT_LIST

// CssmX509RevokedCertListPtr is a Go-name alias for CSSM_X509_REVOKED_CERT_LIST_PTR.
type CssmX509RevokedCertListPtr = CSSM_X509_REVOKED_CERT_LIST_PTR

// CssmX509Signature is a Go-name alias for CSSM_X509_SIGNATURE.
type CssmX509Signature = CSSM_X509_SIGNATURE

// CssmX509SignaturePtr is a Go-name alias for CSSM_X509_SIGNATURE_PTR.
type CssmX509SignaturePtr = CSSM_X509_SIGNATURE_PTR

// CssmX509SignedCertificate is a Go-name alias for CSSM_X509_SIGNED_CERTIFICATE.
type CssmX509SignedCertificate = CSSM_X509_SIGNED_CERTIFICATE

// CssmX509SignedCertificatePtr is a Go-name alias for CSSM_X509_SIGNED_CERTIFICATE_PTR.
type CssmX509SignedCertificatePtr = CSSM_X509_SIGNED_CERTIFICATE_PTR

// CssmX509SignedCrl is a Go-name alias for CSSM_X509_SIGNED_CRL.
type CssmX509SignedCrl = CSSM_X509_SIGNED_CRL

// CssmX509SignedCrlPtr is a Go-name alias for CSSM_X509_SIGNED_CRL_PTR.
type CssmX509SignedCrlPtr = CSSM_X509_SIGNED_CRL_PTR

// CssmX509SubjectPublicKeyInfoPtr is a Go-name alias for CSSM_X509_SUBJECT_PUBLIC_KEY_INFO_PTR.
type CssmX509SubjectPublicKeyInfoPtr = CSSM_X509_SUBJECT_PUBLIC_KEY_INFO_PTR

// CssmX509TbsCertificate is a Go-name alias for CSSM_X509_TBS_CERTIFICATE.
type CssmX509TbsCertificate = CSSM_X509_TBS_CERTIFICATE

// CssmX509TbsCertificatePtr is a Go-name alias for CSSM_X509_TBS_CERTIFICATE_PTR.
type CssmX509TbsCertificatePtr = CSSM_X509_TBS_CERTIFICATE_PTR

// CssmX509TbsCertlist is a Go-name alias for CSSM_X509_TBS_CERTLIST.
type CssmX509TbsCertlist = CSSM_X509_TBS_CERTLIST

// CssmX509TbsCertlistPtr is a Go-name alias for CSSM_X509_TBS_CERTLIST_PTR.
type CssmX509TbsCertlistPtr = CSSM_X509_TBS_CERTLIST_PTR

// CssmX509Time is a Go-name alias for CSSM_X509_TIME.
type CssmX509Time = CSSM_X509_TIME

// CssmX509TimePtr is a Go-name alias for CSSM_X509_TIME_PTR.
type CssmX509TimePtr = CSSM_X509_TIME_PTR

// CssmX509TypeValuePair is a Go-name alias for CSSM_X509_TYPE_VALUE_PAIR.
type CssmX509TypeValuePair = CSSM_X509_TYPE_VALUE_PAIR

// CssmX509TypeValuePairPtr is a Go-name alias for CSSM_X509_TYPE_VALUE_PAIR_PTR.
type CssmX509TypeValuePairPtr = CSSM_X509_TYPE_VALUE_PAIR_PTR

// CssmX509Validity is a Go-name alias for CSSM_X509_VALIDITY.
type CssmX509Validity = CSSM_X509_VALIDITY

// CssmX509ValidityPtr is a Go-name alias for CSSM_X509_VALIDITY_PTR.
type CssmX509ValidityPtr = CSSM_X509_VALIDITY_PTR

// MdsDbHandle is a Go-name alias for MDS_DB_HANDLE.
type MdsDbHandle = MDS_DB_HANDLE

// MdsFuncs is a Go-name alias for MDS_FUNCS.
type MdsFuncs = MDS_FUNCS

// MdsFuncsPtr is a Go-name alias for MDS_FUNCS_PTR.
type MdsFuncsPtr = MDS_FUNCS_PTR

// MdsHandle is a Go-name alias for MDS_HANDLE.
type MdsHandle = MDS_HANDLE

// SecObject is a Go-name alias for Sec_object_t.
type SecObject = Sec_object_t

// SecProtocolChallengeComplete is a Go-name alias for Sec_protocol_challenge_complete_t.
type SecProtocolChallengeComplete = Sec_protocol_challenge_complete_t

// SecProtocolChallenge is a Go-name alias for Sec_protocol_challenge_t.
type SecProtocolChallenge = Sec_protocol_challenge_t

// SecProtocolKeyUpdateComplete is a Go-name alias for Sec_protocol_key_update_complete_t.
type SecProtocolKeyUpdateComplete = Sec_protocol_key_update_complete_t

// SecProtocolKeyUpdate is a Go-name alias for Sec_protocol_key_update_t.
type SecProtocolKeyUpdate = Sec_protocol_key_update_t

// SecProtocolMetadata is a Go-name alias for Sec_protocol_metadata_t.
type SecProtocolMetadata = Sec_protocol_metadata_t

// SecProtocolOptions is a Go-name alias for Sec_protocol_options_t.
type SecProtocolOptions = Sec_protocol_options_t

// SecProtocolPreSharedKeySelectionComplete is a Go-name alias for Sec_protocol_pre_shared_key_selection_complete_t.
type SecProtocolPreSharedKeySelectionComplete = Sec_protocol_pre_shared_key_selection_complete_t

// SecProtocolPreSharedKeySelection is a Go-name alias for Sec_protocol_pre_shared_key_selection_t.
type SecProtocolPreSharedKeySelection = Sec_protocol_pre_shared_key_selection_t

// SecProtocolVerifyComplete is a Go-name alias for Sec_protocol_verify_complete_t.
type SecProtocolVerifyComplete = Sec_protocol_verify_complete_t

// SecProtocolVerify is a Go-name alias for Sec_protocol_verify_t.
type SecProtocolVerify = Sec_protocol_verify_t
