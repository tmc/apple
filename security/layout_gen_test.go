//go:build darwin && arm64

// Code generated from Apple documentation for Security. DO NOT EDIT.

package security

import (
	"testing"
	"unsafe"
)

// Layouts proved on darwin/arm64 against SDK build 26B118.
// Layout source: libclang.
// 43 of 184 rendered structs are proved; only those are asserted.

// TestGeneratedLayouts checks each proved struct against the C layout
// the SDK compiler measured for it.
func TestGeneratedLayouts(t *testing.T) {
	t.Run("0000_AuthorizationExternalForm", func(t *testing.T) {
		var v AuthorizationExternalForm
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("AuthorizationExternalForm: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("AuthorizationExternalForm: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.Bytes); got != 0 {
			t.Errorf("AuthorizationExternalForm.Bytes: offset = %d, want 0", got)
		}
	})
	t.Run("0001_AuthorizationItem", func(t *testing.T) {
		var v AuthorizationItem
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("AuthorizationItem: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("AuthorizationItem: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 0 {
			t.Errorf("AuthorizationItem.Name: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ValueLength); got != 8 {
			t.Errorf("AuthorizationItem.ValueLength: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Value); got != 16 {
			t.Errorf("AuthorizationItem.Value: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 24 {
			t.Errorf("AuthorizationItem.Flags: offset = %d, want 24", got)
		}
	})
	t.Run("0002_AuthorizationItemSet", func(t *testing.T) {
		var v AuthorizationItemSet
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("AuthorizationItemSet: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("AuthorizationItemSet: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 0 {
			t.Errorf("AuthorizationItemSet.Count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Items); got != 8 {
			t.Errorf("AuthorizationItemSet.Items: offset = %d, want 8", got)
		}
	})
	t.Run("0003_AuthorizationValue", func(t *testing.T) {
		var v AuthorizationValue
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("AuthorizationValue: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("AuthorizationValue: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Length); got != 0 {
			t.Errorf("AuthorizationValue.Length: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Data); got != 8 {
			t.Errorf("AuthorizationValue.Data: offset = %d, want 8", got)
		}
	})
	t.Run("0004_AuthorizationValueVector", func(t *testing.T) {
		var v AuthorizationValueVector
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("AuthorizationValueVector: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("AuthorizationValueVector: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Count); got != 0 {
			t.Errorf("AuthorizationValueVector.Count: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Values); got != 8 {
			t.Errorf("AuthorizationValueVector.Values: offset = %d, want 8", got)
		}
	})
	t.Run("0005_CE_AccessDescription", func(t *testing.T) {
		var v CE_AccessDescription
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("CE_AccessDescription: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_AccessDescription: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.AccessMethod); got != 0 {
			t.Errorf("CE_AccessDescription.AccessMethod: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.AccessLocation); got != 16 {
			t.Errorf("CE_AccessDescription.AccessLocation: offset = %d, want 16", got)
		}
	})
	t.Run("0006_CE_AuthorityInfoAccess", func(t *testing.T) {
		var v CE_AuthorityInfoAccess
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_AuthorityInfoAccess: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_AuthorityInfoAccess: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumAccessDescriptions); got != 0 {
			t.Errorf("CE_AuthorityInfoAccess.NumAccessDescriptions: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.AccessDescriptions); got != 8 {
			t.Errorf("CE_AuthorityInfoAccess.AccessDescriptions: offset = %d, want 8", got)
		}
	})
	t.Run("0007_CE_AuthorityKeyID", func(t *testing.T) {
		var v CE_AuthorityKeyID
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("CE_AuthorityKeyID: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_AuthorityKeyID: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.KeyIdentifierPresent); got != 0 {
			t.Errorf("CE_AuthorityKeyID.KeyIdentifierPresent: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.KeyIdentifier); got != 8 {
			t.Errorf("CE_AuthorityKeyID.KeyIdentifier: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.GeneralNamesPresent); got != 24 {
			t.Errorf("CE_AuthorityKeyID.GeneralNamesPresent: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.GeneralNames); got != 32 {
			t.Errorf("CE_AuthorityKeyID.GeneralNames: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.SerialNumberPresent); got != 40 {
			t.Errorf("CE_AuthorityKeyID.SerialNumberPresent: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.SerialNumber); got != 48 {
			t.Errorf("CE_AuthorityKeyID.SerialNumber: offset = %d, want 48", got)
		}
	})
	t.Run("0008_CE_BasicConstraints", func(t *testing.T) {
		var v CE_BasicConstraints
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("CE_BasicConstraints: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("CE_BasicConstraints: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.CA); got != 0 {
			t.Errorf("CE_BasicConstraints.CA: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.PathLenConstraintPresent); got != 4 {
			t.Errorf("CE_BasicConstraints.PathLenConstraintPresent: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.PathLenConstraint); got != 8 {
			t.Errorf("CE_BasicConstraints.PathLenConstraint: offset = %d, want 8", got)
		}
	})
	t.Run("0009_CE_CRLDistPointsSyntax", func(t *testing.T) {
		var v CE_CRLDistPointsSyntax
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_CRLDistPointsSyntax: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_CRLDistPointsSyntax: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumDistPoints); got != 0 {
			t.Errorf("CE_CRLDistPointsSyntax.NumDistPoints: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.DistPoints); got != 8 {
			t.Errorf("CE_CRLDistPointsSyntax.DistPoints: offset = %d, want 8", got)
		}
	})
	t.Run("0010_CE_CRLDistributionPoint", func(t *testing.T) {
		var v CE_CRLDistributionPoint
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("CE_CRLDistributionPoint: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_CRLDistributionPoint: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.DistPointName); got != 0 {
			t.Errorf("CE_CRLDistributionPoint.DistPointName: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ReasonsPresent); got != 8 {
			t.Errorf("CE_CRLDistributionPoint.ReasonsPresent: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Reasons); got != 12 {
			t.Errorf("CE_CRLDistributionPoint.Reasons: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.CrlIssuer); got != 16 {
			t.Errorf("CE_CRLDistributionPoint.CrlIssuer: offset = %d, want 16", got)
		}
	})
	t.Run("0011_CE_CertPolicies", func(t *testing.T) {
		var v CE_CertPolicies
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_CertPolicies: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_CertPolicies: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumPolicies); got != 0 {
			t.Errorf("CE_CertPolicies.NumPolicies: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Policies); got != 8 {
			t.Errorf("CE_CertPolicies.Policies: offset = %d, want 8", got)
		}
	})
	t.Run("0012_CE_DataAndType", func(t *testing.T) {
		var v CE_DataAndType
		if got := unsafe.Sizeof(v); got != 80 {
			t.Errorf("CE_DataAndType: sizeof = %d, want 80", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_DataAndType: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Type); got != 0 {
			t.Errorf("CE_DataAndType.Type: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Extension); got != 8 {
			t.Errorf("CE_DataAndType.Extension: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Critical); got != 72 {
			t.Errorf("CE_DataAndType.Critical: offset = %d, want 72", got)
		}
	})
	t.Run("0013_CE_DistributionPointName", func(t *testing.T) {
		var v CE_DistributionPointName
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_DistributionPointName: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_DistributionPointName: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NameType); got != 0 {
			t.Errorf("CE_DistributionPointName.NameType: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Dpn); got != 8 {
			t.Errorf("CE_DistributionPointName.Dpn: offset = %d, want 8", got)
		}
	})
	t.Run("0014_CE_ExtendedKeyUsage", func(t *testing.T) {
		var v CE_ExtendedKeyUsage
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_ExtendedKeyUsage: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_ExtendedKeyUsage: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumPurposes); got != 0 {
			t.Errorf("CE_ExtendedKeyUsage.NumPurposes: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Purposes); got != 8 {
			t.Errorf("CE_ExtendedKeyUsage.Purposes: offset = %d, want 8", got)
		}
	})
	t.Run("0015_CE_GeneralName", func(t *testing.T) {
		var v CE_GeneralName
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("CE_GeneralName: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_GeneralName: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NameType); got != 0 {
			t.Errorf("CE_GeneralName.NameType: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.BerEncoded); got != 4 {
			t.Errorf("CE_GeneralName.BerEncoded: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Name); got != 8 {
			t.Errorf("CE_GeneralName.Name: offset = %d, want 8", got)
		}
	})
	t.Run("0016_CE_GeneralNames", func(t *testing.T) {
		var v CE_GeneralNames
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_GeneralNames: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_GeneralNames: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumNames); got != 0 {
			t.Errorf("CE_GeneralNames.NumNames: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.GeneralName); got != 8 {
			t.Errorf("CE_GeneralNames.GeneralName: offset = %d, want 8", got)
		}
	})
	t.Run("0017_CE_GeneralSubtree", func(t *testing.T) {
		var v CE_GeneralSubtree
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("CE_GeneralSubtree: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_GeneralSubtree: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Base); got != 0 {
			t.Errorf("CE_GeneralSubtree.Base: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Minimum); got != 8 {
			t.Errorf("CE_GeneralSubtree.Minimum: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.MaximumPresent); got != 12 {
			t.Errorf("CE_GeneralSubtree.MaximumPresent: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Maximum); got != 16 {
			t.Errorf("CE_GeneralSubtree.Maximum: offset = %d, want 16", got)
		}
	})
	t.Run("0018_CE_GeneralSubtrees", func(t *testing.T) {
		var v CE_GeneralSubtrees
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_GeneralSubtrees: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_GeneralSubtrees: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumSubtrees); got != 0 {
			t.Errorf("CE_GeneralSubtrees.NumSubtrees: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Subtrees); got != 8 {
			t.Errorf("CE_GeneralSubtrees.Subtrees: offset = %d, want 8", got)
		}
	})
	t.Run("0019_CE_IssuingDistributionPoint", func(t *testing.T) {
		var v CE_IssuingDistributionPoint
		if got := unsafe.Sizeof(v); got != 40 {
			t.Errorf("CE_IssuingDistributionPoint: sizeof = %d, want 40", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_IssuingDistributionPoint: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.DistPointName); got != 0 {
			t.Errorf("CE_IssuingDistributionPoint.DistPointName: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.OnlyUserCertsPresent); got != 8 {
			t.Errorf("CE_IssuingDistributionPoint.OnlyUserCertsPresent: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.OnlyUserCerts); got != 12 {
			t.Errorf("CE_IssuingDistributionPoint.OnlyUserCerts: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.OnlyCACertsPresent); got != 16 {
			t.Errorf("CE_IssuingDistributionPoint.OnlyCACertsPresent: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.OnlyCACerts); got != 20 {
			t.Errorf("CE_IssuingDistributionPoint.OnlyCACerts: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.OnlySomeReasonsPresent); got != 24 {
			t.Errorf("CE_IssuingDistributionPoint.OnlySomeReasonsPresent: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.OnlySomeReasons); got != 28 {
			t.Errorf("CE_IssuingDistributionPoint.OnlySomeReasons: offset = %d, want 28", got)
		}
		if got := unsafe.Offsetof(v.IndirectCrlPresent); got != 32 {
			t.Errorf("CE_IssuingDistributionPoint.IndirectCrlPresent: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.IndirectCrl); got != 36 {
			t.Errorf("CE_IssuingDistributionPoint.IndirectCrl: offset = %d, want 36", got)
		}
	})
	t.Run("0020_CE_NameConstraints", func(t *testing.T) {
		var v CE_NameConstraints
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_NameConstraints: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_NameConstraints: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Permitted); got != 0 {
			t.Errorf("CE_NameConstraints.Permitted: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Excluded); got != 8 {
			t.Errorf("CE_NameConstraints.Excluded: offset = %d, want 8", got)
		}
	})
	t.Run("0021_CE_OtherName", func(t *testing.T) {
		var v CE_OtherName
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("CE_OtherName: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_OtherName: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.TypeId); got != 0 {
			t.Errorf("CE_OtherName.TypeId: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Value); got != 16 {
			t.Errorf("CE_OtherName.Value: offset = %d, want 16", got)
		}
	})
	t.Run("0022_CE_PolicyConstraints", func(t *testing.T) {
		var v CE_PolicyConstraints
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_PolicyConstraints: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("CE_PolicyConstraints: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.RequireExplicitPolicyPresent); got != 0 {
			t.Errorf("CE_PolicyConstraints.RequireExplicitPolicyPresent: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.RequireExplicitPolicy); got != 4 {
			t.Errorf("CE_PolicyConstraints.RequireExplicitPolicy: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.InhibitPolicyMappingPresent); got != 8 {
			t.Errorf("CE_PolicyConstraints.InhibitPolicyMappingPresent: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.InhibitPolicyMapping); got != 12 {
			t.Errorf("CE_PolicyConstraints.InhibitPolicyMapping: offset = %d, want 12", got)
		}
	})
	t.Run("0023_CE_PolicyInformation", func(t *testing.T) {
		var v CE_PolicyInformation
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("CE_PolicyInformation: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_PolicyInformation: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.CertPolicyId); got != 0 {
			t.Errorf("CE_PolicyInformation.CertPolicyId: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.NumPolicyQualifiers); got != 16 {
			t.Errorf("CE_PolicyInformation.NumPolicyQualifiers: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.PolicyQualifiers); got != 24 {
			t.Errorf("CE_PolicyInformation.PolicyQualifiers: offset = %d, want 24", got)
		}
	})
	t.Run("0024_CE_PolicyMapping", func(t *testing.T) {
		var v CE_PolicyMapping
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("CE_PolicyMapping: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_PolicyMapping: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.IssuerDomainPolicy); got != 0 {
			t.Errorf("CE_PolicyMapping.IssuerDomainPolicy: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SubjectDomainPolicy); got != 16 {
			t.Errorf("CE_PolicyMapping.SubjectDomainPolicy: offset = %d, want 16", got)
		}
	})
	t.Run("0025_CE_PolicyMappings", func(t *testing.T) {
		var v CE_PolicyMappings
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_PolicyMappings: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_PolicyMappings: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumPolicyMappings); got != 0 {
			t.Errorf("CE_PolicyMappings.NumPolicyMappings: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.PolicyMappings); got != 8 {
			t.Errorf("CE_PolicyMappings.PolicyMappings: offset = %d, want 8", got)
		}
	})
	t.Run("0026_CE_PolicyQualifierInfo", func(t *testing.T) {
		var v CE_PolicyQualifierInfo
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("CE_PolicyQualifierInfo: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_PolicyQualifierInfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.PolicyQualifierId); got != 0 {
			t.Errorf("CE_PolicyQualifierInfo.PolicyQualifierId: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Qualifier); got != 16 {
			t.Errorf("CE_PolicyQualifierInfo.Qualifier: offset = %d, want 16", got)
		}
	})
	t.Run("0027_CE_QC_Statement", func(t *testing.T) {
		var v CE_QC_Statement
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("CE_QC_Statement: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_QC_Statement: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.StatementId); got != 0 {
			t.Errorf("CE_QC_Statement.StatementId: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SemanticsInfo); got != 16 {
			t.Errorf("CE_QC_Statement.SemanticsInfo: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.OtherInfo); got != 24 {
			t.Errorf("CE_QC_Statement.OtherInfo: offset = %d, want 24", got)
		}
	})
	t.Run("0028_CE_QC_Statements", func(t *testing.T) {
		var v CE_QC_Statements
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_QC_Statements: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_QC_Statements: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.NumQCStatements); got != 0 {
			t.Errorf("CE_QC_Statements.NumQCStatements: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.QcStatements); got != 8 {
			t.Errorf("CE_QC_Statements.QcStatements: offset = %d, want 8", got)
		}
	})
	t.Run("0029_CE_SemanticsInformation", func(t *testing.T) {
		var v CE_SemanticsInformation
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CE_SemanticsInformation: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CE_SemanticsInformation: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SemanticsIdentifier); got != 0 {
			t.Errorf("CE_SemanticsInformation.SemanticsIdentifier: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.NameRegistrationAuthorities); got != 8 {
			t.Errorf("CE_SemanticsInformation.NameRegistrationAuthorities: offset = %d, want 8", got)
		}
	})
	t.Run("0030_CSSM_APPLE_CL_CSR_REQUEST", func(t *testing.T) {
		var v CSSM_APPLE_CL_CSR_REQUEST
		if got := unsafe.Sizeof(v); got != 64 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST: sizeof = %d, want 64", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SubjectNameX509); got != 0 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST.SubjectNameX509: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SignatureAlg); got != 8 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST.SignatureAlg: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SignatureOid); got != 16 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST.SignatureOid: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.CspHand); got != 32 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST.CspHand: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.SubjectPublicKey); got != 40 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST.SubjectPublicKey: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.SubjectPrivateKey); got != 48 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST.SubjectPrivateKey: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.ChallengeString); got != 56 {
			t.Errorf("CSSM_APPLE_CL_CSR_REQUEST.ChallengeString: offset = %d, want 56", got)
		}
	})
	t.Run("0031_CSSM_APPLE_TP_CERT_REQUEST", func(t *testing.T) {
		var v CSSM_APPLE_TP_CERT_REQUEST
		if got := unsafe.Sizeof(v); got != 128 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST: sizeof = %d, want 128", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.CspHand); got != 0 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.CspHand: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.ClHand); got != 8 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.ClHand: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.SerialNumber); got != 16 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.SerialNumber: offset = %d, want 16", got)
		}
		if got := unsafe.Offsetof(v.NumSubjectNames); got != 20 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.NumSubjectNames: offset = %d, want 20", got)
		}
		if got := unsafe.Offsetof(v.SubjectNames); got != 24 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.SubjectNames: offset = %d, want 24", got)
		}
		if got := unsafe.Offsetof(v.NumIssuerNames); got != 32 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.NumIssuerNames: offset = %d, want 32", got)
		}
		if got := unsafe.Offsetof(v.IssuerNames); got != 40 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.IssuerNames: offset = %d, want 40", got)
		}
		if got := unsafe.Offsetof(v.IssuerNameX509); got != 48 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.IssuerNameX509: offset = %d, want 48", got)
		}
		if got := unsafe.Offsetof(v.CertPublicKey); got != 56 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.CertPublicKey: offset = %d, want 56", got)
		}
		if got := unsafe.Offsetof(v.IssuerPrivateKey); got != 64 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.IssuerPrivateKey: offset = %d, want 64", got)
		}
		if got := unsafe.Offsetof(v.SignatureAlg); got != 72 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.SignatureAlg: offset = %d, want 72", got)
		}
		if got := unsafe.Offsetof(v.SignatureOid); got != 80 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.SignatureOid: offset = %d, want 80", got)
		}
		if got := unsafe.Offsetof(v.NotBefore); got != 96 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.NotBefore: offset = %d, want 96", got)
		}
		if got := unsafe.Offsetof(v.NotAfter); got != 100 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.NotAfter: offset = %d, want 100", got)
		}
		if got := unsafe.Offsetof(v.NumExtensions); got != 104 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.NumExtensions: offset = %d, want 104", got)
		}
		if got := unsafe.Offsetof(v.Extensions); got != 112 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.Extensions: offset = %d, want 112", got)
		}
		if got := unsafe.Offsetof(v.ChallengeString); got != 120 {
			t.Errorf("CSSM_APPLE_TP_CERT_REQUEST.ChallengeString: offset = %d, want 120", got)
		}
	})
	t.Run("0032_CSSM_APPLE_TP_NAME_OID", func(t *testing.T) {
		var v CSSM_APPLE_TP_NAME_OID
		if got := unsafe.Sizeof(v); got != 16 {
			t.Errorf("CSSM_APPLE_TP_NAME_OID: sizeof = %d, want 16", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("CSSM_APPLE_TP_NAME_OID: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.String); got != 0 {
			t.Errorf("CSSM_APPLE_TP_NAME_OID.String: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Oid); got != 8 {
			t.Errorf("CSSM_APPLE_TP_NAME_OID.Oid: offset = %d, want 8", got)
		}
	})
	t.Run("0033_Cssm_acl_keychain_prompt_selector", func(t *testing.T) {
		var v Cssm_acl_keychain_prompt_selector
		if got := unsafe.Sizeof(v); got != 4 {
			t.Errorf("Cssm_acl_keychain_prompt_selector: sizeof = %d, want 4", got)
		}
		if got := unsafe.Alignof(v); got != 2 {
			t.Errorf("Cssm_acl_keychain_prompt_selector: alignof = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 0 {
			t.Errorf("Cssm_acl_keychain_prompt_selector.Version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Flags); got != 2 {
			t.Errorf("Cssm_acl_keychain_prompt_selector.Flags: offset = %d, want 2", got)
		}
	})
	t.Run("0034_Cssm_acl_process_subject_selector", func(t *testing.T) {
		var v Cssm_acl_process_subject_selector
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("Cssm_acl_process_subject_selector: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Cssm_acl_process_subject_selector: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 0 {
			t.Errorf("Cssm_acl_process_subject_selector.Version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Mask); got != 2 {
			t.Errorf("Cssm_acl_process_subject_selector.Mask: offset = %d, want 2", got)
		}
		if got := unsafe.Offsetof(v.Uid); got != 4 {
			t.Errorf("Cssm_acl_process_subject_selector.Uid: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Gid); got != 8 {
			t.Errorf("Cssm_acl_process_subject_selector.Gid: offset = %d, want 8", got)
		}
	})
	t.Run("0035_Cssm_applecspdl_db_change_password_parameters", func(t *testing.T) {
		var v Cssm_applecspdl_db_change_password_parameters
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Cssm_applecspdl_db_change_password_parameters: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("Cssm_applecspdl_db_change_password_parameters: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.AccessCredentials); got != 0 {
			t.Errorf("Cssm_applecspdl_db_change_password_parameters.AccessCredentials: offset = %d, want 0", got)
		}
	})
	t.Run("0036_Cssm_applecspdl_db_is_locked_parameters", func(t *testing.T) {
		var v Cssm_applecspdl_db_is_locked_parameters
		if got := unsafe.Sizeof(v); got != 1 {
			t.Errorf("Cssm_applecspdl_db_is_locked_parameters: sizeof = %d, want 1", got)
		}
		if got := unsafe.Alignof(v); got != 1 {
			t.Errorf("Cssm_applecspdl_db_is_locked_parameters: alignof = %d, want 1", got)
		}
		if got := unsafe.Offsetof(v.IsLocked); got != 0 {
			t.Errorf("Cssm_applecspdl_db_is_locked_parameters.IsLocked: offset = %d, want 0", got)
		}
	})
	t.Run("0037_Cssm_applecspdl_db_settings_parameters", func(t *testing.T) {
		var v Cssm_applecspdl_db_settings_parameters
		if got := unsafe.Sizeof(v); got != 8 {
			t.Errorf("Cssm_applecspdl_db_settings_parameters: sizeof = %d, want 8", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Cssm_applecspdl_db_settings_parameters: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.IdleTimeout); got != 0 {
			t.Errorf("Cssm_applecspdl_db_settings_parameters.IdleTimeout: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.LockOnSleep); got != 4 {
			t.Errorf("Cssm_applecspdl_db_settings_parameters.LockOnSleep: offset = %d, want 4", got)
		}
	})
	t.Run("0038_Cssm_appledl_open_parameters", func(t *testing.T) {
		var v Cssm_appledl_open_parameters
		if got := unsafe.Sizeof(v); got != 20 {
			t.Errorf("Cssm_appledl_open_parameters: sizeof = %d, want 20", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("Cssm_appledl_open_parameters: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Length); got != 0 {
			t.Errorf("Cssm_appledl_open_parameters.Length: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 4 {
			t.Errorf("Cssm_appledl_open_parameters.Version: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.AutoCommit); got != 8 {
			t.Errorf("Cssm_appledl_open_parameters.AutoCommit: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Mask); got != 12 {
			t.Errorf("Cssm_appledl_open_parameters.Mask: offset = %d, want 12", got)
		}
		if got := unsafe.Offsetof(v.Mode); got != 16 {
			t.Errorf("Cssm_appledl_open_parameters.Mode: offset = %d, want 16", got)
		}
	})
	t.Run("0039_SecAsn1AlgId", func(t *testing.T) {
		var v SecAsn1AlgId
		if got := unsafe.Sizeof(v); got != 32 {
			t.Errorf("SecAsn1AlgId: sizeof = %d, want 32", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("SecAsn1AlgId: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Algorithm); got != 0 {
			t.Errorf("SecAsn1AlgId.Algorithm: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Parameters); got != 16 {
			t.Errorf("SecAsn1AlgId.Parameters: offset = %d, want 16", got)
		}
	})
	t.Run("0040_SecAsn1PubKeyInfo", func(t *testing.T) {
		var v SecAsn1PubKeyInfo
		if got := unsafe.Sizeof(v); got != 48 {
			t.Errorf("SecAsn1PubKeyInfo: sizeof = %d, want 48", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("SecAsn1PubKeyInfo: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Algorithm); got != 0 {
			t.Errorf("SecAsn1PubKeyInfo.Algorithm: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.SubjectPublicKey); got != 32 {
			t.Errorf("SecAsn1PubKeyInfo.SubjectPublicKey: offset = %d, want 32", got)
		}
	})
	t.Run("0041_SecAsn1Template_struct", func(t *testing.T) {
		var v SecAsn1Template_struct
		if got := unsafe.Sizeof(v); got != 24 {
			t.Errorf("SecAsn1Template_struct: sizeof = %d, want 24", got)
		}
		if got := unsafe.Alignof(v); got != 8 {
			t.Errorf("SecAsn1Template_struct: alignof = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Kind); got != 0 {
			t.Errorf("SecAsn1Template_struct.Kind: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.Offset); got != 4 {
			t.Errorf("SecAsn1Template_struct.Offset: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Sub); got != 8 {
			t.Errorf("SecAsn1Template_struct.Sub: offset = %d, want 8", got)
		}
		if got := unsafe.Offsetof(v.Size); got != 16 {
			t.Errorf("SecAsn1Template_struct.Size: offset = %d, want 16", got)
		}
	})
	t.Run("0042_SecKeychainSettings", func(t *testing.T) {
		var v SecKeychainSettings
		if got := unsafe.Sizeof(v); got != 12 {
			t.Errorf("SecKeychainSettings: sizeof = %d, want 12", got)
		}
		if got := unsafe.Alignof(v); got != 4 {
			t.Errorf("SecKeychainSettings: alignof = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.Version); got != 0 {
			t.Errorf("SecKeychainSettings.Version: offset = %d, want 0", got)
		}
		if got := unsafe.Offsetof(v.LockOnSleep); got != 4 {
			t.Errorf("SecKeychainSettings.LockOnSleep: offset = %d, want 4", got)
		}
		if got := unsafe.Offsetof(v.UseLockInterval); got != 5 {
			t.Errorf("SecKeychainSettings.UseLockInterval: offset = %d, want 5", got)
		}
		if got := unsafe.Offsetof(v.LockInterval); got != 8 {
			t.Errorf("SecKeychainSettings.LockInterval: offset = %d, want 8", got)
		}
	})
}
