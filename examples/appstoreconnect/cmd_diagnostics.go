package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var diagnosticsCmd = &cobra.Command{
	Use:   "diagnostics",
	Short: "Manage diagnostic signatures and logs",
	Long:  `View diagnostic signatures (crash reports) and logs for builds.`,
}

var diagSignaturesCmd = &cobra.Command{
	Use:   "signatures",
	Short: "Manage diagnostic signatures",
}

var diagSignaturesListCmd = &cobra.Command{
	Use:   "list <build-id>",
	Short: "List diagnostic signatures for a build",
	Long: `List diagnostic signatures (crash reports) for a specific build.

Diagnostic signatures represent aggregated crash data grouped by crash type.`,
	Args: cobra.ExactArgs(1),
	RunE: runDiagSignaturesList,
}

var diagSignaturesGetCmd = &cobra.Command{
	Use:   "get <signature-id>",
	Short: "Get diagnostic signature details",
	Args:  cobra.ExactArgs(1),
	RunE:  runDiagSignaturesGet,
}

var diagLogsCmd = &cobra.Command{
	Use:   "logs",
	Short: "Manage diagnostic logs",
}

var diagLogsListCmd = &cobra.Command{
	Use:   "list <signature-id>",
	Short: "List diagnostic logs for a signature",
	Long: `List diagnostic logs associated with a diagnostic signature.

Each log contains a URL to download the actual diagnostic data.`,
	Args: cobra.ExactArgs(1),
	RunE: runDiagLogsList,
}

func init() {
	// Add list flags
	addListFlags(diagSignaturesListCmd)
	addListFlags(diagLogsListCmd)

	// Build command tree
	diagSignaturesCmd.AddCommand(diagSignaturesListCmd)
	diagSignaturesCmd.AddCommand(diagSignaturesGetCmd)
	diagLogsCmd.AddCommand(diagLogsListCmd)

	diagnosticsCmd.AddCommand(diagSignaturesCmd)
	diagnosticsCmd.AddCommand(diagLogsCmd)
}

func runDiagSignaturesList(cmd *cobra.Command, args []string) error {
	buildID := args[0]
	ctx := getContext()

	resp, err := apiClient.ListAllDiagnosticSignaturesforaBuild(ctx, buildID, nil)
	if err != nil {
		return fmt.Errorf("list diagnostic signatures: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintDiagnosticSignatures(all)
	}

	return printer.PrintDiagnosticSignatures(resp.Data)
}

func runDiagSignaturesGet(cmd *cobra.Command, args []string) error {
	signatureID := args[0]
	ctx := getContext()

	// No dedicated "read single signature" method exists in the generated client.
	// Use GetURL with the full API path.
	url := "https://api.appstoreconnect.apple.com/v1/diagnosticSignatures/" + signatureID
	var resp asc.DiagnosticSignaturesResponse
	if err := apiClient.GetURL(ctx, url, &resp); err != nil {
		return fmt.Errorf("get diagnostic signature: %w", err)
	}

	if len(resp.Data) == 0 {
		return fmt.Errorf("diagnostic signature %s not found", signatureID)
	}

	return printer.PrintDiagnosticSignature(resp.Data[0])
}

func runDiagLogsList(cmd *cobra.Command, args []string) error {
	signatureID := args[0]
	ctx := getContext()

	resp, err := apiClient.DownloadLogsforaDiagnosticSignature(ctx, signatureID, nil)
	if err != nil {
		return fmt.Errorf("list diagnostic logs: %w", err)
	}

	// DiagnosticLogs has a different structure than list responses.
	// It contains ProductData rather than a paginated Data array.
	return printer.PrintJSON(resp)
}
