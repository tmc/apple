package main

import (
	"encoding/base64"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var certsCmd = &cobra.Command{
	Use:     "certs",
	Aliases: []string{"certificates"},
	Short:   "Manage signing certificates",
	Long:    `List, create, download, and revoke signing certificates.`,
}

var certsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List certificates",
	RunE:  runCertsList,
}

var certsGetCmd = &cobra.Command{
	Use:   "get <cert-id>",
	Short: "Get certificate details",
	Args:  cobra.ExactArgs(1),
	RunE:  runCertsGet,
}

var certsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new certificate",
	RunE:  runCertsCreate,
}

var certsRevokeCmd = &cobra.Command{
	Use:   "revoke <cert-id>",
	Short: "Revoke a certificate",
	Args:  cobra.ExactArgs(1),
	RunE:  runCertsRevoke,
}

var certsDownloadCmd = &cobra.Command{
	Use:   "download <cert-id>",
	Short: "Download a certificate",
	Args:  cobra.ExactArgs(1),
	RunE:  runCertsDownload,
}

func init() {
	// certs list
	addListFlags(certsListCmd)
	certsListCmd.Flags().String("type", "", "filter by type (DEVELOPMENT, DISTRIBUTION, etc.)")
	certsListCmd.Flags().String("serial", "", "filter by serial number")

	// certs create
	certsCreateCmd.Flags().String("type", "", "certificate type (required): IOS_DEVELOPMENT, IOS_DISTRIBUTION, MAC_APP_DEVELOPMENT, MAC_APP_DISTRIBUTION, etc.")
	certsCreateCmd.Flags().String("csr", "", "path to CSR file (required)")
	certsCreateCmd.MarkFlagRequired("type")
	certsCreateCmd.MarkFlagRequired("csr")

	// certs download
	certsDownloadCmd.Flags().StringP("output", "o", "", "output file path (default: <name>.cer)")

	certsCmd.AddCommand(certsListCmd)
	certsCmd.AddCommand(certsGetCmd)
	certsCmd.AddCommand(certsCreateCmd)
	certsCmd.AddCommand(certsRevokeCmd)
	certsCmd.AddCommand(certsDownloadCmd)
}

func runCertsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	params := &asc.ListandDownloadCertificatesParams{}

	certType, _ := cmd.Flags().GetString("type")
	if certType != "" {
		params.FilterCertificateType = &certType
	}

	serial, _ := cmd.Flags().GetString("serial")
	if serial != "" {
		params.FilterSerialNumber = &serial
	}

	resp, err := apiClient.ListandDownloadCertificates(ctx, params)
	if err != nil {
		return fmt.Errorf("list certificates: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintCertificates(all)
	}

	return printer.PrintCertificates(resp.Data)
}

func runCertsGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	certID := args[0]

	resp, err := apiClient.ReadandDownloadCertificateInformation(ctx, certID, nil)
	if err != nil {
		return fmt.Errorf("get certificate: %w", err)
	}

	return printer.PrintCertificate(resp.Data)
}

func runCertsCreate(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	certType, _ := cmd.Flags().GetString("type")
	csrPath, _ := cmd.Flags().GetString("csr")

	csrData, err := os.ReadFile(csrPath)
	if err != nil {
		return fmt.Errorf("read CSR file: %w", err)
	}

	req := asc.CertificateCreateRequest{
		Data: asc.CertificateCreateRequestData{
			Type: asc.CertificateCreateRequestDataTypeCertificates,
			Attributes: asc.CertificateCreateRequestDataAttributes{
				CsrContent:      string(csrData),
				CertificateType: asc.CertificateType(certType),
			},
		},
	}

	resp, err := apiClient.CreateaCertificate(ctx, req)
	if err != nil {
		return fmt.Errorf("create certificate: %w", err)
	}

	printer.PrintMessage("Certificate created")
	return printer.PrintCertificate(resp.Data)
}

func runCertsRevoke(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	certID := args[0]

	if err := apiClient.RevokeaCertificate(ctx, certID); err != nil {
		return err
	}

	printer.PrintMessage("Certificate %s revoked", certID)
	return nil
}

func runCertsDownload(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	certID := args[0]

	resp, err := apiClient.ReadandDownloadCertificateInformation(ctx, certID, nil)
	if err != nil {
		return fmt.Errorf("get certificate: %w", err)
	}

	cert := resp.Data
	content := deref(cert.Attributes.CertificateContent)
	if content == "" {
		return fmt.Errorf("certificate content not available")
	}

	certData, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return fmt.Errorf("decode certificate: %w", err)
	}

	outputPath, _ := cmd.Flags().GetString("output")
	if outputPath == "" {
		outputPath = fmt.Sprintf("%s.cer", deref(cert.Attributes.Name))
	}

	if err := os.WriteFile(outputPath, certData, 0644); err != nil {
		return fmt.Errorf("write certificate: %w", err)
	}

	printer.PrintMessage("Certificate downloaded to %s", outputPath)
	return nil
}
