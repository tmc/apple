package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var appsCmd = &cobra.Command{
	Use:   "apps",
	Short: "Manage apps",
	Long:  `List and view App Store Connect apps.`,
}

var appsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all apps",
	RunE:  runAppsList,
}

var appsGetCmd = &cobra.Command{
	Use:   "get <app-id>",
	Short: "Get app details",
	Args:  cobra.ExactArgs(1),
	RunE:  runAppsGet,
}

var versionsCmd = &cobra.Command{
	Use:   "versions",
	Short: "Manage app versions",
}

var versionsListCmd = &cobra.Command{
	Use:   "list <app-id>",
	Short: "List app versions",
	Args:  cobra.ExactArgs(1),
	RunE:  runVersionsList,
}

var versionsGetCmd = &cobra.Command{
	Use:   "get <version-id>",
	Short: "Get version details",
	Args:  cobra.ExactArgs(1),
	RunE:  runVersionsGet,
}

var versionsSubmitCmd = &cobra.Command{
	Use:   "submit <version-id>",
	Short: "Submit version for review",
	Args:  cobra.ExactArgs(1),
	RunE:  runVersionsSubmit,
}

func init() {
	addListFlags(appsListCmd)

	addListFlags(versionsListCmd)
	versionsListCmd.Flags().String("platform", "", "filter by platform (IOS, MAC_OS, TV_OS)")
	versionsListCmd.Flags().String("state", "", "filter by state")

	versionsCmd.AddCommand(versionsListCmd)
	versionsCmd.AddCommand(versionsGetCmd)
	versionsCmd.AddCommand(versionsSubmitCmd)

	appsCmd.AddCommand(appsListCmd)
	appsCmd.AddCommand(appsGetCmd)
	appsCmd.AddCommand(versionsCmd)
}

func runAppsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListApps(ctx, nil)
	if err != nil {
		return fmt.Errorf("list apps: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintApps(all)
	}

	return printer.PrintApps(resp.Data)
}

func runAppsGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	appID := args[0]

	resp, err := apiClient.ReadAppInformation(ctx, appID, nil)
	if err != nil {
		return fmt.Errorf("get app: %w", err)
	}

	return printer.PrintApp(resp.Data)
}

func runVersionsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	appID := args[0]

	resp, err := apiClient.ListAllAppStoreVersionsforanApp(ctx, appID, nil)
	if err != nil {
		return fmt.Errorf("list versions: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintVersions(all)
	}

	return printer.PrintVersions(resp.Data)
}

func runVersionsGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	versionID := args[0]

	url := "https://api.appstoreconnect.apple.com/v1/appStoreVersions/" + versionID
	var resp asc.AppStoreVersionResponse
	if err := apiClient.GetURL(ctx, url, &resp); err != nil {
		return fmt.Errorf("get version: %w", err)
	}

	return printer.PrintVersion(resp.Data)
}

func runVersionsSubmit(cmd *cobra.Command, args []string) error {
	versionID := args[0]

	// The appStoreVersionSubmissions endpoint is deprecated.
	// Use the reviewSubmissions endpoint via the App Store Connect web interface or Xcode.
	printer.PrintMessage("Version submission requires the App Store Connect web interface or Xcode. Version ID: %s", versionID)
	return nil
}
