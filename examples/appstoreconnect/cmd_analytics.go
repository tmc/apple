package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var analyticsCmd = &cobra.Command{
	Use:   "analytics",
	Short: "Manage analytics reports",
	Long:  `Request, list, and download analytics reports for your apps.`,
}

var analyticsReportsCmd = &cobra.Command{
	Use:   "reports",
	Short: "Manage analytics reports",
}

var analyticsReportsRequestCmd = &cobra.Command{
	Use:   "request <app-id>",
	Short: "Request analytics report generation",
	Long: `Request generation of an analytics report for an app.

Access types:
  - ONE_TIME_SNAPSHOT: Historical data snapshot
  - ONGOING: Continuous report updates`,
	Args: cobra.ExactArgs(1),
	RunE: runAnalyticsReportsRequest,
}

var analyticsReportsListCmd = &cobra.Command{
	Use:   "list <app-id>",
	Short: "List analytics report requests for an app",
	Args:  cobra.ExactArgs(1),
	RunE:  runAnalyticsReportsList,
}

var analyticsReportsGetCmd = &cobra.Command{
	Use:   "get <request-id>",
	Short: "List reports for an analytics report request",
	Long: `List the available reports for an analytics report request.

Each report request can contain multiple report types (downloads, sales, etc).`,
	Args: cobra.ExactArgs(1),
	RunE: runAnalyticsReportsGet,
}

var analyticsReportsInstancesCmd = &cobra.Command{
	Use:   "instances <report-id>",
	Short: "List instances for an analytics report",
	Long: `List report instances (daily data snapshots) for a specific report.

Each instance represents data for a specific date or time period.`,
	Args: cobra.ExactArgs(1),
	RunE: runAnalyticsReportsInstances,
}

var analyticsReportsSegmentsCmd = &cobra.Command{
	Use:   "segments <instance-id>",
	Short: "List segments for a report instance",
	Long: `List downloadable segments for a report instance.

Segments contain the actual report data with download URLs.`,
	Args: cobra.ExactArgs(1),
	RunE: runAnalyticsReportsSegments,
}

var (
	flagAccessType string
)

func init() {
	analyticsReportsRequestCmd.Flags().StringVar(&flagAccessType, "access-type", "ONE_TIME_SNAPSHOT", "access type: ONE_TIME_SNAPSHOT or ONGOING")

	addListFlags(analyticsReportsListCmd)
	addListFlags(analyticsReportsGetCmd)
	addListFlags(analyticsReportsInstancesCmd)
	addListFlags(analyticsReportsSegmentsCmd)

	analyticsReportsCmd.AddCommand(analyticsReportsRequestCmd)
	analyticsReportsCmd.AddCommand(analyticsReportsListCmd)
	analyticsReportsCmd.AddCommand(analyticsReportsGetCmd)
	analyticsReportsCmd.AddCommand(analyticsReportsInstancesCmd)
	analyticsReportsCmd.AddCommand(analyticsReportsSegmentsCmd)

	analyticsCmd.AddCommand(analyticsReportsCmd)
}

func runAnalyticsReportsRequest(cmd *cobra.Command, args []string) error {
	appID := args[0]
	ctx := getContext()

	req := asc.AnalyticsReportRequestCreateRequest{
		Data: asc.AnalyticsReportRequestCreateRequestData{
			Type: asc.AnalyticsReportRequestCreateRequestDataTypeAnalyticsreportrequests,
			Attributes: asc.AnalyticsReportRequestCreateRequestDataAttributes{
				AccessType: asc.AnalyticsReportRequestCreateRequestDataAttributesAccessType(flagAccessType),
			},
			Relationships: asc.AnalyticsReportRequestCreateRequestDataRelationships{
				App: asc.AnalyticsReportRequestCreateRequestDataRelationshipsApp{
					Data: asc.AnalyticsReportRequestCreateRequestDataRelationshipsAppData{
						ID:   appID,
						Type: asc.AnalyticsReportRequestCreateRequestDataRelationshipsAppDataTypeApps,
					},
				},
			},
		},
	}

	resp, err := apiClient.Requestreports(ctx, req)
	if err != nil {
		return fmt.Errorf("create analytics report request: %w", err)
	}

	return printer.PrintAnalyticsReportRequest(resp.Data)
}

func runAnalyticsReportsList(cmd *cobra.Command, args []string) error {
	appID := args[0]
	ctx := getContext()

	resp, err := apiClient.ReadReportRequests(ctx, appID, nil)
	if err != nil {
		return fmt.Errorf("list analytics report requests: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintAnalyticsReportRequests(all)
	}

	return printer.PrintAnalyticsReportRequests(resp.Data)
}

func runAnalyticsReportsGet(cmd *cobra.Command, args []string) error {
	requestID := args[0]
	ctx := getContext()

	resp, err := apiClient.ReadReportsforaSpecificRequest(ctx, requestID, nil)
	if err != nil {
		return fmt.Errorf("list analytics reports: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintAnalyticsReports(all)
	}

	return printer.PrintAnalyticsReports(resp.Data)
}

func runAnalyticsReportsInstances(cmd *cobra.Command, args []string) error {
	reportID := args[0]
	ctx := getContext()

	resp, err := apiClient.ReadaListofInstancesofaReport(ctx, reportID, nil)
	if err != nil {
		return fmt.Errorf("list analytics report instances: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintAnalyticsReportInstances(all)
	}

	return printer.PrintAnalyticsReportInstances(resp.Data)
}

func runAnalyticsReportsSegments(cmd *cobra.Command, args []string) error {
	instanceID := args[0]
	ctx := getContext()

	resp, err := apiClient.ReadtheSegmentsforaReport(ctx, instanceID, nil)
	if err != nil {
		return fmt.Errorf("list analytics report segments: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintAnalyticsReportSegments(all)
	}

	return printer.PrintAnalyticsReportSegments(resp.Data)
}
