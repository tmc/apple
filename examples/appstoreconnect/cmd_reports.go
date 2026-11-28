package main

import (
	"compress/gzip"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var reportsCmd = &cobra.Command{
	Use:   "reports",
	Short: "Download sales and finance reports",
	Long: `Download sales and financial reports from App Store Connect.

You need your Vendor Number from App Store Connect:
  1. Go to App Store Connect → Payments and Financial Reports
  2. Your vendor number is shown at the top (e.g., 85012345)

Reports are returned as tab-separated values (TSV).`,
}

// Sales Reports
var salesCmd = &cobra.Command{
	Use:   "sales",
	Short: "Download sales reports",
}

var salesDownloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download a sales report",
	Long: `Download a sales report for a specific date.

Report Types:
  SALES, PRE_ORDER, NEWSSTAND, SUBSCRIPTION, SUBSCRIPTION_EVENT,
  SUBSCRIBER, SUBSCRIPTION_OFFER_CODE_REDEMPTION, INSTALLS, FIRST_ANNUAL

Report Sub-Types:
  SUMMARY, DETAILED, SUMMARY_INSTALL_TYPE, SUMMARY_TERRITORY, SUMMARY_CHANNEL

Frequencies:
  DAILY, WEEKLY, MONTHLY, YEARLY

Example:
  asc reports sales download --vendor 85012345 --type SALES --subtype SUMMARY --freq DAILY --date 2024-01-15`,
	RunE: runSalesDownload,
}

// Finance Reports
var financeCmd = &cobra.Command{
	Use:   "finance",
	Short: "Download finance reports",
}

var financeDownloadCmd = &cobra.Command{
	Use:   "download",
	Short: "Download a finance report",
	Long: `Download a financial report for a specific period.

Report Types:
  FINANCIAL, FINANCE_DETAIL

Example:
  asc reports finance download --vendor 85012345 --region US --date 2024-01`,
	RunE: runFinanceDownload,
}

func init() {
	// Sales download flags
	salesDownloadCmd.Flags().String("vendor", "", "vendor number (required)")
	salesDownloadCmd.Flags().String("type", "SALES", "report type")
	salesDownloadCmd.Flags().String("subtype", "SUMMARY", "report sub-type")
	salesDownloadCmd.Flags().String("freq", "DAILY", "frequency: DAILY, WEEKLY, MONTHLY, YEARLY")
	salesDownloadCmd.Flags().String("date", "", "report date: YYYY-MM-DD (daily), YYYY-MM (monthly)")
	salesDownloadCmd.Flags().String("version", "1_0", "report version")
	salesDownloadCmd.Flags().StringP("output", "o", "", "output file (default: stdout)")
	salesDownloadCmd.MarkFlagRequired("vendor")
	salesDownloadCmd.MarkFlagRequired("date")

	// Finance download flags
	financeDownloadCmd.Flags().String("vendor", "", "vendor number (required)")
	financeDownloadCmd.Flags().String("region", "", "region code: US, EU, JP, etc. (required)")
	financeDownloadCmd.Flags().String("type", "FINANCIAL", "report type: FINANCIAL, FINANCE_DETAIL")
	financeDownloadCmd.Flags().String("date", "", "report date: YYYY-MM (required)")
	financeDownloadCmd.Flags().StringP("output", "o", "", "output file (default: stdout)")
	financeDownloadCmd.MarkFlagRequired("vendor")
	financeDownloadCmd.MarkFlagRequired("region")
	financeDownloadCmd.MarkFlagRequired("date")

	salesCmd.AddCommand(salesDownloadCmd)
	financeCmd.AddCommand(financeDownloadCmd)

	reportsCmd.AddCommand(salesCmd)
	reportsCmd.AddCommand(financeCmd)
}

func runSalesDownload(cmd *cobra.Command, args []string) error {
	vendor, _ := cmd.Flags().GetString("vendor")
	reportType, _ := cmd.Flags().GetString("type")
	subType, _ := cmd.Flags().GetString("subtype")
	freq, _ := cmd.Flags().GetString("freq")
	date, _ := cmd.Flags().GetString("date")
	version, _ := cmd.Flags().GetString("version")
	output, _ := cmd.Flags().GetString("output")

	params := url.Values{}
	params.Set("filter[vendorNumber]", vendor)
	params.Set("filter[reportType]", reportType)
	params.Set("filter[reportSubType]", subType)
	params.Set("filter[frequency]", freq)
	params.Set("filter[reportDate]", date)
	params.Set("filter[version]", version)

	fullURL := "https://api.appstoreconnect.apple.com/v1/salesReports?" + params.Encode()
	return downloadReport(fullURL, output)
}

func runFinanceDownload(cmd *cobra.Command, args []string) error {
	vendor, _ := cmd.Flags().GetString("vendor")
	region, _ := cmd.Flags().GetString("region")
	reportType, _ := cmd.Flags().GetString("type")
	date, _ := cmd.Flags().GetString("date")
	output, _ := cmd.Flags().GetString("output")

	params := url.Values{}
	params.Set("filter[vendorNumber]", vendor)
	params.Set("filter[regionCode]", region)
	params.Set("filter[reportType]", reportType)
	params.Set("filter[reportDate]", date)

	fullURL := "https://api.appstoreconnect.apple.com/v1/financeReports?" + params.Encode()
	return downloadReport(fullURL, output)
}

func downloadReport(reportURL string, outputFile string) error {
	token, err := tokenGen.Token()
	if err != nil {
		return fmt.Errorf("get token: %w", err)
	}

	req, err := http.NewRequest("GET", reportURL, nil)
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/a-gzip, application/json")

	if flagDebug {
		fmt.Printf(">>> GET %s\n", reportURL)
	}

	httpClient := &http.Client{}
	resp, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if flagDebug {
		fmt.Printf("<<< Status: %d\n", resp.StatusCode)
		fmt.Printf("<<< Content-Type: %s\n", resp.Header.Get("Content-Type"))
	}

	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error (status %d): %s", resp.StatusCode, string(body))
	}

	var output io.Writer = os.Stdout
	if outputFile != "" {
		f, err := os.Create(outputFile)
		if err != nil {
			return fmt.Errorf("create output file: %w", err)
		}
		defer f.Close()
		output = f
	}

	contentType := resp.Header.Get("Content-Type")
	if strings.Contains(contentType, "gzip") {
		gzReader, err := gzip.NewReader(resp.Body)
		if err != nil {
			return fmt.Errorf("decompress response: %w", err)
		}
		defer gzReader.Close()

		if _, err = io.Copy(output, gzReader); err != nil {
			return fmt.Errorf("write output: %w", err)
		}
	} else {
		if _, err = io.Copy(output, resp.Body); err != nil {
			return fmt.Errorf("write output: %w", err)
		}
	}

	if outputFile != "" {
		printer.PrintMessage("Report saved to %s", outputFile)
	}

	return nil
}
