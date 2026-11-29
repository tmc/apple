package main

import (
	"context"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var bundlesCmd = &cobra.Command{
	Use:     "bundles",
	Aliases: []string{"bundle-ids"},
	Short:   "Manage bundle IDs",
	Long:    `List, register, and manage bundle identifiers and their capabilities.`,
}

var bundlesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List bundle IDs",
	RunE:  runBundlesList,
}

var bundlesGetCmd = &cobra.Command{
	Use:   "get <bundle-id-or-identifier>",
	Short: "Get bundle ID details",
	Long:  `Get details for a bundle ID. Accepts either a portal ID (e.g., 9AY67XV4JB) or a bundle identifier (e.g., com.example.myapp).`,
	Args:  cobra.ExactArgs(1),
	RunE:  runBundlesGet,
}

var bundlesRegisterCmd = &cobra.Command{
	Use:   "register",
	Short: "Register a new bundle ID",
	RunE:  runBundlesRegister,
}

var capabilitiesCmd = &cobra.Command{
	Use:   "capabilities",
	Short: "Manage bundle ID capabilities",
}

var capabilitiesListCmd = &cobra.Command{
	Use:   "list <bundle-id-or-identifier>",
	Short: "List capabilities for a bundle ID",
	Args:  cobra.ExactArgs(1),
	RunE:  runCapabilitiesList,
}

var capabilitiesEnableCmd = &cobra.Command{
	Use:   "enable <bundle-id-or-identifier> <capability-type>",
	Short: "Enable a capability for a bundle ID",
	Long: `Enable a capability for a bundle ID. Accepts portal ID or bundle identifier.

Common capability types and required settings:
  APPLE_ID_AUTH (Sign in with Apple):
    --setting APPLE_ID_AUTH_APP_CONSENT:PRIMARY_APP_CONSENT
  PUSH_NOTIFICATIONS, GAMEKIT, IN_APP_PURCHASE, MAPS, etc.:
    No settings required`,
	Args: cobra.ExactArgs(2),
	RunE: runCapabilitiesEnable,
}

var capabilitiesDisableCmd = &cobra.Command{
	Use:   "disable <capability-id>",
	Short: "Disable a capability",
	Args:  cobra.ExactArgs(1),
	RunE:  runCapabilitiesDisable,
}

func init() {
	// bundles list
	addListFlags(bundlesListCmd)
	bundlesListCmd.Flags().String("platform", "", "filter by platform (IOS, MAC_OS)")
	bundlesListCmd.Flags().String("identifier", "", "filter by identifier")
	bundlesListCmd.Flags().String("name", "", "filter by name")

	// bundles register
	bundlesRegisterCmd.Flags().String("identifier", "", "bundle identifier (required), e.g., com.example.myapp")
	bundlesRegisterCmd.Flags().String("name", "", "bundle name (required)")
	bundlesRegisterCmd.Flags().String("platform", "IOS", "platform: IOS, MAC_OS")
	bundlesRegisterCmd.MarkFlagRequired("identifier")
	bundlesRegisterCmd.MarkFlagRequired("name")

	// capabilities enable
	capabilitiesEnableCmd.Flags().StringArray("setting", nil,
		`capability setting in KEY:OPTION format (repeatable), e.g.:
  --setting APPLE_ID_AUTH_APP_CONSENT:PRIMARY_APP_CONSENT`)

	// Build command tree
	capabilitiesCmd.AddCommand(capabilitiesListCmd)
	capabilitiesCmd.AddCommand(capabilitiesEnableCmd)
	capabilitiesCmd.AddCommand(capabilitiesDisableCmd)

	bundlesCmd.AddCommand(bundlesListCmd)
	bundlesCmd.AddCommand(bundlesGetCmd)
	bundlesCmd.AddCommand(bundlesRegisterCmd)
	bundlesCmd.AddCommand(capabilitiesCmd)
}

func runBundlesList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	params := &asc.ListBundleIDsParams{}

	platform, _ := cmd.Flags().GetString("platform")
	if platform != "" {
		params.FilterPlatform = &platform
	}

	identifier, _ := cmd.Flags().GetString("identifier")
	if identifier != "" {
		params.FilterIdentifier = &identifier
	}

	name, _ := cmd.Flags().GetString("name")
	if name != "" {
		params.FilterName = &name
	}

	resp, err := apiClient.ListBundleIDs(ctx, params)
	if err != nil {
		return fmt.Errorf("list bundle IDs: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintBundleIDs(all)
	}

	return printer.PrintBundleIDs(resp.Data)
}

func runBundlesGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	bundleIDKey, err := resolveBundleID(ctx, args[0])
	if err != nil {
		return err
	}

	resp, err := apiClient.ReadBundleIDInformation(ctx, bundleIDKey, nil)
	if err != nil {
		return fmt.Errorf("get bundle ID: %w", err)
	}

	return printer.PrintBundleID(resp.Data)
}

func runBundlesRegister(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	identifier, _ := cmd.Flags().GetString("identifier")
	name, _ := cmd.Flags().GetString("name")
	platform, _ := cmd.Flags().GetString("platform")

	req := asc.BundleIdCreateRequest{
		Data: asc.BundleIdCreateRequestData{
			Type: asc.BundleIdCreateRequestDataTypeBundleids,
			Attributes: asc.BundleIdCreateRequestDataAttributes{
				Identifier: identifier,
				Name:       name,
				Platform:   asc.BundleIdPlatform(platform),
			},
		},
	}

	resp, err := apiClient.RegisteraNewBundleID(ctx, req)
	if err != nil {
		return fmt.Errorf("register bundle ID: %w", err)
	}

	printer.PrintMessage("Bundle ID '%s' registered", identifier)
	return printer.PrintBundleID(resp.Data)
}

func runCapabilitiesList(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	bundleIDKey, err := resolveBundleID(ctx, args[0])
	if err != nil {
		return err
	}

	resp, err := apiClient.ListAllCapabilitiesforaBundleID(ctx, bundleIDKey, nil)
	if err != nil {
		return fmt.Errorf("list capabilities: %w", err)
	}

	return printer.PrintCapabilities(resp.Data)
}

func runCapabilitiesEnable(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	bundleIDKey, err := resolveBundleID(ctx, args[0])
	if err != nil {
		return err
	}
	capabilityType := args[1]

	req := asc.BundleIdCapabilityCreateRequest{
		Data: asc.BundleIdCapabilityCreateRequestData{
			Type: asc.BundleIdCapabilityCreateRequestDataTypeBundleidcapabilities,
			Attributes: asc.BundleIdCapabilityCreateRequestDataAttributes{
				CapabilityType: asc.CapabilityType(capabilityType),
			},
			Relationships: asc.BundleIdCapabilityCreateRequestDataRelationships{
				BundleID: asc.BundleIdCapabilityCreateRequestDataRelationshipsBundleID{
					Data: asc.BundleIdCapabilityCreateRequestDataRelationshipsBundleIDData{
						ID:   bundleIDKey,
						Type: asc.BundleIdCapabilityCreateRequestDataRelationshipsBundleIDDataTypeBundleids,
					},
				},
			},
		},
	}

	// Parse --setting flags into capability settings.
	// Format: KEY:OPTION (e.g., APPLE_ID_AUTH_APP_CONSENT:PRIMARY_APP_CONSENT)
	settingFlags, _ := cmd.Flags().GetStringArray("setting")
	if len(settingFlags) > 0 {
		settingsMap := make(map[string][]asc.CapabilityOption)
		for _, s := range settingFlags {
			parts := strings.SplitN(s, ":", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid setting format %q, expected KEY:OPTION", s)
			}
			optKey := asc.CapabilityOptionKey(parts[1])
			enabled := true
			settingsMap[parts[0]] = append(settingsMap[parts[0]], asc.CapabilityOption{
				Key:     &optKey,
				Enabled: &enabled,
			})
		}
		for key, opts := range settingsMap {
			settingKey := asc.CapabilitySettingKey(key)
			req.Data.Attributes.Settings = append(req.Data.Attributes.Settings, asc.CapabilitySetting{
				Key:     &settingKey,
				Options: opts,
			})
		}
	}

	_, err = apiClient.EnableaCapability(ctx, req)
	if err != nil {
		return fmt.Errorf("enable capability: %w", err)
	}

	printer.PrintMessage("Capability %s enabled for bundle ID %s", capabilityType, bundleIDKey)
	return nil
}

func runCapabilitiesDisable(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	capabilityID := args[0]

	if err := apiClient.DisableaCapability(ctx, capabilityID); err != nil {
		return err
	}

	printer.PrintMessage("Capability %s disabled", capabilityID)
	return nil
}

// resolveBundleID resolves a bundle identifier string (e.g., "dev.tmc.Nanoclaw")
// to its portal ID (e.g., "9AY67XV4JB"). If the input doesn't contain a dot,
// it's assumed to already be a portal ID and returned as-is.
func resolveBundleID(ctx context.Context, idOrIdentifier string) (string, error) {
	if !strings.Contains(idOrIdentifier, ".") {
		return idOrIdentifier, nil
	}

	params := &asc.ListBundleIDsParams{
		FilterIdentifier: &idOrIdentifier,
	}
	resp, err := apiClient.ListBundleIDs(ctx, params)
	if err != nil {
		return "", fmt.Errorf("resolve bundle identifier %q: %w", idOrIdentifier, err)
	}
	if len(resp.Data) == 0 {
		return "", fmt.Errorf("no bundle ID found for identifier %q", idOrIdentifier)
	}
	if flagVerbose {
		printer.PrintMessage("Resolved %s -> %s (%s)", idOrIdentifier, resp.Data[0].ID, deref(resp.Data[0].Attributes.Name))
	}
	return resp.Data[0].ID, nil
}
