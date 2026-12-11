// Code generated from Apple documentation. DO NOT EDIT.

package security

import (
	"unsafe"

	"github.com/ebitengine/purego"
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
	// See: https://developer.apple.com/documentation/Security/kCMSEncoderDigestAlgorithmSHA256
	KCMSEncoderDigestAlgorithmSHA256 string
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_3DES_fallback
	KSSLSessionConfig_3DES_fallback string
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_ATSv1
	KSSLSessionConfig_ATSv1 string
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_ATSv1_noPFS
	KSSLSessionConfig_ATSv1_noPFS string
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_RC4_fallback
	KSSLSessionConfig_RC4_fallback string
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_TLSv1_3DES_fallback
	KSSLSessionConfig_TLSv1_3DES_fallback string
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_TLSv1_RC4_fallback
	KSSLSessionConfig_TLSv1_RC4_fallback string
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_TLSv1_fallback
	KSSLSessionConfig_TLSv1_fallback string
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_anonymous
	KSSLSessionConfig_anonymous string
	//
	// Deprecated: Deprecated since macOS 10.13. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_default
	KSSLSessionConfig_default string
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_legacy
	KSSLSessionConfig_legacy string
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_legacy_DHE
	KSSLSessionConfig_legacy_DHE string
	//
	// Deprecated: Deprecated since macOS 10.15. No longer supported. Use Network.framework.
	//
	// See: https://developer.apple.com/documentation/Security/kSSLSessionConfig_standard
	KSSLSessionConfig_standard string
	// KSecACLAuthorizationAny is no restrictions. This ACL entry applies to all operations available to the caller.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationAny
	KSecACLAuthorizationAny string
	// KSecACLAuthorizationChangeACL is change an access control list entry.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationChangeACL
	KSecACLAuthorizationChangeACL string
	// KSecACLAuthorizationChangeOwner is for internal system use only. Use the `CSSM_ACL_AUTHORIZATION_CHANGE_ACL` tag for changes to owner ACL entries.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationChangeOwner
	KSecACLAuthorizationChangeOwner string
	// KSecACLAuthorizationDecrypt is decrypt data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationDecrypt
	KSecACLAuthorizationDecrypt string
	// KSecACLAuthorizationDelete is delete this item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationDelete
	KSecACLAuthorizationDelete string
	// KSecACLAuthorizationDerive is derive a new key from another key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationDerive
	KSecACLAuthorizationDerive string
	// KSecACLAuthorizationEncrypt is encrypt data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationEncrypt
	KSecACLAuthorizationEncrypt string
	// KSecACLAuthorizationExportClear is export an unencrypted key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationExportClear
	KSecACLAuthorizationExportClear string
	// KSecACLAuthorizationExportWrapped is export a wrapped (that is, encrypted) key. This tag is checked on the key being exported; in addition, the `CSSM_ACL_AUTHORIZATION_ENCRYPT` tag is checked for any key used in the wrapping operation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationExportWrapped
	KSecACLAuthorizationExportWrapped string
	// KSecACLAuthorizationGenKey is generate a key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationGenKey
	KSecACLAuthorizationGenKey string
	// KSecACLAuthorizationImportClear is import an unencrypted key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationImportClear
	KSecACLAuthorizationImportClear string
	// KSecACLAuthorizationImportWrapped is import an encrypted key. This tag is checked on the key being imported; in addition, the `CSSM_ACL_AUTHORIZATION_DECRYPT` tag is checked for any key used in the unwrapping operation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationImportWrapped
	KSecACLAuthorizationImportWrapped string
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationIntegrity
	KSecACLAuthorizationIntegrity string
	// KSecACLAuthorizationKeychainCreate is create a new keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainCreate
	KSecACLAuthorizationKeychainCreate string
	// KSecACLAuthorizationKeychainDelete is delete a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainDelete
	KSecACLAuthorizationKeychainDelete string
	// KSecACLAuthorizationKeychainItemDelete is delete an item from a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemDelete
	KSecACLAuthorizationKeychainItemDelete string
	// KSecACLAuthorizationKeychainItemInsert is insert an item into a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemInsert
	KSecACLAuthorizationKeychainItemInsert string
	// KSecACLAuthorizationKeychainItemModify is modify an item in a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemModify
	KSecACLAuthorizationKeychainItemModify string
	// KSecACLAuthorizationKeychainItemRead is read an item from a keychain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationKeychainItemRead
	KSecACLAuthorizationKeychainItemRead string
	// KSecACLAuthorizationLogin is use for a CSP (smart card) login.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationLogin
	KSecACLAuthorizationLogin string
	// KSecACLAuthorizationMAC is create or verify a message authentication code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationMAC
	KSecACLAuthorizationMAC string
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationPartitionID
	KSecACLAuthorizationPartitionID string
	// KSecACLAuthorizationSign is digitally sign data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecACLAuthorizationSign
	KSecACLAuthorizationSign string
	// KSecAttrAccess is a key with a value that indicates access control list settings for the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccess
	KSecAttrAccess string
	// KSecAttrAccessControl is a key with a value that’s an access control instance indicating access control settings for the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessControl
	KSecAttrAccessControl string
	// KSecAttrAccessGroup is a key with a value that’s a string indicating the access group the item is in.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessGroup
	KSecAttrAccessGroup string
	// KSecAttrAccessGroupToken is the access group containing items provided by external tokens.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessGroupToken
	KSecAttrAccessGroupToken string
	// KSecAttrAccessible is a key with a value that indicates when the keychain item is accessible.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessible
	KSecAttrAccessible string
	// KSecAttrAccessibleAfterFirstUnlock is the data in the keychain item cannot be accessed after a restart until the device has been unlocked once by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAfterFirstUnlock
	KSecAttrAccessibleAfterFirstUnlock string
	// KSecAttrAccessibleAfterFirstUnlockThisDeviceOnly is the data in the keychain item cannot be accessed after a restart until the device has been unlocked once by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
	KSecAttrAccessibleAfterFirstUnlockThisDeviceOnly string
	// KSecAttrAccessibleAlways is the data in the keychain item can always be accessed regardless of whether the device is locked.
	//
	// Deprecated: Deprecated since macOS 10.14. Use an accessibility level that provides some user protection, such as kSecAttrAccessibleAfterFirstUnlock
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAlways
	KSecAttrAccessibleAlways string
	// KSecAttrAccessibleAlwaysThisDeviceOnly is the data in the keychain item can always be accessed regardless of whether the device is locked.
	//
	// Deprecated: Deprecated since macOS 10.14. Use an accessibility level that provides some user protection, such as kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleAlwaysThisDeviceOnly
	KSecAttrAccessibleAlwaysThisDeviceOnly string
	// KSecAttrAccessibleWhenPasscodeSetThisDeviceOnly is the data in the keychain can only be accessed when the device is unlocked. Only available if a passcode is set on the device.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleWhenPasscodeSetThisDeviceOnly
	KSecAttrAccessibleWhenPasscodeSetThisDeviceOnly string
	// KSecAttrAccessibleWhenUnlocked is the data in the keychain item can be accessed only while the device is unlocked by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleWhenUnlocked
	KSecAttrAccessibleWhenUnlocked string
	// KSecAttrAccessibleWhenUnlockedThisDeviceOnly is the data in the keychain item can be accessed only while the device is unlocked by the user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccessibleWhenUnlockedThisDeviceOnly
	KSecAttrAccessibleWhenUnlockedThisDeviceOnly string
	// KSecAttrAccount is a key whose value is a string indicating the item’s account name.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAccount
	KSecAttrAccount string
	// KSecAttrApplicationLabel is a key whose value indicates the item’s application label.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrApplicationLabel
	KSecAttrApplicationLabel string
	// KSecAttrApplicationTag is a key whose value indicates the item’s private tag.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrApplicationTag
	KSecAttrApplicationTag string
	// KSecAttrAuthenticationType is a key whose value indicates the item’s authentication scheme.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationType
	KSecAttrAuthenticationType string
	// KSecAttrAuthenticationTypeDPA is distributed Password authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeDPA
	KSecAttrAuthenticationTypeDPA string
	// KSecAttrAuthenticationTypeDefault is the default authentication type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeDefault
	KSecAttrAuthenticationTypeDefault string
	// KSecAttrAuthenticationTypeHTMLForm is hTML form based authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeHTMLForm
	KSecAttrAuthenticationTypeHTMLForm string
	// KSecAttrAuthenticationTypeHTTPBasic is hTTP Basic authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeHTTPBasic
	KSecAttrAuthenticationTypeHTTPBasic string
	// KSecAttrAuthenticationTypeHTTPDigest is hTTP Digest Access authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeHTTPDigest
	KSecAttrAuthenticationTypeHTTPDigest string
	// KSecAttrAuthenticationTypeMSN is microsoft Network default authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeMSN
	KSecAttrAuthenticationTypeMSN string
	// KSecAttrAuthenticationTypeNTLM is windows NT LAN Manager authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeNTLM
	KSecAttrAuthenticationTypeNTLM string
	// KSecAttrAuthenticationTypeRPA is remote Password authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrAuthenticationTypeRPA
	KSecAttrAuthenticationTypeRPA string
	// KSecAttrCanDecrypt is a key whose value is a Boolean that indicates whether the cryptographic key can be used for decryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanDecrypt
	KSecAttrCanDecrypt string
	// KSecAttrCanDerive is a key whose value is a Boolean that indicates whether the cryptographic key can be used for derivation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanDerive
	KSecAttrCanDerive string
	// KSecAttrCanEncrypt is a key whose value is a Boolean that indicates whether the cryptographic key can be used for encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanEncrypt
	KSecAttrCanEncrypt string
	// KSecAttrCanSign is a key whose value is a Boolean that indicates whether the cryptographic key can be used for digital signing.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanSign
	KSecAttrCanSign string
	// KSecAttrCanUnwrap is a key whose value is a Boolean that indicates whether the cryptographic key can be used for unwrapping.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanUnwrap
	KSecAttrCanUnwrap string
	// KSecAttrCanVerify is a key whose value is a Boolean that indicates whether the cryptographic key can be used for signature verification.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanVerify
	KSecAttrCanVerify string
	// KSecAttrCanWrap is a key whose value is a Boolean that indicates whether the cryptographic key can be used for wrapping.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCanWrap
	KSecAttrCanWrap string
	// KSecAttrCertificateEncoding is a key whose value indicates the item’s certificate encoding.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCertificateEncoding
	KSecAttrCertificateEncoding string
	// KSecAttrCertificateType is a key whose value indicates the item’s certificate type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCertificateType
	KSecAttrCertificateType string
	// KSecAttrComment is a key with a value that’s a string indicating a comment associated with the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrComment
	KSecAttrComment string
	// KSecAttrCreationDate is a key with a value that indicates the item’s creation date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCreationDate
	KSecAttrCreationDate string
	// KSecAttrCreator is a key with a value that indicates the item’s creator.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrCreator
	KSecAttrCreator string
	// KSecAttrDescription is a key with a value that’s a string indicating the item’s description.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrDescription
	KSecAttrDescription string
	// KSecAttrEffectiveKeySize is a key whose value indicates the effective number of bits in a cryptographic key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrEffectiveKeySize
	KSecAttrEffectiveKeySize string
	// KSecAttrGeneric is a key whose value indicates the item’s user-defined attributes.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrGeneric
	KSecAttrGeneric string
	// KSecAttrIsExtractable is a key whose value indicates the item’s extractability.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsExtractable
	KSecAttrIsExtractable string
	// KSecAttrIsInvisible is a key with a value that’s a Boolean indicating the item’s visibility.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsInvisible
	KSecAttrIsInvisible string
	// KSecAttrIsNegative is a key with a value that’s a Boolean indicating whether the item has a valid password.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsNegative
	KSecAttrIsNegative string
	// KSecAttrIsPermanent is a key whose value indicates the item’s permanence.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsPermanent
	KSecAttrIsPermanent string
	// KSecAttrIsSensitive is a key whose value indicates the item’s sensitivity.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIsSensitive
	KSecAttrIsSensitive string
	// KSecAttrIssuer is a key whose value indicates the item’s issuer.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrIssuer
	KSecAttrIssuer string
	// KSecAttrKeyClass is a key whose value indicates the item’s cryptographic key class.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClass
	KSecAttrKeyClass string
	// KSecAttrKeyClassPrivate is a private key of a public-private pair.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClassPrivate
	KSecAttrKeyClassPrivate string
	// KSecAttrKeyClassPublic is a public key of a public-private pair.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClassPublic
	KSecAttrKeyClassPublic string
	// KSecAttrKeyClassSymmetric is a private key used for symmetric-key encryption and decryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyClassSymmetric
	KSecAttrKeyClassSymmetric string
	// KSecAttrKeySizeInBits is a key whose value indicates the number of bits in a cryptographic key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeySizeInBits
	KSecAttrKeySizeInBits string
	// KSecAttrKeyType is a key whose value indicates the item’s algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyType
	KSecAttrKeyType string
	// KSecAttrKeyType3DES is 3DES algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyType3DES
	KSecAttrKeyType3DES string
	// KSecAttrKeyTypeAES is aES algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeAES
	KSecAttrKeyTypeAES string
	// KSecAttrKeyTypeCAST is cAST algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeCAST
	KSecAttrKeyTypeCAST string
	// KSecAttrKeyTypeDES is dES algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeDES
	KSecAttrKeyTypeDES string
	// KSecAttrKeyTypeDSA is dSA algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeDSA
	KSecAttrKeyTypeDSA string
	// KSecAttrKeyTypeEC is elliptic curve algorithm.
	//
	// Deprecated: Use [kSecAttrKeyTypeECSECPrimeRandom](<https://developer.apple.com/documentation/Security/kSecAttrKeyTypeECSECPrimeRandom>) instead.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeEC
	KSecAttrKeyTypeEC string
	// KSecAttrKeyTypeECDSA is elliptic curve DSA algorithm.
	//
	// Deprecated: Use [kSecAttrKeyTypeECSECPrimeRandom](<https://developer.apple.com/documentation/Security/kSecAttrKeyTypeECSECPrimeRandom>) instead.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeECDSA
	KSecAttrKeyTypeECDSA string
	// KSecAttrKeyTypeECSECPrimeRandom is elliptic curve algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeECSECPrimeRandom
	KSecAttrKeyTypeECSECPrimeRandom string
	// KSecAttrKeyTypeRC2 is rC2 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeRC2
	KSecAttrKeyTypeRC2 string
	// KSecAttrKeyTypeRC4 is rC4 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeRC4
	KSecAttrKeyTypeRC4 string
	// KSecAttrKeyTypeRSA is rSA algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrKeyTypeRSA
	KSecAttrKeyTypeRSA string
	// KSecAttrLabel is a key with a value that’s a string indicating the item’s label.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrLabel
	KSecAttrLabel string
	// KSecAttrModificationDate is a key with a value that indicates the item’s most recent modification date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrModificationDate
	KSecAttrModificationDate string
	// KSecAttrPRF is a key whose value indicates the item’s pseudorandom function.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRF
	KSecAttrPRF string
	// KSecAttrPRFHmacAlgSHA1 is use the SHA1 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA1
	KSecAttrPRFHmacAlgSHA1 string
	// KSecAttrPRFHmacAlgSHA224 is use the SHA224 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA224
	KSecAttrPRFHmacAlgSHA224 string
	// KSecAttrPRFHmacAlgSHA256 is use the SHA256 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA256
	KSecAttrPRFHmacAlgSHA256 string
	// KSecAttrPRFHmacAlgSHA384 is use the SHA384 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA384
	KSecAttrPRFHmacAlgSHA384 string
	// KSecAttrPRFHmacAlgSHA512 is use the SHA512 algorithm.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPRFHmacAlgSHA512
	KSecAttrPRFHmacAlgSHA512 string
	// KSecAttrPath is a key whose value is a string indicating the item’s path attribute.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPath
	KSecAttrPath string
	// See: https://developer.apple.com/documentation/Security/kSecAttrPersistantReference
	KSecAttrPersistantReference string
	// See: https://developer.apple.com/documentation/Security/kSecAttrPersistentReference
	KSecAttrPersistentReference string
	// KSecAttrPort is a key whose value indicates the item’s port.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPort
	KSecAttrPort string
	// KSecAttrProtocol is a key whose value indicates the item’s protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocol
	KSecAttrProtocol string
	// KSecAttrProtocolAFP is aFP over TCP.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolAFP
	KSecAttrProtocolAFP string
	// KSecAttrProtocolAppleTalk is aFP over AppleTalk.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolAppleTalk
	KSecAttrProtocolAppleTalk string
	// KSecAttrProtocolDAAP is dAAP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolDAAP
	KSecAttrProtocolDAAP string
	// KSecAttrProtocolEPPC is remote Apple Events.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolEPPC
	KSecAttrProtocolEPPC string
	// KSecAttrProtocolFTP is fTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTP
	KSecAttrProtocolFTP string
	// KSecAttrProtocolFTPAccount is a client side FTP account.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTPAccount
	KSecAttrProtocolFTPAccount string
	// KSecAttrProtocolFTPProxy is fTP proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTPProxy
	KSecAttrProtocolFTPProxy string
	// KSecAttrProtocolFTPS is fTP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolFTPS
	KSecAttrProtocolFTPS string
	// KSecAttrProtocolHTTP is hTTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTP
	KSecAttrProtocolHTTP string
	// KSecAttrProtocolHTTPProxy is hTTP proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTPProxy
	KSecAttrProtocolHTTPProxy string
	// KSecAttrProtocolHTTPS is hTTP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTPS
	KSecAttrProtocolHTTPS string
	// KSecAttrProtocolHTTPSProxy is hTTPS proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolHTTPSProxy
	KSecAttrProtocolHTTPSProxy string
	// KSecAttrProtocolIMAP is iMAP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIMAP
	KSecAttrProtocolIMAP string
	// KSecAttrProtocolIMAPS is iMAP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIMAPS
	KSecAttrProtocolIMAPS string
	// KSecAttrProtocolIPP is iPP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIPP
	KSecAttrProtocolIPP string
	// KSecAttrProtocolIRC is iRC protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIRC
	KSecAttrProtocolIRC string
	// KSecAttrProtocolIRCS is iRC over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolIRCS
	KSecAttrProtocolIRCS string
	// KSecAttrProtocolLDAP is lDAP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolLDAP
	KSecAttrProtocolLDAP string
	// KSecAttrProtocolLDAPS is lDAP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolLDAPS
	KSecAttrProtocolLDAPS string
	// KSecAttrProtocolNNTP is nNTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolNNTP
	KSecAttrProtocolNNTP string
	// KSecAttrProtocolNNTPS is nNTP over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolNNTPS
	KSecAttrProtocolNNTPS string
	// KSecAttrProtocolPOP3 is pOP3 protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolPOP3
	KSecAttrProtocolPOP3 string
	// KSecAttrProtocolPOP3S is pOP3 over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolPOP3S
	KSecAttrProtocolPOP3S string
	// KSecAttrProtocolRTSP is rTSP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolRTSP
	KSecAttrProtocolRTSP string
	// KSecAttrProtocolRTSPProxy is rTSP proxy.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolRTSPProxy
	KSecAttrProtocolRTSPProxy string
	// KSecAttrProtocolSMB is sMB protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSMB
	KSecAttrProtocolSMB string
	// KSecAttrProtocolSMTP is sMTP protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSMTP
	KSecAttrProtocolSMTP string
	// KSecAttrProtocolSOCKS is sOCKS protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSOCKS
	KSecAttrProtocolSOCKS string
	// KSecAttrProtocolSSH is sSH protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolSSH
	KSecAttrProtocolSSH string
	// KSecAttrProtocolTelnet is telnet protocol.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolTelnet
	KSecAttrProtocolTelnet string
	// KSecAttrProtocolTelnetS is telnet over TLS/SSL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrProtocolTelnetS
	KSecAttrProtocolTelnetS string
	// KSecAttrPublicKeyHash is a key whose value indicates the item’s public key hash.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrPublicKeyHash
	KSecAttrPublicKeyHash string
	// KSecAttrRounds is a key whose value indicates the number of rounds to run the pseudorandom function.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrRounds
	KSecAttrRounds string
	// KSecAttrSalt is a key whose value indicates the salt to use for this item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSalt
	KSecAttrSalt string
	// KSecAttrSecurityDomain is a key whose value is a string indicating the item’s security domain.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSecurityDomain
	KSecAttrSecurityDomain string
	// KSecAttrSerialNumber is a key whose value indicates the item’s serial number.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSerialNumber
	KSecAttrSerialNumber string
	// KSecAttrServer is a key whose value is a string indicating the item’s server.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrServer
	KSecAttrServer string
	// KSecAttrService is a key whose value is a string indicating the item’s service.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrService
	KSecAttrService string
	// KSecAttrSubject is a key whose value indicates the item’s subject name.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSubject
	KSecAttrSubject string
	// KSecAttrSubjectKeyID is a key whose value indicates the item’s subject key ID.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSubjectKeyID
	KSecAttrSubjectKeyID string
	// KSecAttrSyncViewHint is a key with a value that’s a string that provides a sync view hint.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSyncViewHint
	KSecAttrSyncViewHint string
	// KSecAttrSynchronizable is a key with a value that’s a string indicating whether the item synchronizes through iCloud.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSynchronizable
	KSecAttrSynchronizable string
	// KSecAttrSynchronizableAny is specifies that both synchronizable and non-synchronizable results should be returned from a query.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrSynchronizableAny
	KSecAttrSynchronizableAny string
	// KSecAttrTokenID is a key whose value indicates that a cryptographic key is in an external store.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrTokenID
	KSecAttrTokenID string
	// KSecAttrTokenIDSecureEnclave is specifies an item should be stored in the device’s Secure Enclave.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrTokenIDSecureEnclave
	KSecAttrTokenIDSecureEnclave string
	// KSecAttrType is a key with a value that indicates the item’s type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecAttrType
	KSecAttrType string
	// KSecBase32Encoding is a base 32 encoding.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecBase32Encoding
	KSecBase32Encoding string
	// KSecBase64Encoding is a base 64 encoding.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecBase64Encoding
	KSecBase64Encoding string
	// KSecCFErrorArchitecture is a key whose value is a string containing the name of the architecture that is causing the problem.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorArchitecture
	KSecCFErrorArchitecture string
	// KSecCFErrorGuestAttributes is a key whose value is a Core Foundation object containing an attribute that is unrecognized or that contains a value of the wrong type.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorGuestAttributes
	KSecCFErrorGuestAttributes string
	// KSecCFErrorInfoPlist is a key whose value is a Core Foundation object identifying the invalid component or key in the dictionary.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorInfoPlist
	KSecCFErrorInfoPlist string
	// KSecCFErrorPath is a key whose value is a URL indicating the subcomponent containing the error.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorPath
	KSecCFErrorPath string
	// KSecCFErrorPattern is a key whose value is a string containing a regular expression that’s part of a resource specification that did not parse correctly.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorPattern
	KSecCFErrorPattern string
	// KSecCFErrorRequirementSyntax is a key whose value is a string containing a compilation error generated when parsing a requirement.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorRequirementSyntax
	KSecCFErrorRequirementSyntax string
	// KSecCFErrorResourceAdded is a key whose value is a URL pointing to the resource on disk that is not included in the signed resources for the code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceAdded
	KSecCFErrorResourceAdded string
	// KSecCFErrorResourceAltered is a key whose value is a URL pointing to the resource on disk that has been altered.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceAltered
	KSecCFErrorResourceAltered string
	// KSecCFErrorResourceMissing is a key whose value is a URL indicating the location of the missing resource as it is specified in the [CodeResources] file.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceMissing
	KSecCFErrorResourceMissing string
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceRecursive
	KSecCFErrorResourceRecursive string
	// KSecCFErrorResourceSeal is a key whose value is a Core Foundation object containing the part of the resource seal that had a problem.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceSeal
	KSecCFErrorResourceSeal string
	// KSecCFErrorResourceSideband is a key whose value is a URL representing a sealed resource with invalid sideband data (resource fork, etc.).
	//
	// See: https://developer.apple.com/documentation/Security/kSecCFErrorResourceSideband
	KSecCFErrorResourceSideband string
	// KSecClass is a dictionary key whose value is the item’s class.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClass
	KSecClass string
	// KSecClassCertificate is the value that indicates a certificate item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassCertificate
	KSecClassCertificate string
	// KSecClassGenericPassword is the value that indicates a generic password item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassGenericPassword
	KSecClassGenericPassword string
	// KSecClassIdentity is the value that indicates an identity item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassIdentity
	KSecClassIdentity string
	// KSecClassInternetPassword is the value that indicates an Internet password item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassInternetPassword
	KSecClassInternetPassword string
	// KSecClassKey is the value that indicates a cryptographic key item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecClassKey
	KSecClassKey string
	// KSecCodeAttributeArchitecture is a key whose value is a string that indicates an architecture, such as `i386` or `x86_64`.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeArchitecture
	KSecCodeAttributeArchitecture string
	// KSecCodeAttributeBundleVersion is a key whose value indicates the bundle version.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeBundleVersion
	KSecCodeAttributeBundleVersion string
	// KSecCodeAttributeSubarchitecture is a key whose value is a string indicating a specific processor type, such as `i686` or `core2`.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeSubarchitecture
	KSecCodeAttributeSubarchitecture string
	// KSecCodeAttributeUniversalFileOffset is a key whose value indicates the offset of a Mach-O specific slice of a universal Mach-O file.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeAttributeUniversalFileOffset
	KSecCodeAttributeUniversalFileOffset string
	// KSecCodeInfoCMS is a key whose value is the CMS cryptographic object that secures the code signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoCMS
	KSecCodeInfoCMS string
	// KSecCodeInfoCdHashes is a key whose value is an array containing the unique binary identifier for every digest algorithm supported in the signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoCdHashes
	KSecCodeInfoCdHashes string
	// KSecCodeInfoCertificates is a key whose value is an array of certificates representing the certificate chain of the signing certificate as seen by the system.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoCertificates
	KSecCodeInfoCertificates string
	// KSecCodeInfoChangedFiles is a key whose value is a list of all files in the code that may have been modified by the process of signing it.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoChangedFiles
	KSecCodeInfoChangedFiles string
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDefaultDesignatedLightweightCodeRequirement
	KSecCodeInfoDefaultDesignatedLightweightCodeRequirement string
	// KSecCodeInfoDesignatedRequirement is a keys whose value is the designated requirement of the code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDesignatedRequirement
	KSecCodeInfoDesignatedRequirement string
	// KSecCodeInfoDigestAlgorithm is a key whose value is a number indicating the cryptographic hash function.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDigestAlgorithm
	KSecCodeInfoDigestAlgorithm string
	// KSecCodeInfoDigestAlgorithms is a key whose value is a list of the kinds of cryptographic hash functions available within the signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoDigestAlgorithms
	KSecCodeInfoDigestAlgorithms string
	// KSecCodeInfoEntitlements is a key whose value represents the embedded entitlement blob of the code, if any.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoEntitlements
	KSecCodeInfoEntitlements string
	// KSecCodeInfoEntitlementsDict is a key whose value is a dictionary of embedded entitlements.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoEntitlementsDict
	KSecCodeInfoEntitlementsDict string
	// KSecCodeInfoFlags is a key whose value indicates the static (on-disk) state of the object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoFlags
	KSecCodeInfoFlags string
	// KSecCodeInfoFormat is a key whose value is a string representing the type and format of the code in a form suitable for display to a knowledgeable user.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoFormat
	KSecCodeInfoFormat string
	// KSecCodeInfoIdentifier is a key whose value is the signing identifier sealed into the signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoIdentifier
	KSecCodeInfoIdentifier string
	// KSecCodeInfoImplicitDesignatedRequirement is a key whose value is the designated requirement (DR) that the system generated—or would have generated—for the code in the absence of an explicitly-declared DR.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoImplicitDesignatedRequirement
	KSecCodeInfoImplicitDesignatedRequirement string
	// KSecCodeInfoMainExecutable is a key whose value is a URL locating the main executable file of the code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoMainExecutable
	KSecCodeInfoMainExecutable string
	// KSecCodeInfoPList is a key whose value is an information dictionary containing the contents of the secured `Info.Plist()` file as seen by Code Signing Services.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoPList
	KSecCodeInfoPList string
	// KSecCodeInfoPlatformIdentifier is a key whose value identifies the operating system release with which the code is associated, if any.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoPlatformIdentifier
	KSecCodeInfoPlatformIdentifier string
	// KSecCodeInfoRequirementData is a key whose value is the internal requirements of the code as a binary blob.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoRequirementData
	KSecCodeInfoRequirementData string
	// KSecCodeInfoRequirements is a key whose value is the internal requirements of the code as a text string in canonical syntax.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoRequirements
	KSecCodeInfoRequirements string
	// KSecCodeInfoRuntimeVersion is a key whose value represents the runtime version.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoRuntimeVersion
	KSecCodeInfoRuntimeVersion string
	// KSecCodeInfoSource is the source of the code signature used for the code object in a format suitable for display.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoSource
	KSecCodeInfoSource string
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoStapledNotarizationTicket
	KSecCodeInfoStapledNotarizationTicket string
	// KSecCodeInfoStatus is a key whose value is the set of code status flags for the running code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoStatus
	KSecCodeInfoStatus string
	// KSecCodeInfoTeamIdentifier is a key whose value is the team identifier.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTeamIdentifier
	KSecCodeInfoTeamIdentifier string
	// KSecCodeInfoTime is a key whose value is the signing date embedded in the code signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTime
	KSecCodeInfoTime string
	// KSecCodeInfoTimestamp is a key whose value indicates the actual signing date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTimestamp
	KSecCodeInfoTimestamp string
	// KSecCodeInfoTrust is a key whose value is the trust object the system uses to evaluate the validity of the code’s signature.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoTrust
	KSecCodeInfoTrust string
	// KSecCodeInfoUnique is a key whose value is a binary number that uniquely identifies static code.
	//
	// See: https://developer.apple.com/documentation/Security/kSecCodeInfoUnique
	KSecCodeInfoUnique string
	// KSecCompressionRatio is the compression ratio.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecCompressionRatio
	KSecCompressionRatio string
	// KSecDecodeTypeAttribute is the encoding used by a decode transform.
	//
	// See: https://developer.apple.com/documentation/Security/kSecDecodeTypeAttribute
	KSecDecodeTypeAttribute string
	// KSecDigestHMACKeyAttribute is the key for HMAC operation.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACKeyAttribute
	KSecDigestHMACKeyAttribute string
	// KSecDigestHMACMD5 is an HMAC using the MD5 digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACMD5
	KSecDigestHMACMD5 string
	// KSecDigestHMACSHA1 is an HMAC using the SHA1 digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACSHA1
	KSecDigestHMACSHA1 string
	// KSecDigestHMACSHA2 is an HMAC using one of the SHA2 digest algorithms.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestHMACSHA2
	KSecDigestHMACSHA2 string
	// KSecDigestLengthAttribute is the digest length.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestLengthAttribute
	KSecDigestLengthAttribute string
	// KSecDigestMD2 is an MD2 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestMD2
	KSecDigestMD2 string
	// KSecDigestMD4 is an MD4 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestMD4
	KSecDigestMD4 string
	// KSecDigestMD5 is an MD5 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestMD5
	KSecDigestMD5 string
	// KSecDigestSHA1 is an SHA1 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestSHA1
	KSecDigestSHA1 string
	// KSecDigestSHA2 is an SHA2 digest.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestSHA2
	KSecDigestSHA2 string
	// KSecDigestTypeAttribute is the digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecDigestTypeAttribute
	KSecDigestTypeAttribute string
	// KSecEncodeLineLengthAttribute is the length of encoded Base32 or Base64 lines.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncodeLineLengthAttribute
	KSecEncodeLineLengthAttribute string
	// KSecEncodeTypeAttribute is the encoding used by an encode transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncodeTypeAttribute
	KSecEncodeTypeAttribute string
	// KSecEncryptKey is the encryption key for the transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncryptKey
	KSecEncryptKey string
	// KSecEncryptionMode is the encryption mode.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecEncryptionMode
	KSecEncryptionMode string
	// KSecGuestAttributeArchitecture is a key whose value is a number representing the CPU type under which the guest code is designed to run.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeArchitecture
	KSecGuestAttributeArchitecture string
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeAudit
	KSecGuestAttributeAudit string
	// KSecGuestAttributeCanonical is a key whose value is the guest code object for that guest.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeCanonical
	KSecGuestAttributeCanonical string
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeDynamicCode
	KSecGuestAttributeDynamicCode string
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeDynamicCodeInfoPlist
	KSecGuestAttributeDynamicCodeInfoPlist string
	// KSecGuestAttributeHash is a key whose value is a data object containing the SHA-1 hash of the code directory.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeHash
	KSecGuestAttributeHash string
	// KSecGuestAttributeMachPort is not implemented.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeMachPort
	KSecGuestAttributeMachPort string
	// KSecGuestAttributePid is a key whose value is an integer of type `pid_t` representing a process ID (PID), usually of the kernel’s guest.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributePid
	KSecGuestAttributePid string
	// KSecGuestAttributeSubarchitecture is a key whose value is a number representing the CPU subtype under which the guest code is designed to run.
	//
	// See: https://developer.apple.com/documentation/Security/kSecGuestAttributeSubarchitecture
	KSecGuestAttributeSubarchitecture string
	// KSecIVKey is the setting for an initialization vector.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecIVKey
	KSecIVKey string
	// KSecIdentityDomainDefault is the system-wide default identity.
	//
	// See: https://developer.apple.com/documentation/Security/kSecIdentityDomainDefault
	KSecIdentityDomainDefault string
	// KSecIdentityDomainKerberosKDC is kerberos Key Distribution Center (KDC) identity.
	//
	// See: https://developer.apple.com/documentation/Security/kSecIdentityDomainKerberosKDC
	KSecIdentityDomainKerberosKDC string
	// KSecImportExportAccess is an initial access control list represented by a [SecAccess] object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportExportAccess
	KSecImportExportAccess string
	// KSecImportExportKeychain is a keychain represented by a SecKeychainRef to be used as the target when importing or exporting.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportExportKeychain
	KSecImportExportKeychain string
	// KSecImportExportPassphrase is a passphrase (represented by a [CFStringRef] object) to be used when exporting to or importing from PKCS#12 format.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportExportPassphrase
	KSecImportExportPassphrase string
	// KSecImportItemCertChain is certificate list.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemCertChain
	KSecImportItemCertChain string
	// KSecImportItemIdentity is identity object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemIdentity
	KSecImportItemIdentity string
	// KSecImportItemKeyID is key ID.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemKeyID
	KSecImportItemKeyID string
	// KSecImportItemLabel is item label.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemLabel
	KSecImportItemLabel string
	// KSecImportItemTrust is trust management object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecImportItemTrust
	KSecImportItemTrust string
	// See: https://developer.apple.com/documentation/Security/kSecImportToMemoryOnly
	KSecImportToMemoryOnly string
	// KSecInputIsAttributeName is the type of input to the transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsAttributeName
	KSecInputIsAttributeName string
	// KSecInputIsDigest is the input is a digest of the original data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsDigest
	KSecInputIsDigest string
	// KSecInputIsPlainText is the input is plain text.
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsPlainText
	KSecInputIsPlainText string
	// KSecInputIsRaw is the input is raw.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecInputIsRaw
	KSecInputIsRaw string
	// KSecKeyAttributeName is the cryptographic key associated with a transform.
	//
	// See: https://developer.apple.com/documentation/Security/kSecKeyAttributeName
	KSecKeyAttributeName string
	// KSecLineLength64 is a line length of 64 bytes.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecLineLength64
	KSecLineLength64 string
	// KSecLineLength76 is a line length of 76 bytes.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecLineLength76
	KSecLineLength76 string
	// KSecMatchCaseInsensitive is a key whose value is a Boolean indicating whether case-insensitive matching is performed.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchCaseInsensitive
	KSecMatchCaseInsensitive string
	// KSecMatchDiacriticInsensitive is a key whose value is a Boolean indicating whether diacritic-insensitive matching is performed.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchDiacriticInsensitive
	KSecMatchDiacriticInsensitive string
	// KSecMatchEmailAddressIfPresent is a key whose value is a string to match against a certificate or identity’s email address.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchEmailAddressIfPresent
	KSecMatchEmailAddressIfPresent string
	// See: https://developer.apple.com/documentation/Security/kSecMatchHostOrSubdomainOfHost
	KSecMatchHostOrSubdomainOfHost string
	// KSecMatchIssuers is a key whose value is a string to match against a certificate or identity’s issuers.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchIssuers
	KSecMatchIssuers string
	// KSecMatchItemList is a key whose value indicates a list of items to search.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchItemList
	KSecMatchItemList string
	// KSecMatchLimit is a key whose value indicates the match limit.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchLimit
	KSecMatchLimit string
	// KSecMatchLimitAll is a value that corresponds to matching an unlimited number of items.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchLimitAll
	KSecMatchLimitAll string
	// KSecMatchLimitOne is a value that corresponds to matching exactly one item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchLimitOne
	KSecMatchLimitOne string
	// KSecMatchPolicy is a key whose value indicates a policy with which a matching certificate or identity must verify.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchPolicy
	KSecMatchPolicy string
	// KSecMatchSearchList is a key whose value indicates a list of items to search.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSearchList
	KSecMatchSearchList string
	// KSecMatchSubjectContains is a key whose value is a string to look for in a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectContains
	KSecMatchSubjectContains string
	// KSecMatchSubjectEndsWith is a key whose value is a string to match against the end of a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectEndsWith
	KSecMatchSubjectEndsWith string
	// KSecMatchSubjectStartsWith is a key whose value is a string to match against the beginning of a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectStartsWith
	KSecMatchSubjectStartsWith string
	// KSecMatchSubjectWholeString is a key whose value is a string to exactly match a certificate or identity’s subject.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchSubjectWholeString
	KSecMatchSubjectWholeString string
	// KSecMatchTrustedOnly is a key whose value is a Boolean indicating whether untrusted certificates should be returned.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchTrustedOnly
	KSecMatchTrustedOnly string
	// KSecMatchValidOnDate is a key whose value indicates the validity date.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchValidOnDate
	KSecMatchValidOnDate string
	// KSecMatchWidthInsensitive is a key whose value is a Boolean indicating whether width-insensitive matching is performed.
	//
	// See: https://developer.apple.com/documentation/Security/kSecMatchWidthInsensitive
	KSecMatchWidthInsensitive string
	// KSecModeCBCKey is cBC mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeCBCKey
	KSecModeCBCKey string
	// KSecModeCFBKey is cFB mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeCFBKey
	KSecModeCFBKey string
	// KSecModeECBKey is eCB mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeECBKey
	KSecModeECBKey string
	// KSecModeNoneKey is no mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeNoneKey
	KSecModeNoneKey string
	// KSecModeOFBKey is oFB mode will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecModeOFBKey
	KSecModeOFBKey string
	// KSecOAEPEncodingParametersAttributeName is the OAEP encoding parameters.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecOAEPEncodingParametersAttributeName
	KSecOAEPEncodingParametersAttributeName string
	// KSecOAEPMGF1DigestAlgorithmAttributeName is the OAEP MGF1 digest algorithm.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecOAEPMGF1DigestAlgorithmAttributeName
	KSecOAEPMGF1DigestAlgorithmAttributeName string
	// KSecOAEPMessageLengthAttributeName is the OAEP message length.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecOAEPMessageLengthAttributeName
	KSecOAEPMessageLengthAttributeName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDADC_CERT_POLICY
	KSecOIDADC_CERT_POLICY string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_CERT_POLICY
	KSecOIDAPPLE_CERT_POLICY string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_CODE_SIGNING
	KSecOIDAPPLE_EKU_CODE_SIGNING string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_CODE_SIGNING_DEV
	KSecOIDAPPLE_EKU_CODE_SIGNING_DEV string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_ICHAT_ENCRYPTION
	KSecOIDAPPLE_EKU_ICHAT_ENCRYPTION string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_ICHAT_SIGNING
	KSecOIDAPPLE_EKU_ICHAT_SIGNING string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_RESOURCE_SIGNING
	KSecOIDAPPLE_EKU_RESOURCE_SIGNING string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EKU_SYSTEM_IDENTITY
	KSecOIDAPPLE_EKU_SYSTEM_IDENTITY string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION
	KSecOIDAPPLE_EXTENSION string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING
	KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING
	KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_APPLE_SIGNING
	KSecOIDAPPLE_EXTENSION_APPLE_SIGNING string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_CODE_SIGNING
	KSecOIDAPPLE_EXTENSION_CODE_SIGNING string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER
	KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE
	KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAuthorityInfoAccess
	KSecOIDAuthorityInfoAccess string
	// See: https://developer.apple.com/documentation/Security/kSecOIDAuthorityKeyIdentifier
	KSecOIDAuthorityKeyIdentifier string
	// See: https://developer.apple.com/documentation/Security/kSecOIDBasicConstraints
	KSecOIDBasicConstraints string
	// See: https://developer.apple.com/documentation/Security/kSecOIDBiometricInfo
	KSecOIDBiometricInfo string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCSSMKeyStruct
	KSecOIDCSSMKeyStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCertIssuer
	KSecOIDCertIssuer string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCertificatePolicies
	KSecOIDCertificatePolicies string
	// See: https://developer.apple.com/documentation/Security/kSecOIDClientAuth
	KSecOIDClientAuth string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCollectiveStateProvinceName
	KSecOIDCollectiveStateProvinceName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCollectiveStreetAddress
	KSecOIDCollectiveStreetAddress string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCommonName
	KSecOIDCommonName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCountryName
	KSecOIDCountryName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCrlDistributionPoints
	KSecOIDCrlDistributionPoints string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCrlNumber
	KSecOIDCrlNumber string
	// See: https://developer.apple.com/documentation/Security/kSecOIDCrlReason
	KSecOIDCrlReason string
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_EMAIL_ENCRYPT
	KSecOIDDOTMAC_CERT_EMAIL_ENCRYPT string
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_EMAIL_SIGN
	KSecOIDDOTMAC_CERT_EMAIL_SIGN string
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_EXTENSION
	KSecOIDDOTMAC_CERT_EXTENSION string
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_IDENTITY
	KSecOIDDOTMAC_CERT_IDENTITY string
	// See: https://developer.apple.com/documentation/Security/kSecOIDDOTMAC_CERT_POLICY
	KSecOIDDOTMAC_CERT_POLICY string
	// See: https://developer.apple.com/documentation/Security/kSecOIDDeltaCrlIndicator
	KSecOIDDeltaCrlIndicator string
	// See: https://developer.apple.com/documentation/Security/kSecOIDDescription
	KSecOIDDescription string
	// See: https://developer.apple.com/documentation/Security/kSecOIDEKU_IPSec
	KSecOIDEKU_IPSec string
	// See: https://developer.apple.com/documentation/Security/kSecOIDEmailAddress
	KSecOIDEmailAddress string
	// See: https://developer.apple.com/documentation/Security/kSecOIDEmailProtection
	KSecOIDEmailProtection string
	// See: https://developer.apple.com/documentation/Security/kSecOIDExtendedKeyUsage
	KSecOIDExtendedKeyUsage string
	// See: https://developer.apple.com/documentation/Security/kSecOIDExtendedKeyUsageAny
	KSecOIDExtendedKeyUsageAny string
	// See: https://developer.apple.com/documentation/Security/kSecOIDExtendedUseCodeSigning
	KSecOIDExtendedUseCodeSigning string
	// See: https://developer.apple.com/documentation/Security/kSecOIDGivenName
	KSecOIDGivenName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDHoldInstructionCode
	KSecOIDHoldInstructionCode string
	// See: https://developer.apple.com/documentation/Security/kSecOIDInvalidityDate
	KSecOIDInvalidityDate string
	// See: https://developer.apple.com/documentation/Security/kSecOIDIssuerAltName
	KSecOIDIssuerAltName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDIssuingDistributionPoint
	KSecOIDIssuingDistributionPoint string
	// See: https://developer.apple.com/documentation/Security/kSecOIDIssuingDistributionPoints
	KSecOIDIssuingDistributionPoints string
	// See: https://developer.apple.com/documentation/Security/kSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH
	KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH string
	// See: https://developer.apple.com/documentation/Security/kSecOIDKERBv5_PKINIT_KP_KDC
	KSecOIDKERBv5_PKINIT_KP_KDC string
	// See: https://developer.apple.com/documentation/Security/kSecOIDKeyUsage
	KSecOIDKeyUsage string
	// See: https://developer.apple.com/documentation/Security/kSecOIDLocalityName
	KSecOIDLocalityName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDMS_NTPrincipalName
	KSecOIDMS_NTPrincipalName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDMicrosoftSGC
	KSecOIDMicrosoftSGC string
	// See: https://developer.apple.com/documentation/Security/kSecOIDNameConstraints
	KSecOIDNameConstraints string
	// See: https://developer.apple.com/documentation/Security/kSecOIDNetscapeCertSequence
	KSecOIDNetscapeCertSequence string
	// See: https://developer.apple.com/documentation/Security/kSecOIDNetscapeCertType
	KSecOIDNetscapeCertType string
	// See: https://developer.apple.com/documentation/Security/kSecOIDNetscapeSGC
	KSecOIDNetscapeSGC string
	// See: https://developer.apple.com/documentation/Security/kSecOIDOCSPSigning
	KSecOIDOCSPSigning string
	// See: https://developer.apple.com/documentation/Security/kSecOIDOrganizationName
	KSecOIDOrganizationName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDOrganizationalUnitName
	KSecOIDOrganizationalUnitName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDPolicyConstraints
	KSecOIDPolicyConstraints string
	// See: https://developer.apple.com/documentation/Security/kSecOIDPolicyMappings
	KSecOIDPolicyMappings string
	// See: https://developer.apple.com/documentation/Security/kSecOIDPrivateKeyUsagePeriod
	KSecOIDPrivateKeyUsagePeriod string
	// See: https://developer.apple.com/documentation/Security/kSecOIDQC_Statements
	KSecOIDQC_Statements string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSRVName
	KSecOIDSRVName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSerialNumber
	KSecOIDSerialNumber string
	// See: https://developer.apple.com/documentation/Security/kSecOIDServerAuth
	KSecOIDServerAuth string
	// See: https://developer.apple.com/documentation/Security/kSecOIDStateProvinceName
	KSecOIDStateProvinceName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDStreetAddress
	KSecOIDStreetAddress string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectAltName
	KSecOIDSubjectAltName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectDirectoryAttributes
	KSecOIDSubjectDirectoryAttributes string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectEmailAddress
	KSecOIDSubjectEmailAddress string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectInfoAccess
	KSecOIDSubjectInfoAccess string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectKeyIdentifier
	KSecOIDSubjectKeyIdentifier string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectPicture
	KSecOIDSubjectPicture string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSubjectSignatureBitmap
	KSecOIDSubjectSignatureBitmap string
	// See: https://developer.apple.com/documentation/Security/kSecOIDSurname
	KSecOIDSurname string
	// See: https://developer.apple.com/documentation/Security/kSecOIDTimeStamping
	KSecOIDTimeStamping string
	// See: https://developer.apple.com/documentation/Security/kSecOIDTitle
	KSecOIDTitle string
	// See: https://developer.apple.com/documentation/Security/kSecOIDUseExemptions
	KSecOIDUseExemptions string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1CertificateIssuerUniqueId
	KSecOIDX509V1CertificateIssuerUniqueId string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1CertificateSubjectUniqueId
	KSecOIDX509V1CertificateSubjectUniqueId string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerName
	KSecOIDX509V1IssuerName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerNameCStruct
	KSecOIDX509V1IssuerNameCStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerNameLDAP
	KSecOIDX509V1IssuerNameLDAP string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1IssuerNameStd
	KSecOIDX509V1IssuerNameStd string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SerialNumber
	KSecOIDX509V1SerialNumber string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1Signature
	KSecOIDX509V1Signature string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureAlgorithm
	KSecOIDX509V1SignatureAlgorithm string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureAlgorithmParameters
	KSecOIDX509V1SignatureAlgorithmParameters string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureAlgorithmTBS
	KSecOIDX509V1SignatureAlgorithmTBS string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureCStruct
	KSecOIDX509V1SignatureCStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SignatureStruct
	KSecOIDX509V1SignatureStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectName
	KSecOIDX509V1SubjectName string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectNameCStruct
	KSecOIDX509V1SubjectNameCStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectNameLDAP
	KSecOIDX509V1SubjectNameLDAP string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectNameStd
	KSecOIDX509V1SubjectNameStd string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKey
	KSecOIDX509V1SubjectPublicKey string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKeyAlgorithm
	KSecOIDX509V1SubjectPublicKeyAlgorithm string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKeyAlgorithmParameters
	KSecOIDX509V1SubjectPublicKeyAlgorithmParameters string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1SubjectPublicKeyCStruct
	KSecOIDX509V1SubjectPublicKeyCStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1ValidityNotAfter
	KSecOIDX509V1ValidityNotAfter string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1ValidityNotBefore
	KSecOIDX509V1ValidityNotBefore string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V1Version
	KSecOIDX509V1Version string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3Certificate
	KSecOIDX509V3Certificate string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateCStruct
	KSecOIDX509V3CertificateCStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionCStruct
	KSecOIDX509V3CertificateExtensionCStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionCritical
	KSecOIDX509V3CertificateExtensionCritical string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionId
	KSecOIDX509V3CertificateExtensionId string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionStruct
	KSecOIDX509V3CertificateExtensionStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionType
	KSecOIDX509V3CertificateExtensionType string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionValue
	KSecOIDX509V3CertificateExtensionValue string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionsCStruct
	KSecOIDX509V3CertificateExtensionsCStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateExtensionsStruct
	KSecOIDX509V3CertificateExtensionsStruct string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3CertificateNumberOfExtensions
	KSecOIDX509V3CertificateNumberOfExtensions string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3SignedCertificate
	KSecOIDX509V3SignedCertificate string
	// See: https://developer.apple.com/documentation/Security/kSecOIDX509V3SignedCertificateCStruct
	KSecOIDX509V3SignedCertificateCStruct string
	// KSecPaddingKey is the kind of padding to use.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingKey
	KSecPaddingKey string
	// KSecPaddingNoneKey is no padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingNoneKey
	KSecPaddingNoneKey string
	// KSecPaddingOAEPKey is pKCS7 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingOAEPKey
	KSecPaddingOAEPKey string
	// KSecPaddingPKCS1Key is pKCS1 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingPKCS1Key
	KSecPaddingPKCS1Key string
	// KSecPaddingPKCS5Key is pKCS5 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingPKCS5Key
	KSecPaddingPKCS5Key string
	// KSecPaddingPKCS7Key is pKCS7 padding will be used when encrypting or decrypting.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecPaddingPKCS7Key
	KSecPaddingPKCS7Key string
	// KSecPolicyAppleCodeSigning is policy for use in evaluating Apple code signing certificates.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleCodeSigning
	KSecPolicyAppleCodeSigning string
	// KSecPolicyAppleEAP is extensible Authentication Protocol. Functionally identical to SSL policy. A separate OID is provided to facilitate per-policy, per-certificate trust settings using the [SecTrust] mechanism.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleEAP
	KSecPolicyAppleEAP string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleEAPClient
	KSecPolicyAppleEAPClient string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleEAPServer
	KSecPolicyAppleEAPServer string
	// KSecPolicyAppleIDValidation is policy for use in evaluating Apple ID certificates.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIDValidation
	KSecPolicyAppleIDValidation string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIPSecClient
	KSecPolicyAppleIPSecClient string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIPSecServer
	KSecPolicyAppleIPSecServer string
	// KSecPolicyAppleIPsec is policy for use in IPsec communication. Functionally identical to SSL policy. A separate OID is provided to facilitate per-policy, per-certificate trust settings using the [SecTrust] mechanism.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleIPsec
	KSecPolicyAppleIPsec string
	// KSecPolicyApplePKINITClient is kerberos Pkinit client certificate validation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePKINITClient
	KSecPolicyApplePKINITClient string
	// KSecPolicyApplePKINITServer is kerberos Pkinit server certificate validation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePKINITServer
	KSecPolicyApplePKINITServer string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePassbookSigning
	KSecPolicyApplePassbookSigning string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyApplePayIssuerEncryption
	KSecPolicyApplePayIssuerEncryption string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleRevocation
	KSecPolicyAppleRevocation string
	// KSecPolicyAppleSMIME is basic X509 plus email address verification and [KeyUsage] enforcement per RFC 2632.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSMIME
	KSecPolicyAppleSMIME string
	// KSecPolicyAppleSSL is basic X509 plus host name verification per RFC 2818.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSSL
	KSecPolicyAppleSSL string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSSLClient
	KSecPolicyAppleSSLClient string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleSSLServer
	KSecPolicyAppleSSLServer string
	// KSecPolicyAppleTimeStamping is policy that causes evaluation of the validity of the time stamp on a signature. This can be used to allow verification that a certificate was valid at the time that something was signed with that certificate even if the certificate is no longer valid.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleTimeStamping
	KSecPolicyAppleTimeStamping string
	// KSecPolicyAppleX509Basic is basic X509-style certificate evaluation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleX509Basic
	KSecPolicyAppleX509Basic string
	// KSecPolicyAppleiChat is policy for use in iChat.
	//
	// Deprecated: Deprecated since macOS 10.9.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyAppleiChat
	KSecPolicyAppleiChat string
	// KSecPolicyClient is if true, indicates this policy should be evaluated against the client certificate. If false, the policy is evaluated against the certificate for the server. Default is false.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyClient
	KSecPolicyClient string
	// KSecPolicyKU_CRLSign is if true, the certificate’s key usage must allow it to be used for signing certificate revocation lists (CRLs).
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_CRLSign
	KSecPolicyKU_CRLSign string
	// KSecPolicyKU_DataEncipherment is if true, the certificate’s key usage must allow it to be used for data encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_DataEncipherment
	KSecPolicyKU_DataEncipherment string
	// KSecPolicyKU_DecipherOnly is if true, the certificate’s key usage must allow it to be used only for decryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_DecipherOnly
	KSecPolicyKU_DecipherOnly string
	// KSecPolicyKU_DigitalSignature is if true, the certificate’s key usage must allow it to be used for signing.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_DigitalSignature
	KSecPolicyKU_DigitalSignature string
	// KSecPolicyKU_EncipherOnly is if true, the certificate’s key usage must allow it to be used only for encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_EncipherOnly
	KSecPolicyKU_EncipherOnly string
	// KSecPolicyKU_KeyAgreement is if true, the certificate’s key usage must allow it to be used for key agreement.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_KeyAgreement
	KSecPolicyKU_KeyAgreement string
	// KSecPolicyKU_KeyCertSign is if true, the certificate’s key usage must allow it to be used for signing certificates.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_KeyCertSign
	KSecPolicyKU_KeyCertSign string
	// KSecPolicyKU_KeyEncipherment is if true, the certificate’s key usage must allow it to be used for key encryption.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_KeyEncipherment
	KSecPolicyKU_KeyEncipherment string
	// KSecPolicyKU_NonRepudiation is if true, the certificate’s key usage must allow it to be used for non-repudiation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyKU_NonRepudiation
	KSecPolicyKU_NonRepudiation string
	// KSecPolicyMacAppStoreReceipt is policy for use in evaluating Mac App Store receipts.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyMacAppStoreReceipt
	KSecPolicyMacAppStoreReceipt string
	// KSecPolicyName is a name ([CFStringRef]) that the certificate must match to satisfy this policy. For SSL/TLS, this specifies the server name which must match the common name of the certificate. For S/MIME, this specifies the RFC 822 email address.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyName
	KSecPolicyName string
	// KSecPolicyOid is the object identifier that defines the policy type ([CFStringRef]). All policies have a value for this key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPolicyOid
	KSecPolicyOid string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyRevocationFlags
	KSecPolicyRevocationFlags string
	// See: https://developer.apple.com/documentation/Security/kSecPolicyTeamIdentifier
	KSecPolicyTeamIdentifier string
	// KSecPrivateKeyAttrs is a key whose value is a dictionary of cryptographic key attributes specific to a private key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPrivateKeyAttrs
	KSecPrivateKeyAttrs string
	// KSecPropertyKeyLabel is a key whose value is the label for a certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyLabel
	KSecPropertyKeyLabel string
	// KSecPropertyKeyLocalizedLabel is a key whose value is the localized label for a certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyLocalizedLabel
	KSecPropertyKeyLocalizedLabel string
	// KSecPropertyKeyType is a key whose value indicates the type of certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyType
	KSecPropertyKeyType string
	// KSecPropertyKeyValue is a key whose value is the value for a certificate property.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyKeyValue
	KSecPropertyKeyValue string
	// KSecPropertyTypeArray is specifies a key whose value is an array.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeArray
	KSecPropertyTypeArray string
	// KSecPropertyTypeData is a key whose value is a data object.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeData
	KSecPropertyTypeData string
	// KSecPropertyTypeDate is specifies a key whose value is a string containing a date (or a string listing the bytes of an invalid date).
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeDate
	KSecPropertyTypeDate string
	// KSecPropertyTypeError is specifies a key whose value is a string containing the reason for a trust evaluation failure.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeError
	KSecPropertyTypeError string
	// KSecPropertyTypeNumber is specifies a key whose value is a number.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeNumber
	KSecPropertyTypeNumber string
	// KSecPropertyTypeSection is a key whose value is a string describing the name of a field in the certificate (`CFSTR("Subject Name")`, for example).
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeSection
	KSecPropertyTypeSection string
	// KSecPropertyTypeString is a key whose value is a string.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeString
	KSecPropertyTypeString string
	// KSecPropertyTypeSuccess is a key whose value is a string describing a trust evaluation success.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeSuccess
	KSecPropertyTypeSuccess string
	// KSecPropertyTypeTitle is specifies a key whose value is a string containing the title (display name) of the certificate.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeTitle
	KSecPropertyTypeTitle string
	// KSecPropertyTypeURL is specifies a key whose value is a URL.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeURL
	KSecPropertyTypeURL string
	// KSecPropertyTypeWarning is a key whose value is a string describing a trust evaluation warning.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPropertyTypeWarning
	KSecPropertyTypeWarning string
	// KSecPublicKeyAttrs is a key whose value is a dictionary of cryptographic key attributes specific to a public key.
	//
	// See: https://developer.apple.com/documentation/Security/kSecPublicKeyAttrs
	KSecPublicKeyAttrs string
	// KSecReturnAttributes is a key whose value is a Boolean indicating whether or not to return item attributes.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnAttributes
	KSecReturnAttributes string
	// KSecReturnData is a key whose value is a Boolean that indicates whether or not to return item data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnData
	KSecReturnData string
	// KSecReturnPersistentRef is a key whose value is a Boolean indicating whether or not to return a persistent reference to an item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnPersistentRef
	KSecReturnPersistentRef string
	// KSecReturnRef is a key whose value is a Boolean indicating whether or not to return a reference to an item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecReturnRef
	KSecReturnRef string
	// KSecSharedPassword is a dictionary key whose value is the shared password.
	//
	// See: https://developer.apple.com/documentation/Security/kSecSharedPassword
	KSecSharedPassword string
	// KSecSignatureAttributeName is the cryptographic signature associated with a transform.
	//
	// See: https://developer.apple.com/documentation/Security/kSecSignatureAttributeName
	KSecSignatureAttributeName string
	// KSecTransformAbortAttributeName is the reason for an abort.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformAbortAttributeName
	KSecTransformAbortAttributeName string
	// KSecTransformAbortOriginatorKey is the key in an error’s `userInfo` dictionary whose value indicates the transform that caused the chain to abort.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformAbortOriginatorKey
	KSecTransformAbortOriginatorKey string
	// KSecTransformActionAttributeNotification is an action that triggers when an attribute is set.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionAttributeNotification
	KSecTransformActionAttributeNotification string
	// KSecTransformActionAttributeValidation is an action that triggers to perform validation of an attribute.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionAttributeValidation
	KSecTransformActionAttributeValidation string
	// KSecTransformActionCanExecute is an action that triggers to verify that all required attributes are either set or connected to another transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionCanExecute
	KSecTransformActionCanExecute string
	// KSecTransformActionExternalizeExtraData is an action that triggers after data is stored.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionExternalizeExtraData
	KSecTransformActionExternalizeExtraData string
	// KSecTransformActionFinalize is an action that triggers just before deleting a custom transform to enable custom cleanup operations.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionFinalize
	KSecTransformActionFinalize string
	// KSecTransformActionInternalizeExtraData is an action that triggers after attributes are read into a transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionInternalizeExtraData
	KSecTransformActionInternalizeExtraData string
	// KSecTransformActionProcessData is an action that triggers to process the data of an attribute.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionProcessData
	KSecTransformActionProcessData string
	// KSecTransformActionStartingExecution is an action that triggers just before starting execution of a custom transform.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformActionStartingExecution
	KSecTransformActionStartingExecution string
	// KSecTransformDebugAttributeName is a write stream that should receive debug data.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformDebugAttributeName
	KSecTransformDebugAttributeName string
	// KSecTransformErrorDomain is the domain of any error object created by a transform on failure.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformErrorDomain
	KSecTransformErrorDomain string
	// KSecTransformInputAttributeName is the input to a transform.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformInputAttributeName
	KSecTransformInputAttributeName string
	// KSecTransformOutputAttributeName is the output of a transform.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformOutputAttributeName
	KSecTransformOutputAttributeName string
	// KSecTransformPreviousErrorKey is the key in an error’s `userInfo` dictionary whose value specifies the previous error when multiple errors occur during transform evaluation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformPreviousErrorKey
	KSecTransformPreviousErrorKey string
	// KSecTransformTransformName is the name of a transform.
	//
	// Deprecated: Deprecated since macOS 12.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecTransformTransformName
	KSecTransformTransformName string
	// KSecTrustCertificateTransparency is a key whose value is a Boolean used to indicate Certificate Transparency.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustCertificateTransparency
	KSecTrustCertificateTransparency string
	// KSecTrustCertificateTransparencyWhiteList is a key whose value is a Boolean used to indicate the chain satisfies Certificate Transparency by being on the allow list.
	//
	// Deprecated: Deprecated since macOS 10.13.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustCertificateTransparencyWhiteList
	KSecTrustCertificateTransparencyWhiteList string
	// KSecTrustEvaluationDate is a key whose value indicates the time that the trust evaluation took place.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustEvaluationDate
	KSecTrustEvaluationDate string
	// KSecTrustExtendedValidation is a key whose value is a Boolean used to indicate Extended Validation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustExtendedValidation
	KSecTrustExtendedValidation string
	// KSecTrustOrganizationName is a key whose value is the organization name field of the subject of the leaf certificate.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustOrganizationName
	KSecTrustOrganizationName string
	// See: https://developer.apple.com/documentation/Security/kSecTrustQCStatements
	KSecTrustQCStatements string
	// See: https://developer.apple.com/documentation/Security/kSecTrustQWACValidation
	KSecTrustQWACValidation string
	// KSecTrustResultValue is a key whose value represents the trust evaluation result.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustResultValue
	KSecTrustResultValue string
	// KSecTrustRevocationChecked is a key whose value indicates the outcome of revocation checking during trust evaluation.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustRevocationChecked
	KSecTrustRevocationChecked string
	// KSecTrustRevocationValidUntilDate is a key whose value indicates the earliest date at which revocation information becomes stale.
	//
	// See: https://developer.apple.com/documentation/Security/kSecTrustRevocationValidUntilDate
	KSecTrustRevocationValidUntilDate string
	// KSecUseAuthenticationContext is a key whose value indicates a local authentication context to use.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationContext
	KSecUseAuthenticationContext string
	// KSecUseAuthenticationUI is a key whose value indicates whether the user is prompted for authentication.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUI
	KSecUseAuthenticationUI string
	// KSecUseAuthenticationUIAllow is a value that indicates user authentication is allowed.
	//
	// Deprecated: Deprecated since macOS 11.0. Instead of kSecUseAuthenticationUI, use kSecUseAuthenticationContext and set LAContext.interactionNotAllowed property
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUIAllow
	KSecUseAuthenticationUIAllow string
	// KSecUseAuthenticationUIFail is a value that indicates user authentication is disallowed.
	//
	// Deprecated: Deprecated since macOS 11.0. Instead of kSecUseAuthenticationUI, use kSecUseAuthenticationContext and set LAContext.interactionNotAllowed property
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUIFail
	KSecUseAuthenticationUIFail string
	// KSecUseAuthenticationUISkip is a value that indicates items requiring user authentication should be skipped.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseAuthenticationUISkip
	KSecUseAuthenticationUISkip string
	// KSecUseDataProtectionKeychain is a key whose value indicates whether to treat macOS keychain items like iOS keychain items.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseDataProtectionKeychain
	KSecUseDataProtectionKeychain string
	// KSecUseItemList is a key whose value is an array of items to search.
	//
	// Deprecated: Not implemented on this platform
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseItemList
	KSecUseItemList string
	// KSecUseKeychain is a key whose value is a keychain to operate on.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseKeychain
	KSecUseKeychain string
	// KSecUseNoAuthenticationUI is a key whose value is a Boolean indicating whether to disallow UI authentication.
	//
	// Deprecated: Deprecated since macOS 10.11. Use the key [kSecUseAuthenticationUI](<https://developer.apple.com/documentation/Security/kSecUseAuthenticationUI>) with value [kSecUseAuthenticationUIFail](<https://developer.apple.com/documentation/Security/kSecUseAuthenticationUIFail>) instead.
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseNoAuthenticationUI
	KSecUseNoAuthenticationUI string
	// KSecUseOperationPrompt is a key whose value is an operation prompt.
	//
	// Deprecated: Deprecated since macOS 11.0. Use kSecUseAuthenticationContext and set LAContext.localizedReason property
	//
	// See: https://developer.apple.com/documentation/Security/kSecUseOperationPrompt
	KSecUseOperationPrompt string
	// KSecValueData is a key whose value is the item’s data.
	//
	// See: https://developer.apple.com/documentation/Security/kSecValueData
	KSecValueData string
	// KSecValuePersistentRef is a key whose value is a persistent reference to the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecValuePersistentRef
	KSecValuePersistentRef string
	// KSecValueRef is a key whose value is a reference to the item.
	//
	// See: https://developer.apple.com/documentation/Security/kSecValueRef
	KSecValueRef string
	// KSecZLibEncoding is a compressed encoding.
	//
	// Deprecated: Deprecated since macOS 13.0. SecTransform is no longer supported
	//
	// See: https://developer.apple.com/documentation/Security/kSecZLibEncoding
	KSecZLibEncoding string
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
		CSSMOID_ADC_CERT_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_CA_ISSUERS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_CA_ISSUERS = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_CA_REPOSITORY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_CA_REPOSITORY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_OCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_OCSP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AD_TIME_STAMPING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AD_TIME_STAMPING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_EPHEM"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_EPHEM = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_EPHEM_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_EPHEM_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID1_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID1_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID2_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID2_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_HYBRID_ONEFLOW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_HYBRID_ONEFLOW = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_ONE_FLOW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_ONE_FLOW = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_ONE_FLOW_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_ONE_FLOW_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_PUB_NUMBER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_PUB_NUMBER = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_STATIC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_STATIC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_DH_STATIC_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_DH_STATIC_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV1_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV1_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ANSI_MQV2_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ANSI_MQV2_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLEID_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLEID_CERT_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLEID_SHARING_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLEID_SHARING_CERT_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_ASC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_ASC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_CERT_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_ECDSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_ECDSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_CODE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_CODE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_CODE_SIGNING_DEV"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_CODE_SIGNING_DEV = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_ICHAT_ENCRYPTION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_ICHAT_ENCRYPTION = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_ICHAT_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_ICHAT_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_PASSBOOK_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_PASSBOOK_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_PROFILE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_QA_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_QA_PROFILE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_RESOURCE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_RESOURCE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EKU_SYSTEM_IDENTITY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EKU_SYSTEM_IDENTITY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_AAI_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_AAI_INTERMEDIATE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ADC_APPLE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ADC_APPLE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ADC_DEV_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ADC_DEV_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_APPLEID_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_APPLEID_INTERMEDIATE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_APPLEID_SHARING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_APPLEID_SHARING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_APPLE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_APPLE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_CODE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_CODE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_DEVELOPER_AUTHENTICATION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_DEVELOPER_AUTHENTICATION = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ESCROW_SERVICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ESCROW_SERVICE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_INTERMEDIATE_MARKER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_INTERMEDIATE_MARKER = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_ITMS_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_ITMS_INTERMEDIATE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_MACAPPSTORE_RECEIPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_MACAPPSTORE_RECEIPT = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_PASSBOOK_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_PASSBOOK_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_PROVISIONING_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_PROVISIONING_PROFILE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_SERVER_AUTHENTICATION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_SERVER_AUTHENTICATION = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_SYSINT2_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_SYSINT2_INTERMEDIATE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_EXTENSION_WWDR_INTERMEDIATE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_EXTENSION_WWDR_INTERMEDIATE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEED"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEED = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEEDEXP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEEDEXP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEE_MD5"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEE_MD5 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_FEE_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_FEE_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_ISIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_ISIGN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_APPLEID_SHARING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_APPLEID_SHARING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_CODE_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_CODE_SIGN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_CODE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_CODE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_CSR_GEN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_CSR_GEN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_EAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_EAP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_ESCROW_SERVICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_ESCROW_SERVICE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_ICHAT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_ICHAT = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_IP_SEC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_IP_SEC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_LOCAL_CERT_GEN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_LOCAL_CERT_GEN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_MACAPPSTORE_RECEIPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_MACAPPSTORE_RECEIPT = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_MOBILE_STORE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_MOBILE_STORE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PACKAGE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PACKAGE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PASSBOOK_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PASSBOOK_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PCS_ESCROW_SERVICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PCS_ESCROW_SERVICE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PKINIT_CLIENT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PKINIT_CLIENT = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PKINIT_SERVER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PKINIT_SERVER = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PROFILE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_PROVISIONING_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_PROVISIONING_PROFILE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_QA_PROFILE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_QA_PROFILE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_RESOURCE_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_RESOURCE_SIGN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_REVOCATION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_REVOCATION = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_REVOCATION_CRL"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_REVOCATION_CRL = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_REVOCATION_OCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_REVOCATION_OCSP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_SMIME"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_SMIME = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_SSL"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_SSL = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_SW_UPDATE_SIGNING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_SW_UPDATE_SIGNING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_TEST_MOBILE_STORE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_TEST_MOBILE_STORE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_TP_TIMESTAMPING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_TP_TIMESTAMPING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_APPLE_X509_BASIC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_APPLE_X509_BASIC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AliasedEntryName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AliasedEntryName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AuthorityInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AuthorityInfoAccess = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AuthorityKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AuthorityKeyIdentifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_AuthorityRevocationList"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_AuthorityRevocationList = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_BasicConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_BasicConstraints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_BiometricInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_BiometricInfo = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_BusinessCategory"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_BusinessCategory = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CACertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CACertificate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CSSMKeyStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CSSMKeyStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CertIssuer"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CertIssuer = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Certicom"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Certicom = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CerticomEllCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CerticomEllCurve = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CertificatePolicies"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CertificatePolicies = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CertificateRevocationList"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CertificateRevocationList = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ChallengePassword"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ChallengePassword = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ClientAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ClientAuth = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveFacsimileTelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveFacsimileTelephoneNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveInternationalISDNNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveInternationalISDNNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveOrganizationName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveOrganizationName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveOrganizationalUnitName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveOrganizationalUnitName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePhysicalDeliveryOfficeName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePhysicalDeliveryOfficeName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePostOfficeBox"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePostOfficeBox = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePostalAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePostalAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectivePostalCode"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectivePostalCode = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveStateProvinceName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveStateProvinceName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveStreetAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveStreetAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveTelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveTelephoneNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveTelexNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveTelexNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CollectiveTelexTerminalIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CollectiveTelexTerminalIdentifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CommonName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CommonName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ContentType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ContentType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CounterSignature"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CounterSignature = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CountryName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CountryName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrlDistributionPoints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrlDistributionPoints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrlNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrlNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrlReason"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrlReason = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_CrossCertificatePair"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_CrossCertificatePair = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DES_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DES_CBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DH = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DNQualifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DNQualifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_EMAIL_ENCRYPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_EMAIL_ENCRYPT = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_EMAIL_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_EMAIL_SIGN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_EXTENSION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_EXTENSION = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_IDENTITY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_IDENTITY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_FETCH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_FETCH = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_LIST"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_LIST = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_REMOVE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_REMOVE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_STORE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_ARCHIVE_STORE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_EMAIL_ENCRYPT"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_EMAIL_ENCRYPT = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_EMAIL_SIGN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_EMAIL_SIGN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_IDENTITY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_IDENTITY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_SHARED_SERVICES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_SHARED_SERVICES = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_ASYNC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_ASYNC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_HOSTNAME"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_HOSTNAME = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_IS_PENDING"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_IS_PENDING = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_PASSWORD"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_PASSWORD = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_RENEW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_RENEW = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DOTMAC_CERT_REQ_VALUE_USERNAME"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DOTMAC_CERT_REQ_VALUE_USERNAME = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DSA_CMS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DSA_CMS = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DSA_JDK"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DSA_JDK = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DeltaCrlIndicator"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DeltaCrlIndicator = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Description"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Description = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DestinationIndicator"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DestinationIndicator = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DistinguishedName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DistinguishedName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_DomainComponent"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_DomainComponent = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA224"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA224 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA256"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA256 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA384"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA384 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSHA512"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSHA512 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ECDSA_WithSpecified"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ECDSA_WithSpecified = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EKU_IPSec"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EKU_IPSec = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_COMPLIANCE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_COMPLIANCE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_LIMIT_VALUE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_LIMIT_VALUE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_RETENTION"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_RETENTION = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ETSI_QCS_QC_SSCD"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ETSI_QCS_QC_SSCD = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EmailAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EmailAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EmailProtection"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EmailProtection = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_EnhancedSearchGuide"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_EnhancedSearchGuide = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedCertificateAttributes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedCertificateAttributes = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedKeyUsage = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedKeyUsageAny"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedKeyUsageAny = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ExtendedUseCodeSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ExtendedUseCodeSigning = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_FacsimileTelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_FacsimileTelephoneNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_GenerationQualifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_GenerationQualifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_GivenName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_GivenName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_HoldInstructionCode"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_HoldInstructionCode = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_HouseIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_HouseIdentifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_InhibitAnyPolicy"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_InhibitAnyPolicy = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Initials"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Initials = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_InternationalISDNNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_InternationalISDNNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_InvalidityDate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_InvalidityDate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_IssuerAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_IssuerAltName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_IssuingDistributionPoint"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_IssuingDistributionPoint = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_IssuingDistributionPoints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_IssuingDistributionPoints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_AUTH_DATA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_AUTH_DATA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_DH_KEY_DATA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_DH_KEY_DATA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_KP_CLIENT_AUTH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_KP_CLIENT_AUTH = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_KP_KDC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_KP_KDC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KERBv5_PKINIT_RKEY_DATA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KERBv5_PKINIT_RKEY_DATA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KeyUsage = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_KnowledgeInformation"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_KnowledgeInformation = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_LocalityName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_LocalityName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MACAPPSTORE_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MACAPPSTORE_CERT_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MACAPPSTORE_RECEIPT_CERT_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MACAPPSTORE_RECEIPT_CERT_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD2WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD2WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD4 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD4WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD4WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD5"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD5 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MD5WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MD5WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MOBILE_STORE_SIGNING_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MOBILE_STORE_SIGNING_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Member"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Member = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MessageDigest"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MessageDigest = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_MicrosoftSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_MicrosoftSGC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Name"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Name = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NameConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NameConstraints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NetscapeCertSequence"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NetscapeCertSequence = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NetscapeCertType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NetscapeCertType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_NetscapeSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_NetscapeSGC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OAEP_ID_PSPECIFIED"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OAEP_ID_PSPECIFIED = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OAEP_MGF1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OAEP_MGF1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OCSPSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OCSPSigning = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OID_QCS_SYNTAX_V1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OID_QCS_SYNTAX_V1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OID_QCS_SYNTAX_V2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OID_QCS_SYNTAX_V2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ObjectClass"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ObjectClass = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OrganizationName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OrganizationName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_OrganizationalUnitName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_OrganizationalUnitName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Owner"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Owner = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_COUNTRY_CITIZEN"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_COUNTRY_CITIZEN = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_COUNTRY_RESIDENCE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_COUNTRY_RESIDENCE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_DATE_OF_BIRTH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_DATE_OF_BIRTH = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_GENDER"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_GENDER = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PDA_PLACE_OF_BIRTH"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PDA_PLACE_OF_BIRTH = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_certBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_certBag = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_crlBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_crlBag = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_keyBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_keyBag = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd128BitRC2CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd128BitRC2CBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd128BitRC4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd128BitRC4 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd2Key3DESCBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd2Key3DESCBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd3Key3DESCBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd3Key3DESCBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbeWithSHAAnd40BitRC4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbeWithSHAAnd40BitRC4 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_pbewithSHAAnd40BitRC2CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_pbewithSHAAnd40BitRC2CBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_safeContentsBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_safeContentsBag = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_secretBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_secretBag = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS12_shroudedKeyBag"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS12_shroudedKeyBag = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS3"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS3 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_DES_EDE3_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_DES_EDE3_CBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_DIGEST_ALG"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_DIGEST_ALG = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_ENCRYPT_ALG"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_ENCRYPT_ALG = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_HMAC_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_HMAC_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_PBES2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_PBES2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_PBKDF2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_PBKDF2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_PBMAC1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_PBMAC1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_RC2_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_RC2_CBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_RC5_CBC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_RC5_CBC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD2AndDES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD2AndDES = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD2AndRC2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD2AndRC2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD5AndDES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD5AndDES = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithMD5AndRC2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithMD5AndRC2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithSHA1AndDES"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithSHA1AndDES = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS5_pbeWithSHA1AndRC2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS5_pbeWithSHA1AndRC2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_Data"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_Data = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_DataWithAttributes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_DataWithAttributes = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_DigestedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_DigestedData = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_EncryptedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_EncryptedData = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_EncryptedPrivateKeyInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_EncryptedPrivateKeyInfo = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_EnvelopedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_EnvelopedData = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_SignedAndEnvelopedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_SignedAndEnvelopedData = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS7_SignedData"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS7_SignedData = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_CertTypes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_CertTypes = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_CrlTypes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_CrlTypes = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_FriendlyName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_FriendlyName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_Id_Ct_TSTInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_Id_Ct_TSTInfo = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_LocalKeyId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_LocalKeyId = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_SdsiCertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_SdsiCertificate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_TimeStampToken"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_TimeStampToken = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_X509Certificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_X509Certificate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKCS9_X509Crl"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKCS9_X509Crl = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_ARCHIVE_CUTOFF"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_ARCHIVE_CUTOFF = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_BASIC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_BASIC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_CRL"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_CRL = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_NOCHECK"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_NOCHECK = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_NONCE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_NONCE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_RESPONSE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_RESPONSE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PKIX_OCSP_SERVICE_LOCATOR"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PKIX_OCSP_SERVICE_LOCATOR = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PhysicalDeliveryOfficeName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PhysicalDeliveryOfficeName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PolicyConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PolicyConstraints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PolicyMappings"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PolicyMappings = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PostOfficeBox"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PostOfficeBox = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PostalAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PostalAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PostalCode"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PostalCode = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PreferredDeliveryMethod"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PreferredDeliveryMethod = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PresentationAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PresentationAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_PrivateKeyUsagePeriod"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_PrivateKeyUsagePeriod = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ProtocolInformation"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ProtocolInformation = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_QC_Statements"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_QC_Statements = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_QT_CPS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_QT_CPS = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_QT_UNOTICE"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_QT_UNOTICE = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RSAWithOAEP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RSAWithOAEP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RegisteredAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RegisteredAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_RoleOccupant"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_RoleOccupant = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithDSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithDSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithDSA_CMS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithDSA_CMS = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithDSA_JDK"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithDSA_JDK = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA1WithRSA_OIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA1WithRSA_OIW = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA224"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA224 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA224WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA224WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA256"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA256 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA256WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA256WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA384"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA384 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA384WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA384WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA512"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA512 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SHA512WithRSA"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SHA512WithRSA = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SearchGuide"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SearchGuide = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SeeAlso"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SeeAlso = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SerialNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SerialNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ServerAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ServerAuth = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SigningTime"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SigningTime = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_StateProvinceName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_StateProvinceName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_StreetAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_StreetAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectAltName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectDirectoryAttributes"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectDirectoryAttributes = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectEmailAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectEmailAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectInfoAccess = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectKeyIdentifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectPicture"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectPicture = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SubjectSignatureBitmap"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SubjectSignatureBitmap = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_SupportedApplicationContext"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_SupportedApplicationContext = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Surname"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Surname = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TEST_MOBILE_STORE_SIGNING_POLICY"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TEST_MOBILE_STORE_SIGNING_POLICY = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TelephoneNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TelephoneNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TelexNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TelexNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TelexTerminalIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TelexTerminalIdentifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_TimeStamping"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_TimeStamping = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_Title"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_Title = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UniqueIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UniqueIdentifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UniqueMember"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UniqueMember = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UnstructuredAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UnstructuredAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UnstructuredName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UnstructuredName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UseExemptions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UseExemptions = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UserCertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UserCertificate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UserID"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UserID = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_UserPassword"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_UserPassword = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLIssuerNameCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLIssuerNameCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLIssuerNameLDAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLIssuerNameLDAP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLIssuerStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLIssuerStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLNextUpdate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLNextUpdate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLNumberOfRevokedCertEntries"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLNumberOfRevokedCertEntries = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedCertificatesCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedCertificatesCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedCertificatesStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedCertificatesStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntryCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntryCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntryRevocationDate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntryRevocationDate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntrySerialNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntrySerialNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLRevokedEntryStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLRevokedEntryStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CRLThisUpdate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CRLThisUpdate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CertificateIssuerUniqueId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CertificateIssuerUniqueId = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1CertificateSubjectUniqueId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1CertificateSubjectUniqueId = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerNameCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerNameCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerNameLDAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerNameLDAP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1IssuerNameStd"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1IssuerNameStd = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SerialNumber"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SerialNumber = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1Signature"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1Signature = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureAlgorithm"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureAlgorithm = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureAlgorithmParameters"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureAlgorithmParameters = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureAlgorithmTBS"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureAlgorithmTBS = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SignatureStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SignatureStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectNameCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectNameCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectNameLDAP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectNameLDAP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectNameStd"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectNameStd = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKey"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKey = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKeyAlgorithm"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKeyAlgorithm = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKeyAlgorithmParameters"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKeyAlgorithmParameters = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1SubjectPublicKeyCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1SubjectPublicKeyCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1ValidityNotAfter"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1ValidityNotAfter = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1ValidityNotBefore"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1ValidityNotBefore = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V1Version"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V1Version = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLAllExtensionsCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLAllExtensionsCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLAllExtensionsStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLAllExtensionsStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLExtensionCritical"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLExtensionCritical = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLExtensionId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLExtensionId = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLExtensionType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLExtensionType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLNumberOfExtensions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLNumberOfExtensions = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryAllExtensionsCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryAllExtensionsCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryAllExtensionsStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryAllExtensionsStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionCritical"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionCritical = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionId = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryExtensionValue"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryExtensionValue = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntryNumberOfExtensions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntryNumberOfExtensions = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntrySingleExtensionCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntrySingleExtensionCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLRevokedEntrySingleExtensionStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLRevokedEntrySingleExtensionStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSignedCrlCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSignedCrlCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSignedCrlStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSignedCrlStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSingleExtensionCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSingleExtensionCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLSingleExtensionStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLSingleExtensionStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLTbsCertListCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLTbsCertListCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLTbsCertListStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLTbsCertListStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V2CRLVersion"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V2CRLVersion = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3Certificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3Certificate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionCritical"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionCritical = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionId = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionValue"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionValue = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionsCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionsCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateExtensionsStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateExtensionsStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3CertificateNumberOfExtensions"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3CertificateNumberOfExtensions = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3SignedCertificate"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3SignedCertificate = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X509V3SignedCertificateCStruct"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X509V3SignedCertificateCStruct = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_C_TwoCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_C_TwoCurve = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_EllCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_EllCurve = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_FieldType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_FieldType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_PrimeCurve"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_PrimeCurve = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_PubKeyType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_PubKeyType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X9_62_SigType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X9_62_SigType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_X_121Address"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_X_121Address = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_ecPublicKey"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_ecPublicKey = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp112r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp112r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp112r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp112r2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp128r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp128r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp128r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp128r2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp160k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp160k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp160r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp160r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp160r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp160r2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp192k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp192k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp192r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp192r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp224k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp224k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp224r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp224r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp256k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp256k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp256r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp256r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp384r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp384r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_secp521r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_secp521r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect113r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect113r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect113r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect113r2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect131r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect131r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect131r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect131r2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect163k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect163k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect163r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect163r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect163r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect163r2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect193r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect193r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect193r2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect193r2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect233k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect233k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect233r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect233r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect239k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect239k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect283k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect283k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect283r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect283r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect409k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect409k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect409r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect409r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect571k1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect571k1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "CSSMOID_sect571r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		CSSMOID_sect571r1 = unsafe.Pointer(ptr)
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
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCMSEncoderDigestAlgorithmSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kCMSEncoderDigestAlgorithmSHA256"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KCMSEncoderDigestAlgorithmSHA256 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_3DES_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_3DES_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_ATSv1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_ATSv1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_ATSv1_noPFS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_ATSv1_noPFS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_RC4_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_RC4_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_TLSv1_3DES_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_TLSv1_3DES_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_TLSv1_RC4_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_TLSv1_RC4_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_TLSv1_fallback"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_TLSv1_fallback = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_anonymous"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_anonymous = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_default"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_default = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_legacy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_legacy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_legacy_DHE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_legacy_DHE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSSLSessionConfig_standard"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSSLSessionConfig_standard = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationAny"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationAny = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationChangeACL"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationChangeACL = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationChangeOwner"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationChangeOwner = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationDecrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationDecrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationDelete"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationDelete = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationDerive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationDerive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationEncrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationEncrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationExportClear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationExportClear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationExportWrapped"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationExportWrapped = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationGenKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationGenKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationImportClear"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationImportClear = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationImportWrapped"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationImportWrapped = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationIntegrity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationIntegrity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainCreate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainCreate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainDelete"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainDelete = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemDelete"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemDelete = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemInsert"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemInsert = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemModify"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemModify = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationKeychainItemRead"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationKeychainItemRead = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationLogin"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationLogin = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationMAC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationMAC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationPartitionID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecACLAuthorizationPartitionID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecACLAuthorizationSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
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
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessControl"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessControl = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessGroup"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessGroup = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessGroupToken"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessGroupToken = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessible"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessible = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAfterFirstUnlock"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAfterFirstUnlock = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAfterFirstUnlockThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAfterFirstUnlockThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAlways"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAlways = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleAlwaysThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleAlwaysThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleWhenPasscodeSetThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleWhenPasscodeSetThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleWhenUnlocked"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleWhenUnlocked = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccessibleWhenUnlockedThisDeviceOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccessibleWhenUnlockedThisDeviceOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAccount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAccount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrApplicationLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrApplicationLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrApplicationTag"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrApplicationTag = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeDPA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeDPA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeDefault"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeDefault = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeHTMLForm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeHTMLForm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeHTTPBasic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeHTTPBasic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeHTTPDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeHTTPDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeMSN"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeMSN = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeNTLM"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeNTLM = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrAuthenticationTypeRPA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrAuthenticationTypeRPA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanDecrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanDecrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanDerive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanDerive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanEncrypt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanEncrypt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanSign = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanUnwrap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanUnwrap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanVerify"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanVerify = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCanWrap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCanWrap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCertificateEncoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCertificateEncoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCertificateType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCertificateType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrComment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrComment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCreationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCreationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrCreator"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrCreator = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrEffectiveKeySize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrEffectiveKeySize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrGeneric"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrGeneric = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsExtractable"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsExtractable = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsInvisible"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsInvisible = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsNegative"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsNegative = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsPermanent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsPermanent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIsSensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIsSensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrIssuer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrIssuer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClass"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClass = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClassPrivate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClassPrivate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClassPublic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClassPublic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyClassSymmetric"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyClassSymmetric = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeySizeInBits"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeySizeInBits = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyType3DES"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyType3DES = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeAES"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeAES = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeCAST"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeCAST = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeDES"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeDES = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeDSA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeDSA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeEC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeEC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeECDSA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeECDSA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeECSECPrimeRandom"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeECSECPrimeRandom = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeRC2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeRC2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeRC4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeRC4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrKeyTypeRSA"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrKeyTypeRSA = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrModificationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrModificationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRF"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRF = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA224"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA224 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA256"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA256 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA384"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA384 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPRFHmacAlgSHA512"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPRFHmacAlgSHA512 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPath"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPath = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPersistantReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPersistantReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPersistentReference"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPersistentReference = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPort"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPort = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocol"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocol = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolAFP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolAFP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolAppleTalk"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolAppleTalk = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolDAAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolDAAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolEPPC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolEPPC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTPAccount"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTPAccount = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTPProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTPProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolFTPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolFTPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTPProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTPProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolHTTPSProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolHTTPSProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIMAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIMAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIMAPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIMAPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIPP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIPP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIRC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIRC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolIRCS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolIRCS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolLDAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolLDAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolLDAPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolLDAPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolNNTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolNNTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolNNTPS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolNNTPS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolPOP3"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolPOP3 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolPOP3S"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolPOP3S = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolRTSP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolRTSP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolRTSPProxy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolRTSPProxy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSMB"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSMB = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSMTP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSMTP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSOCKS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSOCKS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolSSH"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolSSH = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolTelnet"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolTelnet = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrProtocolTelnetS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrProtocolTelnetS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrPublicKeyHash"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrPublicKeyHash = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrRounds"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrRounds = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSalt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSalt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSecurityDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSecurityDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrService"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrService = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSubject"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSubject = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSubjectKeyID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSubjectKeyID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSyncViewHint"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSyncViewHint = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSynchronizable"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSynchronizable = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrSynchronizableAny"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrSynchronizableAny = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrTokenID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrTokenID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrTokenIDSecureEnclave"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrTokenIDSecureEnclave = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecAttrType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecAttrType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecBase32Encoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecBase32Encoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecBase64Encoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecBase64Encoding = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorArchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorArchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorGuestAttributes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorGuestAttributes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorInfoPlist"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorInfoPlist = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorPath"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorPath = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorPattern"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorPattern = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorRequirementSyntax"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorRequirementSyntax = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceAdded"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceAdded = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceAltered"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceAltered = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceMissing"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceMissing = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceRecursive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceRecursive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceSeal"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceSeal = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCFErrorResourceSideband"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCFErrorResourceSideband = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClass"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClass = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassCertificate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassCertificate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassGenericPassword"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassGenericPassword = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassIdentity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassIdentity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassInternetPassword"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassInternetPassword = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecClassKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecClassKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeArchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeArchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeBundleVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeBundleVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeSubarchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeSubarchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeAttributeUniversalFileOffset"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeAttributeUniversalFileOffset = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoCMS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoCMS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoCdHashes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoCdHashes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoCertificates"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoCertificates = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoChangedFiles"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoChangedFiles = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDefaultDesignatedLightweightCodeRequirement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDefaultDesignatedLightweightCodeRequirement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDesignatedRequirement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDesignatedRequirement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDigestAlgorithm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDigestAlgorithm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoDigestAlgorithms"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoDigestAlgorithms = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoEntitlements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoEntitlements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoEntitlementsDict"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoEntitlementsDict = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoFlags"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoFlags = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoFormat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoFormat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoImplicitDesignatedRequirement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoImplicitDesignatedRequirement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoMainExecutable"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoMainExecutable = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoPList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoPList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoPlatformIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoPlatformIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoRequirementData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoRequirementData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoRequirements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoRequirements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoRuntimeVersion"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoRuntimeVersion = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoSource"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoSource = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoStapledNotarizationTicket"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoStapledNotarizationTicket = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoStatus"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoStatus = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTeamIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTeamIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTime"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTime = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTimestamp"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTimestamp = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoTrust"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoTrust = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCodeInfoUnique"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCodeInfoUnique = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecCompressionRatio"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecCompressionRatio = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDecodeTypeAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDecodeTypeAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACKeyAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACKeyAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACMD5"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACMD5 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACSHA1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestHMACSHA2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestHMACSHA2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestLengthAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestLengthAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestMD2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestMD2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestMD4"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestMD4 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestMD5"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestMD5 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestSHA1"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestSHA1 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestSHA2"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestSHA2 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecDigestTypeAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecDigestTypeAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncodeLineLengthAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncodeLineLengthAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncodeTypeAttribute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncodeTypeAttribute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncryptKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncryptKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecEncryptionMode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecEncryptionMode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeArchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeArchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeAudit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeAudit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeCanonical"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeCanonical = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeDynamicCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeDynamicCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeDynamicCodeInfoPlist"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeDynamicCodeInfoPlist = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeHash"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeHash = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeMachPort"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeMachPort = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributePid"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributePid = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecGuestAttributeSubarchitecture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecGuestAttributeSubarchitecture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecIVKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecIVKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecIdentityDomainDefault"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecIdentityDomainDefault = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecIdentityDomainKerberosKDC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecIdentityDomainKerberosKDC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportExportAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportExportAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportExportKeychain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportExportKeychain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportExportPassphrase"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportExportPassphrase = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemCertChain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemCertChain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemIdentity"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemIdentity = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemKeyID"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemKeyID = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportItemTrust"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportItemTrust = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecImportToMemoryOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecImportToMemoryOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecInputIsAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsDigest"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecInputIsDigest = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsPlainText"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecInputIsPlainText = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecInputIsRaw"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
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
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecLineLength64 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecLineLength76"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecLineLength76 = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchCaseInsensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchCaseInsensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchDiacriticInsensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchDiacriticInsensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchEmailAddressIfPresent"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchEmailAddressIfPresent = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchHostOrSubdomainOfHost"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchHostOrSubdomainOfHost = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchIssuers"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchIssuers = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchItemList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchItemList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchLimit"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchLimit = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchLimitAll"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchLimitAll = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchLimitOne"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchLimitOne = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchPolicy"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchPolicy = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSearchList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSearchList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectContains"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectContains = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectEndsWith"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectEndsWith = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectStartsWith"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectStartsWith = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchSubjectWholeString"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchSubjectWholeString = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchTrustedOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchTrustedOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchValidOnDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchValidOnDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecMatchWidthInsensitive"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecMatchWidthInsensitive = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeCBCKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeCBCKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeCFBKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeCFBKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeECBKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeECBKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeNoneKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeNoneKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecModeOFBKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecModeOFBKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOAEPEncodingParametersAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOAEPEncodingParametersAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOAEPMGF1DigestAlgorithmAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOAEPMGF1DigestAlgorithmAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOAEPMessageLengthAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOAEPMessageLengthAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDADC_CERT_POLICY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDADC_CERT_POLICY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_CERT_POLICY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_CERT_POLICY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_CODE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_CODE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_CODE_SIGNING_DEV"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_CODE_SIGNING_DEV = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_ICHAT_ENCRYPTION"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_ICHAT_ENCRYPTION = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_ICHAT_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_ICHAT_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_RESOURCE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_RESOURCE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EKU_SYSTEM_IDENTITY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EKU_SYSTEM_IDENTITY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_AAI_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_ADC_APPLE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_ADC_DEV_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_APPLEID_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_APPLE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_APPLE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_CODE_SIGNING"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_CODE_SIGNING = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_INTERMEDIATE_MARKER = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_ITMS_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAPPLE_EXTENSION_WWDR_INTERMEDIATE = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAuthorityInfoAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAuthorityInfoAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDAuthorityKeyIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDAuthorityKeyIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDBasicConstraints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDBasicConstraints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDBiometricInfo"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDBiometricInfo = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCSSMKeyStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCSSMKeyStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCertIssuer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCertIssuer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCertificatePolicies"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCertificatePolicies = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDClientAuth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDClientAuth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCollectiveStateProvinceName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCollectiveStateProvinceName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCollectiveStreetAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCollectiveStreetAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCommonName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCommonName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCountryName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCountryName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCrlDistributionPoints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCrlDistributionPoints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCrlNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCrlNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDCrlReason"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDCrlReason = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_EMAIL_ENCRYPT"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_EMAIL_ENCRYPT = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_EMAIL_SIGN"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_EMAIL_SIGN = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_EXTENSION"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_EXTENSION = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_IDENTITY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_IDENTITY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDOTMAC_CERT_POLICY"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDOTMAC_CERT_POLICY = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDeltaCrlIndicator"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDeltaCrlIndicator = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDDescription"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDDescription = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDEKU_IPSec"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDEKU_IPSec = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDEmailAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDEmailAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDEmailProtection"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDEmailProtection = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDExtendedKeyUsage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDExtendedKeyUsage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDExtendedKeyUsageAny"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDExtendedKeyUsageAny = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDExtendedUseCodeSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDExtendedUseCodeSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDGivenName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDGivenName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDHoldInstructionCode"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDHoldInstructionCode = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDInvalidityDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDInvalidityDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDIssuerAltName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDIssuerAltName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDIssuingDistributionPoint"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDIssuingDistributionPoint = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDIssuingDistributionPoints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDIssuingDistributionPoints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDKERBv5_PKINIT_KP_CLIENT_AUTH = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDKERBv5_PKINIT_KP_KDC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDKERBv5_PKINIT_KP_KDC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDKeyUsage"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDKeyUsage = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDLocalityName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDLocalityName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDMS_NTPrincipalName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDMS_NTPrincipalName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDMicrosoftSGC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDMicrosoftSGC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNameConstraints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNameConstraints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNetscapeCertSequence"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNetscapeCertSequence = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNetscapeCertType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNetscapeCertType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDNetscapeSGC"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDNetscapeSGC = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDOCSPSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDOCSPSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDOrganizationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDOrganizationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDOrganizationalUnitName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDOrganizationalUnitName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDPolicyConstraints"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDPolicyConstraints = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDPolicyMappings"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDPolicyMappings = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDPrivateKeyUsagePeriod"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDPrivateKeyUsagePeriod = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDQC_Statements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDQC_Statements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSRVName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSRVName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDServerAuth"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDServerAuth = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDStateProvinceName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDStateProvinceName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDStreetAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDStreetAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectAltName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectAltName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectDirectoryAttributes"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectDirectoryAttributes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectEmailAddress"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectEmailAddress = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectInfoAccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectInfoAccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectKeyIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectKeyIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectPicture"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectPicture = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSubjectSignatureBitmap"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSubjectSignatureBitmap = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDSurname"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDSurname = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDTimeStamping"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDTimeStamping = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDTitle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDTitle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDUseExemptions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDUseExemptions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1CertificateIssuerUniqueId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1CertificateIssuerUniqueId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1CertificateSubjectUniqueId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1CertificateSubjectUniqueId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerNameCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerNameCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerNameLDAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerNameLDAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1IssuerNameStd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1IssuerNameStd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SerialNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SerialNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1Signature"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1Signature = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureAlgorithm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureAlgorithm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureAlgorithmParameters"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureAlgorithmParameters = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureAlgorithmTBS"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureAlgorithmTBS = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SignatureStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SignatureStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectNameCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectNameCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectNameLDAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectNameLDAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectNameStd"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectNameStd = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKeyAlgorithm"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKeyAlgorithm = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKeyAlgorithmParameters"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKeyAlgorithmParameters = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1SubjectPublicKeyCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1SubjectPublicKeyCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1ValidityNotAfter"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1ValidityNotAfter = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1ValidityNotBefore"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1ValidityNotBefore = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V1Version"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V1Version = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3Certificate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3Certificate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionCritical"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionCritical = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionId"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionId = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionsCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionsCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateExtensionsStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateExtensionsStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3CertificateNumberOfExtensions"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3CertificateNumberOfExtensions = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3SignedCertificate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3SignedCertificate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecOIDX509V3SignedCertificateCStruct"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecOIDX509V3SignedCertificateCStruct = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingNoneKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingNoneKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingOAEPKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingOAEPKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingPKCS1Key"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingPKCS1Key = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingPKCS5Key"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingPKCS5Key = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPaddingPKCS7Key"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPaddingPKCS7Key = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleCodeSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleCodeSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleEAP"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleEAP = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleEAPClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleEAPClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleEAPServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleEAPServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIDValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIDValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIPSecClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIPSecClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIPSecServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIPSecServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleIPsec"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleIPsec = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePKINITClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePKINITClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePKINITServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePKINITServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePassbookSigning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePassbookSigning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyApplePayIssuerEncryption"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyApplePayIssuerEncryption = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleRevocation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleRevocation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSMIME"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSMIME = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSSL"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSSL = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSSLClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSSLClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleSSLServer"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleSSLServer = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleTimeStamping"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleTimeStamping = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleX509Basic"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleX509Basic = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyAppleiChat"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyAppleiChat = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyClient"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyClient = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_CRLSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_CRLSign = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_DataEncipherment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_DataEncipherment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_DecipherOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_DecipherOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_DigitalSignature"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_DigitalSignature = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_EncipherOnly"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_EncipherOnly = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_KeyAgreement"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_KeyAgreement = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_KeyCertSign"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_KeyCertSign = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_KeyEncipherment"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_KeyEncipherment = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyKU_NonRepudiation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyKU_NonRepudiation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyMacAppStoreReceipt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyMacAppStoreReceipt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyOid"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyOid = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyRevocationFlags"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyRevocationFlags = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPolicyTeamIdentifier"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPolicyTeamIdentifier = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPrivateKeyAttrs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPrivateKeyAttrs = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyLocalizedLabel"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyLocalizedLabel = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyType"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyType = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyKeyValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyKeyValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeArray"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeArray = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeError"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeError = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeNumber"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeNumber = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeSection"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeSection = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeString"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeString = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeSuccess"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeSuccess = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeTitle"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeTitle = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeURL"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeURL = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPropertyTypeWarning"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecPropertyTypeWarning = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecPublicKeyAttrs"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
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
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnAttributes = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecReturnData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecReturnPersistentRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnPersistentRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecReturnRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecReturnRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecSharedPassword"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecSharedPassword = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecSignatureAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecSignatureAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformAbortAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformAbortAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformAbortOriginatorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformAbortOriginatorKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionAttributeNotification"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionAttributeNotification = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionAttributeValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionAttributeValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionCanExecute"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionCanExecute = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionExternalizeExtraData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionExternalizeExtraData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionFinalize"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionFinalize = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionInternalizeExtraData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionInternalizeExtraData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionProcessData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionProcessData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformActionStartingExecution"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformActionStartingExecution = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformDebugAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformDebugAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformErrorDomain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformErrorDomain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformInputAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformInputAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformOutputAttributeName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformOutputAttributeName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformPreviousErrorKey"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformPreviousErrorKey = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTransformTransformName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTransformTransformName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustCertificateTransparency"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustCertificateTransparency = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustCertificateTransparencyWhiteList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustCertificateTransparencyWhiteList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustEvaluationDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustEvaluationDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustExtendedValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustExtendedValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustOrganizationName"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustOrganizationName = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustQCStatements"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustQCStatements = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustQWACValidation"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustQWACValidation = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustResultValue"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustResultValue = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustRevocationChecked"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustRevocationChecked = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecTrustRevocationValidUntilDate"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecTrustRevocationValidUntilDate = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationContext"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationContext = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUI"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUI = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUIAllow"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUIAllow = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUIFail"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUIFail = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseAuthenticationUISkip"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseAuthenticationUISkip = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseDataProtectionKeychain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseDataProtectionKeychain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseItemList"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseItemList = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseKeychain"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseKeychain = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseNoAuthenticationUI"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseNoAuthenticationUI = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecUseOperationPrompt"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecUseOperationPrompt = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecValueData"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecValueData = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecValuePersistentRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecValuePersistentRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecValueRef"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
			cstr := objc.Send[*byte](nsStringID, objc.Sel("UTF8String"))
			if cstr != nil {
				KSecValueRef = objc.GoString(cstr)
			}
		}
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "kSecZLibEncoding"); err == nil && ptr != 0 {
		nsStringID := objc.IDValueAt(ptr)
		if nsStringID != 0 {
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
		oidAdCAIssuer = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAdOCSP"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAdOCSP = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnsip384r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnsip384r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnsip521r1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnsip521r1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnyExtendedKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnyExtendedKeyUsage = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAnyPolicy"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAnyPolicy = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAuthorityInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAuthorityInfoAccess = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidAuthorityKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidAuthorityKeyIdentifier = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidBasicConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidBasicConstraints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCertificatePolicies"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCertificatePolicies = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCommonName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCommonName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCountryName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCountryName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidCrlDistributionPoints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidCrlDistributionPoints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidDescription"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidDescription = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEcPrime192v1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEcPrime192v1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEcPrime256v1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEcPrime256v1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEcPubKey"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEcPubKey = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEmailAddress"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEmailAddress = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidEntrustVersInfo"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidEntrustVersInfo = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsage = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageClientAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageClientAuth = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageCodeSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageCodeSigning = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageEmailProtection"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageEmailProtection = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageIPSec"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageIPSec = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageMicrosoftSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageMicrosoftSGC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageNetscapeSGC"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageNetscapeSGC = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageOCSPSigning"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageOCSPSigning = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageServerAuth"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageServerAuth = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidExtendedKeyUsageTimeStamping"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidExtendedKeyUsageTimeStamping = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidFee"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidFee = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidFriendlyName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidFriendlyName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidGoogleEmbeddedSignedCertificateTimestamp"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidGoogleEmbeddedSignedCertificateTimestamp = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidGoogleOCSPSignedCertificateTimestamp"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidGoogleOCSPSignedCertificateTimestamp = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidInhibitAnyPolicy"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidInhibitAnyPolicy = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidIssuerAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidIssuerAltName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidKeyUsage"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidKeyUsage = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidLocalKeyId"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidLocalKeyId = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidLocalityName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidLocalityName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMSNTPrincipalName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMSNTPrincipalName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd2"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd2 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd2Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd2Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd4"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd4 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd4Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd4Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd5"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd5 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd5Fee"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd5Fee = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidMd5Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidMd5Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidNameConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidNameConstraints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidNetscapeCertType"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidNetscapeCertType = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidOrganizationName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidOrganizationName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidOrganizationalUnitName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidOrganizationalUnitName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidPolicyConstraints"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidPolicyConstraints = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidPolicyMappings"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidPolicyMappings = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidPrivateKeyUsagePeriod"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidPrivateKeyUsagePeriod = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidQtCps"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidQtCps = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidQtUNotice"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidQtUNotice = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidRsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidRsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Dsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Dsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1DsaCommonOIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1DsaCommonOIW = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1DsaOIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1DsaOIW = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Ecdsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Fee"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Fee = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha1RsaOIW"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha1RsaOIW = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha224"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha224 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha224Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha224Ecdsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha224Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha224Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha256"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha256 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha256Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha256Ecdsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha256Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha256Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha384"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha384 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha384Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha384Ecdsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha384Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha384Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha512"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha512 = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha512Ecdsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha512Ecdsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSha512Rsa"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSha512Rsa = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidStateOrProvinceName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidStateOrProvinceName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSubjectAltName"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSubjectAltName = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSubjectInfoAccess"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSubjectInfoAccess = unsafe.Pointer(ptr)
	}

	if ptr, err := purego.Dlsym(frameworkHandle, "oidSubjectKeyIdentifier"); err == nil && ptr != 0 {
		// Opaque/struct symbol (e.g. CSSM_GUID): store the symbol address
		// itself. The symbol is not a pointer, so dereferencing its first
		// word as one is both wrong and trips -race checkptr alignment for
		// sub-pointer-aligned structs.
		oidSubjectKeyIdentifier = unsafe.Pointer(ptr)
	}

}
