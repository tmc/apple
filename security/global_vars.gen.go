// Code generated from Apple documentation. DO NOT EDIT.

package security

import (
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
)

var (
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ADC_CERT_POLICY
	CSSMOID_ADC_CERT_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AD_CA_ISSUERS
	CSSMOID_AD_CA_ISSUERS unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AD_CA_REPOSITORY
	CSSMOID_AD_CA_REPOSITORY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AD_OCSP
	CSSMOID_AD_OCSP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AD_TIME_STAMPING
	CSSMOID_AD_TIME_STAMPING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_EPHEM
	CSSMOID_ANSI_DH_EPHEM unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_EPHEM_SHA1
	CSSMOID_ANSI_DH_EPHEM_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_HYBRID1
	CSSMOID_ANSI_DH_HYBRID1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_HYBRID1_SHA1
	CSSMOID_ANSI_DH_HYBRID1_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_HYBRID2
	CSSMOID_ANSI_DH_HYBRID2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_HYBRID2_SHA1
	CSSMOID_ANSI_DH_HYBRID2_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_HYBRID_ONEFLOW
	CSSMOID_ANSI_DH_HYBRID_ONEFLOW unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_ONE_FLOW
	CSSMOID_ANSI_DH_ONE_FLOW unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_ONE_FLOW_SHA1
	CSSMOID_ANSI_DH_ONE_FLOW_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_PUB_NUMBER
	CSSMOID_ANSI_DH_PUB_NUMBER unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_STATIC
	CSSMOID_ANSI_DH_STATIC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_DH_STATIC_SHA1
	CSSMOID_ANSI_DH_STATIC_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_MQV1
	CSSMOID_ANSI_MQV1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_MQV1_SHA1
	CSSMOID_ANSI_MQV1_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_MQV2
	CSSMOID_ANSI_MQV2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ANSI_MQV2_SHA1
	CSSMOID_ANSI_MQV2_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLEID_CERT_POLICY
	CSSMOID_APPLEID_CERT_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLEID_SHARING_CERT_POLICY
	CSSMOID_APPLEID_SHARING_CERT_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_ASC
	CSSMOID_APPLE_ASC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_CERT_POLICY
	CSSMOID_APPLE_CERT_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_ECDSA
	CSSMOID_APPLE_ECDSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_CODE_SIGNING
	CSSMOID_APPLE_EKU_CODE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_CODE_SIGNING_DEV
	CSSMOID_APPLE_EKU_CODE_SIGNING_DEV unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_ICHAT_ENCRYPTION
	CSSMOID_APPLE_EKU_ICHAT_ENCRYPTION unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_ICHAT_SIGNING
	CSSMOID_APPLE_EKU_ICHAT_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_PASSBOOK_SIGNING
	CSSMOID_APPLE_EKU_PASSBOOK_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_PROFILE_SIGNING
	CSSMOID_APPLE_EKU_PROFILE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_QA_PROFILE_SIGNING
	CSSMOID_APPLE_EKU_QA_PROFILE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_RESOURCE_SIGNING
	CSSMOID_APPLE_EKU_RESOURCE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EKU_SYSTEM_IDENTITY
	CSSMOID_APPLE_EKU_SYSTEM_IDENTITY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION
	CSSMOID_APPLE_EXTENSION unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_AAI_INTERMEDIATE
	CSSMOID_APPLE_EXTENSION_AAI_INTERMEDIATE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_ADC_APPLE_SIGNING
	CSSMOID_APPLE_EXTENSION_ADC_APPLE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_ADC_DEV_SIGNING
	CSSMOID_APPLE_EXTENSION_ADC_DEV_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_APPLEID_INTERMEDIATE
	CSSMOID_APPLE_EXTENSION_APPLEID_INTERMEDIATE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_APPLEID_SHARING
	CSSMOID_APPLE_EXTENSION_APPLEID_SHARING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_APPLE_SIGNING
	CSSMOID_APPLE_EXTENSION_APPLE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_CODE_SIGNING
	CSSMOID_APPLE_EXTENSION_CODE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_DEVELOPER_AUTHENTICATION
	CSSMOID_APPLE_EXTENSION_DEVELOPER_AUTHENTICATION unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_ESCROW_SERVICE
	CSSMOID_APPLE_EXTENSION_ESCROW_SERVICE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_INTERMEDIATE_MARKER
	CSSMOID_APPLE_EXTENSION_INTERMEDIATE_MARKER unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_ITMS_INTERMEDIATE
	CSSMOID_APPLE_EXTENSION_ITMS_INTERMEDIATE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_MACAPPSTORE_RECEIPT
	CSSMOID_APPLE_EXTENSION_MACAPPSTORE_RECEIPT unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_PASSBOOK_SIGNING
	CSSMOID_APPLE_EXTENSION_PASSBOOK_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_PROVISIONING_PROFILE_SIGNING
	CSSMOID_APPLE_EXTENSION_PROVISIONING_PROFILE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_SERVER_AUTHENTICATION
	CSSMOID_APPLE_EXTENSION_SERVER_AUTHENTICATION unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_SYSINT2_INTERMEDIATE
	CSSMOID_APPLE_EXTENSION_SYSINT2_INTERMEDIATE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_EXTENSION_WWDR_INTERMEDIATE
	CSSMOID_APPLE_EXTENSION_WWDR_INTERMEDIATE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_FEE
	CSSMOID_APPLE_FEE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_FEED
	CSSMOID_APPLE_FEED unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_FEEDEXP
	CSSMOID_APPLE_FEEDEXP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_FEE_MD5
	CSSMOID_APPLE_FEE_MD5 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_FEE_SHA1
	CSSMOID_APPLE_FEE_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_ISIGN
	CSSMOID_APPLE_ISIGN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_APPLEID_SHARING
	CSSMOID_APPLE_TP_APPLEID_SHARING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_CODE_SIGN
	CSSMOID_APPLE_TP_CODE_SIGN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_CODE_SIGNING
	CSSMOID_APPLE_TP_CODE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_CSR_GEN
	CSSMOID_APPLE_TP_CSR_GEN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_EAP
	CSSMOID_APPLE_TP_EAP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_ESCROW_SERVICE
	CSSMOID_APPLE_TP_ESCROW_SERVICE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_ICHAT
	CSSMOID_APPLE_TP_ICHAT unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_IP_SEC
	CSSMOID_APPLE_TP_IP_SEC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_LOCAL_CERT_GEN
	CSSMOID_APPLE_TP_LOCAL_CERT_GEN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_MACAPPSTORE_RECEIPT
	CSSMOID_APPLE_TP_MACAPPSTORE_RECEIPT unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_MOBILE_STORE
	CSSMOID_APPLE_TP_MOBILE_STORE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_PACKAGE_SIGNING
	CSSMOID_APPLE_TP_PACKAGE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_PASSBOOK_SIGNING
	CSSMOID_APPLE_TP_PASSBOOK_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_PCS_ESCROW_SERVICE
	CSSMOID_APPLE_TP_PCS_ESCROW_SERVICE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_PKINIT_CLIENT
	CSSMOID_APPLE_TP_PKINIT_CLIENT unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_PKINIT_SERVER
	CSSMOID_APPLE_TP_PKINIT_SERVER unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_PROFILE_SIGNING
	CSSMOID_APPLE_TP_PROFILE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_PROVISIONING_PROFILE_SIGNING
	CSSMOID_APPLE_TP_PROVISIONING_PROFILE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_QA_PROFILE_SIGNING
	CSSMOID_APPLE_TP_QA_PROFILE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_RESOURCE_SIGN
	CSSMOID_APPLE_TP_RESOURCE_SIGN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_REVOCATION
	CSSMOID_APPLE_TP_REVOCATION unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_REVOCATION_CRL
	CSSMOID_APPLE_TP_REVOCATION_CRL unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_REVOCATION_OCSP
	CSSMOID_APPLE_TP_REVOCATION_OCSP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_SMIME
	CSSMOID_APPLE_TP_SMIME unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_SSL
	CSSMOID_APPLE_TP_SSL unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_SW_UPDATE_SIGNING
	CSSMOID_APPLE_TP_SW_UPDATE_SIGNING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_TEST_MOBILE_STORE
	CSSMOID_APPLE_TP_TEST_MOBILE_STORE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_TP_TIMESTAMPING
	CSSMOID_APPLE_TP_TIMESTAMPING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_APPLE_X509_BASIC
	CSSMOID_APPLE_X509_BASIC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AliasedEntryName
	CSSMOID_AliasedEntryName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AuthorityInfoAccess
	CSSMOID_AuthorityInfoAccess unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AuthorityKeyIdentifier
	CSSMOID_AuthorityKeyIdentifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_AuthorityRevocationList
	CSSMOID_AuthorityRevocationList unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_BasicConstraints
	CSSMOID_BasicConstraints unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_BiometricInfo
	CSSMOID_BiometricInfo unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_BusinessCategory
	CSSMOID_BusinessCategory unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CACertificate
	CSSMOID_CACertificate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CSSMKeyStruct
	CSSMOID_CSSMKeyStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CertIssuer
	CSSMOID_CertIssuer unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Certicom
	CSSMOID_Certicom unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CerticomEllCurve
	CSSMOID_CerticomEllCurve unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CertificatePolicies
	CSSMOID_CertificatePolicies unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CertificateRevocationList
	CSSMOID_CertificateRevocationList unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ChallengePassword
	CSSMOID_ChallengePassword unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ClientAuth
	CSSMOID_ClientAuth unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveFacsimileTelephoneNumber
	CSSMOID_CollectiveFacsimileTelephoneNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveInternationalISDNNumber
	CSSMOID_CollectiveInternationalISDNNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveOrganizationName
	CSSMOID_CollectiveOrganizationName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveOrganizationalUnitName
	CSSMOID_CollectiveOrganizationalUnitName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectivePhysicalDeliveryOfficeName
	CSSMOID_CollectivePhysicalDeliveryOfficeName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectivePostOfficeBox
	CSSMOID_CollectivePostOfficeBox unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectivePostalAddress
	CSSMOID_CollectivePostalAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectivePostalCode
	CSSMOID_CollectivePostalCode unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveStateProvinceName
	CSSMOID_CollectiveStateProvinceName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveStreetAddress
	CSSMOID_CollectiveStreetAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveTelephoneNumber
	CSSMOID_CollectiveTelephoneNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveTelexNumber
	CSSMOID_CollectiveTelexNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CollectiveTelexTerminalIdentifier
	CSSMOID_CollectiveTelexTerminalIdentifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CommonName
	CSSMOID_CommonName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ContentType
	CSSMOID_ContentType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CounterSignature
	CSSMOID_CounterSignature unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CountryName
	CSSMOID_CountryName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CrlDistributionPoints
	CSSMOID_CrlDistributionPoints unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CrlNumber
	CSSMOID_CrlNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CrlReason
	CSSMOID_CrlReason unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_CrossCertificatePair
	CSSMOID_CrossCertificatePair unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DES_CBC
	CSSMOID_DES_CBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DH
	CSSMOID_DH unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DNQualifier
	CSSMOID_DNQualifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT
	CSSMOID_DOTMAC_CERT unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_EMAIL_ENCRYPT
	CSSMOID_DOTMAC_CERT_EMAIL_ENCRYPT unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_EMAIL_SIGN
	CSSMOID_DOTMAC_CERT_EMAIL_SIGN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_EXTENSION
	CSSMOID_DOTMAC_CERT_EXTENSION unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_IDENTITY
	CSSMOID_DOTMAC_CERT_IDENTITY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_POLICY
	CSSMOID_DOTMAC_CERT_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ
	CSSMOID_DOTMAC_CERT_REQ unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_FETCH
	CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_FETCH unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_LIST
	CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_LIST unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_REMOVE
	CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_REMOVE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_STORE
	CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_STORE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_EMAIL_ENCRYPT
	CSSMOID_DOTMAC_CERT_REQ_EMAIL_ENCRYPT unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_EMAIL_SIGN
	CSSMOID_DOTMAC_CERT_REQ_EMAIL_SIGN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_IDENTITY
	CSSMOID_DOTMAC_CERT_REQ_IDENTITY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_SHARED_SERVICES
	CSSMOID_DOTMAC_CERT_REQ_SHARED_SERVICES unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_VALUE_ASYNC
	CSSMOID_DOTMAC_CERT_REQ_VALUE_ASYNC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_VALUE_HOSTNAME
	CSSMOID_DOTMAC_CERT_REQ_VALUE_HOSTNAME unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_VALUE_IS_PENDING
	CSSMOID_DOTMAC_CERT_REQ_VALUE_IS_PENDING unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_VALUE_PASSWORD
	CSSMOID_DOTMAC_CERT_REQ_VALUE_PASSWORD unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_VALUE_RENEW
	CSSMOID_DOTMAC_CERT_REQ_VALUE_RENEW unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DOTMAC_CERT_REQ_VALUE_USERNAME
	CSSMOID_DOTMAC_CERT_REQ_VALUE_USERNAME unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DSA
	CSSMOID_DSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DSA_CMS
	CSSMOID_DSA_CMS unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DSA_JDK
	CSSMOID_DSA_JDK unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DeltaCrlIndicator
	CSSMOID_DeltaCrlIndicator unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Description
	CSSMOID_Description unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DestinationIndicator
	CSSMOID_DestinationIndicator unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DistinguishedName
	CSSMOID_DistinguishedName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_DomainComponent
	CSSMOID_DomainComponent unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ECDSA_WithSHA1
	CSSMOID_ECDSA_WithSHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ECDSA_WithSHA224
	CSSMOID_ECDSA_WithSHA224 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ECDSA_WithSHA256
	CSSMOID_ECDSA_WithSHA256 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ECDSA_WithSHA384
	CSSMOID_ECDSA_WithSHA384 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ECDSA_WithSHA512
	CSSMOID_ECDSA_WithSHA512 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ECDSA_WithSpecified
	CSSMOID_ECDSA_WithSpecified unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_EKU_IPSec
	CSSMOID_EKU_IPSec unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ETSI_QCS_QC_COMPLIANCE
	CSSMOID_ETSI_QCS_QC_COMPLIANCE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ETSI_QCS_QC_LIMIT_VALUE
	CSSMOID_ETSI_QCS_QC_LIMIT_VALUE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ETSI_QCS_QC_RETENTION
	CSSMOID_ETSI_QCS_QC_RETENTION unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ETSI_QCS_QC_SSCD
	CSSMOID_ETSI_QCS_QC_SSCD unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_EmailAddress
	CSSMOID_EmailAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_EmailProtection
	CSSMOID_EmailProtection unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_EnhancedSearchGuide
	CSSMOID_EnhancedSearchGuide unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ExtendedCertificateAttributes
	CSSMOID_ExtendedCertificateAttributes unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ExtendedKeyUsage
	CSSMOID_ExtendedKeyUsage unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ExtendedKeyUsageAny
	CSSMOID_ExtendedKeyUsageAny unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ExtendedUseCodeSigning
	CSSMOID_ExtendedUseCodeSigning unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_FacsimileTelephoneNumber
	CSSMOID_FacsimileTelephoneNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_GenerationQualifier
	CSSMOID_GenerationQualifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_GivenName
	CSSMOID_GivenName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_HoldInstructionCode
	CSSMOID_HoldInstructionCode unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_HouseIdentifier
	CSSMOID_HouseIdentifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_InhibitAnyPolicy
	CSSMOID_InhibitAnyPolicy unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Initials
	CSSMOID_Initials unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_InternationalISDNNumber
	CSSMOID_InternationalISDNNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_InvalidityDate
	CSSMOID_InvalidityDate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_IssuerAltName
	CSSMOID_IssuerAltName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_IssuingDistributionPoint
	CSSMOID_IssuingDistributionPoint unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_IssuingDistributionPoints
	CSSMOID_IssuingDistributionPoints unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_KERBv5_PKINIT_AUTH_DATA
	CSSMOID_KERBv5_PKINIT_AUTH_DATA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_KERBv5_PKINIT_DH_KEY_DATA
	CSSMOID_KERBv5_PKINIT_DH_KEY_DATA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_KERBv5_PKINIT_KP_CLIENT_AUTH
	CSSMOID_KERBv5_PKINIT_KP_CLIENT_AUTH unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_KERBv5_PKINIT_KP_KDC
	CSSMOID_KERBv5_PKINIT_KP_KDC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_KERBv5_PKINIT_RKEY_DATA
	CSSMOID_KERBv5_PKINIT_RKEY_DATA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_KeyUsage
	CSSMOID_KeyUsage unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_KnowledgeInformation
	CSSMOID_KnowledgeInformation unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_LocalityName
	CSSMOID_LocalityName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MACAPPSTORE_CERT_POLICY
	CSSMOID_MACAPPSTORE_CERT_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MACAPPSTORE_RECEIPT_CERT_POLICY
	CSSMOID_MACAPPSTORE_RECEIPT_CERT_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MD2
	CSSMOID_MD2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MD2WithRSA
	CSSMOID_MD2WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MD4
	CSSMOID_MD4 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MD4WithRSA
	CSSMOID_MD4WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MD5
	CSSMOID_MD5 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MD5WithRSA
	CSSMOID_MD5WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MOBILE_STORE_SIGNING_POLICY
	CSSMOID_MOBILE_STORE_SIGNING_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Member
	CSSMOID_Member unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MessageDigest
	CSSMOID_MessageDigest unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_MicrosoftSGC
	CSSMOID_MicrosoftSGC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Name
	CSSMOID_Name unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_NameConstraints
	CSSMOID_NameConstraints unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_NetscapeCertSequence
	CSSMOID_NetscapeCertSequence unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_NetscapeCertType
	CSSMOID_NetscapeCertType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_NetscapeSGC
	CSSMOID_NetscapeSGC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_OAEP_ID_PSPECIFIED
	CSSMOID_OAEP_ID_PSPECIFIED unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_OAEP_MGF1
	CSSMOID_OAEP_MGF1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_OCSPSigning
	CSSMOID_OCSPSigning unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_OID_QCS_SYNTAX_V1
	CSSMOID_OID_QCS_SYNTAX_V1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_OID_QCS_SYNTAX_V2
	CSSMOID_OID_QCS_SYNTAX_V2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ObjectClass
	CSSMOID_ObjectClass unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_OrganizationName
	CSSMOID_OrganizationName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_OrganizationalUnitName
	CSSMOID_OrganizationalUnitName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Owner
	CSSMOID_Owner unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PDA_COUNTRY_CITIZEN
	CSSMOID_PDA_COUNTRY_CITIZEN unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PDA_COUNTRY_RESIDENCE
	CSSMOID_PDA_COUNTRY_RESIDENCE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PDA_DATE_OF_BIRTH
	CSSMOID_PDA_DATE_OF_BIRTH unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PDA_GENDER
	CSSMOID_PDA_GENDER unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PDA_PLACE_OF_BIRTH
	CSSMOID_PDA_PLACE_OF_BIRTH unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_certBag
	CSSMOID_PKCS12_certBag unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_crlBag
	CSSMOID_PKCS12_crlBag unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_keyBag
	CSSMOID_PKCS12_keyBag unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_pbeWithSHAAnd128BitRC2CBC
	CSSMOID_PKCS12_pbeWithSHAAnd128BitRC2CBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_pbeWithSHAAnd128BitRC4
	CSSMOID_PKCS12_pbeWithSHAAnd128BitRC4 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_pbeWithSHAAnd2Key3DESCBC
	CSSMOID_PKCS12_pbeWithSHAAnd2Key3DESCBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_pbeWithSHAAnd3Key3DESCBC
	CSSMOID_PKCS12_pbeWithSHAAnd3Key3DESCBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_pbeWithSHAAnd40BitRC4
	CSSMOID_PKCS12_pbeWithSHAAnd40BitRC4 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_pbewithSHAAnd40BitRC2CBC
	CSSMOID_PKCS12_pbewithSHAAnd40BitRC2CBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_safeContentsBag
	CSSMOID_PKCS12_safeContentsBag unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_secretBag
	CSSMOID_PKCS12_secretBag unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS12_shroudedKeyBag
	CSSMOID_PKCS12_shroudedKeyBag unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS3
	CSSMOID_PKCS3 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_DES_EDE3_CBC
	CSSMOID_PKCS5_DES_EDE3_CBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_DIGEST_ALG
	CSSMOID_PKCS5_DIGEST_ALG unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_ENCRYPT_ALG
	CSSMOID_PKCS5_ENCRYPT_ALG unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_HMAC_SHA1
	CSSMOID_PKCS5_HMAC_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_PBES2
	CSSMOID_PKCS5_PBES2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_PBKDF2
	CSSMOID_PKCS5_PBKDF2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_PBMAC1
	CSSMOID_PKCS5_PBMAC1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_RC2_CBC
	CSSMOID_PKCS5_RC2_CBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_RC5_CBC
	CSSMOID_PKCS5_RC5_CBC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_pbeWithMD2AndDES
	CSSMOID_PKCS5_pbeWithMD2AndDES unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_pbeWithMD2AndRC2
	CSSMOID_PKCS5_pbeWithMD2AndRC2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_pbeWithMD5AndDES
	CSSMOID_PKCS5_pbeWithMD5AndDES unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_pbeWithMD5AndRC2
	CSSMOID_PKCS5_pbeWithMD5AndRC2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_pbeWithSHA1AndDES
	CSSMOID_PKCS5_pbeWithSHA1AndDES unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS5_pbeWithSHA1AndRC2
	CSSMOID_PKCS5_pbeWithSHA1AndRC2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_Data
	CSSMOID_PKCS7_Data unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_DataWithAttributes
	CSSMOID_PKCS7_DataWithAttributes unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_DigestedData
	CSSMOID_PKCS7_DigestedData unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_EncryptedData
	CSSMOID_PKCS7_EncryptedData unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_EncryptedPrivateKeyInfo
	CSSMOID_PKCS7_EncryptedPrivateKeyInfo unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_EnvelopedData
	CSSMOID_PKCS7_EnvelopedData unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_SignedAndEnvelopedData
	CSSMOID_PKCS7_SignedAndEnvelopedData unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS7_SignedData
	CSSMOID_PKCS7_SignedData unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_CertTypes
	CSSMOID_PKCS9_CertTypes unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_CrlTypes
	CSSMOID_PKCS9_CrlTypes unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_FriendlyName
	CSSMOID_PKCS9_FriendlyName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_Id_Ct_TSTInfo
	CSSMOID_PKCS9_Id_Ct_TSTInfo unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_LocalKeyId
	CSSMOID_PKCS9_LocalKeyId unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_SdsiCertificate
	CSSMOID_PKCS9_SdsiCertificate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_TimeStampToken
	CSSMOID_PKCS9_TimeStampToken unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_X509Certificate
	CSSMOID_PKCS9_X509Certificate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKCS9_X509Crl
	CSSMOID_PKCS9_X509Crl unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP
	CSSMOID_PKIX_OCSP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP_ARCHIVE_CUTOFF
	CSSMOID_PKIX_OCSP_ARCHIVE_CUTOFF unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP_BASIC
	CSSMOID_PKIX_OCSP_BASIC unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP_CRL
	CSSMOID_PKIX_OCSP_CRL unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP_NOCHECK
	CSSMOID_PKIX_OCSP_NOCHECK unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP_NONCE
	CSSMOID_PKIX_OCSP_NONCE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP_RESPONSE
	CSSMOID_PKIX_OCSP_RESPONSE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PKIX_OCSP_SERVICE_LOCATOR
	CSSMOID_PKIX_OCSP_SERVICE_LOCATOR unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PhysicalDeliveryOfficeName
	CSSMOID_PhysicalDeliveryOfficeName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PolicyConstraints
	CSSMOID_PolicyConstraints unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PolicyMappings
	CSSMOID_PolicyMappings unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PostOfficeBox
	CSSMOID_PostOfficeBox unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PostalAddress
	CSSMOID_PostalAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PostalCode
	CSSMOID_PostalCode unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PreferredDeliveryMethod
	CSSMOID_PreferredDeliveryMethod unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PresentationAddress
	CSSMOID_PresentationAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_PrivateKeyUsagePeriod
	CSSMOID_PrivateKeyUsagePeriod unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ProtocolInformation
	CSSMOID_ProtocolInformation unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_QC_Statements
	CSSMOID_QC_Statements unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_QT_CPS
	CSSMOID_QT_CPS unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_QT_UNOTICE
	CSSMOID_QT_UNOTICE unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_RSA
	CSSMOID_RSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_RSAWithOAEP
	CSSMOID_RSAWithOAEP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_RegisteredAddress
	CSSMOID_RegisteredAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_RoleOccupant
	CSSMOID_RoleOccupant unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA1
	CSSMOID_SHA1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA1WithDSA
	CSSMOID_SHA1WithDSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA1WithDSA_CMS
	CSSMOID_SHA1WithDSA_CMS unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA1WithDSA_JDK
	CSSMOID_SHA1WithDSA_JDK unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA1WithRSA
	CSSMOID_SHA1WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA1WithRSA_OIW
	CSSMOID_SHA1WithRSA_OIW unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA224
	CSSMOID_SHA224 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA224WithRSA
	CSSMOID_SHA224WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA256
	CSSMOID_SHA256 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA256WithRSA
	CSSMOID_SHA256WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA384
	CSSMOID_SHA384 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA384WithRSA
	CSSMOID_SHA384WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA512
	CSSMOID_SHA512 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SHA512WithRSA
	CSSMOID_SHA512WithRSA unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SearchGuide
	CSSMOID_SearchGuide unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SeeAlso
	CSSMOID_SeeAlso unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SerialNumber
	CSSMOID_SerialNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ServerAuth
	CSSMOID_ServerAuth unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SigningTime
	CSSMOID_SigningTime unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_StateProvinceName
	CSSMOID_StateProvinceName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_StreetAddress
	CSSMOID_StreetAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SubjectAltName
	CSSMOID_SubjectAltName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SubjectDirectoryAttributes
	CSSMOID_SubjectDirectoryAttributes unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SubjectEmailAddress
	CSSMOID_SubjectEmailAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SubjectInfoAccess
	CSSMOID_SubjectInfoAccess unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SubjectKeyIdentifier
	CSSMOID_SubjectKeyIdentifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SubjectPicture
	CSSMOID_SubjectPicture unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SubjectSignatureBitmap
	CSSMOID_SubjectSignatureBitmap unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_SupportedApplicationContext
	CSSMOID_SupportedApplicationContext unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Surname
	CSSMOID_Surname unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_TEST_MOBILE_STORE_SIGNING_POLICY
	CSSMOID_TEST_MOBILE_STORE_SIGNING_POLICY unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_TelephoneNumber
	CSSMOID_TelephoneNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_TelexNumber
	CSSMOID_TelexNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_TelexTerminalIdentifier
	CSSMOID_TelexTerminalIdentifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_TimeStamping
	CSSMOID_TimeStamping unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_Title
	CSSMOID_Title unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UniqueIdentifier
	CSSMOID_UniqueIdentifier unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UniqueMember
	CSSMOID_UniqueMember unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UnstructuredAddress
	CSSMOID_UnstructuredAddress unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UnstructuredName
	CSSMOID_UnstructuredName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UseExemptions
	CSSMOID_UseExemptions unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UserCertificate
	CSSMOID_UserCertificate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UserID
	CSSMOID_UserID unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_UserPassword
	CSSMOID_UserPassword unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLIssuerNameCStruct
	CSSMOID_X509V1CRLIssuerNameCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLIssuerNameLDAP
	CSSMOID_X509V1CRLIssuerNameLDAP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLIssuerStruct
	CSSMOID_X509V1CRLIssuerStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLNextUpdate
	CSSMOID_X509V1CRLNextUpdate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLNumberOfRevokedCertEntries
	CSSMOID_X509V1CRLNumberOfRevokedCertEntries unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLRevokedCertificatesCStruct
	CSSMOID_X509V1CRLRevokedCertificatesCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLRevokedCertificatesStruct
	CSSMOID_X509V1CRLRevokedCertificatesStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLRevokedEntryCStruct
	CSSMOID_X509V1CRLRevokedEntryCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLRevokedEntryRevocationDate
	CSSMOID_X509V1CRLRevokedEntryRevocationDate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLRevokedEntrySerialNumber
	CSSMOID_X509V1CRLRevokedEntrySerialNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLRevokedEntryStruct
	CSSMOID_X509V1CRLRevokedEntryStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CRLThisUpdate
	CSSMOID_X509V1CRLThisUpdate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CertificateIssuerUniqueId
	CSSMOID_X509V1CertificateIssuerUniqueId unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1CertificateSubjectUniqueId
	CSSMOID_X509V1CertificateSubjectUniqueId unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1IssuerName
	CSSMOID_X509V1IssuerName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1IssuerNameCStruct
	CSSMOID_X509V1IssuerNameCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1IssuerNameLDAP
	CSSMOID_X509V1IssuerNameLDAP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1IssuerNameStd
	CSSMOID_X509V1IssuerNameStd unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SerialNumber
	CSSMOID_X509V1SerialNumber unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1Signature
	CSSMOID_X509V1Signature unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SignatureAlgorithm
	CSSMOID_X509V1SignatureAlgorithm unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SignatureAlgorithmParameters
	CSSMOID_X509V1SignatureAlgorithmParameters unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SignatureAlgorithmTBS
	CSSMOID_X509V1SignatureAlgorithmTBS unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SignatureCStruct
	CSSMOID_X509V1SignatureCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SignatureStruct
	CSSMOID_X509V1SignatureStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectName
	CSSMOID_X509V1SubjectName unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectNameCStruct
	CSSMOID_X509V1SubjectNameCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectNameLDAP
	CSSMOID_X509V1SubjectNameLDAP unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectNameStd
	CSSMOID_X509V1SubjectNameStd unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectPublicKey
	CSSMOID_X509V1SubjectPublicKey unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectPublicKeyAlgorithm
	CSSMOID_X509V1SubjectPublicKeyAlgorithm unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectPublicKeyAlgorithmParameters
	CSSMOID_X509V1SubjectPublicKeyAlgorithmParameters unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1SubjectPublicKeyCStruct
	CSSMOID_X509V1SubjectPublicKeyCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1ValidityNotAfter
	CSSMOID_X509V1ValidityNotAfter unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1ValidityNotBefore
	CSSMOID_X509V1ValidityNotBefore unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V1Version
	CSSMOID_X509V1Version unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLAllExtensionsCStruct
	CSSMOID_X509V2CRLAllExtensionsCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLAllExtensionsStruct
	CSSMOID_X509V2CRLAllExtensionsStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLExtensionCritical
	CSSMOID_X509V2CRLExtensionCritical unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLExtensionId
	CSSMOID_X509V2CRLExtensionId unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLExtensionType
	CSSMOID_X509V2CRLExtensionType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLNumberOfExtensions
	CSSMOID_X509V2CRLNumberOfExtensions unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntryAllExtensionsCStruct
	CSSMOID_X509V2CRLRevokedEntryAllExtensionsCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntryAllExtensionsStruct
	CSSMOID_X509V2CRLRevokedEntryAllExtensionsStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntryExtensionCritical
	CSSMOID_X509V2CRLRevokedEntryExtensionCritical unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntryExtensionId
	CSSMOID_X509V2CRLRevokedEntryExtensionId unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntryExtensionType
	CSSMOID_X509V2CRLRevokedEntryExtensionType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntryExtensionValue
	CSSMOID_X509V2CRLRevokedEntryExtensionValue unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntryNumberOfExtensions
	CSSMOID_X509V2CRLRevokedEntryNumberOfExtensions unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntrySingleExtensionCStruct
	CSSMOID_X509V2CRLRevokedEntrySingleExtensionCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLRevokedEntrySingleExtensionStruct
	CSSMOID_X509V2CRLRevokedEntrySingleExtensionStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLSignedCrlCStruct
	CSSMOID_X509V2CRLSignedCrlCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLSignedCrlStruct
	CSSMOID_X509V2CRLSignedCrlStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLSingleExtensionCStruct
	CSSMOID_X509V2CRLSingleExtensionCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLSingleExtensionStruct
	CSSMOID_X509V2CRLSingleExtensionStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLTbsCertListCStruct
	CSSMOID_X509V2CRLTbsCertListCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLTbsCertListStruct
	CSSMOID_X509V2CRLTbsCertListStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V2CRLVersion
	CSSMOID_X509V2CRLVersion unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3Certificate
	CSSMOID_X509V3Certificate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateCStruct
	CSSMOID_X509V3CertificateCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionCStruct
	CSSMOID_X509V3CertificateExtensionCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionCritical
	CSSMOID_X509V3CertificateExtensionCritical unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionId
	CSSMOID_X509V3CertificateExtensionId unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionStruct
	CSSMOID_X509V3CertificateExtensionStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionType
	CSSMOID_X509V3CertificateExtensionType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionValue
	CSSMOID_X509V3CertificateExtensionValue unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionsCStruct
	CSSMOID_X509V3CertificateExtensionsCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateExtensionsStruct
	CSSMOID_X509V3CertificateExtensionsStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3CertificateNumberOfExtensions
	CSSMOID_X509V3CertificateNumberOfExtensions unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3SignedCertificate
	CSSMOID_X509V3SignedCertificate unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X509V3SignedCertificateCStruct
	CSSMOID_X509V3SignedCertificateCStruct unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X9_62
	CSSMOID_X9_62 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X9_62_C_TwoCurve
	CSSMOID_X9_62_C_TwoCurve unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X9_62_EllCurve
	CSSMOID_X9_62_EllCurve unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X9_62_FieldType
	CSSMOID_X9_62_FieldType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X9_62_PrimeCurve
	CSSMOID_X9_62_PrimeCurve unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X9_62_PubKeyType
	CSSMOID_X9_62_PubKeyType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X9_62_SigType
	CSSMOID_X9_62_SigType unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_X_121Address
	CSSMOID_X_121Address unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_ecPublicKey
	CSSMOID_ecPublicKey unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp112r1
	CSSMOID_secp112r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp112r2
	CSSMOID_secp112r2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp128r1
	CSSMOID_secp128r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp128r2
	CSSMOID_secp128r2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp160k1
	CSSMOID_secp160k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp160r1
	CSSMOID_secp160r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp160r2
	CSSMOID_secp160r2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp192k1
	CSSMOID_secp192k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp192r1
	CSSMOID_secp192r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp224k1
	CSSMOID_secp224k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp224r1
	CSSMOID_secp224r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp256k1
	CSSMOID_secp256k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp256r1
	CSSMOID_secp256r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp384r1
	CSSMOID_secp384r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_secp521r1
	CSSMOID_secp521r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect113r1
	CSSMOID_sect113r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect113r2
	CSSMOID_sect113r2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect131r1
	CSSMOID_sect131r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect131r2
	CSSMOID_sect131r2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect163k1
	CSSMOID_sect163k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect163r1
	CSSMOID_sect163r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect163r2
	CSSMOID_sect163r2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect193r1
	CSSMOID_sect193r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect193r2
	CSSMOID_sect193r2 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect233k1
	CSSMOID_sect233k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect233r1
	CSSMOID_sect233r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect239k1
	CSSMOID_sect239k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect283k1
	CSSMOID_sect283k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect283r1
	CSSMOID_sect283r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect409k1
	CSSMOID_sect409k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect409r1
	CSSMOID_sect409r1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect571k1
	CSSMOID_sect571k1 unsafe.Pointer
	//
	// Deprecated: Deprecated since macOS 10.7.
	//
	// See: https://developer.apple.com/documentation/Security/CSSMOID_sect571r1
	CSSMOID_sect571r1 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAdCAIssuer
	oidAdCAIssuer unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAdOCSP
	oidAdOCSP unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAnsip384r1
	oidAnsip384r1 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAnsip521r1
	oidAnsip521r1 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAnyExtendedKeyUsage
	oidAnyExtendedKeyUsage unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAnyPolicy
	oidAnyPolicy unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAuthorityInfoAccess
	oidAuthorityInfoAccess unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidAuthorityKeyIdentifier
	oidAuthorityKeyIdentifier unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidBasicConstraints
	oidBasicConstraints unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidCertificatePolicies
	oidCertificatePolicies unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidCommonName
	oidCommonName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidCountryName
	oidCountryName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidCrlDistributionPoints
	oidCrlDistributionPoints unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidDescription
	oidDescription unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidEcPrime192v1
	oidEcPrime192v1 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidEcPrime256v1
	oidEcPrime256v1 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidEcPubKey
	oidEcPubKey unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidEmailAddress
	oidEmailAddress unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidEntrustVersInfo
	oidEntrustVersInfo unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsage
	oidExtendedKeyUsage unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageClientAuth
	oidExtendedKeyUsageClientAuth unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageCodeSigning
	oidExtendedKeyUsageCodeSigning unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageEmailProtection
	oidExtendedKeyUsageEmailProtection unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageIPSec
	oidExtendedKeyUsageIPSec unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageMicrosoftSGC
	oidExtendedKeyUsageMicrosoftSGC unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageNetscapeSGC
	oidExtendedKeyUsageNetscapeSGC unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageOCSPSigning
	oidExtendedKeyUsageOCSPSigning unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageServerAuth
	oidExtendedKeyUsageServerAuth unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidExtendedKeyUsageTimeStamping
	oidExtendedKeyUsageTimeStamping unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidFee
	oidFee unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidFriendlyName
	oidFriendlyName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidGoogleEmbeddedSignedCertificateTimestamp
	oidGoogleEmbeddedSignedCertificateTimestamp unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidGoogleOCSPSignedCertificateTimestamp
	oidGoogleOCSPSignedCertificateTimestamp unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidInhibitAnyPolicy
	oidInhibitAnyPolicy unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidIssuerAltName
	oidIssuerAltName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidKeyUsage
	oidKeyUsage unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidLocalKeyId
	oidLocalKeyId unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidLocalityName
	oidLocalityName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMSNTPrincipalName
	oidMSNTPrincipalName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMd2
	oidMd2 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMd2Rsa
	oidMd2Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMd4
	oidMd4 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMd4Rsa
	oidMd4Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMd5
	oidMd5 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMd5Fee
	oidMd5Fee unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidMd5Rsa
	oidMd5Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidNameConstraints
	oidNameConstraints unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidNetscapeCertType
	oidNetscapeCertType unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidOrganizationName
	oidOrganizationName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidOrganizationalUnitName
	oidOrganizationalUnitName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidPolicyConstraints
	oidPolicyConstraints unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidPolicyMappings
	oidPolicyMappings unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidPrivateKeyUsagePeriod
	oidPrivateKeyUsagePeriod unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidQtCps
	oidQtCps unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidQtUNotice
	oidQtUNotice unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidRsa
	oidRsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1
	oidSha1 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1Dsa
	oidSha1Dsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1DsaCommonOIW
	oidSha1DsaCommonOIW unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1DsaOIW
	oidSha1DsaOIW unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1Ecdsa
	oidSha1Ecdsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1Fee
	oidSha1Fee unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1Rsa
	oidSha1Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha1RsaOIW
	oidSha1RsaOIW unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha224
	oidSha224 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha224Ecdsa
	oidSha224Ecdsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha224Rsa
	oidSha224Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha256
	oidSha256 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha256Ecdsa
	oidSha256Ecdsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha256Rsa
	oidSha256Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha384
	oidSha384 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha384Ecdsa
	oidSha384Ecdsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha384Rsa
	oidSha384Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha512
	oidSha512 unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha512Ecdsa
	oidSha512Ecdsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSha512Rsa
	oidSha512Rsa unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidStateOrProvinceName
	oidStateOrProvinceName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSubjectAltName
	oidSubjectAltName unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSubjectInfoAccess
	oidSubjectInfoAccess unsafe.Pointer
	// See: https://developer.apple.com/documentation/Security/oidSubjectKeyIdentifier
	oidSubjectKeyIdentifier unsafe.Pointer
)

var (
	// See: https://developer.apple.com/documentation/Security/gGuidAppleCSP
	gGuidAppleCSP CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleCSPDL
	gGuidAppleCSPDL CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleDotMacDL
	gGuidAppleDotMacDL CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleDotMacTP
	gGuidAppleDotMacTP CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleFileDL
	gGuidAppleFileDL CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleLDAPDL
	gGuidAppleLDAPDL CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleSdCSPDL
	gGuidAppleSdCSPDL CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleX509CL
	gGuidAppleX509CL CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidAppleX509TP
	gGuidAppleX509TP CSSM_GUID
	// See: https://developer.apple.com/documentation/Security/gGuidCssm
	gGuidCssm CSSM_GUID
)

var (
	// See: https://developer.apple.com/documentation/Security/kCMSEncoderDigestAlgorithmSHA1
	KCMSEncoderDigestAlgorithmSHA1 string
	// KCMSEncoderDigestAlgorithmSHA1Ref is the borrowed native CFStringRef for [KCMSEncoderDigestAlgorithmSHA1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCMSEncoderDigestAlgorithmSHA1Ref corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kCMSEncoderDigestAlgorithmSHA256
	KCMSEncoderDigestAlgorithmSHA256 string
	// KCMSEncoderDigestAlgorithmSHA256Ref is the borrowed native CFStringRef for [KCMSEncoderDigestAlgorithmSHA256].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KCMSEncoderDigestAlgorithmSHA256Ref corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_3DES_fallback
	KSSLSessionConfig_3DES_fallback string
	// KSSLSessionConfig_3DES_fallbackRef is the borrowed native CFStringRef for [KSSLSessionConfig_3DES_fallback].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_3DES_fallbackRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_ATSv1
	KSSLSessionConfig_ATSv1 string
	// KSSLSessionConfig_ATSv1Ref is the borrowed native CFStringRef for [KSSLSessionConfig_ATSv1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_ATSv1Ref corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_ATSv1_noPFS
	KSSLSessionConfig_ATSv1_noPFS string
	// KSSLSessionConfig_ATSv1_noPFSRef is the borrowed native CFStringRef for [KSSLSessionConfig_ATSv1_noPFS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_ATSv1_noPFSRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_RC4_fallback
	KSSLSessionConfig_RC4_fallback string
	// KSSLSessionConfig_RC4_fallbackRef is the borrowed native CFStringRef for [KSSLSessionConfig_RC4_fallback].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_RC4_fallbackRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_TLSv1_3DES_fallback
	KSSLSessionConfig_TLSv1_3DES_fallback string
	// KSSLSessionConfig_TLSv1_3DES_fallbackRef is the borrowed native CFStringRef for [KSSLSessionConfig_TLSv1_3DES_fallback].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_TLSv1_3DES_fallbackRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_TLSv1_RC4_fallback
	KSSLSessionConfig_TLSv1_RC4_fallback string
	// KSSLSessionConfig_TLSv1_RC4_fallbackRef is the borrowed native CFStringRef for [KSSLSessionConfig_TLSv1_RC4_fallback].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_TLSv1_RC4_fallbackRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_TLSv1_fallback
	KSSLSessionConfig_TLSv1_fallback string
	// KSSLSessionConfig_TLSv1_fallbackRef is the borrowed native CFStringRef for [KSSLSessionConfig_TLSv1_fallback].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_TLSv1_fallbackRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_anonymous
	KSSLSessionConfig_anonymous string
	// KSSLSessionConfig_anonymousRef is the borrowed native CFStringRef for [KSSLSessionConfig_anonymous].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_anonymousRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_default
	KSSLSessionConfig_default string
	// KSSLSessionConfig_defaultRef is the borrowed native CFStringRef for [KSSLSessionConfig_default].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_defaultRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_legacy
	KSSLSessionConfig_legacy string
	// KSSLSessionConfig_legacyRef is the borrowed native CFStringRef for [KSSLSessionConfig_legacy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_legacyRef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_legacy_DHE
	KSSLSessionConfig_legacy_DHE string
	// KSSLSessionConfig_legacy_DHERef is the borrowed native CFStringRef for [KSSLSessionConfig_legacy_DHE].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_legacy_DHERef corefoundation.CFStringRef
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_standard
	KSSLSessionConfig_standard string
	// KSSLSessionConfig_standardRef is the borrowed native CFStringRef for [KSSLSessionConfig_standard].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSSLSessionConfig_standardRef corefoundation.CFStringRef
	// KSecACLAuthorizationAny is no restrictions. This ACL entry applies to all operations available to the caller.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationAny
	KSecACLAuthorizationAny string
	// KSecACLAuthorizationAnyRef is the borrowed native CFStringRef for [KSecACLAuthorizationAny].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationAnyRef corefoundation.CFStringRef
	// KSecACLAuthorizationChangeACL is change an access control list entry.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationChangeACL
	KSecACLAuthorizationChangeACL string
	// KSecACLAuthorizationChangeACLRef is the borrowed native CFStringRef for [KSecACLAuthorizationChangeACL].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationChangeACLRef corefoundation.CFStringRef
	// KSecACLAuthorizationChangeOwner is for internal system use only. Use the `CSSM_ACL_AUTHORIZATION_CHANGE_ACL` tag for changes to owner ACL entries.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationChangeOwner
	KSecACLAuthorizationChangeOwner string
	// KSecACLAuthorizationChangeOwnerRef is the borrowed native CFStringRef for [KSecACLAuthorizationChangeOwner].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationChangeOwnerRef corefoundation.CFStringRef
	// KSecACLAuthorizationDecrypt is decrypt data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationDecrypt
	KSecACLAuthorizationDecrypt string
	// KSecACLAuthorizationDecryptRef is the borrowed native CFStringRef for [KSecACLAuthorizationDecrypt].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationDecryptRef corefoundation.CFStringRef
	// KSecACLAuthorizationDelete is delete this item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationDelete
	KSecACLAuthorizationDelete string
	// KSecACLAuthorizationDeleteRef is the borrowed native CFStringRef for [KSecACLAuthorizationDelete].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationDeleteRef corefoundation.CFStringRef
	// KSecACLAuthorizationDerive is derive a new key from another key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationDerive
	KSecACLAuthorizationDerive string
	// KSecACLAuthorizationDeriveRef is the borrowed native CFStringRef for [KSecACLAuthorizationDerive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationDeriveRef corefoundation.CFStringRef
	// KSecACLAuthorizationEncrypt is encrypt data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationEncrypt
	KSecACLAuthorizationEncrypt string
	// KSecACLAuthorizationEncryptRef is the borrowed native CFStringRef for [KSecACLAuthorizationEncrypt].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationEncryptRef corefoundation.CFStringRef
	// KSecACLAuthorizationExportClear is export an unencrypted key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationExportClear
	KSecACLAuthorizationExportClear string
	// KSecACLAuthorizationExportClearRef is the borrowed native CFStringRef for [KSecACLAuthorizationExportClear].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationExportClearRef corefoundation.CFStringRef
	// KSecACLAuthorizationExportWrapped is export a wrapped (that is, encrypted) key. This tag is checked on the key being exported; in addition, the `CSSM_ACL_AUTHORIZATION_ENCRYPT` tag is checked for any key used in the wrapping operation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationExportWrapped
	KSecACLAuthorizationExportWrapped string
	// KSecACLAuthorizationExportWrappedRef is the borrowed native CFStringRef for [KSecACLAuthorizationExportWrapped].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationExportWrappedRef corefoundation.CFStringRef
	// KSecACLAuthorizationGenKey is generate a key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationGenKey
	KSecACLAuthorizationGenKey string
	// KSecACLAuthorizationGenKeyRef is the borrowed native CFStringRef for [KSecACLAuthorizationGenKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationGenKeyRef corefoundation.CFStringRef
	// KSecACLAuthorizationImportClear is import an unencrypted key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationImportClear
	KSecACLAuthorizationImportClear string
	// KSecACLAuthorizationImportClearRef is the borrowed native CFStringRef for [KSecACLAuthorizationImportClear].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationImportClearRef corefoundation.CFStringRef
	// KSecACLAuthorizationImportWrapped is import an encrypted key. This tag is checked on the key being imported; in addition, the `CSSM_ACL_AUTHORIZATION_DECRYPT` tag is checked for any key used in the unwrapping operation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationImportWrapped
	KSecACLAuthorizationImportWrapped string
	// KSecACLAuthorizationImportWrappedRef is the borrowed native CFStringRef for [KSecACLAuthorizationImportWrapped].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationImportWrappedRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationIntegrity
	KSecACLAuthorizationIntegrity string
	// KSecACLAuthorizationIntegrityRef is the borrowed native CFStringRef for [KSecACLAuthorizationIntegrity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationIntegrityRef corefoundation.CFStringRef
	// KSecACLAuthorizationKeychainCreate is create a new keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainCreate
	KSecACLAuthorizationKeychainCreate string
	// KSecACLAuthorizationKeychainCreateRef is the borrowed native CFStringRef for [KSecACLAuthorizationKeychainCreate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationKeychainCreateRef corefoundation.CFStringRef
	// KSecACLAuthorizationKeychainDelete is delete a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainDelete
	KSecACLAuthorizationKeychainDelete string
	// KSecACLAuthorizationKeychainDeleteRef is the borrowed native CFStringRef for [KSecACLAuthorizationKeychainDelete].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationKeychainDeleteRef corefoundation.CFStringRef
	// KSecACLAuthorizationKeychainItemDelete is delete an item from a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemDelete
	KSecACLAuthorizationKeychainItemDelete string
	// KSecACLAuthorizationKeychainItemDeleteRef is the borrowed native CFStringRef for [KSecACLAuthorizationKeychainItemDelete].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationKeychainItemDeleteRef corefoundation.CFStringRef
	// KSecACLAuthorizationKeychainItemInsert is insert an item into a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemInsert
	KSecACLAuthorizationKeychainItemInsert string
	// KSecACLAuthorizationKeychainItemInsertRef is the borrowed native CFStringRef for [KSecACLAuthorizationKeychainItemInsert].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationKeychainItemInsertRef corefoundation.CFStringRef
	// KSecACLAuthorizationKeychainItemModify is modify an item in a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemModify
	KSecACLAuthorizationKeychainItemModify string
	// KSecACLAuthorizationKeychainItemModifyRef is the borrowed native CFStringRef for [KSecACLAuthorizationKeychainItemModify].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationKeychainItemModifyRef corefoundation.CFStringRef
	// KSecACLAuthorizationKeychainItemRead is read an item from a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemRead
	KSecACLAuthorizationKeychainItemRead string
	// KSecACLAuthorizationKeychainItemReadRef is the borrowed native CFStringRef for [KSecACLAuthorizationKeychainItemRead].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationKeychainItemReadRef corefoundation.CFStringRef
	// KSecACLAuthorizationLogin is use for a CSP (smart card) login.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationLogin
	KSecACLAuthorizationLogin string
	// KSecACLAuthorizationLoginRef is the borrowed native CFStringRef for [KSecACLAuthorizationLogin].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationLoginRef corefoundation.CFStringRef
	// KSecACLAuthorizationMAC is create or verify a message authentication code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationMAC
	KSecACLAuthorizationMAC string
	// KSecACLAuthorizationMACRef is the borrowed native CFStringRef for [KSecACLAuthorizationMAC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationMACRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationPartitionID
	KSecACLAuthorizationPartitionID string
	// KSecACLAuthorizationPartitionIDRef is the borrowed native CFStringRef for [KSecACLAuthorizationPartitionID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationPartitionIDRef corefoundation.CFStringRef
	// KSecACLAuthorizationSign is digitally sign data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationSign
	KSecACLAuthorizationSign string
	// KSecACLAuthorizationSignRef is the borrowed native CFStringRef for [KSecACLAuthorizationSign].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecACLAuthorizationSignRef corefoundation.CFStringRef
	// KSecAttrAccess is a key with a value that indicates access control list settings for the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccess
	KSecAttrAccess string
	// KSecAttrAccessRef is the borrowed native CFStringRef for [KSecAttrAccess].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessRef corefoundation.CFStringRef
	// KSecAttrAccessControl is a key with a value that’s an access control instance indicating access control settings for the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessControl
	KSecAttrAccessControl string
	// KSecAttrAccessControlRef is the borrowed native CFStringRef for [KSecAttrAccessControl].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessControlRef corefoundation.CFStringRef
	// KSecAttrAccessGroup is a key with a value that’s a string indicating the access group the item is in.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessGroup
	KSecAttrAccessGroup string
	// KSecAttrAccessGroupRef is the borrowed native CFStringRef for [KSecAttrAccessGroup].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessGroupRef corefoundation.CFStringRef
	// KSecAttrAccessGroupToken is the access group containing items provided by external tokens.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessGroupToken
	KSecAttrAccessGroupToken string
	// KSecAttrAccessGroupTokenRef is the borrowed native CFStringRef for [KSecAttrAccessGroupToken].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessGroupTokenRef corefoundation.CFStringRef
	// KSecAttrAccessible is a key with a value that indicates when the keychain item is accessible.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessible
	KSecAttrAccessible string
	// KSecAttrAccessibleRef is the borrowed native CFStringRef for [KSecAttrAccessible].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleRef corefoundation.CFStringRef
	// KSecAttrAccessibleAfterFirstUnlock is the data in the keychain item cannot be accessed after a restart until the device has been unlocked once by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAfterFirstUnlock
	KSecAttrAccessibleAfterFirstUnlock string
	// KSecAttrAccessibleAfterFirstUnlockRef is the borrowed native CFStringRef for [KSecAttrAccessibleAfterFirstUnlock].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleAfterFirstUnlockRef corefoundation.CFStringRef
	// KSecAttrAccessibleAfterFirstUnlockThisDeviceOnly is the data in the keychain item cannot be accessed after a restart until the device has been unlocked once by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
	KSecAttrAccessibleAfterFirstUnlockThisDeviceOnly string
	// KSecAttrAccessibleAfterFirstUnlockThisDeviceOnlyRef is the borrowed native CFStringRef for [KSecAttrAccessibleAfterFirstUnlockThisDeviceOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleAfterFirstUnlockThisDeviceOnlyRef corefoundation.CFStringRef
	// KSecAttrAccessibleAlways is the data in the keychain item can always be accessed regardless of whether the device is locked.
	//
	// Deprecated: Deprecated since macOS 10.14. Use an accessibility level that provides some user protection, such as kSecAttrAccessibleAfterFirstUnlock
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAlways
	KSecAttrAccessibleAlways string
	// KSecAttrAccessibleAlwaysRef is the borrowed native CFStringRef for [KSecAttrAccessibleAlways].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleAlwaysRef corefoundation.CFStringRef
	// KSecAttrAccessibleAlwaysThisDeviceOnly is the data in the keychain item can always be accessed regardless of whether the device is locked.
	//
	// Deprecated: Deprecated since macOS 10.14. Use an accessibility level that provides some user protection, such as kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAlwaysThisDeviceOnly
	KSecAttrAccessibleAlwaysThisDeviceOnly string
	// KSecAttrAccessibleAlwaysThisDeviceOnlyRef is the borrowed native CFStringRef for [KSecAttrAccessibleAlwaysThisDeviceOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleAlwaysThisDeviceOnlyRef corefoundation.CFStringRef
	// KSecAttrAccessibleWhenPasscodeSetThisDeviceOnly is the data in the keychain can only be accessed when the device is unlocked. Only available if a passcode is set on the device.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleWhenPasscodeSetThisDeviceOnly
	KSecAttrAccessibleWhenPasscodeSetThisDeviceOnly string
	// KSecAttrAccessibleWhenPasscodeSetThisDeviceOnlyRef is the borrowed native CFStringRef for [KSecAttrAccessibleWhenPasscodeSetThisDeviceOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleWhenPasscodeSetThisDeviceOnlyRef corefoundation.CFStringRef
	// KSecAttrAccessibleWhenUnlocked is the data in the keychain item can be accessed only while the device is unlocked by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleWhenUnlocked
	KSecAttrAccessibleWhenUnlocked string
	// KSecAttrAccessibleWhenUnlockedRef is the borrowed native CFStringRef for [KSecAttrAccessibleWhenUnlocked].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleWhenUnlockedRef corefoundation.CFStringRef
	// KSecAttrAccessibleWhenUnlockedThisDeviceOnly is the data in the keychain item can be accessed only while the device is unlocked by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleWhenUnlockedThisDeviceOnly
	KSecAttrAccessibleWhenUnlockedThisDeviceOnly string
	// KSecAttrAccessibleWhenUnlockedThisDeviceOnlyRef is the borrowed native CFStringRef for [KSecAttrAccessibleWhenUnlockedThisDeviceOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccessibleWhenUnlockedThisDeviceOnlyRef corefoundation.CFStringRef
	// KSecAttrAccount is a key whose value is a string indicating the item’s account name.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccount
	KSecAttrAccount string
	// KSecAttrAccountRef is the borrowed native CFStringRef for [KSecAttrAccount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAccountRef corefoundation.CFStringRef
	// KSecAttrApplicationLabel is a key whose value indicates the item’s application label.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrApplicationLabel
	KSecAttrApplicationLabel string
	// KSecAttrApplicationLabelRef is the borrowed native CFStringRef for [KSecAttrApplicationLabel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrApplicationLabelRef corefoundation.CFStringRef
	// KSecAttrApplicationTag is a key whose value indicates the item’s private tag.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrApplicationTag
	KSecAttrApplicationTag string
	// KSecAttrApplicationTagRef is the borrowed native CFStringRef for [KSecAttrApplicationTag].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrApplicationTagRef corefoundation.CFStringRef
	// KSecAttrAuthenticationType is a key whose value indicates the item’s authentication scheme.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationType
	KSecAttrAuthenticationType string
	// KSecAttrAuthenticationTypeRef is the borrowed native CFStringRef for [KSecAttrAuthenticationType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeRef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeDPA is distributed Password authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeDPA
	KSecAttrAuthenticationTypeDPA string
	// KSecAttrAuthenticationTypeDPARef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeDPA].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeDPARef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeDefault is the default authentication type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeDefault
	KSecAttrAuthenticationTypeDefault string
	// KSecAttrAuthenticationTypeDefaultRef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeDefault].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeDefaultRef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeHTMLForm is hTML form based authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeHTMLForm
	KSecAttrAuthenticationTypeHTMLForm string
	// KSecAttrAuthenticationTypeHTMLFormRef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeHTMLForm].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeHTMLFormRef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeHTTPBasic is hTTP Basic authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeHTTPBasic
	KSecAttrAuthenticationTypeHTTPBasic string
	// KSecAttrAuthenticationTypeHTTPBasicRef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeHTTPBasic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeHTTPBasicRef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeHTTPDigest is hTTP Digest Access authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeHTTPDigest
	KSecAttrAuthenticationTypeHTTPDigest string
	// KSecAttrAuthenticationTypeHTTPDigestRef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeHTTPDigest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeHTTPDigestRef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeMSN is microsoft Network default authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeMSN
	KSecAttrAuthenticationTypeMSN string
	// KSecAttrAuthenticationTypeMSNRef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeMSN].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeMSNRef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeNTLM is windows NT LAN Manager authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeNTLM
	KSecAttrAuthenticationTypeNTLM string
	// KSecAttrAuthenticationTypeNTLMRef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeNTLM].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeNTLMRef corefoundation.CFStringRef
	// KSecAttrAuthenticationTypeRPA is remote Password authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeRPA
	KSecAttrAuthenticationTypeRPA string
	// KSecAttrAuthenticationTypeRPARef is the borrowed native CFStringRef for [KSecAttrAuthenticationTypeRPA].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrAuthenticationTypeRPARef corefoundation.CFStringRef
	// KSecAttrCanDecrypt is a key whose value is a Boolean that indicates whether the cryptographic key can be used for decryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanDecrypt
	KSecAttrCanDecrypt string
	// KSecAttrCanDecryptRef is the borrowed native CFStringRef for [KSecAttrCanDecrypt].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCanDecryptRef corefoundation.CFStringRef
	// KSecAttrCanDerive is a key whose value is a Boolean that indicates whether the cryptographic key can be used for derivation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanDerive
	KSecAttrCanDerive string
	// KSecAttrCanDeriveRef is the borrowed native CFStringRef for [KSecAttrCanDerive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCanDeriveRef corefoundation.CFStringRef
	// KSecAttrCanEncrypt is a key whose value is a Boolean that indicates whether the cryptographic key can be used for encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanEncrypt
	KSecAttrCanEncrypt string
	// KSecAttrCanEncryptRef is the borrowed native CFStringRef for [KSecAttrCanEncrypt].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCanEncryptRef corefoundation.CFStringRef
	// KSecAttrCanSign is a key whose value is a Boolean that indicates whether the cryptographic key can be used for digital signing.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanSign
	KSecAttrCanSign string
	// KSecAttrCanSignRef is the borrowed native CFStringRef for [KSecAttrCanSign].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCanSignRef corefoundation.CFStringRef
	// KSecAttrCanUnwrap is a key whose value is a Boolean that indicates whether the cryptographic key can be used for unwrapping.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanUnwrap
	KSecAttrCanUnwrap string
	// KSecAttrCanUnwrapRef is the borrowed native CFStringRef for [KSecAttrCanUnwrap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCanUnwrapRef corefoundation.CFStringRef
	// KSecAttrCanVerify is a key whose value is a Boolean that indicates whether the cryptographic key can be used for signature verification.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanVerify
	KSecAttrCanVerify string
	// KSecAttrCanVerifyRef is the borrowed native CFStringRef for [KSecAttrCanVerify].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCanVerifyRef corefoundation.CFStringRef
	// KSecAttrCanWrap is a key whose value is a Boolean that indicates whether the cryptographic key can be used for wrapping.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanWrap
	KSecAttrCanWrap string
	// KSecAttrCanWrapRef is the borrowed native CFStringRef for [KSecAttrCanWrap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCanWrapRef corefoundation.CFStringRef
	// KSecAttrCertificateEncoding is a key whose value indicates the item’s certificate encoding.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCertificateEncoding
	KSecAttrCertificateEncoding string
	// KSecAttrCertificateEncodingRef is the borrowed native CFStringRef for [KSecAttrCertificateEncoding].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCertificateEncodingRef corefoundation.CFStringRef
	// KSecAttrCertificateType is a key whose value indicates the item’s certificate type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCertificateType
	KSecAttrCertificateType string
	// KSecAttrCertificateTypeRef is the borrowed native CFStringRef for [KSecAttrCertificateType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCertificateTypeRef corefoundation.CFStringRef
	// KSecAttrComment is a key with a value that’s a string indicating a comment associated with the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrComment
	KSecAttrComment string
	// KSecAttrCommentRef is the borrowed native CFStringRef for [KSecAttrComment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCommentRef corefoundation.CFStringRef
	// KSecAttrCreationDate is a key with a value that indicates the item’s creation date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCreationDate
	KSecAttrCreationDate string
	// KSecAttrCreationDateRef is the borrowed native CFStringRef for [KSecAttrCreationDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCreationDateRef corefoundation.CFStringRef
	// KSecAttrCreator is a key with a value that indicates the item’s creator.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCreator
	KSecAttrCreator string
	// KSecAttrCreatorRef is the borrowed native CFStringRef for [KSecAttrCreator].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrCreatorRef corefoundation.CFStringRef
	// KSecAttrDescription is a key with a value that’s a string indicating the item’s description.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrDescription
	KSecAttrDescription string
	// KSecAttrDescriptionRef is the borrowed native CFStringRef for [KSecAttrDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrDescriptionRef corefoundation.CFStringRef
	// KSecAttrEffectiveKeySize is a key whose value indicates the effective number of bits in a cryptographic key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrEffectiveKeySize
	KSecAttrEffectiveKeySize string
	// KSecAttrEffectiveKeySizeRef is the borrowed native CFStringRef for [KSecAttrEffectiveKeySize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrEffectiveKeySizeRef corefoundation.CFStringRef
	// KSecAttrGeneric is a key whose value indicates the item’s user-defined attributes.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrGeneric
	KSecAttrGeneric string
	// KSecAttrGenericRef is the borrowed native CFStringRef for [KSecAttrGeneric].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrGenericRef corefoundation.CFStringRef
	// KSecAttrIsExtractable is a key whose value indicates the item’s extractability.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsExtractable
	KSecAttrIsExtractable string
	// KSecAttrIsExtractableRef is the borrowed native CFStringRef for [KSecAttrIsExtractable].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrIsExtractableRef corefoundation.CFStringRef
	// KSecAttrIsInvisible is a key with a value that’s a Boolean indicating the item’s visibility.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsInvisible
	KSecAttrIsInvisible string
	// KSecAttrIsInvisibleRef is the borrowed native CFStringRef for [KSecAttrIsInvisible].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrIsInvisibleRef corefoundation.CFStringRef
	// KSecAttrIsNegative is a key with a value that’s a Boolean indicating whether the item has a valid password.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsNegative
	KSecAttrIsNegative string
	// KSecAttrIsNegativeRef is the borrowed native CFStringRef for [KSecAttrIsNegative].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrIsNegativeRef corefoundation.CFStringRef
	// KSecAttrIsPermanent is a key whose value indicates the item’s permanence.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsPermanent
	KSecAttrIsPermanent string
	// KSecAttrIsPermanentRef is the borrowed native CFStringRef for [KSecAttrIsPermanent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrIsPermanentRef corefoundation.CFStringRef
	// KSecAttrIsSensitive is a key whose value indicates the item’s sensitivity.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsSensitive
	KSecAttrIsSensitive string
	// KSecAttrIsSensitiveRef is the borrowed native CFStringRef for [KSecAttrIsSensitive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrIsSensitiveRef corefoundation.CFStringRef
	// KSecAttrIssuer is a key whose value indicates the item’s issuer.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIssuer
	KSecAttrIssuer string
	// KSecAttrIssuerRef is the borrowed native CFStringRef for [KSecAttrIssuer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrIssuerRef corefoundation.CFStringRef
	// KSecAttrKeyClass is a key whose value indicates the item’s cryptographic key class.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClass
	KSecAttrKeyClass string
	// KSecAttrKeyClassRef is the borrowed native CFStringRef for [KSecAttrKeyClass].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyClassRef corefoundation.CFStringRef
	// KSecAttrKeyClassPrivate is a private key of a public-private pair.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClassPrivate
	KSecAttrKeyClassPrivate string
	// KSecAttrKeyClassPrivateRef is the borrowed native CFStringRef for [KSecAttrKeyClassPrivate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyClassPrivateRef corefoundation.CFStringRef
	// KSecAttrKeyClassPublic is a public key of a public-private pair.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClassPublic
	KSecAttrKeyClassPublic string
	// KSecAttrKeyClassPublicRef is the borrowed native CFStringRef for [KSecAttrKeyClassPublic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyClassPublicRef corefoundation.CFStringRef
	// KSecAttrKeyClassSymmetric is a private key used for symmetric-key encryption and decryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClassSymmetric
	KSecAttrKeyClassSymmetric string
	// KSecAttrKeyClassSymmetricRef is the borrowed native CFStringRef for [KSecAttrKeyClassSymmetric].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyClassSymmetricRef corefoundation.CFStringRef
	// KSecAttrKeySizeInBits is a key whose value indicates the number of bits in a cryptographic key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeySizeInBits
	KSecAttrKeySizeInBits string
	// KSecAttrKeySizeInBitsRef is the borrowed native CFStringRef for [KSecAttrKeySizeInBits].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeySizeInBitsRef corefoundation.CFStringRef
	// KSecAttrKeyType is a key whose value indicates the item’s algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyType
	KSecAttrKeyType string
	// KSecAttrKeyTypeRef is the borrowed native CFStringRef for [KSecAttrKeyType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeRef corefoundation.CFStringRef
	// KSecAttrKeyType3DES is 3DES algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyType3DES
	KSecAttrKeyType3DES string
	// KSecAttrKeyType3DESRef is the borrowed native CFStringRef for [KSecAttrKeyType3DES].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyType3DESRef corefoundation.CFStringRef
	// KSecAttrKeyTypeAES is aES algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeAES
	KSecAttrKeyTypeAES string
	// KSecAttrKeyTypeAESRef is the borrowed native CFStringRef for [KSecAttrKeyTypeAES].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeAESRef corefoundation.CFStringRef
	// KSecAttrKeyTypeCAST is cAST algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeCAST
	KSecAttrKeyTypeCAST string
	// KSecAttrKeyTypeCASTRef is the borrowed native CFStringRef for [KSecAttrKeyTypeCAST].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeCASTRef corefoundation.CFStringRef
	// KSecAttrKeyTypeDES is dES algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeDES
	KSecAttrKeyTypeDES string
	// KSecAttrKeyTypeDESRef is the borrowed native CFStringRef for [KSecAttrKeyTypeDES].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeDESRef corefoundation.CFStringRef
	// KSecAttrKeyTypeDSA is dSA algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeDSA
	KSecAttrKeyTypeDSA string
	// KSecAttrKeyTypeDSARef is the borrowed native CFStringRef for [KSecAttrKeyTypeDSA].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeDSARef corefoundation.CFStringRef
	// KSecAttrKeyTypeEC is elliptic curve algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeEC
	KSecAttrKeyTypeEC string
	// KSecAttrKeyTypeECRef is the borrowed native CFStringRef for [KSecAttrKeyTypeEC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeECRef corefoundation.CFStringRef
	// KSecAttrKeyTypeECDSA is elliptic curve DSA algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeECDSA
	KSecAttrKeyTypeECDSA string
	// KSecAttrKeyTypeECDSARef is the borrowed native CFStringRef for [KSecAttrKeyTypeECDSA].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeECDSARef corefoundation.CFStringRef
	// KSecAttrKeyTypeECSECPrimeRandom is elliptic curve algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeECSECPrimeRandom
	KSecAttrKeyTypeECSECPrimeRandom string
	// KSecAttrKeyTypeECSECPrimeRandomRef is the borrowed native CFStringRef for [KSecAttrKeyTypeECSECPrimeRandom].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeECSECPrimeRandomRef corefoundation.CFStringRef
	// KSecAttrKeyTypeRC2 is rC2 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeRC2
	KSecAttrKeyTypeRC2 string
	// KSecAttrKeyTypeRC2Ref is the borrowed native CFStringRef for [KSecAttrKeyTypeRC2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeRC2Ref corefoundation.CFStringRef
	// KSecAttrKeyTypeRC4 is rC4 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeRC4
	KSecAttrKeyTypeRC4 string
	// KSecAttrKeyTypeRC4Ref is the borrowed native CFStringRef for [KSecAttrKeyTypeRC4].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeRC4Ref corefoundation.CFStringRef
	// KSecAttrKeyTypeRSA is rSA algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeRSA
	KSecAttrKeyTypeRSA string
	// KSecAttrKeyTypeRSARef is the borrowed native CFStringRef for [KSecAttrKeyTypeRSA].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrKeyTypeRSARef corefoundation.CFStringRef
	// KSecAttrLabel is a key with a value that’s a string indicating the item’s label.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrLabel
	KSecAttrLabel string
	// KSecAttrLabelRef is the borrowed native CFStringRef for [KSecAttrLabel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrLabelRef corefoundation.CFStringRef
	// KSecAttrModificationDate is a key with a value that indicates the item’s most recent modification date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrModificationDate
	KSecAttrModificationDate string
	// KSecAttrModificationDateRef is the borrowed native CFStringRef for [KSecAttrModificationDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrModificationDateRef corefoundation.CFStringRef
	// KSecAttrPRF is a key whose value indicates the item’s pseudorandom function.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRF
	KSecAttrPRF string
	// KSecAttrPRFRef is the borrowed native CFStringRef for [KSecAttrPRF].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPRFRef corefoundation.CFStringRef
	// KSecAttrPRFHmacAlgSHA1 is use the SHA1 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA1
	KSecAttrPRFHmacAlgSHA1 string
	// KSecAttrPRFHmacAlgSHA1Ref is the borrowed native CFStringRef for [KSecAttrPRFHmacAlgSHA1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPRFHmacAlgSHA1Ref corefoundation.CFStringRef
	// KSecAttrPRFHmacAlgSHA224 is use the SHA224 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA224
	KSecAttrPRFHmacAlgSHA224 string
	// KSecAttrPRFHmacAlgSHA224Ref is the borrowed native CFStringRef for [KSecAttrPRFHmacAlgSHA224].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPRFHmacAlgSHA224Ref corefoundation.CFStringRef
	// KSecAttrPRFHmacAlgSHA256 is use the SHA256 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA256
	KSecAttrPRFHmacAlgSHA256 string
	// KSecAttrPRFHmacAlgSHA256Ref is the borrowed native CFStringRef for [KSecAttrPRFHmacAlgSHA256].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPRFHmacAlgSHA256Ref corefoundation.CFStringRef
	// KSecAttrPRFHmacAlgSHA384 is use the SHA384 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA384
	KSecAttrPRFHmacAlgSHA384 string
	// KSecAttrPRFHmacAlgSHA384Ref is the borrowed native CFStringRef for [KSecAttrPRFHmacAlgSHA384].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPRFHmacAlgSHA384Ref corefoundation.CFStringRef
	// KSecAttrPRFHmacAlgSHA512 is use the SHA512 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA512
	KSecAttrPRFHmacAlgSHA512 string
	// KSecAttrPRFHmacAlgSHA512Ref is the borrowed native CFStringRef for [KSecAttrPRFHmacAlgSHA512].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPRFHmacAlgSHA512Ref corefoundation.CFStringRef
	// KSecAttrPath is a key whose value is a string indicating the item’s path attribute.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPath
	KSecAttrPath string
	// KSecAttrPathRef is the borrowed native CFStringRef for [KSecAttrPath].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPathRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecAttrPersistantReference
	KSecAttrPersistantReference string
	// KSecAttrPersistantReferenceRef is the borrowed native CFStringRef for [KSecAttrPersistantReference].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPersistantReferenceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecAttrPersistentReference
	KSecAttrPersistentReference string
	// KSecAttrPersistentReferenceRef is the borrowed native CFStringRef for [KSecAttrPersistentReference].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPersistentReferenceRef corefoundation.CFStringRef
	// KSecAttrPort is a key whose value indicates the item’s port.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPort
	KSecAttrPort string
	// KSecAttrPortRef is the borrowed native CFStringRef for [KSecAttrPort].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPortRef corefoundation.CFStringRef
	// KSecAttrProtocol is a key whose value indicates the item’s protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocol
	KSecAttrProtocol string
	// KSecAttrProtocolRef is the borrowed native CFStringRef for [KSecAttrProtocol].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolRef corefoundation.CFStringRef
	// KSecAttrProtocolAFP is aFP over TCP.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolAFP
	KSecAttrProtocolAFP string
	// KSecAttrProtocolAFPRef is the borrowed native CFStringRef for [KSecAttrProtocolAFP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolAFPRef corefoundation.CFStringRef
	// KSecAttrProtocolAppleTalk is aFP over AppleTalk.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolAppleTalk
	KSecAttrProtocolAppleTalk string
	// KSecAttrProtocolAppleTalkRef is the borrowed native CFStringRef for [KSecAttrProtocolAppleTalk].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolAppleTalkRef corefoundation.CFStringRef
	// KSecAttrProtocolDAAP is dAAP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolDAAP
	KSecAttrProtocolDAAP string
	// KSecAttrProtocolDAAPRef is the borrowed native CFStringRef for [KSecAttrProtocolDAAP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolDAAPRef corefoundation.CFStringRef
	// KSecAttrProtocolEPPC is remote Apple Events.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolEPPC
	KSecAttrProtocolEPPC string
	// KSecAttrProtocolEPPCRef is the borrowed native CFStringRef for [KSecAttrProtocolEPPC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolEPPCRef corefoundation.CFStringRef
	// KSecAttrProtocolFTP is fTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTP
	KSecAttrProtocolFTP string
	// KSecAttrProtocolFTPRef is the borrowed native CFStringRef for [KSecAttrProtocolFTP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolFTPRef corefoundation.CFStringRef
	// KSecAttrProtocolFTPAccount is a client side FTP account.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTPAccount
	KSecAttrProtocolFTPAccount string
	// KSecAttrProtocolFTPAccountRef is the borrowed native CFStringRef for [KSecAttrProtocolFTPAccount].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolFTPAccountRef corefoundation.CFStringRef
	// KSecAttrProtocolFTPProxy is fTP proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTPProxy
	KSecAttrProtocolFTPProxy string
	// KSecAttrProtocolFTPProxyRef is the borrowed native CFStringRef for [KSecAttrProtocolFTPProxy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolFTPProxyRef corefoundation.CFStringRef
	// KSecAttrProtocolFTPS is fTP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTPS
	KSecAttrProtocolFTPS string
	// KSecAttrProtocolFTPSRef is the borrowed native CFStringRef for [KSecAttrProtocolFTPS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolFTPSRef corefoundation.CFStringRef
	// KSecAttrProtocolHTTP is hTTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTP
	KSecAttrProtocolHTTP string
	// KSecAttrProtocolHTTPRef is the borrowed native CFStringRef for [KSecAttrProtocolHTTP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolHTTPRef corefoundation.CFStringRef
	// KSecAttrProtocolHTTPProxy is hTTP proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTPProxy
	KSecAttrProtocolHTTPProxy string
	// KSecAttrProtocolHTTPProxyRef is the borrowed native CFStringRef for [KSecAttrProtocolHTTPProxy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolHTTPProxyRef corefoundation.CFStringRef
	// KSecAttrProtocolHTTPS is hTTP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTPS
	KSecAttrProtocolHTTPS string
	// KSecAttrProtocolHTTPSRef is the borrowed native CFStringRef for [KSecAttrProtocolHTTPS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolHTTPSRef corefoundation.CFStringRef
	// KSecAttrProtocolHTTPSProxy is hTTPS proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTPSProxy
	KSecAttrProtocolHTTPSProxy string
	// KSecAttrProtocolHTTPSProxyRef is the borrowed native CFStringRef for [KSecAttrProtocolHTTPSProxy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolHTTPSProxyRef corefoundation.CFStringRef
	// KSecAttrProtocolIMAP is iMAP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIMAP
	KSecAttrProtocolIMAP string
	// KSecAttrProtocolIMAPRef is the borrowed native CFStringRef for [KSecAttrProtocolIMAP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolIMAPRef corefoundation.CFStringRef
	// KSecAttrProtocolIMAPS is iMAP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIMAPS
	KSecAttrProtocolIMAPS string
	// KSecAttrProtocolIMAPSRef is the borrowed native CFStringRef for [KSecAttrProtocolIMAPS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolIMAPSRef corefoundation.CFStringRef
	// KSecAttrProtocolIPP is iPP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIPP
	KSecAttrProtocolIPP string
	// KSecAttrProtocolIPPRef is the borrowed native CFStringRef for [KSecAttrProtocolIPP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolIPPRef corefoundation.CFStringRef
	// KSecAttrProtocolIRC is iRC protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIRC
	KSecAttrProtocolIRC string
	// KSecAttrProtocolIRCRef is the borrowed native CFStringRef for [KSecAttrProtocolIRC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolIRCRef corefoundation.CFStringRef
	// KSecAttrProtocolIRCS is iRC over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIRCS
	KSecAttrProtocolIRCS string
	// KSecAttrProtocolIRCSRef is the borrowed native CFStringRef for [KSecAttrProtocolIRCS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolIRCSRef corefoundation.CFStringRef
	// KSecAttrProtocolLDAP is lDAP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolLDAP
	KSecAttrProtocolLDAP string
	// KSecAttrProtocolLDAPRef is the borrowed native CFStringRef for [KSecAttrProtocolLDAP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolLDAPRef corefoundation.CFStringRef
	// KSecAttrProtocolLDAPS is lDAP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolLDAPS
	KSecAttrProtocolLDAPS string
	// KSecAttrProtocolLDAPSRef is the borrowed native CFStringRef for [KSecAttrProtocolLDAPS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolLDAPSRef corefoundation.CFStringRef
	// KSecAttrProtocolNNTP is nNTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolNNTP
	KSecAttrProtocolNNTP string
	// KSecAttrProtocolNNTPRef is the borrowed native CFStringRef for [KSecAttrProtocolNNTP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolNNTPRef corefoundation.CFStringRef
	// KSecAttrProtocolNNTPS is nNTP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolNNTPS
	KSecAttrProtocolNNTPS string
	// KSecAttrProtocolNNTPSRef is the borrowed native CFStringRef for [KSecAttrProtocolNNTPS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolNNTPSRef corefoundation.CFStringRef
	// KSecAttrProtocolPOP3 is pOP3 protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolPOP3
	KSecAttrProtocolPOP3 string
	// KSecAttrProtocolPOP3Ref is the borrowed native CFStringRef for [KSecAttrProtocolPOP3].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolPOP3Ref corefoundation.CFStringRef
	// KSecAttrProtocolPOP3S is pOP3 over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolPOP3S
	KSecAttrProtocolPOP3S string
	// KSecAttrProtocolPOP3SRef is the borrowed native CFStringRef for [KSecAttrProtocolPOP3S].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolPOP3SRef corefoundation.CFStringRef
	// KSecAttrProtocolRTSP is rTSP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolRTSP
	KSecAttrProtocolRTSP string
	// KSecAttrProtocolRTSPRef is the borrowed native CFStringRef for [KSecAttrProtocolRTSP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolRTSPRef corefoundation.CFStringRef
	// KSecAttrProtocolRTSPProxy is rTSP proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolRTSPProxy
	KSecAttrProtocolRTSPProxy string
	// KSecAttrProtocolRTSPProxyRef is the borrowed native CFStringRef for [KSecAttrProtocolRTSPProxy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolRTSPProxyRef corefoundation.CFStringRef
	// KSecAttrProtocolSMB is sMB protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSMB
	KSecAttrProtocolSMB string
	// KSecAttrProtocolSMBRef is the borrowed native CFStringRef for [KSecAttrProtocolSMB].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolSMBRef corefoundation.CFStringRef
	// KSecAttrProtocolSMTP is sMTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSMTP
	KSecAttrProtocolSMTP string
	// KSecAttrProtocolSMTPRef is the borrowed native CFStringRef for [KSecAttrProtocolSMTP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolSMTPRef corefoundation.CFStringRef
	// KSecAttrProtocolSOCKS is sOCKS protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSOCKS
	KSecAttrProtocolSOCKS string
	// KSecAttrProtocolSOCKSRef is the borrowed native CFStringRef for [KSecAttrProtocolSOCKS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolSOCKSRef corefoundation.CFStringRef
	// KSecAttrProtocolSSH is sSH protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSSH
	KSecAttrProtocolSSH string
	// KSecAttrProtocolSSHRef is the borrowed native CFStringRef for [KSecAttrProtocolSSH].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolSSHRef corefoundation.CFStringRef
	// KSecAttrProtocolTelnet is telnet protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolTelnet
	KSecAttrProtocolTelnet string
	// KSecAttrProtocolTelnetRef is the borrowed native CFStringRef for [KSecAttrProtocolTelnet].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolTelnetRef corefoundation.CFStringRef
	// KSecAttrProtocolTelnetS is telnet over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolTelnetS
	KSecAttrProtocolTelnetS string
	// KSecAttrProtocolTelnetSRef is the borrowed native CFStringRef for [KSecAttrProtocolTelnetS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrProtocolTelnetSRef corefoundation.CFStringRef
	// KSecAttrPublicKeyHash is a key whose value indicates the item’s public key hash.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPublicKeyHash
	KSecAttrPublicKeyHash string
	// KSecAttrPublicKeyHashRef is the borrowed native CFStringRef for [KSecAttrPublicKeyHash].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrPublicKeyHashRef corefoundation.CFStringRef
	// KSecAttrRounds is a key whose value indicates the number of rounds to run the pseudorandom function.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrRounds
	KSecAttrRounds string
	// KSecAttrRoundsRef is the borrowed native CFStringRef for [KSecAttrRounds].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrRoundsRef corefoundation.CFStringRef
	// KSecAttrSalt is a key whose value indicates the salt to use for this item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSalt
	KSecAttrSalt string
	// KSecAttrSaltRef is the borrowed native CFStringRef for [KSecAttrSalt].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSaltRef corefoundation.CFStringRef
	// KSecAttrSecurityDomain is a key whose value is a string indicating the item’s security domain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSecurityDomain
	KSecAttrSecurityDomain string
	// KSecAttrSecurityDomainRef is the borrowed native CFStringRef for [KSecAttrSecurityDomain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSecurityDomainRef corefoundation.CFStringRef
	// KSecAttrSerialNumber is a key whose value indicates the item’s serial number.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSerialNumber
	KSecAttrSerialNumber string
	// KSecAttrSerialNumberRef is the borrowed native CFStringRef for [KSecAttrSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSerialNumberRef corefoundation.CFStringRef
	// KSecAttrServer is a key whose value is a string indicating the item’s server.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrServer
	KSecAttrServer string
	// KSecAttrServerRef is the borrowed native CFStringRef for [KSecAttrServer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrServerRef corefoundation.CFStringRef
	// KSecAttrService is a key whose value is a string indicating the item’s service.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrService
	KSecAttrService string
	// KSecAttrServiceRef is the borrowed native CFStringRef for [KSecAttrService].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrServiceRef corefoundation.CFStringRef
	// KSecAttrSubject is a key whose value indicates the item’s subject name.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSubject
	KSecAttrSubject string
	// KSecAttrSubjectRef is the borrowed native CFStringRef for [KSecAttrSubject].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSubjectRef corefoundation.CFStringRef
	// KSecAttrSubjectKeyID is a key whose value indicates the item’s subject key ID.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSubjectKeyID
	KSecAttrSubjectKeyID string
	// KSecAttrSubjectKeyIDRef is the borrowed native CFStringRef for [KSecAttrSubjectKeyID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSubjectKeyIDRef corefoundation.CFStringRef
	// KSecAttrSyncViewHint is a key with a value that’s a string that provides a sync view hint.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSyncViewHint
	KSecAttrSyncViewHint string
	// KSecAttrSyncViewHintRef is the borrowed native CFStringRef for [KSecAttrSyncViewHint].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSyncViewHintRef corefoundation.CFStringRef
	// KSecAttrSynchronizable is a key with a value that’s a string indicating whether the item synchronizes through iCloud.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSynchronizable
	KSecAttrSynchronizable string
	// KSecAttrSynchronizableRef is the borrowed native CFStringRef for [KSecAttrSynchronizable].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSynchronizableRef corefoundation.CFStringRef
	// KSecAttrSynchronizableAny is specifies that both synchronizable and non-synchronizable results should be returned from a query.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSynchronizableAny
	KSecAttrSynchronizableAny string
	// KSecAttrSynchronizableAnyRef is the borrowed native CFStringRef for [KSecAttrSynchronizableAny].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrSynchronizableAnyRef corefoundation.CFStringRef
	// KSecAttrTokenID is a key whose value indicates that a cryptographic key is in an external store.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrTokenID
	KSecAttrTokenID string
	// KSecAttrTokenIDRef is the borrowed native CFStringRef for [KSecAttrTokenID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrTokenIDRef corefoundation.CFStringRef
	// KSecAttrTokenIDSecureEnclave is specifies an item should be stored in the device’s Secure Enclave.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrTokenIDSecureEnclave
	KSecAttrTokenIDSecureEnclave string
	// KSecAttrTokenIDSecureEnclaveRef is the borrowed native CFStringRef for [KSecAttrTokenIDSecureEnclave].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrTokenIDSecureEnclaveRef corefoundation.CFStringRef
	// KSecAttrType is a key with a value that indicates the item’s type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrType
	KSecAttrType string
	// KSecAttrTypeRef is the borrowed native CFStringRef for [KSecAttrType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecAttrTypeRef corefoundation.CFStringRef
	// KSecBase32Encoding is a base 32 encoding.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecBase32Encoding
	KSecBase32Encoding string
	// KSecBase32EncodingRef is the borrowed native CFStringRef for [KSecBase32Encoding].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecBase32EncodingRef corefoundation.CFStringRef
	// KSecBase64Encoding is a base 64 encoding.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecBase64Encoding
	KSecBase64Encoding string
	// KSecBase64EncodingRef is the borrowed native CFStringRef for [KSecBase64Encoding].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecBase64EncodingRef corefoundation.CFStringRef
	// KSecCFErrorArchitecture is a key whose value is a string containing the name of the architecture that is causing the problem.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorArchitecture
	KSecCFErrorArchitecture string
	// KSecCFErrorArchitectureRef is the borrowed native CFStringRef for [KSecCFErrorArchitecture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorArchitectureRef corefoundation.CFStringRef
	// KSecCFErrorGuestAttributes is a key whose value is a Core Foundation object containing an attribute that is unrecognized or that contains a value of the wrong type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorGuestAttributes
	KSecCFErrorGuestAttributes string
	// KSecCFErrorGuestAttributesRef is the borrowed native CFStringRef for [KSecCFErrorGuestAttributes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorGuestAttributesRef corefoundation.CFStringRef
	// KSecCFErrorInfoPlist is a key whose value is a Core Foundation object identifying the invalid component or key in the dictionary.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorInfoPlist
	KSecCFErrorInfoPlist string
	// KSecCFErrorInfoPlistRef is the borrowed native CFStringRef for [KSecCFErrorInfoPlist].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorInfoPlistRef corefoundation.CFStringRef
	// KSecCFErrorPath is a key whose value is a URL indicating the subcomponent containing the error.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorPath
	KSecCFErrorPath string
	// KSecCFErrorPathRef is the borrowed native CFStringRef for [KSecCFErrorPath].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorPathRef corefoundation.CFStringRef
	// KSecCFErrorPattern is a key whose value is a string containing a regular expression that’s part of a resource specification that did not parse correctly.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorPattern
	KSecCFErrorPattern string
	// KSecCFErrorPatternRef is the borrowed native CFStringRef for [KSecCFErrorPattern].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorPatternRef corefoundation.CFStringRef
	// KSecCFErrorRequirementSyntax is a key whose value is a string containing a compilation error generated when parsing a requirement.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorRequirementSyntax
	KSecCFErrorRequirementSyntax string
	// KSecCFErrorRequirementSyntaxRef is the borrowed native CFStringRef for [KSecCFErrorRequirementSyntax].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorRequirementSyntaxRef corefoundation.CFStringRef
	// KSecCFErrorResourceAdded is a key whose value is a URL pointing to the resource on disk that is not included in the signed resources for the code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceAdded
	KSecCFErrorResourceAdded string
	// KSecCFErrorResourceAddedRef is the borrowed native CFStringRef for [KSecCFErrorResourceAdded].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorResourceAddedRef corefoundation.CFStringRef
	// KSecCFErrorResourceAltered is a key whose value is a URL pointing to the resource on disk that has been altered.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceAltered
	KSecCFErrorResourceAltered string
	// KSecCFErrorResourceAlteredRef is the borrowed native CFStringRef for [KSecCFErrorResourceAltered].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorResourceAlteredRef corefoundation.CFStringRef
	// KSecCFErrorResourceMissing is a key whose value is a URL indicating the location of the missing resource as it is specified in the [CodeResources] file.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceMissing
	KSecCFErrorResourceMissing string
	// KSecCFErrorResourceMissingRef is the borrowed native CFStringRef for [KSecCFErrorResourceMissing].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorResourceMissingRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceRecursive
	KSecCFErrorResourceRecursive string
	// KSecCFErrorResourceRecursiveRef is the borrowed native CFStringRef for [KSecCFErrorResourceRecursive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorResourceRecursiveRef corefoundation.CFStringRef
	// KSecCFErrorResourceSeal is a key whose value is a Core Foundation object containing the part of the resource seal that had a problem.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceSeal
	KSecCFErrorResourceSeal string
	// KSecCFErrorResourceSealRef is the borrowed native CFStringRef for [KSecCFErrorResourceSeal].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorResourceSealRef corefoundation.CFStringRef
	// KSecCFErrorResourceSideband is a key whose value is a URL representing a sealed resource with invalid sideband data (resource fork, etc.).
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceSideband
	KSecCFErrorResourceSideband string
	// KSecCFErrorResourceSidebandRef is the borrowed native CFStringRef for [KSecCFErrorResourceSideband].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCFErrorResourceSidebandRef corefoundation.CFStringRef
	// KSecClass is a dictionary key whose value is the item’s class.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClass
	KSecClass string
	// KSecClassRef is the borrowed native CFStringRef for [KSecClass].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecClassRef corefoundation.CFStringRef
	// KSecClassCertificate is the value that indicates a certificate item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassCertificate
	KSecClassCertificate string
	// KSecClassCertificateRef is the borrowed native CFStringRef for [KSecClassCertificate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecClassCertificateRef corefoundation.CFStringRef
	// KSecClassGenericPassword is the value that indicates a generic password item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassGenericPassword
	KSecClassGenericPassword string
	// KSecClassGenericPasswordRef is the borrowed native CFStringRef for [KSecClassGenericPassword].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecClassGenericPasswordRef corefoundation.CFStringRef
	// KSecClassIdentity is the value that indicates an identity item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassIdentity
	KSecClassIdentity string
	// KSecClassIdentityRef is the borrowed native CFStringRef for [KSecClassIdentity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecClassIdentityRef corefoundation.CFStringRef
	// KSecClassInternetPassword is the value that indicates an Internet password item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassInternetPassword
	KSecClassInternetPassword string
	// KSecClassInternetPasswordRef is the borrowed native CFStringRef for [KSecClassInternetPassword].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecClassInternetPasswordRef corefoundation.CFStringRef
	// KSecClassKey is the value that indicates a cryptographic key item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassKey
	KSecClassKey string
	// KSecClassKeyRef is the borrowed native CFStringRef for [KSecClassKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecClassKeyRef corefoundation.CFStringRef
	// KSecCodeAttributeArchitecture is a key whose value is a string that indicates an architecture, such as `i386` or `x86_64`.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeArchitecture
	KSecCodeAttributeArchitecture string
	// KSecCodeAttributeArchitectureRef is the borrowed native CFStringRef for [KSecCodeAttributeArchitecture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeAttributeArchitectureRef corefoundation.CFStringRef
	// KSecCodeAttributeBundleVersion is a key whose value indicates the bundle version.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeBundleVersion
	KSecCodeAttributeBundleVersion string
	// KSecCodeAttributeBundleVersionRef is the borrowed native CFStringRef for [KSecCodeAttributeBundleVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeAttributeBundleVersionRef corefoundation.CFStringRef
	// KSecCodeAttributeSubarchitecture is a key whose value is a string indicating a specific processor type, such as `i686` or `core2`.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeSubarchitecture
	KSecCodeAttributeSubarchitecture string
	// KSecCodeAttributeSubarchitectureRef is the borrowed native CFStringRef for [KSecCodeAttributeSubarchitecture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeAttributeSubarchitectureRef corefoundation.CFStringRef
	// KSecCodeAttributeUniversalFileOffset is a key whose value indicates the offset of a Mach-O specific slice of a universal Mach-O file.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeUniversalFileOffset
	KSecCodeAttributeUniversalFileOffset string
	// KSecCodeAttributeUniversalFileOffsetRef is the borrowed native CFStringRef for [KSecCodeAttributeUniversalFileOffset].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeAttributeUniversalFileOffsetRef corefoundation.CFStringRef
	// KSecCodeInfoCMS is a key whose value is the CMS cryptographic object that secures the code signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoCMS
	KSecCodeInfoCMS string
	// KSecCodeInfoCMSRef is the borrowed native CFStringRef for [KSecCodeInfoCMS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoCMSRef corefoundation.CFStringRef
	// KSecCodeInfoCdHashes is a key whose value is an array containing the unique binary identifier for every digest algorithm supported in the signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoCdHashes
	KSecCodeInfoCdHashes string
	// KSecCodeInfoCdHashesRef is the borrowed native CFStringRef for [KSecCodeInfoCdHashes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoCdHashesRef corefoundation.CFStringRef
	// KSecCodeInfoCertificates is a key whose value is an array of certificates representing the certificate chain of the signing certificate as seen by the system.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoCertificates
	KSecCodeInfoCertificates string
	// KSecCodeInfoCertificatesRef is the borrowed native CFStringRef for [KSecCodeInfoCertificates].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoCertificatesRef corefoundation.CFStringRef
	// KSecCodeInfoChangedFiles is a key whose value is a list of all files in the code that may have been modified by the process of signing it.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoChangedFiles
	KSecCodeInfoChangedFiles string
	// KSecCodeInfoChangedFilesRef is the borrowed native CFStringRef for [KSecCodeInfoChangedFiles].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoChangedFilesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDefaultDesignatedLightweightCodeRequirement
	KSecCodeInfoDefaultDesignatedLightweightCodeRequirement string
	// KSecCodeInfoDefaultDesignatedLightweightCodeRequirementRef is the borrowed native CFStringRef for [KSecCodeInfoDefaultDesignatedLightweightCodeRequirement].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoDefaultDesignatedLightweightCodeRequirementRef corefoundation.CFStringRef
	// KSecCodeInfoDesignatedRequirement is a keys whose value is the designated requirement of the code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDesignatedRequirement
	KSecCodeInfoDesignatedRequirement string
	// KSecCodeInfoDesignatedRequirementRef is the borrowed native CFStringRef for [KSecCodeInfoDesignatedRequirement].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoDesignatedRequirementRef corefoundation.CFStringRef
	// KSecCodeInfoDigestAlgorithm is a key whose value is a number indicating the cryptographic hash function.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDigestAlgorithm
	KSecCodeInfoDigestAlgorithm string
	// KSecCodeInfoDigestAlgorithmRef is the borrowed native CFStringRef for [KSecCodeInfoDigestAlgorithm].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoDigestAlgorithmRef corefoundation.CFStringRef
	// KSecCodeInfoDigestAlgorithms is a key whose value is a list of the kinds of cryptographic hash functions available within the signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDigestAlgorithms
	KSecCodeInfoDigestAlgorithms string
	// KSecCodeInfoDigestAlgorithmsRef is the borrowed native CFStringRef for [KSecCodeInfoDigestAlgorithms].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoDigestAlgorithmsRef corefoundation.CFStringRef
	// KSecCodeInfoEntitlements is a key whose value represents the embedded entitlement blob of the code, if any.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoEntitlements
	KSecCodeInfoEntitlements string
	// KSecCodeInfoEntitlementsRef is the borrowed native CFStringRef for [KSecCodeInfoEntitlements].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoEntitlementsRef corefoundation.CFStringRef
	// KSecCodeInfoEntitlementsDict is a key whose value is a dictionary of embedded entitlements.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoEntitlementsDict
	KSecCodeInfoEntitlementsDict string
	// KSecCodeInfoEntitlementsDictRef is the borrowed native CFStringRef for [KSecCodeInfoEntitlementsDict].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoEntitlementsDictRef corefoundation.CFStringRef
	// KSecCodeInfoFlags is a key whose value indicates the static (on-disk) state of the object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoFlags
	KSecCodeInfoFlags string
	// KSecCodeInfoFlagsRef is the borrowed native CFStringRef for [KSecCodeInfoFlags].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoFlagsRef corefoundation.CFStringRef
	// KSecCodeInfoFormat is a key whose value is a string representing the type and format of the code in a form suitable for display to a knowledgeable user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoFormat
	KSecCodeInfoFormat string
	// KSecCodeInfoFormatRef is the borrowed native CFStringRef for [KSecCodeInfoFormat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoFormatRef corefoundation.CFStringRef
	// KSecCodeInfoIdentifier is a key whose value is the signing identifier sealed into the signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoIdentifier
	KSecCodeInfoIdentifier string
	// KSecCodeInfoIdentifierRef is the borrowed native CFStringRef for [KSecCodeInfoIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoIdentifierRef corefoundation.CFStringRef
	// KSecCodeInfoImplicitDesignatedRequirement is a key whose value is the designated requirement (DR) that the system generated—or would have generated—for the code in the absence of an explicitly-declared DR.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoImplicitDesignatedRequirement
	KSecCodeInfoImplicitDesignatedRequirement string
	// KSecCodeInfoImplicitDesignatedRequirementRef is the borrowed native CFStringRef for [KSecCodeInfoImplicitDesignatedRequirement].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoImplicitDesignatedRequirementRef corefoundation.CFStringRef
	// KSecCodeInfoMainExecutable is a key whose value is a URL locating the main executable file of the code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoMainExecutable
	KSecCodeInfoMainExecutable string
	// KSecCodeInfoMainExecutableRef is the borrowed native CFStringRef for [KSecCodeInfoMainExecutable].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoMainExecutableRef corefoundation.CFStringRef
	// KSecCodeInfoPList is a key whose value is an information dictionary containing the contents of the secured `Info.Plist()` file as seen by Code Signing Services.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoPList
	KSecCodeInfoPList string
	// KSecCodeInfoPListRef is the borrowed native CFStringRef for [KSecCodeInfoPList].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoPListRef corefoundation.CFStringRef
	// KSecCodeInfoPlatformIdentifier is a key whose value identifies the operating system release with which the code is associated, if any.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoPlatformIdentifier
	KSecCodeInfoPlatformIdentifier string
	// KSecCodeInfoPlatformIdentifierRef is the borrowed native CFStringRef for [KSecCodeInfoPlatformIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoPlatformIdentifierRef corefoundation.CFStringRef
	// KSecCodeInfoRequirementData is a key whose value is the internal requirements of the code as a binary blob.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoRequirementData
	KSecCodeInfoRequirementData string
	// KSecCodeInfoRequirementDataRef is the borrowed native CFStringRef for [KSecCodeInfoRequirementData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoRequirementDataRef corefoundation.CFStringRef
	// KSecCodeInfoRequirements is a key whose value is the internal requirements of the code as a text string in canonical syntax.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoRequirements
	KSecCodeInfoRequirements string
	// KSecCodeInfoRequirementsRef is the borrowed native CFStringRef for [KSecCodeInfoRequirements].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoRequirementsRef corefoundation.CFStringRef
	// KSecCodeInfoRuntimeVersion is a key whose value represents the runtime version.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoRuntimeVersion
	KSecCodeInfoRuntimeVersion string
	// KSecCodeInfoRuntimeVersionRef is the borrowed native CFStringRef for [KSecCodeInfoRuntimeVersion].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoRuntimeVersionRef corefoundation.CFStringRef
	// KSecCodeInfoSource is the source of the code signature used for the code object in a format suitable for display.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoSource
	KSecCodeInfoSource string
	// KSecCodeInfoSourceRef is the borrowed native CFStringRef for [KSecCodeInfoSource].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoSourceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoStapledNotarizationTicket
	KSecCodeInfoStapledNotarizationTicket string
	// KSecCodeInfoStapledNotarizationTicketRef is the borrowed native CFStringRef for [KSecCodeInfoStapledNotarizationTicket].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoStapledNotarizationTicketRef corefoundation.CFStringRef
	// KSecCodeInfoStatus is a key whose value is the set of code status flags for the running code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoStatus
	KSecCodeInfoStatus string
	// KSecCodeInfoStatusRef is the borrowed native CFStringRef for [KSecCodeInfoStatus].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoStatusRef corefoundation.CFStringRef
	// KSecCodeInfoTeamIdentifier is a key whose value is the team identifier.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTeamIdentifier
	KSecCodeInfoTeamIdentifier string
	// KSecCodeInfoTeamIdentifierRef is the borrowed native CFStringRef for [KSecCodeInfoTeamIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoTeamIdentifierRef corefoundation.CFStringRef
	// KSecCodeInfoTime is a key whose value is the signing date embedded in the code signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTime
	KSecCodeInfoTime string
	// KSecCodeInfoTimeRef is the borrowed native CFStringRef for [KSecCodeInfoTime].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoTimeRef corefoundation.CFStringRef
	// KSecCodeInfoTimestamp is a key whose value indicates the actual signing date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTimestamp
	KSecCodeInfoTimestamp string
	// KSecCodeInfoTimestampRef is the borrowed native CFStringRef for [KSecCodeInfoTimestamp].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoTimestampRef corefoundation.CFStringRef
	// KSecCodeInfoTrust is a key whose value is the trust object the system uses to evaluate the validity of the code’s signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTrust
	KSecCodeInfoTrust string
	// KSecCodeInfoTrustRef is the borrowed native CFStringRef for [KSecCodeInfoTrust].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoTrustRef corefoundation.CFStringRef
	// KSecCodeInfoUnique is a key whose value is a binary number that uniquely identifies static code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoUnique
	KSecCodeInfoUnique string
	// KSecCodeInfoUniqueRef is the borrowed native CFStringRef for [KSecCodeInfoUnique].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCodeInfoUniqueRef corefoundation.CFStringRef
	// KSecCompressionRatio is the compression ratio.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecCompressionRatio
	KSecCompressionRatio string
	// KSecCompressionRatioRef is the borrowed native CFStringRef for [KSecCompressionRatio].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecCompressionRatioRef corefoundation.CFStringRef
	// KSecDecodeTypeAttribute is the encoding used by a decode transform.
	//
	// See: https://developer.apple.com/documentation/Security/kSecDecodeTypeAttribute
	KSecDecodeTypeAttribute string
	// KSecDecodeTypeAttributeRef is the borrowed native CFStringRef for [KSecDecodeTypeAttribute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDecodeTypeAttributeRef corefoundation.CFStringRef
	// KSecDigestHMACKeyAttribute is the key for HMAC operation.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACKeyAttribute
	KSecDigestHMACKeyAttribute string
	// KSecDigestHMACKeyAttributeRef is the borrowed native CFStringRef for [KSecDigestHMACKeyAttribute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestHMACKeyAttributeRef corefoundation.CFStringRef
	// KSecDigestHMACMD5 is an HMAC using the MD5 digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACMD5
	KSecDigestHMACMD5 string
	// KSecDigestHMACMD5Ref is the borrowed native CFStringRef for [KSecDigestHMACMD5].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestHMACMD5Ref corefoundation.CFStringRef
	// KSecDigestHMACSHA1 is an HMAC using the SHA1 digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACSHA1
	KSecDigestHMACSHA1 string
	// KSecDigestHMACSHA1Ref is the borrowed native CFStringRef for [KSecDigestHMACSHA1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestHMACSHA1Ref corefoundation.CFStringRef
	// KSecDigestHMACSHA2 is an HMAC using one of the SHA2 digest algorithms.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACSHA2
	KSecDigestHMACSHA2 string
	// KSecDigestHMACSHA2Ref is the borrowed native CFStringRef for [KSecDigestHMACSHA2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestHMACSHA2Ref corefoundation.CFStringRef
	// KSecDigestLengthAttribute is the digest length.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestLengthAttribute
	KSecDigestLengthAttribute string
	// KSecDigestLengthAttributeRef is the borrowed native CFStringRef for [KSecDigestLengthAttribute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestLengthAttributeRef corefoundation.CFStringRef
	// KSecDigestMD2 is an MD2 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestMD2
	KSecDigestMD2 string
	// KSecDigestMD2Ref is the borrowed native CFStringRef for [KSecDigestMD2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestMD2Ref corefoundation.CFStringRef
	// KSecDigestMD4 is an MD4 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestMD4
	KSecDigestMD4 string
	// KSecDigestMD4Ref is the borrowed native CFStringRef for [KSecDigestMD4].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestMD4Ref corefoundation.CFStringRef
	// KSecDigestMD5 is an MD5 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestMD5
	KSecDigestMD5 string
	// KSecDigestMD5Ref is the borrowed native CFStringRef for [KSecDigestMD5].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestMD5Ref corefoundation.CFStringRef
	// KSecDigestSHA1 is an SHA1 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestSHA1
	KSecDigestSHA1 string
	// KSecDigestSHA1Ref is the borrowed native CFStringRef for [KSecDigestSHA1].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestSHA1Ref corefoundation.CFStringRef
	// KSecDigestSHA2 is an SHA2 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestSHA2
	KSecDigestSHA2 string
	// KSecDigestSHA2Ref is the borrowed native CFStringRef for [KSecDigestSHA2].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestSHA2Ref corefoundation.CFStringRef
	// KSecDigestTypeAttribute is the digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestTypeAttribute
	KSecDigestTypeAttribute string
	// KSecDigestTypeAttributeRef is the borrowed native CFStringRef for [KSecDigestTypeAttribute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecDigestTypeAttributeRef corefoundation.CFStringRef
	// KSecEncodeLineLengthAttribute is the length of encoded Base32 or Base64 lines.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncodeLineLengthAttribute
	KSecEncodeLineLengthAttribute string
	// KSecEncodeLineLengthAttributeRef is the borrowed native CFStringRef for [KSecEncodeLineLengthAttribute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecEncodeLineLengthAttributeRef corefoundation.CFStringRef
	// KSecEncodeTypeAttribute is the encoding used by an encode transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncodeTypeAttribute
	KSecEncodeTypeAttribute string
	// KSecEncodeTypeAttributeRef is the borrowed native CFStringRef for [KSecEncodeTypeAttribute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecEncodeTypeAttributeRef corefoundation.CFStringRef
	// KSecEncryptKey is the encryption key for the transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncryptKey
	KSecEncryptKey string
	// KSecEncryptKeyRef is the borrowed native CFStringRef for [KSecEncryptKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecEncryptKeyRef corefoundation.CFStringRef
	// KSecEncryptionMode is the encryption mode.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncryptionMode
	KSecEncryptionMode string
	// KSecEncryptionModeRef is the borrowed native CFStringRef for [KSecEncryptionMode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecEncryptionModeRef corefoundation.CFStringRef
	// KSecGuestAttributeArchitecture is a key whose value is a number representing the CPU type under which the guest code is designed to run.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeArchitecture
	KSecGuestAttributeArchitecture string
	// KSecGuestAttributeArchitectureRef is the borrowed native CFStringRef for [KSecGuestAttributeArchitecture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeArchitectureRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeAudit
	KSecGuestAttributeAudit string
	// KSecGuestAttributeAuditRef is the borrowed native CFStringRef for [KSecGuestAttributeAudit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeAuditRef corefoundation.CFStringRef
	// KSecGuestAttributeCanonical is a key whose value is the guest code object for that guest.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeCanonical
	KSecGuestAttributeCanonical string
	// KSecGuestAttributeCanonicalRef is the borrowed native CFStringRef for [KSecGuestAttributeCanonical].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeCanonicalRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeDynamicCode
	KSecGuestAttributeDynamicCode string
	// KSecGuestAttributeDynamicCodeRef is the borrowed native CFStringRef for [KSecGuestAttributeDynamicCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeDynamicCodeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeDynamicCodeInfoPlist
	KSecGuestAttributeDynamicCodeInfoPlist string
	// KSecGuestAttributeDynamicCodeInfoPlistRef is the borrowed native CFStringRef for [KSecGuestAttributeDynamicCodeInfoPlist].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeDynamicCodeInfoPlistRef corefoundation.CFStringRef
	// KSecGuestAttributeHash is a key whose value is a data object containing the SHA-1 hash of the code directory.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeHash
	KSecGuestAttributeHash string
	// KSecGuestAttributeHashRef is the borrowed native CFStringRef for [KSecGuestAttributeHash].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeHashRef corefoundation.CFStringRef
	// KSecGuestAttributeMachPort is not implemented.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeMachPort
	KSecGuestAttributeMachPort string
	// KSecGuestAttributeMachPortRef is the borrowed native CFStringRef for [KSecGuestAttributeMachPort].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeMachPortRef corefoundation.CFStringRef
	// KSecGuestAttributePid is a key whose value is an integer of type `pid_t` representing a process ID (PID), usually of the kernel’s guest.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributePid
	KSecGuestAttributePid string
	// KSecGuestAttributePidRef is the borrowed native CFStringRef for [KSecGuestAttributePid].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributePidRef corefoundation.CFStringRef
	// KSecGuestAttributeSubarchitecture is a key whose value is a number representing the CPU subtype under which the guest code is designed to run.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeSubarchitecture
	KSecGuestAttributeSubarchitecture string
	// KSecGuestAttributeSubarchitectureRef is the borrowed native CFStringRef for [KSecGuestAttributeSubarchitecture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecGuestAttributeSubarchitectureRef corefoundation.CFStringRef
	// KSecIVKey is the setting for an initialization vector.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecIVKey
	KSecIVKey string
	// KSecIVKeyRef is the borrowed native CFStringRef for [KSecIVKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecIVKeyRef corefoundation.CFStringRef
	// KSecIdentityDomainDefault is the system-wide default identity.
	//
	// See: https://developer.apple.com/documentation/Security/kSecIdentityDomainDefault
	KSecIdentityDomainDefault string
	// KSecIdentityDomainDefaultRef is the borrowed native CFStringRef for [KSecIdentityDomainDefault].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecIdentityDomainDefaultRef corefoundation.CFStringRef
	// KSecIdentityDomainKerberosKDC is kerberos Key Distribution Center (KDC) identity.
	//
	// See: https://developer.apple.com/documentation/Security/kSecIdentityDomainKerberosKDC
	KSecIdentityDomainKerberosKDC string
	// KSecIdentityDomainKerberosKDCRef is the borrowed native CFStringRef for [KSecIdentityDomainKerberosKDC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecIdentityDomainKerberosKDCRef corefoundation.CFStringRef
	// KSecImportExportAccess is an initial access control list represented by a [SecAccess] object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportExportAccess
	KSecImportExportAccess string
	// KSecImportExportAccessRef is the borrowed native CFStringRef for [KSecImportExportAccess].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportExportAccessRef corefoundation.CFStringRef
	// KSecImportExportKeychain is a keychain represented by a SecKeychainRef to be used as the target when importing or exporting.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportExportKeychain
	KSecImportExportKeychain string
	// KSecImportExportKeychainRef is the borrowed native CFStringRef for [KSecImportExportKeychain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportExportKeychainRef corefoundation.CFStringRef
	// KSecImportExportPassphrase is a passphrase (represented by a [CFStringRef] object) to be used when exporting to or importing from PKCS#12 format.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportExportPassphrase
	KSecImportExportPassphrase string
	// KSecImportExportPassphraseRef is the borrowed native CFStringRef for [KSecImportExportPassphrase].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportExportPassphraseRef corefoundation.CFStringRef
	// KSecImportItemCertChain is certificate list.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemCertChain
	KSecImportItemCertChain string
	// KSecImportItemCertChainRef is the borrowed native CFStringRef for [KSecImportItemCertChain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportItemCertChainRef corefoundation.CFStringRef
	// KSecImportItemIdentity is identity object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemIdentity
	KSecImportItemIdentity string
	// KSecImportItemIdentityRef is the borrowed native CFStringRef for [KSecImportItemIdentity].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportItemIdentityRef corefoundation.CFStringRef
	// KSecImportItemKeyID is key ID.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemKeyID
	KSecImportItemKeyID string
	// KSecImportItemKeyIDRef is the borrowed native CFStringRef for [KSecImportItemKeyID].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportItemKeyIDRef corefoundation.CFStringRef
	// KSecImportItemLabel is item label.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemLabel
	KSecImportItemLabel string
	// KSecImportItemLabelRef is the borrowed native CFStringRef for [KSecImportItemLabel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportItemLabelRef corefoundation.CFStringRef
	// KSecImportItemTrust is trust management object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemTrust
	KSecImportItemTrust string
	// KSecImportItemTrustRef is the borrowed native CFStringRef for [KSecImportItemTrust].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportItemTrustRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecImportToMemoryOnly
	KSecImportToMemoryOnly string
	// KSecImportToMemoryOnlyRef is the borrowed native CFStringRef for [KSecImportToMemoryOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecImportToMemoryOnlyRef corefoundation.CFStringRef
	// KSecInputIsAttributeName is the type of input to the transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsAttributeName
	KSecInputIsAttributeName string
	// KSecInputIsAttributeNameRef is the borrowed native CFStringRef for [KSecInputIsAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecInputIsAttributeNameRef corefoundation.CFStringRef
	// KSecInputIsDigest is the input is a digest of the original data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsDigest
	KSecInputIsDigest string
	// KSecInputIsDigestRef is the borrowed native CFStringRef for [KSecInputIsDigest].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecInputIsDigestRef corefoundation.CFStringRef
	// KSecInputIsPlainText is the input is plain text.
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsPlainText
	KSecInputIsPlainText string
	// KSecInputIsPlainTextRef is the borrowed native CFStringRef for [KSecInputIsPlainText].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecInputIsPlainTextRef corefoundation.CFStringRef
	// KSecInputIsRaw is the input is raw.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsRaw
	KSecInputIsRaw string
	// KSecInputIsRawRef is the borrowed native CFStringRef for [KSecInputIsRaw].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecInputIsRawRef corefoundation.CFStringRef
	// KSecKeyAttributeName is the cryptographic key associated with a transform.
	//
	// See: https://developer.apple.com/documentation/Security/kSecKeyAttributeName
	KSecKeyAttributeName string
	// KSecKeyAttributeNameRef is the borrowed native CFStringRef for [KSecKeyAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecKeyAttributeNameRef corefoundation.CFStringRef
	// KSecLineLength64 is a line length of 64 bytes.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecLineLength64
	KSecLineLength64 string
	// KSecLineLength64Ref is the borrowed native CFStringRef for [KSecLineLength64].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecLineLength64Ref corefoundation.CFStringRef
	// KSecLineLength76 is a line length of 76 bytes.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecLineLength76
	KSecLineLength76 string
	// KSecLineLength76Ref is the borrowed native CFStringRef for [KSecLineLength76].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecLineLength76Ref corefoundation.CFStringRef
	// KSecMatchCaseInsensitive is a key whose value is a Boolean indicating whether case-insensitive matching is performed.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchCaseInsensitive
	KSecMatchCaseInsensitive string
	// KSecMatchCaseInsensitiveRef is the borrowed native CFStringRef for [KSecMatchCaseInsensitive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchCaseInsensitiveRef corefoundation.CFStringRef
	// KSecMatchDiacriticInsensitive is a key whose value is a Boolean indicating whether diacritic-insensitive matching is performed.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchDiacriticInsensitive
	KSecMatchDiacriticInsensitive string
	// KSecMatchDiacriticInsensitiveRef is the borrowed native CFStringRef for [KSecMatchDiacriticInsensitive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchDiacriticInsensitiveRef corefoundation.CFStringRef
	// KSecMatchEmailAddressIfPresent is a key whose value is a string to match against a certificate or identity’s email address.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchEmailAddressIfPresent
	KSecMatchEmailAddressIfPresent string
	// KSecMatchEmailAddressIfPresentRef is the borrowed native CFStringRef for [KSecMatchEmailAddressIfPresent].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchEmailAddressIfPresentRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecMatchHostOrSubdomainOfHost
	KSecMatchHostOrSubdomainOfHost string
	// KSecMatchHostOrSubdomainOfHostRef is the borrowed native CFStringRef for [KSecMatchHostOrSubdomainOfHost].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchHostOrSubdomainOfHostRef corefoundation.CFStringRef
	// KSecMatchIssuers is a key whose value is a string to match against a certificate or identity’s issuers.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchIssuers
	KSecMatchIssuers string
	// KSecMatchIssuersRef is the borrowed native CFStringRef for [KSecMatchIssuers].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchIssuersRef corefoundation.CFStringRef
	// KSecMatchItemList is a key whose value indicates a list of items to search.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchItemList
	KSecMatchItemList string
	// KSecMatchItemListRef is the borrowed native CFStringRef for [KSecMatchItemList].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchItemListRef corefoundation.CFStringRef
	// KSecMatchLimit is a key whose value indicates the match limit.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchLimit
	KSecMatchLimit string
	// KSecMatchLimitRef is the borrowed native CFStringRef for [KSecMatchLimit].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchLimitRef corefoundation.CFStringRef
	// KSecMatchLimitAll is a value that corresponds to matching an unlimited number of items.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchLimitAll
	KSecMatchLimitAll string
	// KSecMatchLimitAllRef is the borrowed native CFStringRef for [KSecMatchLimitAll].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchLimitAllRef corefoundation.CFStringRef
	// KSecMatchLimitOne is a value that corresponds to matching exactly one item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchLimitOne
	KSecMatchLimitOne string
	// KSecMatchLimitOneRef is the borrowed native CFStringRef for [KSecMatchLimitOne].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchLimitOneRef corefoundation.CFStringRef
	// KSecMatchPolicy is a key whose value indicates a policy with which a matching certificate or identity must verify.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchPolicy
	KSecMatchPolicy string
	// KSecMatchPolicyRef is the borrowed native CFStringRef for [KSecMatchPolicy].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchPolicyRef corefoundation.CFStringRef
	// KSecMatchSearchList is a key whose value indicates a list of items to search.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSearchList
	KSecMatchSearchList string
	// KSecMatchSearchListRef is the borrowed native CFStringRef for [KSecMatchSearchList].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchSearchListRef corefoundation.CFStringRef
	// KSecMatchSubjectContains is a key whose value is a string to look for in a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectContains
	KSecMatchSubjectContains string
	// KSecMatchSubjectContainsRef is the borrowed native CFStringRef for [KSecMatchSubjectContains].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchSubjectContainsRef corefoundation.CFStringRef
	// KSecMatchSubjectEndsWith is a key whose value is a string to match against the end of a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectEndsWith
	KSecMatchSubjectEndsWith string
	// KSecMatchSubjectEndsWithRef is the borrowed native CFStringRef for [KSecMatchSubjectEndsWith].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchSubjectEndsWithRef corefoundation.CFStringRef
	// KSecMatchSubjectStartsWith is a key whose value is a string to match against the beginning of a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectStartsWith
	KSecMatchSubjectStartsWith string
	// KSecMatchSubjectStartsWithRef is the borrowed native CFStringRef for [KSecMatchSubjectStartsWith].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchSubjectStartsWithRef corefoundation.CFStringRef
	// KSecMatchSubjectWholeString is a key whose value is a string to exactly match a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectWholeString
	KSecMatchSubjectWholeString string
	// KSecMatchSubjectWholeStringRef is the borrowed native CFStringRef for [KSecMatchSubjectWholeString].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchSubjectWholeStringRef corefoundation.CFStringRef
	// KSecMatchTrustedOnly is a key whose value is a Boolean indicating whether untrusted certificates should be returned.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchTrustedOnly
	KSecMatchTrustedOnly string
	// KSecMatchTrustedOnlyRef is the borrowed native CFStringRef for [KSecMatchTrustedOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchTrustedOnlyRef corefoundation.CFStringRef
	// KSecMatchValidOnDate is a key whose value indicates the validity date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchValidOnDate
	KSecMatchValidOnDate string
	// KSecMatchValidOnDateRef is the borrowed native CFStringRef for [KSecMatchValidOnDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchValidOnDateRef corefoundation.CFStringRef
	// KSecMatchWidthInsensitive is a key whose value is a Boolean indicating whether width-insensitive matching is performed.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchWidthInsensitive
	KSecMatchWidthInsensitive string
	// KSecMatchWidthInsensitiveRef is the borrowed native CFStringRef for [KSecMatchWidthInsensitive].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecMatchWidthInsensitiveRef corefoundation.CFStringRef
	// KSecModeCBCKey is cBC mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeCBCKey
	KSecModeCBCKey string
	// KSecModeCBCKeyRef is the borrowed native CFStringRef for [KSecModeCBCKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecModeCBCKeyRef corefoundation.CFStringRef
	// KSecModeCFBKey is cFB mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeCFBKey
	KSecModeCFBKey string
	// KSecModeCFBKeyRef is the borrowed native CFStringRef for [KSecModeCFBKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecModeCFBKeyRef corefoundation.CFStringRef
	// KSecModeECBKey is eCB mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeECBKey
	KSecModeECBKey string
	// KSecModeECBKeyRef is the borrowed native CFStringRef for [KSecModeECBKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecModeECBKeyRef corefoundation.CFStringRef
	// KSecModeNoneKey is no mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeNoneKey
	KSecModeNoneKey string
	// KSecModeNoneKeyRef is the borrowed native CFStringRef for [KSecModeNoneKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecModeNoneKeyRef corefoundation.CFStringRef
	// KSecModeOFBKey is oFB mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeOFBKey
	KSecModeOFBKey string
	// KSecModeOFBKeyRef is the borrowed native CFStringRef for [KSecModeOFBKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecModeOFBKeyRef corefoundation.CFStringRef
	// KSecOAEPEncodingParametersAttributeName is the OAEP encoding parameters.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecOAEPEncodingParametersAttributeName
	KSecOAEPEncodingParametersAttributeName string
	// KSecOAEPEncodingParametersAttributeNameRef is the borrowed native CFStringRef for [KSecOAEPEncodingParametersAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOAEPEncodingParametersAttributeNameRef corefoundation.CFStringRef
	// KSecOAEPMGF1DigestAlgorithmAttributeName is the OAEP MGF1 digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecOAEPMGF1DigestAlgorithmAttributeName
	KSecOAEPMGF1DigestAlgorithmAttributeName string
	// KSecOAEPMGF1DigestAlgorithmAttributeNameRef is the borrowed native CFStringRef for [KSecOAEPMGF1DigestAlgorithmAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOAEPMGF1DigestAlgorithmAttributeNameRef corefoundation.CFStringRef
	// KSecOAEPMessageLengthAttributeName is the OAEP message length.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecOAEPMessageLengthAttributeName
	KSecOAEPMessageLengthAttributeName string
	// KSecOAEPMessageLengthAttributeNameRef is the borrowed native CFStringRef for [KSecOAEPMessageLengthAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOAEPMessageLengthAttributeNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDADC_CERT_POLICY
	KSecOIDADC_CERT_POLICY string
	// KSecOIDADC_CERT_POLICYRef is the borrowed native CFStringRef for [KSecOIDADC_CERT_POLICY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDADC_CERT_POLICYRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_CERT_POLICY
	KSecOIDAPPLE_CERT_POLICY string
	// KSecOIDAPPLE_CERT_POLICYRef is the borrowed native CFStringRef for [KSecOIDAPPLE_CERT_POLICY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_CERT_POLICYRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_CODE_SIGNING
	KSecOIDAPPLE_EKU_CODE_SIGNING string
	// KSecOIDAPPLE_EKU_CODE_SIGNINGRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EKU_CODE_SIGNING].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EKU_CODE_SIGNINGRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_CODE_SIGNING_DEV
	KSecOIDAPPLE_EKU_CODE_SIGNING_DEV string
	// KSecOIDAPPLE_EKU_CODE_SIGNING_DEVRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EKU_CODE_SIGNING_DEV].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EKU_CODE_SIGNING_DEVRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_ICHAT_ENCRYPTION
	KSecOIDAPPLE_EKU_ICHAT_ENCRYPTION string
	// KSecOIDAPPLE_EKU_ICHAT_ENCRYPTIONRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EKU_ICHAT_ENCRYPTION].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EKU_ICHAT_ENCRYPTIONRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_ICHAT_SIGNING
	KSecOIDAPPLE_EKU_ICHAT_SIGNING string
	// KSecOIDAPPLE_EKU_ICHAT_SIGNINGRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EKU_ICHAT_SIGNING].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EKU_ICHAT_SIGNINGRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_RESOURCE_SIGNING
	KSecOIDAPPLE_EKU_RESOURCE_SIGNING string
	// KSecOIDAPPLE_EKU_RESOURCE_SIGNINGRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EKU_RESOURCE_SIGNING].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EKU_RESOURCE_SIGNINGRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_SYSTEM_IDENTITY
	KSecOIDAPPLE_EKU_SYSTEM_IDENTITY string
	// KSecOIDAPPLE_EKU_SYSTEM_IDENTITYRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EKU_SYSTEM_IDENTITY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EKU_SYSTEM_IDENTITYRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION
	KSecOIDAPPLE_EXTENSION string
	// KSecOIDAPPLE_EXTENSIONRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSIONRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE string
	// KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATERef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATERef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING
	KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING string
	// KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNINGRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNINGRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING
	KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING string
	// KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNINGRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNINGRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE string
	// KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATERef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATERef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_APPLE_SIGNING
	KSecOIDAPPLE_EXTENSION_APPLE_SIGNING string
	// KSecOIDAPPLE_EXTENSION_APPLE_SIGNINGRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_APPLE_SIGNING].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_APPLE_SIGNINGRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_CODE_SIGNING
	KSecOIDAPPLE_EXTENSION_CODE_SIGNING string
	// KSecOIDAPPLE_EXTENSION_CODE_SIGNINGRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_CODE_SIGNING].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_CODE_SIGNINGRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER
	KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER string
	// KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKERRef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKERRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE string
	// KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATERef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATERef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE string
	// KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATERef is the borrowed native CFStringRef for [KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATERef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAuthorityInfoAccess
	KSecOIDAuthorityInfoAccess string
	// KSecOIDAuthorityInfoAccessRef is the borrowed native CFStringRef for [KSecOIDAuthorityInfoAccess].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAuthorityInfoAccessRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDAuthorityKeyIdentifier
	KSecOIDAuthorityKeyIdentifier string
	// KSecOIDAuthorityKeyIdentifierRef is the borrowed native CFStringRef for [KSecOIDAuthorityKeyIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDAuthorityKeyIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDBasicConstraints
	KSecOIDBasicConstraints string
	// KSecOIDBasicConstraintsRef is the borrowed native CFStringRef for [KSecOIDBasicConstraints].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDBasicConstraintsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDBiometricInfo
	KSecOIDBiometricInfo string
	// KSecOIDBiometricInfoRef is the borrowed native CFStringRef for [KSecOIDBiometricInfo].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDBiometricInfoRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCSSMKeyStruct
	KSecOIDCSSMKeyStruct string
	// KSecOIDCSSMKeyStructRef is the borrowed native CFStringRef for [KSecOIDCSSMKeyStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCSSMKeyStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCertIssuer
	KSecOIDCertIssuer string
	// KSecOIDCertIssuerRef is the borrowed native CFStringRef for [KSecOIDCertIssuer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCertIssuerRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCertificatePolicies
	KSecOIDCertificatePolicies string
	// KSecOIDCertificatePoliciesRef is the borrowed native CFStringRef for [KSecOIDCertificatePolicies].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCertificatePoliciesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDClientAuth
	KSecOIDClientAuth string
	// KSecOIDClientAuthRef is the borrowed native CFStringRef for [KSecOIDClientAuth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDClientAuthRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCollectiveStateProvinceName
	KSecOIDCollectiveStateProvinceName string
	// KSecOIDCollectiveStateProvinceNameRef is the borrowed native CFStringRef for [KSecOIDCollectiveStateProvinceName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCollectiveStateProvinceNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCollectiveStreetAddress
	KSecOIDCollectiveStreetAddress string
	// KSecOIDCollectiveStreetAddressRef is the borrowed native CFStringRef for [KSecOIDCollectiveStreetAddress].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCollectiveStreetAddressRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCommonName
	KSecOIDCommonName string
	// KSecOIDCommonNameRef is the borrowed native CFStringRef for [KSecOIDCommonName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCommonNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCountryName
	KSecOIDCountryName string
	// KSecOIDCountryNameRef is the borrowed native CFStringRef for [KSecOIDCountryName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCountryNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCrlDistributionPoints
	KSecOIDCrlDistributionPoints string
	// KSecOIDCrlDistributionPointsRef is the borrowed native CFStringRef for [KSecOIDCrlDistributionPoints].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCrlDistributionPointsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCrlNumber
	KSecOIDCrlNumber string
	// KSecOIDCrlNumberRef is the borrowed native CFStringRef for [KSecOIDCrlNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCrlNumberRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDCrlReason
	KSecOIDCrlReason string
	// KSecOIDCrlReasonRef is the borrowed native CFStringRef for [KSecOIDCrlReason].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDCrlReasonRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_EMAIL_ENCRYPT
	KSecOIDDOTMAC_CERT_EMAIL_ENCRYPT string
	// KSecOIDDOTMAC_CERT_EMAIL_ENCRYPTRef is the borrowed native CFStringRef for [KSecOIDDOTMAC_CERT_EMAIL_ENCRYPT].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDDOTMAC_CERT_EMAIL_ENCRYPTRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_EMAIL_SIGN
	KSecOIDDOTMAC_CERT_EMAIL_SIGN string
	// KSecOIDDOTMAC_CERT_EMAIL_SIGNRef is the borrowed native CFStringRef for [KSecOIDDOTMAC_CERT_EMAIL_SIGN].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDDOTMAC_CERT_EMAIL_SIGNRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_EXTENSION
	KSecOIDDOTMAC_CERT_EXTENSION string
	// KSecOIDDOTMAC_CERT_EXTENSIONRef is the borrowed native CFStringRef for [KSecOIDDOTMAC_CERT_EXTENSION].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDDOTMAC_CERT_EXTENSIONRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_IDENTITY
	KSecOIDDOTMAC_CERT_IDENTITY string
	// KSecOIDDOTMAC_CERT_IDENTITYRef is the borrowed native CFStringRef for [KSecOIDDOTMAC_CERT_IDENTITY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDDOTMAC_CERT_IDENTITYRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_POLICY
	KSecOIDDOTMAC_CERT_POLICY string
	// KSecOIDDOTMAC_CERT_POLICYRef is the borrowed native CFStringRef for [KSecOIDDOTMAC_CERT_POLICY].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDDOTMAC_CERT_POLICYRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDDeltaCrlIndicator
	KSecOIDDeltaCrlIndicator string
	// KSecOIDDeltaCrlIndicatorRef is the borrowed native CFStringRef for [KSecOIDDeltaCrlIndicator].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDDeltaCrlIndicatorRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDDescription
	KSecOIDDescription string
	// KSecOIDDescriptionRef is the borrowed native CFStringRef for [KSecOIDDescription].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDDescriptionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDEKU_IPSec
	KSecOIDEKU_IPSec string
	// KSecOIDEKU_IPSecRef is the borrowed native CFStringRef for [KSecOIDEKU_IPSec].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDEKU_IPSecRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDEmailAddress
	KSecOIDEmailAddress string
	// KSecOIDEmailAddressRef is the borrowed native CFStringRef for [KSecOIDEmailAddress].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDEmailAddressRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDEmailProtection
	KSecOIDEmailProtection string
	// KSecOIDEmailProtectionRef is the borrowed native CFStringRef for [KSecOIDEmailProtection].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDEmailProtectionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDExtendedKeyUsage
	KSecOIDExtendedKeyUsage string
	// KSecOIDExtendedKeyUsageRef is the borrowed native CFStringRef for [KSecOIDExtendedKeyUsage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDExtendedKeyUsageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDExtendedKeyUsageAny
	KSecOIDExtendedKeyUsageAny string
	// KSecOIDExtendedKeyUsageAnyRef is the borrowed native CFStringRef for [KSecOIDExtendedKeyUsageAny].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDExtendedKeyUsageAnyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDExtendedUseCodeSigning
	KSecOIDExtendedUseCodeSigning string
	// KSecOIDExtendedUseCodeSigningRef is the borrowed native CFStringRef for [KSecOIDExtendedUseCodeSigning].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDExtendedUseCodeSigningRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDGivenName
	KSecOIDGivenName string
	// KSecOIDGivenNameRef is the borrowed native CFStringRef for [KSecOIDGivenName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDGivenNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDHoldInstructionCode
	KSecOIDHoldInstructionCode string
	// KSecOIDHoldInstructionCodeRef is the borrowed native CFStringRef for [KSecOIDHoldInstructionCode].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDHoldInstructionCodeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDInvalidityDate
	KSecOIDInvalidityDate string
	// KSecOIDInvalidityDateRef is the borrowed native CFStringRef for [KSecOIDInvalidityDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDInvalidityDateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDIssuerAltName
	KSecOIDIssuerAltName string
	// KSecOIDIssuerAltNameRef is the borrowed native CFStringRef for [KSecOIDIssuerAltName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDIssuerAltNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDIssuingDistributionPoint
	KSecOIDIssuingDistributionPoint string
	// KSecOIDIssuingDistributionPointRef is the borrowed native CFStringRef for [KSecOIDIssuingDistributionPoint].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDIssuingDistributionPointRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDIssuingDistributionPoints
	KSecOIDIssuingDistributionPoints string
	// KSecOIDIssuingDistributionPointsRef is the borrowed native CFStringRef for [KSecOIDIssuingDistributionPoints].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDIssuingDistributionPointsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH
	KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH string
	// KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTHRef is the borrowed native CFStringRef for [KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTHRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDKERBv5_PKINIT_KP_KDC
	KSecOIDKERBv5_PKINIT_KP_KDC string
	// KSecOIDKERBv5_PKINIT_KP_KDCRef is the borrowed native CFStringRef for [KSecOIDKERBv5_PKINIT_KP_KDC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDKERBv5_PKINIT_KP_KDCRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDKeyUsage
	KSecOIDKeyUsage string
	// KSecOIDKeyUsageRef is the borrowed native CFStringRef for [KSecOIDKeyUsage].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDKeyUsageRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDLocalityName
	KSecOIDLocalityName string
	// KSecOIDLocalityNameRef is the borrowed native CFStringRef for [KSecOIDLocalityName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDLocalityNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDMS_NTPrincipalName
	KSecOIDMS_NTPrincipalName string
	// KSecOIDMS_NTPrincipalNameRef is the borrowed native CFStringRef for [KSecOIDMS_NTPrincipalName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDMS_NTPrincipalNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDMicrosoftSGC
	KSecOIDMicrosoftSGC string
	// KSecOIDMicrosoftSGCRef is the borrowed native CFStringRef for [KSecOIDMicrosoftSGC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDMicrosoftSGCRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDNameConstraints
	KSecOIDNameConstraints string
	// KSecOIDNameConstraintsRef is the borrowed native CFStringRef for [KSecOIDNameConstraints].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDNameConstraintsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDNetscapeCertSequence
	KSecOIDNetscapeCertSequence string
	// KSecOIDNetscapeCertSequenceRef is the borrowed native CFStringRef for [KSecOIDNetscapeCertSequence].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDNetscapeCertSequenceRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDNetscapeCertType
	KSecOIDNetscapeCertType string
	// KSecOIDNetscapeCertTypeRef is the borrowed native CFStringRef for [KSecOIDNetscapeCertType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDNetscapeCertTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDNetscapeSGC
	KSecOIDNetscapeSGC string
	// KSecOIDNetscapeSGCRef is the borrowed native CFStringRef for [KSecOIDNetscapeSGC].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDNetscapeSGCRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDOCSPSigning
	KSecOIDOCSPSigning string
	// KSecOIDOCSPSigningRef is the borrowed native CFStringRef for [KSecOIDOCSPSigning].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDOCSPSigningRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDOrganizationName
	KSecOIDOrganizationName string
	// KSecOIDOrganizationNameRef is the borrowed native CFStringRef for [KSecOIDOrganizationName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDOrganizationNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDOrganizationalUnitName
	KSecOIDOrganizationalUnitName string
	// KSecOIDOrganizationalUnitNameRef is the borrowed native CFStringRef for [KSecOIDOrganizationalUnitName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDOrganizationalUnitNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDPolicyConstraints
	KSecOIDPolicyConstraints string
	// KSecOIDPolicyConstraintsRef is the borrowed native CFStringRef for [KSecOIDPolicyConstraints].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDPolicyConstraintsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDPolicyMappings
	KSecOIDPolicyMappings string
	// KSecOIDPolicyMappingsRef is the borrowed native CFStringRef for [KSecOIDPolicyMappings].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDPolicyMappingsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDPrivateKeyUsagePeriod
	KSecOIDPrivateKeyUsagePeriod string
	// KSecOIDPrivateKeyUsagePeriodRef is the borrowed native CFStringRef for [KSecOIDPrivateKeyUsagePeriod].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDPrivateKeyUsagePeriodRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDQC_Statements
	KSecOIDQC_Statements string
	// KSecOIDQC_StatementsRef is the borrowed native CFStringRef for [KSecOIDQC_Statements].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDQC_StatementsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSRVName
	KSecOIDSRVName string
	// KSecOIDSRVNameRef is the borrowed native CFStringRef for [KSecOIDSRVName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSRVNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSerialNumber
	KSecOIDSerialNumber string
	// KSecOIDSerialNumberRef is the borrowed native CFStringRef for [KSecOIDSerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSerialNumberRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDServerAuth
	KSecOIDServerAuth string
	// KSecOIDServerAuthRef is the borrowed native CFStringRef for [KSecOIDServerAuth].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDServerAuthRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDStateProvinceName
	KSecOIDStateProvinceName string
	// KSecOIDStateProvinceNameRef is the borrowed native CFStringRef for [KSecOIDStateProvinceName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDStateProvinceNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDStreetAddress
	KSecOIDStreetAddress string
	// KSecOIDStreetAddressRef is the borrowed native CFStringRef for [KSecOIDStreetAddress].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDStreetAddressRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectAltName
	KSecOIDSubjectAltName string
	// KSecOIDSubjectAltNameRef is the borrowed native CFStringRef for [KSecOIDSubjectAltName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSubjectAltNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectDirectoryAttributes
	KSecOIDSubjectDirectoryAttributes string
	// KSecOIDSubjectDirectoryAttributesRef is the borrowed native CFStringRef for [KSecOIDSubjectDirectoryAttributes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSubjectDirectoryAttributesRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectEmailAddress
	KSecOIDSubjectEmailAddress string
	// KSecOIDSubjectEmailAddressRef is the borrowed native CFStringRef for [KSecOIDSubjectEmailAddress].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSubjectEmailAddressRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectInfoAccess
	KSecOIDSubjectInfoAccess string
	// KSecOIDSubjectInfoAccessRef is the borrowed native CFStringRef for [KSecOIDSubjectInfoAccess].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSubjectInfoAccessRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectKeyIdentifier
	KSecOIDSubjectKeyIdentifier string
	// KSecOIDSubjectKeyIdentifierRef is the borrowed native CFStringRef for [KSecOIDSubjectKeyIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSubjectKeyIdentifierRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectPicture
	KSecOIDSubjectPicture string
	// KSecOIDSubjectPictureRef is the borrowed native CFStringRef for [KSecOIDSubjectPicture].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSubjectPictureRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectSignatureBitmap
	KSecOIDSubjectSignatureBitmap string
	// KSecOIDSubjectSignatureBitmapRef is the borrowed native CFStringRef for [KSecOIDSubjectSignatureBitmap].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSubjectSignatureBitmapRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDSurname
	KSecOIDSurname string
	// KSecOIDSurnameRef is the borrowed native CFStringRef for [KSecOIDSurname].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDSurnameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDTimeStamping
	KSecOIDTimeStamping string
	// KSecOIDTimeStampingRef is the borrowed native CFStringRef for [KSecOIDTimeStamping].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDTimeStampingRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDTitle
	KSecOIDTitle string
	// KSecOIDTitleRef is the borrowed native CFStringRef for [KSecOIDTitle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDTitleRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDUseExemptions
	KSecOIDUseExemptions string
	// KSecOIDUseExemptionsRef is the borrowed native CFStringRef for [KSecOIDUseExemptions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDUseExemptionsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1CertificateIssuerUniqueId
	KSecOIDX509V1CertificateIssuerUniqueId string
	// KSecOIDX509V1CertificateIssuerUniqueIdRef is the borrowed native CFStringRef for [KSecOIDX509V1CertificateIssuerUniqueId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1CertificateIssuerUniqueIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1CertificateSubjectUniqueId
	KSecOIDX509V1CertificateSubjectUniqueId string
	// KSecOIDX509V1CertificateSubjectUniqueIdRef is the borrowed native CFStringRef for [KSecOIDX509V1CertificateSubjectUniqueId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1CertificateSubjectUniqueIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerName
	KSecOIDX509V1IssuerName string
	// KSecOIDX509V1IssuerNameRef is the borrowed native CFStringRef for [KSecOIDX509V1IssuerName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1IssuerNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerNameCStruct
	KSecOIDX509V1IssuerNameCStruct string
	// KSecOIDX509V1IssuerNameCStructRef is the borrowed native CFStringRef for [KSecOIDX509V1IssuerNameCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1IssuerNameCStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerNameLDAP
	KSecOIDX509V1IssuerNameLDAP string
	// KSecOIDX509V1IssuerNameLDAPRef is the borrowed native CFStringRef for [KSecOIDX509V1IssuerNameLDAP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1IssuerNameLDAPRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerNameStd
	KSecOIDX509V1IssuerNameStd string
	// KSecOIDX509V1IssuerNameStdRef is the borrowed native CFStringRef for [KSecOIDX509V1IssuerNameStd].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1IssuerNameStdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SerialNumber
	KSecOIDX509V1SerialNumber string
	// KSecOIDX509V1SerialNumberRef is the borrowed native CFStringRef for [KSecOIDX509V1SerialNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SerialNumberRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1Signature
	KSecOIDX509V1Signature string
	// KSecOIDX509V1SignatureRef is the borrowed native CFStringRef for [KSecOIDX509V1Signature].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SignatureRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureAlgorithm
	KSecOIDX509V1SignatureAlgorithm string
	// KSecOIDX509V1SignatureAlgorithmRef is the borrowed native CFStringRef for [KSecOIDX509V1SignatureAlgorithm].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SignatureAlgorithmRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureAlgorithmParameters
	KSecOIDX509V1SignatureAlgorithmParameters string
	// KSecOIDX509V1SignatureAlgorithmParametersRef is the borrowed native CFStringRef for [KSecOIDX509V1SignatureAlgorithmParameters].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SignatureAlgorithmParametersRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureAlgorithmTBS
	KSecOIDX509V1SignatureAlgorithmTBS string
	// KSecOIDX509V1SignatureAlgorithmTBSRef is the borrowed native CFStringRef for [KSecOIDX509V1SignatureAlgorithmTBS].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SignatureAlgorithmTBSRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureCStruct
	KSecOIDX509V1SignatureCStruct string
	// KSecOIDX509V1SignatureCStructRef is the borrowed native CFStringRef for [KSecOIDX509V1SignatureCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SignatureCStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureStruct
	KSecOIDX509V1SignatureStruct string
	// KSecOIDX509V1SignatureStructRef is the borrowed native CFStringRef for [KSecOIDX509V1SignatureStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SignatureStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectName
	KSecOIDX509V1SubjectName string
	// KSecOIDX509V1SubjectNameRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectNameCStruct
	KSecOIDX509V1SubjectNameCStruct string
	// KSecOIDX509V1SubjectNameCStructRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectNameCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectNameCStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectNameLDAP
	KSecOIDX509V1SubjectNameLDAP string
	// KSecOIDX509V1SubjectNameLDAPRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectNameLDAP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectNameLDAPRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectNameStd
	KSecOIDX509V1SubjectNameStd string
	// KSecOIDX509V1SubjectNameStdRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectNameStd].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectNameStdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKey
	KSecOIDX509V1SubjectPublicKey string
	// KSecOIDX509V1SubjectPublicKeyRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectPublicKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectPublicKeyRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKeyAlgorithm
	KSecOIDX509V1SubjectPublicKeyAlgorithm string
	// KSecOIDX509V1SubjectPublicKeyAlgorithmRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectPublicKeyAlgorithm].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectPublicKeyAlgorithmRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKeyAlgorithmParameters
	KSecOIDX509V1SubjectPublicKeyAlgorithmParameters string
	// KSecOIDX509V1SubjectPublicKeyAlgorithmParametersRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectPublicKeyAlgorithmParameters].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectPublicKeyAlgorithmParametersRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKeyCStruct
	KSecOIDX509V1SubjectPublicKeyCStruct string
	// KSecOIDX509V1SubjectPublicKeyCStructRef is the borrowed native CFStringRef for [KSecOIDX509V1SubjectPublicKeyCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1SubjectPublicKeyCStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1ValidityNotAfter
	KSecOIDX509V1ValidityNotAfter string
	// KSecOIDX509V1ValidityNotAfterRef is the borrowed native CFStringRef for [KSecOIDX509V1ValidityNotAfter].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1ValidityNotAfterRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1ValidityNotBefore
	KSecOIDX509V1ValidityNotBefore string
	// KSecOIDX509V1ValidityNotBeforeRef is the borrowed native CFStringRef for [KSecOIDX509V1ValidityNotBefore].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1ValidityNotBeforeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1Version
	KSecOIDX509V1Version string
	// KSecOIDX509V1VersionRef is the borrowed native CFStringRef for [KSecOIDX509V1Version].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V1VersionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3Certificate
	KSecOIDX509V3Certificate string
	// KSecOIDX509V3CertificateRef is the borrowed native CFStringRef for [KSecOIDX509V3Certificate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateCStruct
	KSecOIDX509V3CertificateCStruct string
	// KSecOIDX509V3CertificateCStructRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateCStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionCStruct
	KSecOIDX509V3CertificateExtensionCStruct string
	// KSecOIDX509V3CertificateExtensionCStructRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionCStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionCritical
	KSecOIDX509V3CertificateExtensionCritical string
	// KSecOIDX509V3CertificateExtensionCriticalRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionCritical].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionCriticalRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionId
	KSecOIDX509V3CertificateExtensionId string
	// KSecOIDX509V3CertificateExtensionIdRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionId].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionIdRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionStruct
	KSecOIDX509V3CertificateExtensionStruct string
	// KSecOIDX509V3CertificateExtensionStructRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionType
	KSecOIDX509V3CertificateExtensionType string
	// KSecOIDX509V3CertificateExtensionTypeRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionTypeRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionValue
	KSecOIDX509V3CertificateExtensionValue string
	// KSecOIDX509V3CertificateExtensionValueRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionValueRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionsCStruct
	KSecOIDX509V3CertificateExtensionsCStruct string
	// KSecOIDX509V3CertificateExtensionsCStructRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionsCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionsCStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionsStruct
	KSecOIDX509V3CertificateExtensionsStruct string
	// KSecOIDX509V3CertificateExtensionsStructRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateExtensionsStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateExtensionsStructRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateNumberOfExtensions
	KSecOIDX509V3CertificateNumberOfExtensions string
	// KSecOIDX509V3CertificateNumberOfExtensionsRef is the borrowed native CFStringRef for [KSecOIDX509V3CertificateNumberOfExtensions].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3CertificateNumberOfExtensionsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3SignedCertificate
	KSecOIDX509V3SignedCertificate string
	// KSecOIDX509V3SignedCertificateRef is the borrowed native CFStringRef for [KSecOIDX509V3SignedCertificate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3SignedCertificateRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3SignedCertificateCStruct
	KSecOIDX509V3SignedCertificateCStruct string
	// KSecOIDX509V3SignedCertificateCStructRef is the borrowed native CFStringRef for [KSecOIDX509V3SignedCertificateCStruct].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecOIDX509V3SignedCertificateCStructRef corefoundation.CFStringRef
	// KSecPaddingKey is the kind of padding to use.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingKey
	KSecPaddingKey string
	// KSecPaddingKeyRef is the borrowed native CFStringRef for [KSecPaddingKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPaddingKeyRef corefoundation.CFStringRef
	// KSecPaddingNoneKey is no padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingNoneKey
	KSecPaddingNoneKey string
	// KSecPaddingNoneKeyRef is the borrowed native CFStringRef for [KSecPaddingNoneKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPaddingNoneKeyRef corefoundation.CFStringRef
	// KSecPaddingOAEPKey is pKCS7 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingOAEPKey
	KSecPaddingOAEPKey string
	// KSecPaddingOAEPKeyRef is the borrowed native CFStringRef for [KSecPaddingOAEPKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPaddingOAEPKeyRef corefoundation.CFStringRef
	// KSecPaddingPKCS1Key is pKCS1 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingPKCS1Key
	KSecPaddingPKCS1Key string
	// KSecPaddingPKCS1KeyRef is the borrowed native CFStringRef for [KSecPaddingPKCS1Key].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPaddingPKCS1KeyRef corefoundation.CFStringRef
	// KSecPaddingPKCS5Key is pKCS5 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingPKCS5Key
	KSecPaddingPKCS5Key string
	// KSecPaddingPKCS5KeyRef is the borrowed native CFStringRef for [KSecPaddingPKCS5Key].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPaddingPKCS5KeyRef corefoundation.CFStringRef
	// KSecPaddingPKCS7Key is pKCS7 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingPKCS7Key
	KSecPaddingPKCS7Key string
	// KSecPaddingPKCS7KeyRef is the borrowed native CFStringRef for [KSecPaddingPKCS7Key].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPaddingPKCS7KeyRef corefoundation.CFStringRef
	// KSecPolicyAppleCodeSigning is policy for use in evaluating Apple code signing certificates.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleCodeSigning
	KSecPolicyAppleCodeSigning string
	// KSecPolicyAppleCodeSigningRef is the borrowed native CFStringRef for [KSecPolicyAppleCodeSigning].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleCodeSigningRef corefoundation.CFStringRef
	// KSecPolicyAppleEAP is extensible Authentication Protocol. Functionally identical to SSL policy. A separate OID is provided to facilitate per-policy, per-certificate trust settings using the [SecTrust] mechanism.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleEAP
	KSecPolicyAppleEAP string
	// KSecPolicyAppleEAPRef is the borrowed native CFStringRef for [KSecPolicyAppleEAP].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleEAPRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleEAPClient
	KSecPolicyAppleEAPClient string
	// KSecPolicyAppleEAPClientRef is the borrowed native CFStringRef for [KSecPolicyAppleEAPClient].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleEAPClientRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleEAPServer
	KSecPolicyAppleEAPServer string
	// KSecPolicyAppleEAPServerRef is the borrowed native CFStringRef for [KSecPolicyAppleEAPServer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleEAPServerRef corefoundation.CFStringRef
	// KSecPolicyAppleIDValidation is policy for use in evaluating Apple ID certificates.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIDValidation
	KSecPolicyAppleIDValidation string
	// KSecPolicyAppleIDValidationRef is the borrowed native CFStringRef for [KSecPolicyAppleIDValidation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleIDValidationRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIPSecClient
	KSecPolicyAppleIPSecClient string
	// KSecPolicyAppleIPSecClientRef is the borrowed native CFStringRef for [KSecPolicyAppleIPSecClient].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleIPSecClientRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIPSecServer
	KSecPolicyAppleIPSecServer string
	// KSecPolicyAppleIPSecServerRef is the borrowed native CFStringRef for [KSecPolicyAppleIPSecServer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleIPSecServerRef corefoundation.CFStringRef
	// KSecPolicyAppleIPsec is policy for use in IPsec communication. Functionally identical to SSL policy. A separate OID is provided to facilitate per-policy, per-certificate trust settings using the [SecTrust] mechanism.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIPsec
	KSecPolicyAppleIPsec string
	// KSecPolicyAppleIPsecRef is the borrowed native CFStringRef for [KSecPolicyAppleIPsec].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleIPsecRef corefoundation.CFStringRef
	// KSecPolicyApplePKINITClient is kerberos Pkinit client certificate validation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePKINITClient
	KSecPolicyApplePKINITClient string
	// KSecPolicyApplePKINITClientRef is the borrowed native CFStringRef for [KSecPolicyApplePKINITClient].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyApplePKINITClientRef corefoundation.CFStringRef
	// KSecPolicyApplePKINITServer is kerberos Pkinit server certificate validation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePKINITServer
	KSecPolicyApplePKINITServer string
	// KSecPolicyApplePKINITServerRef is the borrowed native CFStringRef for [KSecPolicyApplePKINITServer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyApplePKINITServerRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePassbookSigning
	KSecPolicyApplePassbookSigning string
	// KSecPolicyApplePassbookSigningRef is the borrowed native CFStringRef for [KSecPolicyApplePassbookSigning].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyApplePassbookSigningRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePayIssuerEncryption
	KSecPolicyApplePayIssuerEncryption string
	// KSecPolicyApplePayIssuerEncryptionRef is the borrowed native CFStringRef for [KSecPolicyApplePayIssuerEncryption].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyApplePayIssuerEncryptionRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleRevocation
	KSecPolicyAppleRevocation string
	// KSecPolicyAppleRevocationRef is the borrowed native CFStringRef for [KSecPolicyAppleRevocation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleRevocationRef corefoundation.CFStringRef
	// KSecPolicyAppleSMIME is basic X509 plus email address verification and [KeyUsage] enforcement per RFC 2632.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSMIME
	KSecPolicyAppleSMIME string
	// KSecPolicyAppleSMIMERef is the borrowed native CFStringRef for [KSecPolicyAppleSMIME].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleSMIMERef corefoundation.CFStringRef
	// KSecPolicyAppleSSL is basic X509 plus host name verification per RFC 2818.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSSL
	KSecPolicyAppleSSL string
	// KSecPolicyAppleSSLRef is the borrowed native CFStringRef for [KSecPolicyAppleSSL].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleSSLRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSSLClient
	KSecPolicyAppleSSLClient string
	// KSecPolicyAppleSSLClientRef is the borrowed native CFStringRef for [KSecPolicyAppleSSLClient].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleSSLClientRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSSLServer
	KSecPolicyAppleSSLServer string
	// KSecPolicyAppleSSLServerRef is the borrowed native CFStringRef for [KSecPolicyAppleSSLServer].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleSSLServerRef corefoundation.CFStringRef
	// KSecPolicyAppleTimeStamping is policy that causes evaluation of the validity of the time stamp on a signature. This can be used to allow verification that a certificate was valid at the time that something was signed with that certificate even if the certificate is no longer valid.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleTimeStamping
	KSecPolicyAppleTimeStamping string
	// KSecPolicyAppleTimeStampingRef is the borrowed native CFStringRef for [KSecPolicyAppleTimeStamping].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleTimeStampingRef corefoundation.CFStringRef
	// KSecPolicyAppleX509Basic is basic X509-style certificate evaluation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleX509Basic
	KSecPolicyAppleX509Basic string
	// KSecPolicyAppleX509BasicRef is the borrowed native CFStringRef for [KSecPolicyAppleX509Basic].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleX509BasicRef corefoundation.CFStringRef
	// KSecPolicyAppleiChat is policy for use in iChat.
	//
	// Deprecated: Deprecated since macOS 10.9.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleiChat
	KSecPolicyAppleiChat string
	// KSecPolicyAppleiChatRef is the borrowed native CFStringRef for [KSecPolicyAppleiChat].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyAppleiChatRef corefoundation.CFStringRef
	// KSecPolicyClient is if true, indicates this policy should be evaluated against the client certificate. If false, the policy is evaluated against the certificate for the server. Default is false.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyClient
	KSecPolicyClient string
	// KSecPolicyClientRef is the borrowed native CFStringRef for [KSecPolicyClient].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyClientRef corefoundation.CFStringRef
	// KSecPolicyKU_CRLSign is if true, the certificate’s key usage must allow it to be used for signing certificate revocation lists (CRLs).
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_CRLSign
	KSecPolicyKU_CRLSign string
	// KSecPolicyKU_CRLSignRef is the borrowed native CFStringRef for [KSecPolicyKU_CRLSign].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_CRLSignRef corefoundation.CFStringRef
	// KSecPolicyKU_DataEncipherment is if true, the certificate’s key usage must allow it to be used for data encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_DataEncipherment
	KSecPolicyKU_DataEncipherment string
	// KSecPolicyKU_DataEnciphermentRef is the borrowed native CFStringRef for [KSecPolicyKU_DataEncipherment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_DataEnciphermentRef corefoundation.CFStringRef
	// KSecPolicyKU_DecipherOnly is if true, the certificate’s key usage must allow it to be used only for decryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_DecipherOnly
	KSecPolicyKU_DecipherOnly string
	// KSecPolicyKU_DecipherOnlyRef is the borrowed native CFStringRef for [KSecPolicyKU_DecipherOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_DecipherOnlyRef corefoundation.CFStringRef
	// KSecPolicyKU_DigitalSignature is if true, the certificate’s key usage must allow it to be used for signing.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_DigitalSignature
	KSecPolicyKU_DigitalSignature string
	// KSecPolicyKU_DigitalSignatureRef is the borrowed native CFStringRef for [KSecPolicyKU_DigitalSignature].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_DigitalSignatureRef corefoundation.CFStringRef
	// KSecPolicyKU_EncipherOnly is if true, the certificate’s key usage must allow it to be used only for encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_EncipherOnly
	KSecPolicyKU_EncipherOnly string
	// KSecPolicyKU_EncipherOnlyRef is the borrowed native CFStringRef for [KSecPolicyKU_EncipherOnly].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_EncipherOnlyRef corefoundation.CFStringRef
	// KSecPolicyKU_KeyAgreement is if true, the certificate’s key usage must allow it to be used for key agreement.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_KeyAgreement
	KSecPolicyKU_KeyAgreement string
	// KSecPolicyKU_KeyAgreementRef is the borrowed native CFStringRef for [KSecPolicyKU_KeyAgreement].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_KeyAgreementRef corefoundation.CFStringRef
	// KSecPolicyKU_KeyCertSign is if true, the certificate’s key usage must allow it to be used for signing certificates.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_KeyCertSign
	KSecPolicyKU_KeyCertSign string
	// KSecPolicyKU_KeyCertSignRef is the borrowed native CFStringRef for [KSecPolicyKU_KeyCertSign].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_KeyCertSignRef corefoundation.CFStringRef
	// KSecPolicyKU_KeyEncipherment is if true, the certificate’s key usage must allow it to be used for key encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_KeyEncipherment
	KSecPolicyKU_KeyEncipherment string
	// KSecPolicyKU_KeyEnciphermentRef is the borrowed native CFStringRef for [KSecPolicyKU_KeyEncipherment].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_KeyEnciphermentRef corefoundation.CFStringRef
	// KSecPolicyKU_NonRepudiation is if true, the certificate’s key usage must allow it to be used for non-repudiation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_NonRepudiation
	KSecPolicyKU_NonRepudiation string
	// KSecPolicyKU_NonRepudiationRef is the borrowed native CFStringRef for [KSecPolicyKU_NonRepudiation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyKU_NonRepudiationRef corefoundation.CFStringRef
	// KSecPolicyMacAppStoreReceipt is policy for use in evaluating Mac App Store receipts.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyMacAppStoreReceipt
	KSecPolicyMacAppStoreReceipt string
	// KSecPolicyMacAppStoreReceiptRef is the borrowed native CFStringRef for [KSecPolicyMacAppStoreReceipt].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyMacAppStoreReceiptRef corefoundation.CFStringRef
	// KSecPolicyName is a name ([CFStringRef]) that the certificate must match to satisfy this policy. For SSL/TLS, this specifies the server name which must match the common name of the certificate. For S/MIME, this specifies the RFC 822 email address.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyName
	KSecPolicyName string
	// KSecPolicyNameRef is the borrowed native CFStringRef for [KSecPolicyName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyNameRef corefoundation.CFStringRef
	// KSecPolicyOid is the object identifier that defines the policy type ([CFStringRef]). All policies have a value for this key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyOid
	KSecPolicyOid string
	// KSecPolicyOidRef is the borrowed native CFStringRef for [KSecPolicyOid].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyOidRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyRevocationFlags
	KSecPolicyRevocationFlags string
	// KSecPolicyRevocationFlagsRef is the borrowed native CFStringRef for [KSecPolicyRevocationFlags].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyRevocationFlagsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecPolicyTeamIdentifier
	KSecPolicyTeamIdentifier string
	// KSecPolicyTeamIdentifierRef is the borrowed native CFStringRef for [KSecPolicyTeamIdentifier].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPolicyTeamIdentifierRef corefoundation.CFStringRef
	// KSecPrivateKeyAttrs is a key whose value is a dictionary of cryptographic key attributes specific to a private key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPrivateKeyAttrs
	KSecPrivateKeyAttrs string
	// KSecPrivateKeyAttrsRef is the borrowed native CFStringRef for [KSecPrivateKeyAttrs].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPrivateKeyAttrsRef corefoundation.CFStringRef
	// KSecPropertyKeyLabel is a key whose value is the label for a certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyLabel
	KSecPropertyKeyLabel string
	// KSecPropertyKeyLabelRef is the borrowed native CFStringRef for [KSecPropertyKeyLabel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyKeyLabelRef corefoundation.CFStringRef
	// KSecPropertyKeyLocalizedLabel is a key whose value is the localized label for a certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyLocalizedLabel
	KSecPropertyKeyLocalizedLabel string
	// KSecPropertyKeyLocalizedLabelRef is the borrowed native CFStringRef for [KSecPropertyKeyLocalizedLabel].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyKeyLocalizedLabelRef corefoundation.CFStringRef
	// KSecPropertyKeyType is a key whose value indicates the type of certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyType
	KSecPropertyKeyType string
	// KSecPropertyKeyTypeRef is the borrowed native CFStringRef for [KSecPropertyKeyType].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyKeyTypeRef corefoundation.CFStringRef
	// KSecPropertyKeyValue is a key whose value is the value for a certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyValue
	KSecPropertyKeyValue string
	// KSecPropertyKeyValueRef is the borrowed native CFStringRef for [KSecPropertyKeyValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyKeyValueRef corefoundation.CFStringRef
	// KSecPropertyTypeArray is specifies a key whose value is an array.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeArray
	KSecPropertyTypeArray string
	// KSecPropertyTypeArrayRef is the borrowed native CFStringRef for [KSecPropertyTypeArray].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeArrayRef corefoundation.CFStringRef
	// KSecPropertyTypeData is a key whose value is a data object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeData
	KSecPropertyTypeData string
	// KSecPropertyTypeDataRef is the borrowed native CFStringRef for [KSecPropertyTypeData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeDataRef corefoundation.CFStringRef
	// KSecPropertyTypeDate is specifies a key whose value is a string containing a date (or a string listing the bytes of an invalid date).
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeDate
	KSecPropertyTypeDate string
	// KSecPropertyTypeDateRef is the borrowed native CFStringRef for [KSecPropertyTypeDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeDateRef corefoundation.CFStringRef
	// KSecPropertyTypeError is specifies a key whose value is a string containing the reason for a trust evaluation failure.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeError
	KSecPropertyTypeError string
	// KSecPropertyTypeErrorRef is the borrowed native CFStringRef for [KSecPropertyTypeError].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeErrorRef corefoundation.CFStringRef
	// KSecPropertyTypeNumber is specifies a key whose value is a number.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeNumber
	KSecPropertyTypeNumber string
	// KSecPropertyTypeNumberRef is the borrowed native CFStringRef for [KSecPropertyTypeNumber].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeNumberRef corefoundation.CFStringRef
	// KSecPropertyTypeSection is a key whose value is a string describing the name of a field in the certificate (`CFSTR("Subject Name")`, for example).
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeSection
	KSecPropertyTypeSection string
	// KSecPropertyTypeSectionRef is the borrowed native CFStringRef for [KSecPropertyTypeSection].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeSectionRef corefoundation.CFStringRef
	// KSecPropertyTypeString is a key whose value is a string.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeString
	KSecPropertyTypeString string
	// KSecPropertyTypeStringRef is the borrowed native CFStringRef for [KSecPropertyTypeString].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeStringRef corefoundation.CFStringRef
	// KSecPropertyTypeSuccess is a key whose value is a string describing a trust evaluation success.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeSuccess
	KSecPropertyTypeSuccess string
	// KSecPropertyTypeSuccessRef is the borrowed native CFStringRef for [KSecPropertyTypeSuccess].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeSuccessRef corefoundation.CFStringRef
	// KSecPropertyTypeTitle is specifies a key whose value is a string containing the title (display name) of the certificate.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeTitle
	KSecPropertyTypeTitle string
	// KSecPropertyTypeTitleRef is the borrowed native CFStringRef for [KSecPropertyTypeTitle].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeTitleRef corefoundation.CFStringRef
	// KSecPropertyTypeURL is specifies a key whose value is a URL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeURL
	KSecPropertyTypeURL string
	// KSecPropertyTypeURLRef is the borrowed native CFStringRef for [KSecPropertyTypeURL].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeURLRef corefoundation.CFStringRef
	// KSecPropertyTypeWarning is a key whose value is a string describing a trust evaluation warning.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeWarning
	KSecPropertyTypeWarning string
	// KSecPropertyTypeWarningRef is the borrowed native CFStringRef for [KSecPropertyTypeWarning].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPropertyTypeWarningRef corefoundation.CFStringRef
	// KSecPublicKeyAttrs is a key whose value is a dictionary of cryptographic key attributes specific to a public key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPublicKeyAttrs
	KSecPublicKeyAttrs string
	// KSecPublicKeyAttrsRef is the borrowed native CFStringRef for [KSecPublicKeyAttrs].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecPublicKeyAttrsRef corefoundation.CFStringRef
	// KSecReturnAttributes is a key whose value is a Boolean indicating whether or not to return item attributes.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnAttributes
	KSecReturnAttributes string
	// KSecReturnAttributesRef is the borrowed native CFStringRef for [KSecReturnAttributes].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecReturnAttributesRef corefoundation.CFStringRef
	// KSecReturnData is a key whose value is a Boolean that indicates whether or not to return item data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnData
	KSecReturnData string
	// KSecReturnDataRef is the borrowed native CFStringRef for [KSecReturnData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecReturnDataRef corefoundation.CFStringRef
	// KSecReturnPersistentRef is a key whose value is a Boolean indicating whether or not to return a persistent reference to an item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnPersistentRef
	KSecReturnPersistentRef string
	// KSecReturnPersistentRefRef is the borrowed native CFStringRef for [KSecReturnPersistentRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecReturnPersistentRefRef corefoundation.CFStringRef
	// KSecReturnRef is a key whose value is a Boolean indicating whether or not to return a reference to an item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnRef
	KSecReturnRef string
	// KSecReturnRefRef is the borrowed native CFStringRef for [KSecReturnRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecReturnRefRef corefoundation.CFStringRef
	// KSecSharedPassword is a dictionary key whose value is the shared password.
	//
	// See: https://developer.apple.com/documentation/Security/kSecSharedPassword
	KSecSharedPassword string
	// KSecSharedPasswordRef is the borrowed native CFStringRef for [KSecSharedPassword].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecSharedPasswordRef corefoundation.CFStringRef
	// KSecSignatureAttributeName is the cryptographic signature associated with a transform.
	//
	// See: https://developer.apple.com/documentation/Security/kSecSignatureAttributeName
	KSecSignatureAttributeName string
	// KSecSignatureAttributeNameRef is the borrowed native CFStringRef for [KSecSignatureAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecSignatureAttributeNameRef corefoundation.CFStringRef
	// KSecTransformAbortAttributeName is the reason for an abort.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformAbortAttributeName
	KSecTransformAbortAttributeName string
	// KSecTransformAbortAttributeNameRef is the borrowed native CFStringRef for [KSecTransformAbortAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformAbortAttributeNameRef corefoundation.CFStringRef
	// KSecTransformAbortOriginatorKey is the key in an error’s `userInfo` dictionary whose value indicates the transform that caused the chain to abort.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformAbortOriginatorKey
	KSecTransformAbortOriginatorKey string
	// KSecTransformAbortOriginatorKeyRef is the borrowed native CFStringRef for [KSecTransformAbortOriginatorKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformAbortOriginatorKeyRef corefoundation.CFStringRef
	// KSecTransformActionAttributeNotification is an action that triggers when an attribute is set.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionAttributeNotification
	KSecTransformActionAttributeNotification string
	// KSecTransformActionAttributeNotificationRef is the borrowed native CFStringRef for [KSecTransformActionAttributeNotification].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionAttributeNotificationRef corefoundation.CFStringRef
	// KSecTransformActionAttributeValidation is an action that triggers to perform validation of an attribute.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionAttributeValidation
	KSecTransformActionAttributeValidation string
	// KSecTransformActionAttributeValidationRef is the borrowed native CFStringRef for [KSecTransformActionAttributeValidation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionAttributeValidationRef corefoundation.CFStringRef
	// KSecTransformActionCanExecute is an action that triggers to verify that all required attributes are either set or connected to another transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionCanExecute
	KSecTransformActionCanExecute string
	// KSecTransformActionCanExecuteRef is the borrowed native CFStringRef for [KSecTransformActionCanExecute].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionCanExecuteRef corefoundation.CFStringRef
	// KSecTransformActionExternalizeExtraData is an action that triggers after data is stored.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionExternalizeExtraData
	KSecTransformActionExternalizeExtraData string
	// KSecTransformActionExternalizeExtraDataRef is the borrowed native CFStringRef for [KSecTransformActionExternalizeExtraData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionExternalizeExtraDataRef corefoundation.CFStringRef
	// KSecTransformActionFinalize is an action that triggers just before deleting a custom transform to enable custom cleanup operations.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionFinalize
	KSecTransformActionFinalize string
	// KSecTransformActionFinalizeRef is the borrowed native CFStringRef for [KSecTransformActionFinalize].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionFinalizeRef corefoundation.CFStringRef
	// KSecTransformActionInternalizeExtraData is an action that triggers after attributes are read into a transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionInternalizeExtraData
	KSecTransformActionInternalizeExtraData string
	// KSecTransformActionInternalizeExtraDataRef is the borrowed native CFStringRef for [KSecTransformActionInternalizeExtraData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionInternalizeExtraDataRef corefoundation.CFStringRef
	// KSecTransformActionProcessData is an action that triggers to process the data of an attribute.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionProcessData
	KSecTransformActionProcessData string
	// KSecTransformActionProcessDataRef is the borrowed native CFStringRef for [KSecTransformActionProcessData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionProcessDataRef corefoundation.CFStringRef
	// KSecTransformActionStartingExecution is an action that triggers just before starting execution of a custom transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionStartingExecution
	KSecTransformActionStartingExecution string
	// KSecTransformActionStartingExecutionRef is the borrowed native CFStringRef for [KSecTransformActionStartingExecution].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformActionStartingExecutionRef corefoundation.CFStringRef
	// KSecTransformDebugAttributeName is a write stream that should receive debug data.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformDebugAttributeName
	KSecTransformDebugAttributeName string
	// KSecTransformDebugAttributeNameRef is the borrowed native CFStringRef for [KSecTransformDebugAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformDebugAttributeNameRef corefoundation.CFStringRef
	// KSecTransformErrorDomain is the domain of any error object created by a transform on failure.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformErrorDomain
	KSecTransformErrorDomain string
	// KSecTransformErrorDomainRef is the borrowed native CFStringRef for [KSecTransformErrorDomain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformErrorDomainRef corefoundation.CFStringRef
	// KSecTransformInputAttributeName is the input to a transform.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformInputAttributeName
	KSecTransformInputAttributeName string
	// KSecTransformInputAttributeNameRef is the borrowed native CFStringRef for [KSecTransformInputAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformInputAttributeNameRef corefoundation.CFStringRef
	// KSecTransformOutputAttributeName is the output of a transform.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformOutputAttributeName
	KSecTransformOutputAttributeName string
	// KSecTransformOutputAttributeNameRef is the borrowed native CFStringRef for [KSecTransformOutputAttributeName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformOutputAttributeNameRef corefoundation.CFStringRef
	// KSecTransformPreviousErrorKey is the key in an error’s `userInfo` dictionary whose value specifies the previous error when multiple errors occur during transform evaluation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformPreviousErrorKey
	KSecTransformPreviousErrorKey string
	// KSecTransformPreviousErrorKeyRef is the borrowed native CFStringRef for [KSecTransformPreviousErrorKey].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformPreviousErrorKeyRef corefoundation.CFStringRef
	// KSecTransformTransformName is the name of a transform.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformTransformName
	KSecTransformTransformName string
	// KSecTransformTransformNameRef is the borrowed native CFStringRef for [KSecTransformTransformName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTransformTransformNameRef corefoundation.CFStringRef
	// KSecTrustCertificateTransparency is a key whose value is a Boolean used to indicate Certificate Transparency.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustCertificateTransparency
	KSecTrustCertificateTransparency string
	// KSecTrustCertificateTransparencyRef is the borrowed native CFStringRef for [KSecTrustCertificateTransparency].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustCertificateTransparencyRef corefoundation.CFStringRef
	// KSecTrustCertificateTransparencyWhiteList is a key whose value is a Boolean used to indicate the chain satisfies Certificate Transparency by being on the allow list.
	//
	// Deprecated: Deprecated since macOS 10.13.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustCertificateTransparencyWhiteList
	KSecTrustCertificateTransparencyWhiteList string
	// KSecTrustCertificateTransparencyWhiteListRef is the borrowed native CFStringRef for [KSecTrustCertificateTransparencyWhiteList].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustCertificateTransparencyWhiteListRef corefoundation.CFStringRef
	// KSecTrustEvaluationDate is a key whose value indicates the time that the trust evaluation took place.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustEvaluationDate
	KSecTrustEvaluationDate string
	// KSecTrustEvaluationDateRef is the borrowed native CFStringRef for [KSecTrustEvaluationDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustEvaluationDateRef corefoundation.CFStringRef
	// KSecTrustExtendedValidation is a key whose value is a Boolean used to indicate Extended Validation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustExtendedValidation
	KSecTrustExtendedValidation string
	// KSecTrustExtendedValidationRef is the borrowed native CFStringRef for [KSecTrustExtendedValidation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustExtendedValidationRef corefoundation.CFStringRef
	// KSecTrustOrganizationName is a key whose value is the organization name field of the subject of the leaf certificate.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustOrganizationName
	KSecTrustOrganizationName string
	// KSecTrustOrganizationNameRef is the borrowed native CFStringRef for [KSecTrustOrganizationName].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustOrganizationNameRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecTrustQCStatements
	KSecTrustQCStatements string
	// KSecTrustQCStatementsRef is the borrowed native CFStringRef for [KSecTrustQCStatements].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustQCStatementsRef corefoundation.CFStringRef
	// See: https://developer.apple.com/documentation/Security/kSecTrustQWACValidation
	KSecTrustQWACValidation string
	// KSecTrustQWACValidationRef is the borrowed native CFStringRef for [KSecTrustQWACValidation].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustQWACValidationRef corefoundation.CFStringRef
	// KSecTrustResultValue is a key whose value represents the trust evaluation result.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustResultValue
	KSecTrustResultValue string
	// KSecTrustResultValueRef is the borrowed native CFStringRef for [KSecTrustResultValue].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustResultValueRef corefoundation.CFStringRef
	// KSecTrustRevocationChecked is a key whose value indicates the outcome of revocation checking during trust evaluation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustRevocationChecked
	KSecTrustRevocationChecked string
	// KSecTrustRevocationCheckedRef is the borrowed native CFStringRef for [KSecTrustRevocationChecked].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustRevocationCheckedRef corefoundation.CFStringRef
	// KSecTrustRevocationValidUntilDate is a key whose value indicates the earliest date at which revocation information becomes stale.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustRevocationValidUntilDate
	KSecTrustRevocationValidUntilDate string
	// KSecTrustRevocationValidUntilDateRef is the borrowed native CFStringRef for [KSecTrustRevocationValidUntilDate].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecTrustRevocationValidUntilDateRef corefoundation.CFStringRef
	// KSecUseAuthenticationContext is a key whose value indicates a local authentication context to use.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationContext
	KSecUseAuthenticationContext string
	// KSecUseAuthenticationContextRef is the borrowed native CFStringRef for [KSecUseAuthenticationContext].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseAuthenticationContextRef corefoundation.CFStringRef
	// KSecUseAuthenticationUI is a key whose value indicates whether the user is prompted for authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUI
	KSecUseAuthenticationUI string
	// KSecUseAuthenticationUIRef is the borrowed native CFStringRef for [KSecUseAuthenticationUI].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseAuthenticationUIRef corefoundation.CFStringRef
	// KSecUseAuthenticationUIAllow is a value that indicates user authentication is allowed.
	//
	// Deprecated: Deprecated since macOS 11.0. Instead of kSecUseAuthenticationUI, use kSecUseAuthenticationContext and set LAContext.interactionNotAllowed property
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUIAllow
	KSecUseAuthenticationUIAllow string
	// KSecUseAuthenticationUIAllowRef is the borrowed native CFStringRef for [KSecUseAuthenticationUIAllow].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseAuthenticationUIAllowRef corefoundation.CFStringRef
	// KSecUseAuthenticationUIFail is a value that indicates user authentication is disallowed.
	//
	// Deprecated: Deprecated since macOS 11.0. Instead of kSecUseAuthenticationUI, use kSecUseAuthenticationContext and set LAContext.interactionNotAllowed property
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUIFail
	KSecUseAuthenticationUIFail string
	// KSecUseAuthenticationUIFailRef is the borrowed native CFStringRef for [KSecUseAuthenticationUIFail].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseAuthenticationUIFailRef corefoundation.CFStringRef
	// KSecUseAuthenticationUISkip is a value that indicates items requiring user authentication should be skipped.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUISkip
	KSecUseAuthenticationUISkip string
	// KSecUseAuthenticationUISkipRef is the borrowed native CFStringRef for [KSecUseAuthenticationUISkip].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseAuthenticationUISkipRef corefoundation.CFStringRef
	// KSecUseDataProtectionKeychain is a key whose value indicates whether to treat macOS keychain items like iOS keychain items.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseDataProtectionKeychain
	KSecUseDataProtectionKeychain string
	// KSecUseDataProtectionKeychainRef is the borrowed native CFStringRef for [KSecUseDataProtectionKeychain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseDataProtectionKeychainRef corefoundation.CFStringRef
	// KSecUseItemList is a key whose value is an array of items to search.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseItemList
	KSecUseItemList string
	// KSecUseItemListRef is the borrowed native CFStringRef for [KSecUseItemList].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseItemListRef corefoundation.CFStringRef
	// KSecUseKeychain is a key whose value is a keychain to operate on.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseKeychain
	KSecUseKeychain string
	// KSecUseKeychainRef is the borrowed native CFStringRef for [KSecUseKeychain].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseKeychainRef corefoundation.CFStringRef
	// KSecUseNoAuthenticationUI is a key whose value is a Boolean indicating whether to disallow UI authentication.
	//
	// Deprecated: Deprecated since macOS 10.11. Use the key [kSecUseAuthenticationUI](<https://developer.apple.com/documentation/Security/kSecUseAuthenticationUI>) with value [kSecUseAuthenticationUIFail](<https://developer.apple.com/documentation/Security/kSecUseAuthenticationUIFail>) instead.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseNoAuthenticationUI
	KSecUseNoAuthenticationUI string
	// KSecUseNoAuthenticationUIRef is the borrowed native CFStringRef for [KSecUseNoAuthenticationUI].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseNoAuthenticationUIRef corefoundation.CFStringRef
	// KSecUseOperationPrompt is a key whose value is an operation prompt.
	//
	// Deprecated: Deprecated since macOS 11.0. Use kSecUseAuthenticationContext and set LAContext.localizedReason property
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseOperationPrompt
	KSecUseOperationPrompt string
	// KSecUseOperationPromptRef is the borrowed native CFStringRef for [KSecUseOperationPrompt].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecUseOperationPromptRef corefoundation.CFStringRef
	// KSecValueData is a key whose value is the item’s data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecValueData
	KSecValueData string
	// KSecValueDataRef is the borrowed native CFStringRef for [KSecValueData].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecValueDataRef corefoundation.CFStringRef
	// KSecValuePersistentRef is a key whose value is a persistent reference to the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecValuePersistentRef
	KSecValuePersistentRef string
	// KSecValuePersistentRefRef is the borrowed native CFStringRef for [KSecValuePersistentRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecValuePersistentRefRef corefoundation.CFStringRef
	// KSecValueRef is a key whose value is a reference to the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecValueRef
	KSecValueRef string
	// KSecValueRefRef is the borrowed native CFStringRef for [KSecValueRef].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecValueRefRef corefoundation.CFStringRef
	// KSecZLibEncoding is a compressed encoding.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecZLibEncoding
	KSecZLibEncoding string
	// KSecZLibEncodingRef is the borrowed native CFStringRef for [KSecZLibEncoding].
	// It is owned by the framework and must not be released by callers.
	// It is 0 if the symbol is unavailable at run time.
	KSecZLibEncodingRef corefoundation.CFStringRef
)

var (
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1AnyTemplate
	KSecAsn1AnyTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1BMPStringTemplate
	KSecAsn1BMPStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1BitStringTemplate
	KSecAsn1BitStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1BooleanTemplate
	KSecAsn1BooleanTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1EnumeratedTemplate
	KSecAsn1EnumeratedTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1GeneralizedTimeTemplate
	KSecAsn1GeneralizedTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1IA5StringTemplate
	KSecAsn1IA5StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1IntegerTemplate
	KSecAsn1IntegerTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1NullTemplate
	KSecAsn1NullTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1ObjectIDTemplate
	KSecAsn1ObjectIDTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1OctetStringTemplate
	KSecAsn1OctetStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToAnyTemplate
	KSecAsn1PointerToAnyTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToBMPStringTemplate
	KSecAsn1PointerToBMPStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToBitStringTemplate
	KSecAsn1PointerToBitStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToBooleanTemplate
	KSecAsn1PointerToBooleanTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToEnumeratedTemplate
	KSecAsn1PointerToEnumeratedTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToGeneralizedTimeTemplate
	KSecAsn1PointerToGeneralizedTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToIA5StringTemplate
	KSecAsn1PointerToIA5StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToIntegerTemplate
	KSecAsn1PointerToIntegerTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToNullTemplate
	KSecAsn1PointerToNullTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToObjectIDTemplate
	KSecAsn1PointerToObjectIDTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToOctetStringTemplate
	KSecAsn1PointerToOctetStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToPrintableStringTemplate
	KSecAsn1PointerToPrintableStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToT61StringTemplate
	KSecAsn1PointerToT61StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToTeletexStringTemplate
	KSecAsn1PointerToTeletexStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToUTCTimeTemplate
	KSecAsn1PointerToUTCTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToUTF8StringTemplate
	KSecAsn1PointerToUTF8StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToUniversalStringTemplate
	KSecAsn1PointerToUniversalStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PointerToVisibleStringTemplate
	KSecAsn1PointerToVisibleStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1PrintableStringTemplate
	KSecAsn1PrintableStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfAnyTemplate
	KSecAsn1SequenceOfAnyTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfBMPStringTemplate
	KSecAsn1SequenceOfBMPStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfBitStringTemplate
	KSecAsn1SequenceOfBitStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfBooleanTemplate
	KSecAsn1SequenceOfBooleanTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfEnumeratedTemplate
	KSecAsn1SequenceOfEnumeratedTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfGeneralizedTimeTemplate
	KSecAsn1SequenceOfGeneralizedTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfIA5StringTemplate
	KSecAsn1SequenceOfIA5StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfIntegerTemplate
	KSecAsn1SequenceOfIntegerTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfNullTemplate
	KSecAsn1SequenceOfNullTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfObjectIDTemplate
	KSecAsn1SequenceOfObjectIDTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfOctetStringTemplate
	KSecAsn1SequenceOfOctetStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfPrintableStringTemplate
	KSecAsn1SequenceOfPrintableStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfT61StringTemplate
	KSecAsn1SequenceOfT61StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfTeletexStringTemplate
	KSecAsn1SequenceOfTeletexStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfUTCTimeTemplate
	KSecAsn1SequenceOfUTCTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfUTF8StringTemplate
	KSecAsn1SequenceOfUTF8StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfUniversalStringTemplate
	KSecAsn1SequenceOfUniversalStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SequenceOfVisibleStringTemplate
	KSecAsn1SequenceOfVisibleStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfAnyTemplate
	KSecAsn1SetOfAnyTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfBMPStringTemplate
	KSecAsn1SetOfBMPStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfBitStringTemplate
	KSecAsn1SetOfBitStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfBooleanTemplate
	KSecAsn1SetOfBooleanTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfEnumeratedTemplate
	KSecAsn1SetOfEnumeratedTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfGeneralizedTimeTemplate
	KSecAsn1SetOfGeneralizedTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfIA5StringTemplate
	KSecAsn1SetOfIA5StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfIntegerTemplate
	KSecAsn1SetOfIntegerTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfNullTemplate
	KSecAsn1SetOfNullTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfObjectIDTemplate
	KSecAsn1SetOfObjectIDTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfOctetStringTemplate
	KSecAsn1SetOfOctetStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfPrintableStringTemplate
	KSecAsn1SetOfPrintableStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfT61StringTemplate
	KSecAsn1SetOfT61StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfTeletexStringTemplate
	KSecAsn1SetOfTeletexStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfUTCTimeTemplate
	KSecAsn1SetOfUTCTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfUTF8StringTemplate
	KSecAsn1SetOfUTF8StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfUniversalStringTemplate
	KSecAsn1SetOfUniversalStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SetOfVisibleStringTemplate
	KSecAsn1SetOfVisibleStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1SkipTemplate
	KSecAsn1SkipTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1T61StringTemplate
	KSecAsn1T61StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1TeletexStringTemplate
	KSecAsn1TeletexStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1UTCTimeTemplate
	KSecAsn1UTCTimeTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1UTF8StringTemplate
	KSecAsn1UTF8StringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1UniversalStringTemplate
	KSecAsn1UniversalStringTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1UnsignedIntegerTemplate
	KSecAsn1UnsignedIntegerTemplate SecAsn1Template
	//
	// Deprecated: Deprecated since macOS 12.0.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAsn1VisibleStringTemplate
	KSecAsn1VisibleStringTemplate SecAsn1Template
)

var (
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeCofactor
	KSecKeyAlgorithmECDHKeyExchangeCofactor SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeCofactorX963SHA1
	KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeCofactorX963SHA224
	KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeCofactorX963SHA256
	KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeCofactorX963SHA384
	KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeCofactorX963SHA512
	KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeStandard
	KSecKeyAlgorithmECDHKeyExchangeStandard SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeStandardX963SHA1
	KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeStandardX963SHA224
	KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeStandardX963SHA256
	KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeStandardX963SHA384
	KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdhKeyExchangeStandardX963SHA512
	KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA512 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureDigestRFC4754 is an algorithm for generating message digest signatures.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestRFC4754
	KSecKeyAlgorithmECDSASignatureDigestRFC4754 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA1 is an algorithm for generating signatures of SHA1 message digests.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestRFC4754SHA1
	KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA1 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA224 is an algorithm for generating signatures of SHA224 message digests.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestRFC4754SHA224
	KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA224 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA256 is an algorithm for generating signatures of SHA256 message digests.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestRFC4754SHA256
	KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA256 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA384 is an algorithm for generating signatures of SHA384 message digests.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestRFC4754SHA384
	KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA384 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA512 is an algorithm for generating signatures of SHA512 message digests.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestRFC4754SHA512
	KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestX962
	KSecKeyAlgorithmECDSASignatureDigestX962 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestX962SHA1
	KSecKeyAlgorithmECDSASignatureDigestX962SHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestX962SHA224
	KSecKeyAlgorithmECDSASignatureDigestX962SHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestX962SHA256
	KSecKeyAlgorithmECDSASignatureDigestX962SHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestX962SHA384
	KSecKeyAlgorithmECDSASignatureDigestX962SHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureDigestX962SHA512
	KSecKeyAlgorithmECDSASignatureDigestX962SHA512 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA1 is an algorithm for generating message signatures by calculating and signing the SHA1 message digest.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageRFC4754SHA1
	KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA1 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA224 is an algorithm for generating message signatures by calculating and signing the SHA224 message digest.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageRFC4754SHA224
	KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA224 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA256 is an algorithm for generating message signatures by calculating and signing the SHA256 message digest.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageRFC4754SHA256
	KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA256 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA384 is an algorithm for generating message signatures by calculating and signing the SHA384 message digest.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageRFC4754SHA384
	KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA384 SecKeyAlgorithm
	// KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA512 is an algorithm for generating message signatures by calculating and signing the SHA512 message digest.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageRFC4754SHA512
	KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageX962SHA1
	KSecKeyAlgorithmECDSASignatureMessageX962SHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageX962SHA224
	KSecKeyAlgorithmECDSASignatureMessageX962SHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageX962SHA256
	KSecKeyAlgorithmECDSASignatureMessageX962SHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageX962SHA384
	KSecKeyAlgorithmECDSASignatureMessageX962SHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureMessageX962SHA512
	KSecKeyAlgorithmECDSASignatureMessageX962SHA512 SecKeyAlgorithm
	//
	// Deprecated: Deprecated since macOS 14.0.
	//
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/ecdsaSignatureRFC4754
	KSecKeyAlgorithmECDSASignatureRFC4754 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorVariableIVX963SHA224AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA224AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorVariableIVX963SHA256AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA256AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorVariableIVX963SHA384AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA384AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorVariableIVX963SHA512AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA512AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorX963SHA1AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorX963SHA1AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorX963SHA224AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorX963SHA224AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorX963SHA256AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorX963SHA256AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorX963SHA384AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorX963SHA384AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionCofactorX963SHA512AESGCM
	KSecKeyAlgorithmECIESEncryptionCofactorX963SHA512AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardVariableIVX963SHA224AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA224AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardVariableIVX963SHA256AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA256AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardVariableIVX963SHA384AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA384AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardVariableIVX963SHA512AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA512AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardX963SHA1AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardX963SHA1AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardX963SHA224AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardX963SHA224AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardX963SHA256AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardX963SHA256AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardX963SHA384AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardX963SHA384AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/eciesEncryptionStandardX963SHA512AESGCM
	KSecKeyAlgorithmECIESEncryptionStandardX963SHA512AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA1
	KSecKeyAlgorithmRSAEncryptionOAEPSHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA1AESGCM
	KSecKeyAlgorithmRSAEncryptionOAEPSHA1AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA224
	KSecKeyAlgorithmRSAEncryptionOAEPSHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA224AESGCM
	KSecKeyAlgorithmRSAEncryptionOAEPSHA224AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA256
	KSecKeyAlgorithmRSAEncryptionOAEPSHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA256AESGCM
	KSecKeyAlgorithmRSAEncryptionOAEPSHA256AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA384
	KSecKeyAlgorithmRSAEncryptionOAEPSHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA384AESGCM
	KSecKeyAlgorithmRSAEncryptionOAEPSHA384AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA512
	KSecKeyAlgorithmRSAEncryptionOAEPSHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionOAEPSHA512AESGCM
	KSecKeyAlgorithmRSAEncryptionOAEPSHA512AESGCM SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionPKCS1
	KSecKeyAlgorithmRSAEncryptionPKCS1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaEncryptionRaw
	KSecKeyAlgorithmRSAEncryptionRaw SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPKCS1v15Raw
	KSecKeyAlgorithmRSASignatureDigestPKCS1v15Raw SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPKCS1v15SHA1
	KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPKCS1v15SHA224
	KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPKCS1v15SHA256
	KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPKCS1v15SHA384
	KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPKCS1v15SHA512
	KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPSSSHA1
	KSecKeyAlgorithmRSASignatureDigestPSSSHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPSSSHA224
	KSecKeyAlgorithmRSASignatureDigestPSSSHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPSSSHA256
	KSecKeyAlgorithmRSASignatureDigestPSSSHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPSSSHA384
	KSecKeyAlgorithmRSASignatureDigestPSSSHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureDigestPSSSHA512
	KSecKeyAlgorithmRSASignatureDigestPSSSHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePKCS1v15SHA1
	KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePKCS1v15SHA224
	KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePKCS1v15SHA256
	KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePKCS1v15SHA384
	KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePKCS1v15SHA512
	KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePSSSHA1
	KSecKeyAlgorithmRSASignatureMessagePSSSHA1 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePSSSHA224
	KSecKeyAlgorithmRSASignatureMessagePSSSHA224 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePSSSHA256
	KSecKeyAlgorithmRSASignatureMessagePSSSHA256 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePSSSHA384
	KSecKeyAlgorithmRSASignatureMessagePSSSHA384 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureMessagePSSSHA512
	KSecKeyAlgorithmRSASignatureMessagePSSSHA512 SecKeyAlgorithm
	// See: https://developer.apple.com/documentation/Security/SecKeyAlgorithm/rsaSignatureRaw
	KSecKeyAlgorithmRSASignatureRaw SecKeyAlgorithm
)

var (
	// See: https://developer.apple.com/documentation/Security/SecKeyKeyExchangeParameter/requestedSize
	KSecKeyKeyExchangeParameterRequestedSize SecKeyKeyExchangeParameter
	// See: https://developer.apple.com/documentation/Security/SecKeyKeyExchangeParameter/sharedInfo
	KSecKeyKeyExchangeParameterSharedInfo SecKeyKeyExchangeParameter
)

var (
	// KSecRandomDefault is an alias for the default random number generator.
	//
	// See: https://developer.apple.com/documentation/Security/kSecRandomDefault
	KSecRandomDefault SecRandomRef
)

func init() {
	if frameworkHandle == 0 {
		return
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ADC_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ADC_CERT_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_CA_ISSUERS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_CA_ISSUERS = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_CA_REPOSITORY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_CA_REPOSITORY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_OCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_OCSP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_TIME_STAMPING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_TIME_STAMPING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_EPHEM"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_EPHEM = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_EPHEM_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_EPHEM_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID1_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID1_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID2_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID2_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID_ONEFLOW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID_ONEFLOW = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_ONE_FLOW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_ONE_FLOW = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_ONE_FLOW_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_ONE_FLOW_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_PUB_NUMBER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_PUB_NUMBER = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_STATIC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_STATIC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_STATIC_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_STATIC_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV1_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV1_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV2_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV2_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLEID_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLEID_CERT_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLEID_SHARING_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLEID_SHARING_CERT_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_ASC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_ASC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_CERT_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_ECDSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_ECDSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_CODE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_CODE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_CODE_SIGNING_DEV"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_CODE_SIGNING_DEV = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_ICHAT_ENCRYPTION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_ICHAT_ENCRYPTION = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_ICHAT_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_ICHAT_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_PASSBOOK_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_PASSBOOK_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_PROFILE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_QA_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_QA_PROFILE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_RESOURCE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_RESOURCE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_SYSTEM_IDENTITY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_SYSTEM_IDENTITY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_AAI_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_AAI_INTERMEDIATE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ADC_APPLE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ADC_APPLE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ADC_DEV_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ADC_DEV_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_APPLEID_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_APPLEID_INTERMEDIATE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_APPLEID_SHARING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_APPLEID_SHARING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_APPLE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_APPLE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_CODE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_CODE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_DEVELOPER_AUTHENTICATION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_DEVELOPER_AUTHENTICATION = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ESCROW_SERVICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ESCROW_SERVICE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_INTERMEDIATE_MARKER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_INTERMEDIATE_MARKER = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ITMS_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ITMS_INTERMEDIATE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_MACAPPSTORE_RECEIPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_MACAPPSTORE_RECEIPT = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_PASSBOOK_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_PASSBOOK_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_PROVISIONING_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_PROVISIONING_PROFILE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_SERVER_AUTHENTICATION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_SERVER_AUTHENTICATION = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_SYSINT2_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_SYSINT2_INTERMEDIATE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_WWDR_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_WWDR_INTERMEDIATE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEED"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEED = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEEDEXP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEEDEXP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEE_MD5"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEE_MD5 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEE_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEE_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_ISIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_ISIGN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_APPLEID_SHARING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_APPLEID_SHARING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_CODE_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_CODE_SIGN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_CODE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_CODE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_CSR_GEN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_CSR_GEN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_EAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_EAP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_ESCROW_SERVICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_ESCROW_SERVICE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_ICHAT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_ICHAT = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_IP_SEC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_IP_SEC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_LOCAL_CERT_GEN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_LOCAL_CERT_GEN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_MACAPPSTORE_RECEIPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_MACAPPSTORE_RECEIPT = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_MOBILE_STORE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_MOBILE_STORE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PACKAGE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PACKAGE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PASSBOOK_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PASSBOOK_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PCS_ESCROW_SERVICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PCS_ESCROW_SERVICE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PKINIT_CLIENT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PKINIT_CLIENT = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PKINIT_SERVER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PKINIT_SERVER = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PROFILE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PROVISIONING_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PROVISIONING_PROFILE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_QA_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_QA_PROFILE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_RESOURCE_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_RESOURCE_SIGN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_REVOCATION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_REVOCATION = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_REVOCATION_CRL"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_REVOCATION_CRL = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_REVOCATION_OCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_REVOCATION_OCSP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_SMIME"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_SMIME = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_SSL"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_SSL = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_SW_UPDATE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_SW_UPDATE_SIGNING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_TEST_MOBILE_STORE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_TEST_MOBILE_STORE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_TIMESTAMPING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_TIMESTAMPING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_X509_BASIC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_X509_BASIC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AliasedEntryName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AliasedEntryName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AuthorityInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AuthorityInfoAccess = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AuthorityKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AuthorityKeyIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AuthorityRevocationList"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AuthorityRevocationList = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_BasicConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_BasicConstraints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_BiometricInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_BiometricInfo = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_BusinessCategory"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_BusinessCategory = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CACertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CACertificate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CSSMKeyStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CSSMKeyStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CertIssuer"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CertIssuer = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Certicom"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Certicom = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CerticomEllCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CerticomEllCurve = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CertificatePolicies"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CertificatePolicies = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CertificateRevocationList"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CertificateRevocationList = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ChallengePassword"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ChallengePassword = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ClientAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ClientAuth = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveFacsimileTelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveFacsimileTelephoneNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveInternationalISDNNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveInternationalISDNNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveOrganizationName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveOrganizationName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveOrganizationalUnitName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveOrganizationalUnitName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePhysicalDeliveryOfficeName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePhysicalDeliveryOfficeName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePostOfficeBox"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePostOfficeBox = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePostalAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePostalAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePostalCode"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePostalCode = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveStateProvinceName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveStateProvinceName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveStreetAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveStreetAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveTelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveTelephoneNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveTelexNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveTelexNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveTelexTerminalIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveTelexTerminalIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CommonName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CommonName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ContentType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ContentType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CounterSignature"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CounterSignature = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CountryName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CountryName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrlDistributionPoints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrlDistributionPoints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrlNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrlNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrlReason"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrlReason = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrossCertificatePair"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrossCertificatePair = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DES_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DES_CBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DH = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DNQualifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DNQualifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_EMAIL_ENCRYPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_EMAIL_ENCRYPT = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_EMAIL_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_EMAIL_SIGN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_EXTENSION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_EXTENSION = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_IDENTITY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_IDENTITY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_FETCH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_FETCH = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_LIST"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_LIST = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_REMOVE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_REMOVE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_STORE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_STORE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_EMAIL_ENCRYPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_EMAIL_ENCRYPT = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_EMAIL_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_EMAIL_SIGN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_IDENTITY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_IDENTITY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_SHARED_SERVICES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_SHARED_SERVICES = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_ASYNC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_ASYNC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_HOSTNAME"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_HOSTNAME = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_IS_PENDING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_IS_PENDING = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_PASSWORD"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_PASSWORD = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_RENEW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_RENEW = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_USERNAME"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_USERNAME = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DSA_CMS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DSA_CMS = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DSA_JDK"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DSA_JDK = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DeltaCrlIndicator"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DeltaCrlIndicator = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Description"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Description = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DestinationIndicator"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DestinationIndicator = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DistinguishedName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DistinguishedName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DomainComponent"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DomainComponent = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA224"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA224 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA256"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA256 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA384"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA384 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA512"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA512 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSpecified"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSpecified = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EKU_IPSec"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EKU_IPSec = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_COMPLIANCE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_COMPLIANCE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_LIMIT_VALUE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_LIMIT_VALUE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_RETENTION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_RETENTION = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_SSCD"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_SSCD = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EmailAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EmailAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EmailProtection"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EmailProtection = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EnhancedSearchGuide"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EnhancedSearchGuide = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedCertificateAttributes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedCertificateAttributes = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedKeyUsage = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedKeyUsageAny"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedKeyUsageAny = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedUseCodeSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedUseCodeSigning = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_FacsimileTelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_FacsimileTelephoneNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_GenerationQualifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_GenerationQualifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_GivenName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_GivenName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_HoldInstructionCode"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_HoldInstructionCode = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_HouseIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_HouseIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_InhibitAnyPolicy"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_InhibitAnyPolicy = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Initials"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Initials = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_InternationalISDNNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_InternationalISDNNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_InvalidityDate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_InvalidityDate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_IssuerAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_IssuerAltName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_IssuingDistributionPoint"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_IssuingDistributionPoint = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_IssuingDistributionPoints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_IssuingDistributionPoints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_AUTH_DATA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_AUTH_DATA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_DH_KEY_DATA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_DH_KEY_DATA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_KP_CLIENT_AUTH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_KP_CLIENT_AUTH = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_KP_KDC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_KP_KDC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_RKEY_DATA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_RKEY_DATA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KeyUsage = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KnowledgeInformation"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KnowledgeInformation = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_LocalityName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_LocalityName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MACAPPSTORE_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MACAPPSTORE_CERT_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MACAPPSTORE_RECEIPT_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MACAPPSTORE_RECEIPT_CERT_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD2WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD2WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD4 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD4WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD4WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD5"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD5 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD5WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD5WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MOBILE_STORE_SIGNING_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MOBILE_STORE_SIGNING_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Member"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Member = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MessageDigest"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MessageDigest = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MicrosoftSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MicrosoftSGC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Name"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Name = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NameConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NameConstraints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NetscapeCertSequence"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NetscapeCertSequence = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NetscapeCertType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NetscapeCertType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NetscapeSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NetscapeSGC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OAEP_ID_PSPECIFIED"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OAEP_ID_PSPECIFIED = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OAEP_MGF1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OAEP_MGF1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OCSPSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OCSPSigning = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OID_QCS_SYNTAX_V1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OID_QCS_SYNTAX_V1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OID_QCS_SYNTAX_V2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OID_QCS_SYNTAX_V2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ObjectClass"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ObjectClass = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OrganizationName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OrganizationName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OrganizationalUnitName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OrganizationalUnitName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Owner"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Owner = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_COUNTRY_CITIZEN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_COUNTRY_CITIZEN = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_COUNTRY_RESIDENCE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_COUNTRY_RESIDENCE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_DATE_OF_BIRTH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_DATE_OF_BIRTH = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_GENDER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_GENDER = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_PLACE_OF_BIRTH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_PLACE_OF_BIRTH = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_certBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_certBag = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_crlBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_crlBag = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_keyBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_keyBag = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd128BitRC2CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd128BitRC2CBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd128BitRC4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd128BitRC4 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd2Key3DESCBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd2Key3DESCBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd3Key3DESCBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd3Key3DESCBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd40BitRC4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd40BitRC4 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbewithSHAAnd40BitRC2CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbewithSHAAnd40BitRC2CBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_safeContentsBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_safeContentsBag = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_secretBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_secretBag = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_shroudedKeyBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_shroudedKeyBag = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS3"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS3 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_DES_EDE3_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_DES_EDE3_CBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_DIGEST_ALG"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_DIGEST_ALG = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_ENCRYPT_ALG"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_ENCRYPT_ALG = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_HMAC_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_HMAC_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_PBES2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_PBES2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_PBKDF2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_PBKDF2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_PBMAC1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_PBMAC1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_RC2_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_RC2_CBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_RC5_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_RC5_CBC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD2AndDES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD2AndDES = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD2AndRC2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD2AndRC2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD5AndDES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD5AndDES = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD5AndRC2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD5AndRC2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithSHA1AndDES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithSHA1AndDES = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithSHA1AndRC2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithSHA1AndRC2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_Data"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_Data = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_DataWithAttributes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_DataWithAttributes = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_DigestedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_DigestedData = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_EncryptedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_EncryptedData = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_EncryptedPrivateKeyInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_EncryptedPrivateKeyInfo = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_EnvelopedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_EnvelopedData = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_SignedAndEnvelopedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_SignedAndEnvelopedData = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_SignedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_SignedData = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_CertTypes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_CertTypes = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_CrlTypes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_CrlTypes = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_FriendlyName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_FriendlyName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_Id_Ct_TSTInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_Id_Ct_TSTInfo = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_LocalKeyId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_LocalKeyId = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_SdsiCertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_SdsiCertificate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_TimeStampToken"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_TimeStampToken = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_X509Certificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_X509Certificate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_X509Crl"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_X509Crl = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_ARCHIVE_CUTOFF"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_ARCHIVE_CUTOFF = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_BASIC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_BASIC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_CRL"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_CRL = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_NOCHECK"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_NOCHECK = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_NONCE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_NONCE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_RESPONSE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_RESPONSE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_SERVICE_LOCATOR"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_SERVICE_LOCATOR = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PhysicalDeliveryOfficeName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PhysicalDeliveryOfficeName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PolicyConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PolicyConstraints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PolicyMappings"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PolicyMappings = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PostOfficeBox"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PostOfficeBox = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PostalAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PostalAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PostalCode"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PostalCode = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PreferredDeliveryMethod"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PreferredDeliveryMethod = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PresentationAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PresentationAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PrivateKeyUsagePeriod"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PrivateKeyUsagePeriod = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ProtocolInformation"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ProtocolInformation = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_QC_Statements"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_QC_Statements = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_QT_CPS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_QT_CPS = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_QT_UNOTICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_QT_UNOTICE = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RSAWithOAEP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RSAWithOAEP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RegisteredAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RegisteredAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RoleOccupant"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RoleOccupant = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithDSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithDSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithDSA_CMS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithDSA_CMS = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithDSA_JDK"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithDSA_JDK = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithRSA_OIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithRSA_OIW = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA224"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA224 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA224WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA224WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA256"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA256 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA256WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA256WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA384"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA384 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA384WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA384WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA512"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA512 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA512WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA512WithRSA = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SearchGuide"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SearchGuide = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SeeAlso"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SeeAlso = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SerialNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SerialNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ServerAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ServerAuth = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SigningTime"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SigningTime = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_StateProvinceName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_StateProvinceName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_StreetAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_StreetAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectAltName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectDirectoryAttributes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectDirectoryAttributes = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectEmailAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectEmailAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectInfoAccess = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectKeyIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectPicture"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectPicture = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectSignatureBitmap"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectSignatureBitmap = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SupportedApplicationContext"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SupportedApplicationContext = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Surname"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Surname = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TEST_MOBILE_STORE_SIGNING_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TEST_MOBILE_STORE_SIGNING_POLICY = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TelephoneNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TelexNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TelexNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TelexTerminalIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TelexTerminalIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TimeStamping"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TimeStamping = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Title"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Title = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UniqueIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UniqueIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UniqueMember"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UniqueMember = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UnstructuredAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UnstructuredAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UnstructuredName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UnstructuredName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UseExemptions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UseExemptions = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UserCertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UserCertificate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UserID"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UserID = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UserPassword"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UserPassword = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLIssuerNameCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLIssuerNameCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLIssuerNameLDAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLIssuerNameLDAP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLIssuerStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLIssuerStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLNextUpdate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLNextUpdate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLNumberOfRevokedCertEntries"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLNumberOfRevokedCertEntries = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedCertificatesCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedCertificatesCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedCertificatesStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedCertificatesStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntryCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntryCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntryRevocationDate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntryRevocationDate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntrySerialNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntrySerialNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntryStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntryStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLThisUpdate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLThisUpdate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CertificateIssuerUniqueId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CertificateIssuerUniqueId = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CertificateSubjectUniqueId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CertificateSubjectUniqueId = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerNameCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerNameCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerNameLDAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerNameLDAP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerNameStd"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerNameStd = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SerialNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SerialNumber = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1Signature"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1Signature = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureAlgorithm"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureAlgorithm = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureAlgorithmParameters"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureAlgorithmParameters = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureAlgorithmTBS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureAlgorithmTBS = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectNameCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectNameCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectNameLDAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectNameLDAP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectNameStd"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectNameStd = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKey"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKey = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKeyAlgorithm"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKeyAlgorithm = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKeyAlgorithmParameters"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKeyAlgorithmParameters = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKeyCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKeyCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1ValidityNotAfter"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1ValidityNotAfter = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1ValidityNotBefore"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1ValidityNotBefore = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1Version"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1Version = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLAllExtensionsCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLAllExtensionsCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLAllExtensionsStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLAllExtensionsStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLExtensionCritical"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLExtensionCritical = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLExtensionId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLExtensionId = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLExtensionType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLExtensionType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLNumberOfExtensions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLNumberOfExtensions = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryAllExtensionsCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryAllExtensionsCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryAllExtensionsStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryAllExtensionsStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionCritical"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionCritical = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionId = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionValue"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionValue = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryNumberOfExtensions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryNumberOfExtensions = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntrySingleExtensionCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntrySingleExtensionCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntrySingleExtensionStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntrySingleExtensionStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSignedCrlCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSignedCrlCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSignedCrlStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSignedCrlStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSingleExtensionCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSingleExtensionCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSingleExtensionStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSingleExtensionStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLTbsCertListCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLTbsCertListCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLTbsCertListStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLTbsCertListStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLVersion"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLVersion = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3Certificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3Certificate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionCritical"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionCritical = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionId = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionValue"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionValue = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionsCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionsCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionsStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionsStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateNumberOfExtensions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateNumberOfExtensions = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3SignedCertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3SignedCertificate = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3SignedCertificateCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3SignedCertificateCStruct = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_C_TwoCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_C_TwoCurve = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_EllCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_EllCurve = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_FieldType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_FieldType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_PrimeCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_PrimeCurve = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_PubKeyType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_PubKeyType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_SigType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_SigType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X_121Address"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X_121Address = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ecPublicKey"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ecPublicKey = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp112r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp112r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp112r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp112r2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp128r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp128r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp128r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp128r2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp160k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp160k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp160r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp160r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp160r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp160r2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp192k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp192k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp192r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp192r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp224k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp224k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp224r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp224r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp256k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp256k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp256r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp256r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp384r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp384r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp521r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp521r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect113r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect113r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect113r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect113r2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect131r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect131r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect131r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect131r2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect163k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect163k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect163r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect163r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect163r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect163r2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect193r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect193r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect193r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect193r2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect233k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect233k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect233r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect233r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect239k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect239k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect283k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect283k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect283r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect283r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect409k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect409k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect409r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect409r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect571k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect571k1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect571r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect571r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleCSP"); err == nil && ptr != 0 {
		gGuidAppleCSP = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleCSPDL"); err == nil && ptr != 0 {
		gGuidAppleCSPDL = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleDotMacDL"); err == nil && ptr != 0 {
		gGuidAppleDotMacDL = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleDotMacTP"); err == nil && ptr != 0 {
		gGuidAppleDotMacTP = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleFileDL"); err == nil && ptr != 0 {
		gGuidAppleFileDL = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleLDAPDL"); err == nil && ptr != 0 {
		gGuidAppleLDAPDL = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleSdCSPDL"); err == nil && ptr != 0 {
		gGuidAppleSdCSPDL = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleX509CL"); err == nil && ptr != 0 {
		gGuidAppleX509CL = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidAppleX509TP"); err == nil && ptr != 0 {
		gGuidAppleX509TP = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "gGuidCssm"); err == nil && ptr != 0 {
		gGuidCssm = objc.ValueAt[CSSM_GUID](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCMSEncoderDigestAlgorithmSHA1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCMSEncoderDigestAlgorithmSHA1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCMSEncoderDigestAlgorithmSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCMSEncoderDigestAlgorithmSHA256"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KCMSEncoderDigestAlgorithmSHA256Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCMSEncoderDigestAlgorithmSHA256 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_3DES_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_3DES_fallbackRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_3DES_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_ATSv1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_ATSv1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_ATSv1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_ATSv1_noPFS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_ATSv1_noPFSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_ATSv1_noPFS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_RC4_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_RC4_fallbackRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_RC4_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_TLSv1_3DES_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_TLSv1_3DES_fallbackRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_TLSv1_3DES_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_TLSv1_RC4_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_TLSv1_RC4_fallbackRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_TLSv1_RC4_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_TLSv1_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_TLSv1_fallbackRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_TLSv1_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_anonymous"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_anonymousRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_anonymous = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_default"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_defaultRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_default = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_legacy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_legacyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_legacy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_legacy_DHE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_legacy_DHERef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_legacy_DHE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_standard"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSSLSessionConfig_standardRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_standard = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationAny"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationAnyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationAny = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationChangeACL"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationChangeACLRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationChangeACL = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationChangeOwner"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationChangeOwnerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationChangeOwner = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationDecrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationDecryptRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationDecrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationDelete"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationDeleteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationDelete = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationDerive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationDeriveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationDerive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationEncrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationEncryptRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationEncrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationExportClear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationExportClearRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationExportClear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationExportWrapped"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationExportWrappedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationExportWrapped = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationGenKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationGenKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationGenKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationImportClear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationImportClearRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationImportClear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationImportWrapped"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationImportWrappedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationImportWrapped = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationIntegrity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationIntegrityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationIntegrity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainCreate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationKeychainCreateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainCreate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainDelete"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationKeychainDeleteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainDelete = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemDelete"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationKeychainItemDeleteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemDelete = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemInsert"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationKeychainItemInsertRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemInsert = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemModify"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationKeychainItemModifyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemModify = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemRead"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationKeychainItemReadRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemRead = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationLogin"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationLoginRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationLogin = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationMAC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationMACRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationMAC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationPartitionID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationPartitionIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationPartitionID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecACLAuthorizationSignRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationSign = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1AnyTemplate"); err == nil && ptr != 0 {
		KSecAsn1AnyTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1BMPStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1BMPStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1BitStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1BitStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1BooleanTemplate"); err == nil && ptr != 0 {
		KSecAsn1BooleanTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1EnumeratedTemplate"); err == nil && ptr != 0 {
		KSecAsn1EnumeratedTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1GeneralizedTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1GeneralizedTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1IA5StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1IA5StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1IntegerTemplate"); err == nil && ptr != 0 {
		KSecAsn1IntegerTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1NullTemplate"); err == nil && ptr != 0 {
		KSecAsn1NullTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1ObjectIDTemplate"); err == nil && ptr != 0 {
		KSecAsn1ObjectIDTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1OctetStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1OctetStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToAnyTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToAnyTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToBMPStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToBMPStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToBitStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToBitStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToBooleanTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToBooleanTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToEnumeratedTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToEnumeratedTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToGeneralizedTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToGeneralizedTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToIA5StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToIA5StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToIntegerTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToIntegerTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToNullTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToNullTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToObjectIDTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToObjectIDTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToOctetStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToOctetStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToPrintableStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToPrintableStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToT61StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToT61StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToTeletexStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToTeletexStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToUTCTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToUTCTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToUTF8StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToUTF8StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToUniversalStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToUniversalStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PointerToVisibleStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PointerToVisibleStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1PrintableStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1PrintableStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfAnyTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfAnyTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfBMPStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfBMPStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfBitStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfBitStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfBooleanTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfBooleanTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfEnumeratedTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfEnumeratedTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfGeneralizedTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfGeneralizedTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfIA5StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfIA5StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfIntegerTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfIntegerTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfNullTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfNullTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfObjectIDTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfObjectIDTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfOctetStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfOctetStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfPrintableStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfPrintableStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfT61StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfT61StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfTeletexStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfTeletexStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfUTCTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfUTCTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfUTF8StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfUTF8StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfUniversalStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfUniversalStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SequenceOfVisibleStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SequenceOfVisibleStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfAnyTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfAnyTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfBMPStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfBMPStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfBitStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfBitStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfBooleanTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfBooleanTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfEnumeratedTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfEnumeratedTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfGeneralizedTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfGeneralizedTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfIA5StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfIA5StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfIntegerTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfIntegerTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfNullTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfNullTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfObjectIDTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfObjectIDTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfOctetStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfOctetStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfPrintableStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfPrintableStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfT61StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfT61StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfTeletexStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfTeletexStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfUTCTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfUTCTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfUTF8StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfUTF8StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfUniversalStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfUniversalStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SetOfVisibleStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1SetOfVisibleStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1SkipTemplate"); err == nil && ptr != 0 {
		KSecAsn1SkipTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1T61StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1T61StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1TeletexStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1TeletexStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1UTCTimeTemplate"); err == nil && ptr != 0 {
		KSecAsn1UTCTimeTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1UTF8StringTemplate"); err == nil && ptr != 0 {
		KSecAsn1UTF8StringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1UniversalStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1UniversalStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1UnsignedIntegerTemplate"); err == nil && ptr != 0 {
		KSecAsn1UnsignedIntegerTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAsn1VisibleStringTemplate"); err == nil && ptr != 0 {
		KSecAsn1VisibleStringTemplate = objc.ValueAt[SecAsn1Template](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessControl"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessControlRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessControl = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessGroup"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessGroupRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessGroup = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessGroupToken"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessGroupTokenRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessGroupToken = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessible"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessible = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAfterFirstUnlock"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleAfterFirstUnlockRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAfterFirstUnlock = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleAfterFirstUnlockThisDeviceOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAfterFirstUnlockThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAlways"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleAlwaysRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAlways = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAlwaysThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleAlwaysThisDeviceOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAlwaysThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleWhenPasscodeSetThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleWhenPasscodeSetThisDeviceOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleWhenPasscodeSetThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleWhenUnlocked"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleWhenUnlockedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleWhenUnlocked = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleWhenUnlockedThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccessibleWhenUnlockedThisDeviceOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleWhenUnlockedThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAccountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrApplicationLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrApplicationLabelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrApplicationLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrApplicationTag"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrApplicationTagRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrApplicationTag = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeDPA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeDPARef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeDPA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeDefault"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeDefaultRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeDefault = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeHTMLForm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeHTMLFormRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeHTMLForm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeHTTPBasic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeHTTPBasicRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeHTTPBasic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeHTTPDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeHTTPDigestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeHTTPDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeMSN"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeMSNRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeMSN = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeNTLM"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeNTLMRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeNTLM = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeRPA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrAuthenticationTypeRPARef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeRPA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanDecrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCanDecryptRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanDecrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanDerive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCanDeriveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanDerive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanEncrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCanEncryptRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanEncrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCanSignRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanSign = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanUnwrap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCanUnwrapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanUnwrap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanVerify"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCanVerifyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanVerify = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanWrap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCanWrapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanWrap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCertificateEncoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCertificateEncodingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCertificateEncoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCertificateType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCertificateTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCertificateType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrComment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCommentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrComment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCreationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCreationDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCreationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCreator"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrCreatorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCreator = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrEffectiveKeySize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrEffectiveKeySizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrEffectiveKeySize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrGeneric"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrGenericRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrGeneric = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsExtractable"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrIsExtractableRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsExtractable = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsInvisible"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrIsInvisibleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsInvisible = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsNegative"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrIsNegativeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsNegative = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsPermanent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrIsPermanentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsPermanent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsSensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrIsSensitiveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsSensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIssuer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrIssuerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIssuer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClass"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyClassRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClass = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClassPrivate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyClassPrivateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClassPrivate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClassPublic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyClassPublicRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClassPublic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClassSymmetric"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyClassSymmetricRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClassSymmetric = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeySizeInBits"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeySizeInBitsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeySizeInBits = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyType3DES"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyType3DESRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyType3DES = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeAES"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeAESRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeAES = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeCAST"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeCASTRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeCAST = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeDES"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeDESRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeDES = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeDSA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeDSARef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeDSA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeEC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeECRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeEC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeECDSA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeECDSARef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeECDSA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeECSECPrimeRandom"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeECSECPrimeRandomRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeECSECPrimeRandom = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeRC2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeRC2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeRC2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeRC4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeRC4Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeRC4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeRSA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrKeyTypeRSARef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeRSA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrLabelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrModificationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrModificationDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrModificationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRF"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPRFRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRF = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPRFHmacAlgSHA1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA224"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPRFHmacAlgSHA224Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA224 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA256"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPRFHmacAlgSHA256Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA256 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA384"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPRFHmacAlgSHA384Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA384 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA512"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPRFHmacAlgSHA512Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA512 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPath"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPathRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPath = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPersistantReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPersistantReferenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPersistantReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPersistentReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPersistentReferenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPersistentReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPort"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPortRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPort = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocol"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocol = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolAFP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolAFPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolAFP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolAppleTalk"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolAppleTalkRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolAppleTalk = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolDAAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolDAAPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolDAAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolEPPC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolEPPCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolEPPC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolFTPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTPAccount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolFTPAccountRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTPAccount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTPProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolFTPProxyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTPProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolFTPSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolHTTPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTPProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolHTTPProxyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTPProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolHTTPSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTPSProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolHTTPSProxyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTPSProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIMAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolIMAPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIMAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIMAPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolIMAPSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIMAPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIPP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolIPPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIPP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIRC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolIRCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIRC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIRCS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolIRCSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIRCS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolLDAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolLDAPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolLDAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolLDAPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolLDAPSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolLDAPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolNNTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolNNTPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolNNTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolNNTPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolNNTPSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolNNTPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolPOP3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolPOP3Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolPOP3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolPOP3S"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolPOP3SRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolPOP3S = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolRTSP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolRTSPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolRTSP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolRTSPProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolRTSPProxyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolRTSPProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSMB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolSMBRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSMB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSMTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolSMTPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSMTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSOCKS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolSOCKSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSOCKS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSSH"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolSSHRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSSH = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolTelnet"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolTelnetRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolTelnet = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolTelnetS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrProtocolTelnetSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolTelnetS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPublicKeyHash"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrPublicKeyHashRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPublicKeyHash = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrRounds"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrRoundsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrRounds = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSalt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSaltRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSalt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSecurityDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSecurityDomainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSecurityDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrServerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrService"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrServiceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrService = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSubject"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSubjectRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSubject = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSubjectKeyID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSubjectKeyIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSubjectKeyID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSyncViewHint"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSyncViewHintRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSyncViewHint = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSynchronizable"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSynchronizableRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSynchronizable = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSynchronizableAny"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrSynchronizableAnyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSynchronizableAny = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrTokenID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrTokenIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrTokenID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrTokenIDSecureEnclave"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrTokenIDSecureEnclaveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrTokenIDSecureEnclave = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecAttrTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecBase32Encoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecBase32EncodingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecBase32Encoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecBase64Encoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecBase64EncodingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecBase64Encoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorArchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorArchitectureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorArchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorGuestAttributes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorGuestAttributesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorGuestAttributes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorInfoPlist"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorInfoPlistRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorInfoPlist = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorPath"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorPathRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorPath = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorPattern"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorPatternRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorPattern = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorRequirementSyntax"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorRequirementSyntaxRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorRequirementSyntax = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceAdded"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorResourceAddedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceAdded = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceAltered"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorResourceAlteredRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceAltered = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceMissing"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorResourceMissingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceMissing = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceRecursive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorResourceRecursiveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceRecursive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceSeal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorResourceSealRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceSeal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceSideband"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCFErrorResourceSidebandRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceSideband = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClass"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecClassRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClass = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassCertificate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecClassCertificateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassCertificate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassGenericPassword"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecClassGenericPasswordRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassGenericPassword = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassIdentity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecClassIdentityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassIdentity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassInternetPassword"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecClassInternetPasswordRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassInternetPassword = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecClassKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeArchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeAttributeArchitectureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeArchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeBundleVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeAttributeBundleVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeBundleVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeSubarchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeAttributeSubarchitectureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeSubarchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeUniversalFileOffset"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeAttributeUniversalFileOffsetRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeUniversalFileOffset = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoCMS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoCMSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoCMS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoCdHashes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoCdHashesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoCdHashes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoCertificates"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoCertificatesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoCertificates = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoChangedFiles"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoChangedFilesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoChangedFiles = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDefaultDesignatedLightweightCodeRequirement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoDefaultDesignatedLightweightCodeRequirementRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDefaultDesignatedLightweightCodeRequirement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDesignatedRequirement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoDesignatedRequirementRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDesignatedRequirement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDigestAlgorithm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoDigestAlgorithmRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDigestAlgorithm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDigestAlgorithms"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoDigestAlgorithmsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDigestAlgorithms = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoEntitlements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoEntitlementsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoEntitlements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoEntitlementsDict"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoEntitlementsDictRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoEntitlementsDict = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoFlags"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoFlagsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoFlags = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoFormatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoImplicitDesignatedRequirement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoImplicitDesignatedRequirementRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoImplicitDesignatedRequirement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoMainExecutable"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoMainExecutableRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoMainExecutable = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoPList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoPListRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoPList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoPlatformIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoPlatformIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoPlatformIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoRequirementData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoRequirementDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoRequirementData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoRequirements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoRequirementsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoRequirements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoRuntimeVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoRuntimeVersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoRuntimeVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoSourceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoStapledNotarizationTicket"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoStapledNotarizationTicketRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoStapledNotarizationTicket = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoStatus"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoStatusRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoStatus = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTeamIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoTeamIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTeamIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoTimeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTimestamp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoTimestampRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTimestamp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTrust"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoTrustRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTrust = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoUnique"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCodeInfoUniqueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoUnique = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCompressionRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecCompressionRatioRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCompressionRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDecodeTypeAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDecodeTypeAttributeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDecodeTypeAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACKeyAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestHMACKeyAttributeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACKeyAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACMD5"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestHMACMD5Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACMD5 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACSHA1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestHMACSHA1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACSHA2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestHMACSHA2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACSHA2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestLengthAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestLengthAttributeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestLengthAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestMD2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestMD2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestMD2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestMD4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestMD4Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestMD4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestMD5"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestMD5Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestMD5 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestSHA1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestSHA1Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestSHA2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestSHA2Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestSHA2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestTypeAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecDigestTypeAttributeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestTypeAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncodeLineLengthAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecEncodeLineLengthAttributeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncodeLineLengthAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncodeTypeAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecEncodeTypeAttributeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncodeTypeAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncryptKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecEncryptKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncryptKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncryptionMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecEncryptionModeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncryptionMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeArchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeArchitectureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeArchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeAudit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeAuditRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeAudit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeCanonical"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeCanonicalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeCanonical = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeDynamicCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeDynamicCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeDynamicCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeDynamicCodeInfoPlist"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeDynamicCodeInfoPlistRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeDynamicCodeInfoPlist = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeHash"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeHashRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeHash = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeMachPort"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeMachPortRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeMachPort = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributePid"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributePidRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributePid = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeSubarchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecGuestAttributeSubarchitectureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeSubarchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecIVKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecIVKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecIVKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecIdentityDomainDefault"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecIdentityDomainDefaultRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecIdentityDomainDefault = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecIdentityDomainKerberosKDC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecIdentityDomainKerberosKDCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecIdentityDomainKerberosKDC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportExportAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportExportAccessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportExportAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportExportKeychain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportExportKeychainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportExportKeychain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportExportPassphrase"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportExportPassphraseRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportExportPassphrase = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemCertChain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportItemCertChainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemCertChain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemIdentity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportItemIdentityRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemIdentity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemKeyID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportItemKeyIDRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemKeyID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportItemLabelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemTrust"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportItemTrustRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemTrust = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportToMemoryOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecImportToMemoryOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportToMemoryOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecInputIsAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecInputIsAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecInputIsDigestRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecInputIsDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsPlainText"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecInputIsPlainTextRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecInputIsPlainText = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsRaw"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecInputIsRawRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecInputIsRaw = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeCofactor"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeCofactor = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeCofactorX963SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeStandard"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeStandard = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeStandardX963SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeStandardX963SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeStandardX963SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeStandardX963SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDHKeyExchangeStandardX963SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDHKeyExchangeStandardX963SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestRFC4754"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestRFC4754 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestRFC4754SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestRFC4754SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestRFC4754SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestRFC4754SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestRFC4754SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestRFC4754SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestX962"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestX962 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestX962SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestX962SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestX962SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestX962SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestX962SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestX962SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestX962SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestX962SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureDigestX962SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureDigestX962SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageRFC4754SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageRFC4754SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageRFC4754SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageRFC4754SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageRFC4754SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageRFC4754SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageX962SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageX962SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageX962SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageX962SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageX962SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageX962SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageX962SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageX962SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureMessageX962SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureMessageX962SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECDSASignatureRFC4754"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECDSASignatureRFC4754 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA224AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA224AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA256AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA256AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA384AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA384AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA512AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA512AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorX963SHA1AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorX963SHA1AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorX963SHA224AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorX963SHA224AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorX963SHA256AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorX963SHA256AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorX963SHA384AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorX963SHA384AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionCofactorX963SHA512AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionCofactorX963SHA512AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA224AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA224AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA256AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA256AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA384AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA384AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA512AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardVariableIVX963SHA512AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardX963SHA1AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardX963SHA1AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardX963SHA224AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardX963SHA224AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardX963SHA256AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardX963SHA256AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardX963SHA384AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardX963SHA384AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmECIESEncryptionStandardX963SHA512AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmECIESEncryptionStandardX963SHA512AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA1AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA1AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA224AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA224AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA256AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA256AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA384AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA384AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionOAEPSHA512AESGCM"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionOAEPSHA512AESGCM = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionPKCS1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionPKCS1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSAEncryptionRaw"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSAEncryptionRaw = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPKCS1v15Raw"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPKCS1v15Raw = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPKCS1v15SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPSSSHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPSSSHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPSSSHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPSSSHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPSSSHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPSSSHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPSSSHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPSSSHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureDigestPSSSHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureDigestPSSSHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePKCS1v15SHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePSSSHA1"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePSSSHA1 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePSSSHA224"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePSSSHA224 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePSSSHA256"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePSSSHA256 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePSSSHA384"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePSSSHA384 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureMessagePSSSHA512"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureMessagePSSSHA512 = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAlgorithmRSASignatureRaw"); err == nil && ptr != 0 {
		KSecKeyAlgorithmRSASignatureRaw = objc.ValueAt[SecKeyAlgorithm](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecKeyAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecKeyAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyKeyExchangeParameterRequestedSize"); err == nil && ptr != 0 {
		KSecKeyKeyExchangeParameterRequestedSize = objc.ValueAt[SecKeyKeyExchangeParameter](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecKeyKeyExchangeParameterSharedInfo"); err == nil && ptr != 0 {
		KSecKeyKeyExchangeParameterSharedInfo = objc.ValueAt[SecKeyKeyExchangeParameter](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecLineLength64"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecLineLength64Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecLineLength64 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecLineLength76"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecLineLength76Ref = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecLineLength76 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchCaseInsensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchCaseInsensitiveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchCaseInsensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchDiacriticInsensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchDiacriticInsensitiveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchDiacriticInsensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchEmailAddressIfPresent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchEmailAddressIfPresentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchEmailAddressIfPresent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchHostOrSubdomainOfHost"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchHostOrSubdomainOfHostRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchHostOrSubdomainOfHost = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchIssuers"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchIssuersRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchIssuers = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchItemList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchItemListRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchItemList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchLimit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchLimitRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchLimit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchLimitAll"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchLimitAllRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchLimitAll = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchLimitOne"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchLimitOneRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchLimitOne = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchPolicy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchPolicyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchPolicy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSearchList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchSearchListRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSearchList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectContains"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchSubjectContainsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectContains = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectEndsWith"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchSubjectEndsWithRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectEndsWith = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectStartsWith"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchSubjectStartsWithRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectStartsWith = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectWholeString"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchSubjectWholeStringRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectWholeString = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchTrustedOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchTrustedOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchTrustedOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchValidOnDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchValidOnDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchValidOnDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchWidthInsensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecMatchWidthInsensitiveRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchWidthInsensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeCBCKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecModeCBCKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeCBCKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeCFBKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecModeCFBKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeCFBKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeECBKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecModeECBKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeECBKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeNoneKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecModeNoneKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeNoneKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeOFBKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecModeOFBKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeOFBKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOAEPEncodingParametersAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOAEPEncodingParametersAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOAEPEncodingParametersAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOAEPMGF1DigestAlgorithmAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOAEPMGF1DigestAlgorithmAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOAEPMGF1DigestAlgorithmAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOAEPMessageLengthAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOAEPMessageLengthAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOAEPMessageLengthAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDADC_CERT_POLICY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDADC_CERT_POLICYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDADC_CERT_POLICY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_CERT_POLICY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_CERT_POLICYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_CERT_POLICY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_CODE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EKU_CODE_SIGNINGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_CODE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_CODE_SIGNING_DEV"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EKU_CODE_SIGNING_DEVRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_CODE_SIGNING_DEV = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_ICHAT_ENCRYPTION"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EKU_ICHAT_ENCRYPTIONRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_ICHAT_ENCRYPTION = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_ICHAT_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EKU_ICHAT_SIGNINGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_ICHAT_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_RESOURCE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EKU_RESOURCE_SIGNINGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_RESOURCE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_SYSTEM_IDENTITY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EKU_SYSTEM_IDENTITYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_SYSTEM_IDENTITY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSIONRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATERef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNINGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNINGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATERef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_APPLE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_APPLE_SIGNINGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_APPLE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_CODE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_CODE_SIGNINGRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_CODE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKERRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATERef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATERef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAuthorityInfoAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAuthorityInfoAccessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAuthorityInfoAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAuthorityKeyIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDAuthorityKeyIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAuthorityKeyIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDBasicConstraints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDBasicConstraintsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDBasicConstraints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDBiometricInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDBiometricInfoRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDBiometricInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCSSMKeyStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCSSMKeyStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCSSMKeyStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCertIssuer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCertIssuerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCertIssuer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCertificatePolicies"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCertificatePoliciesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCertificatePolicies = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDClientAuth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDClientAuthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDClientAuth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCollectiveStateProvinceName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCollectiveStateProvinceNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCollectiveStateProvinceName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCollectiveStreetAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCollectiveStreetAddressRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCollectiveStreetAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCommonName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCommonNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCommonName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCountryName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCountryNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCountryName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCrlDistributionPoints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCrlDistributionPointsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCrlDistributionPoints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCrlNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCrlNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCrlNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCrlReason"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDCrlReasonRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCrlReason = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_EMAIL_ENCRYPT"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDDOTMAC_CERT_EMAIL_ENCRYPTRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_EMAIL_ENCRYPT = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_EMAIL_SIGN"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDDOTMAC_CERT_EMAIL_SIGNRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_EMAIL_SIGN = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_EXTENSION"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDDOTMAC_CERT_EXTENSIONRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_EXTENSION = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_IDENTITY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDDOTMAC_CERT_IDENTITYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_IDENTITY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_POLICY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDDOTMAC_CERT_POLICYRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_POLICY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDeltaCrlIndicator"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDDeltaCrlIndicatorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDeltaCrlIndicator = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDDescriptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDEKU_IPSec"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDEKU_IPSecRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDEKU_IPSec = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDEmailAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDEmailAddressRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDEmailAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDEmailProtection"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDEmailProtectionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDEmailProtection = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDExtendedKeyUsage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDExtendedKeyUsageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDExtendedKeyUsage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDExtendedKeyUsageAny"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDExtendedKeyUsageAnyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDExtendedKeyUsageAny = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDExtendedUseCodeSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDExtendedUseCodeSigningRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDExtendedUseCodeSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDGivenName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDGivenNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDGivenName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDHoldInstructionCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDHoldInstructionCodeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDHoldInstructionCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDInvalidityDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDInvalidityDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDInvalidityDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDIssuerAltName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDIssuerAltNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDIssuerAltName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDIssuingDistributionPoint"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDIssuingDistributionPointRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDIssuingDistributionPoint = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDIssuingDistributionPoints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDIssuingDistributionPointsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDIssuingDistributionPoints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTHRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDKERBv5_PKINIT_KP_KDC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDKERBv5_PKINIT_KP_KDCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDKERBv5_PKINIT_KP_KDC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDKeyUsage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDKeyUsageRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDKeyUsage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDLocalityName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDLocalityNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDLocalityName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDMS_NTPrincipalName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDMS_NTPrincipalNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDMS_NTPrincipalName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDMicrosoftSGC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDMicrosoftSGCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDMicrosoftSGC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNameConstraints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDNameConstraintsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNameConstraints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNetscapeCertSequence"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDNetscapeCertSequenceRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNetscapeCertSequence = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNetscapeCertType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDNetscapeCertTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNetscapeCertType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNetscapeSGC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDNetscapeSGCRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNetscapeSGC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDOCSPSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDOCSPSigningRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDOCSPSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDOrganizationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDOrganizationNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDOrganizationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDOrganizationalUnitName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDOrganizationalUnitNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDOrganizationalUnitName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDPolicyConstraints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDPolicyConstraintsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDPolicyConstraints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDPolicyMappings"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDPolicyMappingsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDPolicyMappings = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDPrivateKeyUsagePeriod"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDPrivateKeyUsagePeriodRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDPrivateKeyUsagePeriod = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDQC_Statements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDQC_StatementsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDQC_Statements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSRVName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSRVNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSRVName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDServerAuth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDServerAuthRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDServerAuth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDStateProvinceName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDStateProvinceNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDStateProvinceName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDStreetAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDStreetAddressRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDStreetAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectAltName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSubjectAltNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectAltName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectDirectoryAttributes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSubjectDirectoryAttributesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectDirectoryAttributes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectEmailAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSubjectEmailAddressRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectEmailAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectInfoAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSubjectInfoAccessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectInfoAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectKeyIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSubjectKeyIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectKeyIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectPicture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSubjectPictureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectPicture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectSignatureBitmap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSubjectSignatureBitmapRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectSignatureBitmap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSurname"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDSurnameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSurname = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDTimeStamping"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDTimeStampingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDTimeStamping = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDTitle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDTitleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDTitle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDUseExemptions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDUseExemptionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDUseExemptions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1CertificateIssuerUniqueId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1CertificateIssuerUniqueIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1CertificateIssuerUniqueId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1CertificateSubjectUniqueId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1CertificateSubjectUniqueIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1CertificateSubjectUniqueId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1IssuerNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerNameCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1IssuerNameCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerNameCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerNameLDAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1IssuerNameLDAPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerNameLDAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerNameStd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1IssuerNameStdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerNameStd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SerialNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1Signature"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SignatureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1Signature = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureAlgorithm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SignatureAlgorithmRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureAlgorithm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureAlgorithmParameters"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SignatureAlgorithmParametersRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureAlgorithmParameters = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureAlgorithmTBS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SignatureAlgorithmTBSRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureAlgorithmTBS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SignatureCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SignatureStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectNameCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectNameCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectNameCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectNameLDAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectNameLDAPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectNameLDAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectNameStd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectNameStdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectNameStd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectPublicKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKeyAlgorithm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectPublicKeyAlgorithmRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKeyAlgorithm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKeyAlgorithmParameters"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectPublicKeyAlgorithmParametersRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKeyAlgorithmParameters = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKeyCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1SubjectPublicKeyCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKeyCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1ValidityNotAfter"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1ValidityNotAfterRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1ValidityNotAfter = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1ValidityNotBefore"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1ValidityNotBeforeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1ValidityNotBefore = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1Version"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V1VersionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1Version = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3Certificate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3Certificate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionCritical"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionCriticalRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionCritical = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionIdRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionsCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionsCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionsCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionsStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateExtensionsStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionsStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateNumberOfExtensions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3CertificateNumberOfExtensionsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateNumberOfExtensions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3SignedCertificate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3SignedCertificateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3SignedCertificate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3SignedCertificateCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecOIDX509V3SignedCertificateCStructRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3SignedCertificateCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPaddingKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingNoneKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPaddingNoneKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingNoneKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingOAEPKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPaddingOAEPKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingOAEPKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingPKCS1Key"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPaddingPKCS1KeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingPKCS1Key = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingPKCS5Key"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPaddingPKCS5KeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingPKCS5Key = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingPKCS7Key"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPaddingPKCS7KeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingPKCS7Key = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleCodeSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleCodeSigningRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleCodeSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleEAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleEAPRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleEAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleEAPClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleEAPClientRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleEAPClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleEAPServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleEAPServerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleEAPServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIDValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleIDValidationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIDValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIPSecClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleIPSecClientRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIPSecClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIPSecServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleIPSecServerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIPSecServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIPsec"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleIPsecRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIPsec = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePKINITClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyApplePKINITClientRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePKINITClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePKINITServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyApplePKINITServerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePKINITServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePassbookSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyApplePassbookSigningRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePassbookSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePayIssuerEncryption"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyApplePayIssuerEncryptionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePayIssuerEncryption = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleRevocation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleRevocationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleRevocation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSMIME"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleSMIMERef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSMIME = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSSL"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleSSLRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSSL = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSSLClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleSSLClientRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSSLClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSSLServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleSSLServerRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSSLServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleTimeStamping"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleTimeStampingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleTimeStamping = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleX509Basic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleX509BasicRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleX509Basic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleiChat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyAppleiChatRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleiChat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyClientRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_CRLSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_CRLSignRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_CRLSign = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_DataEncipherment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_DataEnciphermentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_DataEncipherment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_DecipherOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_DecipherOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_DecipherOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_DigitalSignature"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_DigitalSignatureRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_DigitalSignature = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_EncipherOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_EncipherOnlyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_EncipherOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_KeyAgreement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_KeyAgreementRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_KeyAgreement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_KeyCertSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_KeyCertSignRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_KeyCertSign = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_KeyEncipherment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_KeyEnciphermentRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_KeyEncipherment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_NonRepudiation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyKU_NonRepudiationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_NonRepudiation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyMacAppStoreReceipt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyMacAppStoreReceiptRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyMacAppStoreReceipt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyOid"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyOidRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyOid = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyRevocationFlags"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyRevocationFlagsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyRevocationFlags = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyTeamIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPolicyTeamIdentifierRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyTeamIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPrivateKeyAttrs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPrivateKeyAttrsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPrivateKeyAttrs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyKeyLabelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyLocalizedLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyKeyLocalizedLabelRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyLocalizedLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyKeyTypeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyKeyValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeArrayRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeError"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeErrorRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeError = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeNumberRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeSection"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeSectionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeSection = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeString"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeStringRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeString = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeSuccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeSuccessRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeSuccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeTitle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeTitleRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeTitle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeURL"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeURLRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeURL = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeWarning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPropertyTypeWarningRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeWarning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPublicKeyAttrs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecPublicKeyAttrsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPublicKeyAttrs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecRandomDefault"); err == nil && ptr != 0 {
		KSecRandomDefault = objc.ValueAt[SecRandomRef](ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecReturnAttributes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecReturnAttributesRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnAttributes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecReturnData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecReturnDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecReturnPersistentRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecReturnPersistentRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnPersistentRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecReturnRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecReturnRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecSharedPassword"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecSharedPasswordRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecSharedPassword = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecSignatureAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecSignatureAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecSignatureAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformAbortAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformAbortAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformAbortAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformAbortOriginatorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformAbortOriginatorKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformAbortOriginatorKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionAttributeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionAttributeNotificationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionAttributeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionAttributeValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionAttributeValidationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionAttributeValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionCanExecute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionCanExecuteRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionCanExecute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionExternalizeExtraData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionExternalizeExtraDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionExternalizeExtraData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionFinalize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionFinalizeRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionFinalize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionInternalizeExtraData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionInternalizeExtraDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionInternalizeExtraData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionProcessData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionProcessDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionProcessData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionStartingExecution"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformActionStartingExecutionRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionStartingExecution = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformDebugAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformDebugAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformDebugAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformErrorDomainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformInputAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformInputAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformInputAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformOutputAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformOutputAttributeNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformOutputAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformPreviousErrorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformPreviousErrorKeyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformPreviousErrorKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformTransformName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTransformTransformNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformTransformName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustCertificateTransparency"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustCertificateTransparencyRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustCertificateTransparency = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustCertificateTransparencyWhiteList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustCertificateTransparencyWhiteListRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustCertificateTransparencyWhiteList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustEvaluationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustEvaluationDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustEvaluationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustExtendedValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustExtendedValidationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustExtendedValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustOrganizationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustOrganizationNameRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustOrganizationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustQCStatements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustQCStatementsRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustQCStatements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustQWACValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustQWACValidationRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustQWACValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustResultValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustResultValueRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustResultValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustRevocationChecked"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustRevocationCheckedRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustRevocationChecked = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustRevocationValidUntilDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecTrustRevocationValidUntilDateRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustRevocationValidUntilDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationContext"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseAuthenticationContextRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationContext = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUI"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseAuthenticationUIRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUI = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUIAllow"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseAuthenticationUIAllowRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUIAllow = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUIFail"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseAuthenticationUIFailRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUIFail = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUISkip"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseAuthenticationUISkipRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUISkip = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseDataProtectionKeychain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseDataProtectionKeychainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseDataProtectionKeychain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseItemList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseItemListRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseItemList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseKeychain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseKeychainRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseKeychain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseNoAuthenticationUI"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseNoAuthenticationUIRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseNoAuthenticationUI = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseOperationPrompt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecUseOperationPromptRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseOperationPrompt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecValueData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecValueDataRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecValueData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecValuePersistentRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecValuePersistentRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecValuePersistentRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecValueRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecValueRefRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecValueRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecZLibEncoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			KSecZLibEncodingRef = corefoundation.CFStringRef(nsStringID)
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecZLibEncoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAdCAIssuer"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAdCAIssuer = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAdOCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAdOCSP = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnsip384r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnsip384r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnsip521r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnsip521r1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnyExtendedKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnyExtendedKeyUsage = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnyPolicy"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnyPolicy = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAuthorityInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAuthorityInfoAccess = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAuthorityKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAuthorityKeyIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidBasicConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidBasicConstraints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCertificatePolicies"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCertificatePolicies = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCommonName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCommonName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCountryName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCountryName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCrlDistributionPoints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCrlDistributionPoints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidDescription"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidDescription = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEcPrime192v1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEcPrime192v1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEcPrime256v1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEcPrime256v1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEcPubKey"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEcPubKey = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEmailAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEmailAddress = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEntrustVersInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEntrustVersInfo = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsage = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageClientAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageClientAuth = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageCodeSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageCodeSigning = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageEmailProtection"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageEmailProtection = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageIPSec"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageIPSec = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageMicrosoftSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageMicrosoftSGC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageNetscapeSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageNetscapeSGC = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageOCSPSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageOCSPSigning = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageServerAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageServerAuth = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageTimeStamping"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageTimeStamping = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidFee"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidFee = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidFriendlyName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidFriendlyName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidGoogleEmbeddedSignedCertificateTimestamp"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidGoogleEmbeddedSignedCertificateTimestamp = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidGoogleOCSPSignedCertificateTimestamp"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidGoogleOCSPSignedCertificateTimestamp = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidInhibitAnyPolicy"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidInhibitAnyPolicy = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidIssuerAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidIssuerAltName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidKeyUsage = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidLocalKeyId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidLocalKeyId = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidLocalityName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidLocalityName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMSNTPrincipalName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMSNTPrincipalName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd2 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd2Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd2Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd4 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd4Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd4Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd5"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd5 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd5Fee"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd5Fee = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd5Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd5Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidNameConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidNameConstraints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidNetscapeCertType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidNetscapeCertType = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidOrganizationName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidOrganizationName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidOrganizationalUnitName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidOrganizationalUnitName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidPolicyConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidPolicyConstraints = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidPolicyMappings"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidPolicyMappings = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidPrivateKeyUsagePeriod"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidPrivateKeyUsagePeriod = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidQtCps"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidQtCps = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidQtUNotice"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidQtUNotice = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidRsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidRsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Dsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Dsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1DsaCommonOIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1DsaCommonOIW = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1DsaOIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1DsaOIW = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Ecdsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Fee"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Fee = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1RsaOIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1RsaOIW = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha224"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha224 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha224Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha224Ecdsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha224Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha224Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha256"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha256 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha256Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha256Ecdsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha256Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha256Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha384"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha384 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha384Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha384Ecdsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha384Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha384Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha512"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha512 = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha512Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha512Ecdsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha512Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha512Rsa = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidStateOrProvinceName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidStateOrProvinceName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSubjectAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSubjectAltName = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSubjectInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSubjectInfoAccess = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSubjectKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSubjectKeyIdentifier = *(*unsafe.Pointer)(unsafe.Pointer(&ptr))
	}

}
