package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var buildsCmd = &cobra.Command{
	Use:   "builds",
	Short: "Manage builds",
	Long:  `List, view, and manage app builds.`,
}

var buildsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List builds",
	RunE:  runBuildsList,
}

var buildsGetCmd = &cobra.Command{
	Use:   "get <build-id>",
	Short: "Get build details",
	Args:  cobra.ExactArgs(1),
	RunE:  runBuildsGet,
}

var buildsExpireCmd = &cobra.Command{
	Use:   "expire <build-id>",
	Short: "Expire a build",
	Args:  cobra.ExactArgs(1),
	RunE:  runBuildsExpire,
}

var buildsSetComplianceCmd = &cobra.Command{
	Use:   "set-compliance <build-id>",
	Short: "Set export compliance for a build",
	Long:  `Declare whether a build uses non-exempt encryption. Required before the build can be submitted for external testing.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runBuildsSetCompliance,
}

func init() {
	addListFlags(buildsListCmd)
	buildsListCmd.Flags().String("app", "", "filter by app ID")
	buildsListCmd.Flags().String("version", "", "filter by version")
	buildsListCmd.Flags().String("state", "", "filter by processing state")

	buildsSetComplianceCmd.Flags().Bool("uses-encryption", false, "whether the build uses non-exempt encryption")

	buildsCmd.AddCommand(buildsListCmd)
	buildsCmd.AddCommand(buildsGetCmd)
	buildsCmd.AddCommand(buildsExpireCmd)
	buildsCmd.AddCommand(buildsSetComplianceCmd)
}

func runBuildsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListBuilds(ctx, nil)
	if err != nil {
		return fmt.Errorf("list builds: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintBuilds(all)
	}

	return printer.PrintBuilds(resp.Data)
}

func runBuildsGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	buildID := args[0]

	resp, err := apiClient.ReadBuildInformation(ctx, buildID, nil)
	if err != nil {
		return fmt.Errorf("get build: %w", err)
	}

	return printer.PrintBuild(resp.Data)
}

func runBuildsSetCompliance(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	buildID := args[0]

	usesEncryption, _ := cmd.Flags().GetBool("uses-encryption")

	resp, err := apiClient.ModifyaBuild(ctx, buildID, asc.BuildUpdateRequest{
		Data: asc.BuildUpdateRequestData{
			ID:   buildID,
			Type: asc.BuildUpdateRequestDataTypeBuilds,
			Attributes: &asc.BuildUpdateRequestDataAttributes{
				UsesNonExemptEncryption: &usesEncryption,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("set compliance: %w", err)
	}

	status := "does not use"
	if usesEncryption {
		status = "uses"
	}
	printer.PrintMessage("Build %s: declared %s non-exempt encryption", buildID, status)
	return printer.PrintBuild(resp.Data)
}

func runBuildsExpire(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	buildID := args[0]

	expired := true
	_, err := apiClient.ModifyaBuild(ctx, buildID, asc.BuildUpdateRequest{
		Data: asc.BuildUpdateRequestData{
			ID:   buildID,
			Type: asc.BuildUpdateRequestDataTypeBuilds,
			Attributes: &asc.BuildUpdateRequestDataAttributes{
				Expired: &expired,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("expire build: %w", err)
	}

	fmt.Printf("Build %s expired\n", buildID)
	return nil
}
