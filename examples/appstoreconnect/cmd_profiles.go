package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var profilesCmd = &cobra.Command{
	Use:   "profiles",
	Short: "Manage provisioning profiles",
	Long:  `List, create, download, and delete provisioning profiles.`,
}

var profilesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List provisioning profiles",
	RunE:  runProfilesList,
}

var profilesGetCmd = &cobra.Command{
	Use:   "get <profile-id>",
	Short: "Get profile details",
	Args:  cobra.ExactArgs(1),
	RunE:  runProfilesGet,
}

var profilesCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new provisioning profile",
	RunE:  runProfilesCreate,
}

var profilesDeleteCmd = &cobra.Command{
	Use:   "delete <profile-id>",
	Short: "Delete a provisioning profile",
	Args:  cobra.ExactArgs(1),
	RunE:  runProfilesDelete,
}

var profilesDownloadCmd = &cobra.Command{
	Use:   "download <profile-id>",
	Short: "Download a provisioning profile",
	Args:  cobra.ExactArgs(1),
	RunE:  runProfilesDownload,
}

func init() {
	// profiles list
	addListFlags(profilesListCmd)
	profilesListCmd.Flags().String("type", "", "filter by type (IOS_APP_DEVELOPMENT, IOS_APP_STORE, etc.)")
	profilesListCmd.Flags().String("name", "", "filter by name")

	// profiles create
	profilesCreateCmd.Flags().String("name", "", "profile name (required)")
	profilesCreateCmd.Flags().String("type", "", "profile type (required): IOS_APP_DEVELOPMENT, IOS_APP_STORE, IOS_APP_ADHOC, IOS_APP_INHOUSE, MAC_APP_DEVELOPMENT, MAC_APP_STORE, MAC_APP_DIRECT")
	profilesCreateCmd.Flags().String("bundle", "", "bundle ID resource ID (required)")
	profilesCreateCmd.Flags().StringSlice("certs", nil, "certificate IDs (required)")
	profilesCreateCmd.Flags().StringSlice("devices", nil, "device IDs (for development/ad-hoc)")
	profilesCreateCmd.MarkFlagRequired("name")
	profilesCreateCmd.MarkFlagRequired("type")
	profilesCreateCmd.MarkFlagRequired("bundle")
	profilesCreateCmd.MarkFlagRequired("certs")

	// profiles download
	profilesDownloadCmd.Flags().StringP("output", "o", "", "output file path (default: <name>.mobileprovision)")

	profilesCmd.AddCommand(profilesListCmd)
	profilesCmd.AddCommand(profilesGetCmd)
	profilesCmd.AddCommand(profilesCreateCmd)
	profilesCmd.AddCommand(profilesDeleteCmd)
	profilesCmd.AddCommand(profilesDownloadCmd)
}

func runProfilesList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListandDownloadProfiles(ctx, nil)
	if err != nil {
		return fmt.Errorf("list profiles: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintProfiles(all)
	}

	return printer.PrintProfiles(resp.Data)
}

func runProfilesGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	profileID := args[0]

	resp, err := apiClient.ReadandDownloadProfileInformation(ctx, profileID, nil)
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}

	return printer.PrintProfile(resp.Data)
}

func runProfilesCreate(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	name, _ := cmd.Flags().GetString("name")
	profileType, _ := cmd.Flags().GetString("type")
	bundleID, _ := cmd.Flags().GetString("bundle")
	certIDs, _ := cmd.Flags().GetStringSlice("certs")
	deviceIDs, _ := cmd.Flags().GetStringSlice("devices")

	certRels := make([]asc.ProfileCreateRequestDataRelationshipsCertificatesData, len(certIDs))
	for i, id := range certIDs {
		certRels[i] = asc.ProfileCreateRequestDataRelationshipsCertificatesData{
			ID:   id,
			Type: asc.ProfileCreateRequestDataRelationshipsCertificatesDataTypeCertificates,
		}
	}

	req := asc.ProfileCreateRequest{
		Data: asc.ProfileCreateRequestData{
			Type: asc.ProfileCreateRequestDataTypeProfiles,
			Attributes: asc.ProfileCreateRequestDataAttributes{
				Name:        name,
				ProfileType: asc.ProfileCreateRequestDataAttributesProfileType(profileType),
			},
			Relationships: asc.ProfileCreateRequestDataRelationships{
				BundleID: asc.ProfileCreateRequestDataRelationshipsBundleID{
					Data: asc.ProfileCreateRequestDataRelationshipsBundleIDData{
						ID:   bundleID,
						Type: asc.ProfileCreateRequestDataRelationshipsBundleIDDataTypeBundleids,
					},
				},
				Certificates: asc.ProfileCreateRequestDataRelationshipsCertificates{
					Data: certRels,
				},
			},
		},
	}

	if len(deviceIDs) > 0 {
		deviceRels := make([]asc.ProfileCreateRequestDataRelationshipsDevicesData, len(deviceIDs))
		for i, id := range deviceIDs {
			deviceRels[i] = asc.ProfileCreateRequestDataRelationshipsDevicesData{
				ID:   id,
				Type: asc.ProfileCreateRequestDataRelationshipsDevicesDataTypeDevices,
			}
		}
		req.Data.Relationships.Devices = &asc.ProfileCreateRequestDataRelationshipsDevices{
			Data: deviceRels,
		}
	}

	resp, err := apiClient.CreateaProfile(ctx, req)
	if err != nil {
		return fmt.Errorf("create profile: %w", err)
	}

	printer.PrintMessage("Profile '%s' created", name)
	return printer.PrintProfile(resp.Data)
}

func runProfilesDelete(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	profileID := args[0]

	if err := apiClient.DeleteaProfile(ctx, profileID); err != nil {
		return fmt.Errorf("delete profile: %w", err)
	}

	printer.PrintMessage("Profile %s deleted", profileID)
	return nil
}

func runProfilesDownload(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	profileID := args[0]

	resp, err := apiClient.ReadandDownloadProfileInformation(ctx, profileID, nil)
	if err != nil {
		return fmt.Errorf("get profile: %w", err)
	}

	prof := resp.Data
	content := deref(prof.Attributes.ProfileContent)
	if content == "" {
		return fmt.Errorf("profile content not available")
	}

	profileData, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return fmt.Errorf("decode profile: %w", err)
	}

	outputPath, _ := cmd.Flags().GetString("output")
	if outputPath == "" {
		safeName := strings.ReplaceAll(deref(prof.Attributes.Name), " ", "_")
		safeName = strings.ReplaceAll(safeName, "/", "_")
		outputPath = fmt.Sprintf("%s.mobileprovision", safeName)
	}

	if err := os.WriteFile(outputPath, profileData, 0644); err != nil {
		return fmt.Errorf("write profile: %w", err)
	}

	printer.PrintMessage("Profile downloaded to %s", outputPath)
	return nil
}
