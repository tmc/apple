package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var testflightCmd = &cobra.Command{
	Use:     "testflight",
	Aliases: []string{"tf"},
	Short:   "Manage TestFlight settings",
	Long:    `Manage TestFlight app localizations, build localizations, and pre-release versions.`,
}

// App Localizations (TestFlight app info)
var tfAppLocalizationsCmd = &cobra.Command{
	Use:     "app-info",
	Aliases: []string{"app-localizations"},
	Short:   "Manage TestFlight app localizations",
}

var tfAppLocalizationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List TestFlight app localizations",
	RunE:  runTFAppLocalizationsList,
}

var tfAppLocalizationsGetCmd = &cobra.Command{
	Use:   "get <localization-id>",
	Short: "Get app localization details",
	Args:  cobra.ExactArgs(1),
	RunE:  runTFAppLocalizationsGet,
}

// Build Localizations (What's New)
var tfBuildLocalizationsCmd = &cobra.Command{
	Use:     "whats-new",
	Aliases: []string{"build-localizations"},
	Short:   "Manage TestFlight build localizations (What's New)",
}

var tfBuildLocalizationsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List TestFlight build localizations",
	RunE:  runTFBuildLocalizationsList,
}

var tfBuildLocalizationsGetCmd = &cobra.Command{
	Use:   "get <localization-id>",
	Short: "Get build localization details",
	Args:  cobra.ExactArgs(1),
	RunE:  runTFBuildLocalizationsGet,
}

// Pre-Release Versions
var tfPreReleaseVersionsCmd = &cobra.Command{
	Use:     "versions",
	Aliases: []string{"prerelease"},
	Short:   "Manage pre-release versions",
}

var tfPreReleaseVersionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List pre-release versions",
	RunE:  runTFPreReleaseVersionsList,
}

var tfPreReleaseVersionsGetCmd = &cobra.Command{
	Use:   "get <version-id>",
	Short: "Get pre-release version details",
	Args:  cobra.ExactArgs(1),
	RunE:  runTFPreReleaseVersionsGet,
}

// Encryption Declarations
var tfEncryptionCmd = &cobra.Command{
	Use:     "encryption",
	Aliases: []string{"export-compliance"},
	Short:   "Manage app encryption declarations",
}

var tfEncryptionListCmd = &cobra.Command{
	Use:   "list",
	Short: "List encryption declarations",
	RunE:  runTFEncryptionList,
}

// Beta Description (app localization)
var tfBetaDescriptionCmd = &cobra.Command{
	Use:   "beta-description",
	Short: "Manage beta app descriptions",
}

var tfBetaDescriptionSetCmd = &cobra.Command{
	Use:   "set",
	Short: "Set beta app description for a locale",
	Long:  `Create or update the beta app description shown to TestFlight testers. Required before submitting for external beta review.`,
	RunE:  runTFBetaDescriptionSet,
}

// Submit for Beta Review
var tfSubmitForReviewCmd = &cobra.Command{
	Use:   "submit-for-review <build-id>",
	Short: "Submit a build for beta app review",
	Long:  `Submit a build for external TestFlight beta review. The build must have export compliance set and a beta app description before submission.`,
	Args:  cobra.ExactArgs(1),
	RunE:  runTFSubmitForReview,
}

func init() {
	// App Localizations
	addListFlags(tfAppLocalizationsListCmd)
	tfAppLocalizationsCmd.AddCommand(tfAppLocalizationsListCmd)
	tfAppLocalizationsCmd.AddCommand(tfAppLocalizationsGetCmd)

	// Build Localizations
	addListFlags(tfBuildLocalizationsListCmd)
	tfBuildLocalizationsCmd.AddCommand(tfBuildLocalizationsListCmd)
	tfBuildLocalizationsCmd.AddCommand(tfBuildLocalizationsGetCmd)

	// Pre-Release Versions
	addListFlags(tfPreReleaseVersionsListCmd)
	tfPreReleaseVersionsCmd.AddCommand(tfPreReleaseVersionsListCmd)
	tfPreReleaseVersionsCmd.AddCommand(tfPreReleaseVersionsGetCmd)

	// Encryption
	addListFlags(tfEncryptionListCmd)
	tfEncryptionCmd.AddCommand(tfEncryptionListCmd)

	// Beta Description
	tfBetaDescriptionSetCmd.Flags().String("app", "", "app ID (required)")
	tfBetaDescriptionSetCmd.Flags().String("locale", "en-US", "locale for the description")
	tfBetaDescriptionSetCmd.Flags().String("description", "", "beta app description")
	tfBetaDescriptionSetCmd.Flags().String("feedback-email", "", "feedback email")
	tfBetaDescriptionSetCmd.Flags().String("marketing-url", "", "marketing URL")
	tfBetaDescriptionSetCmd.Flags().String("privacy-policy-url", "", "privacy policy URL")
	tfBetaDescriptionSetCmd.MarkFlagRequired("app")
	tfBetaDescriptionCmd.AddCommand(tfBetaDescriptionSetCmd)

	// Main command
	testflightCmd.AddCommand(tfAppLocalizationsCmd)
	testflightCmd.AddCommand(tfBuildLocalizationsCmd)
	testflightCmd.AddCommand(tfPreReleaseVersionsCmd)
	testflightCmd.AddCommand(tfEncryptionCmd)
	testflightCmd.AddCommand(tfBetaDescriptionCmd)
	testflightCmd.AddCommand(tfSubmitForReviewCmd)
}

func runTFAppLocalizationsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListBetaAppLocalizations(ctx, nil)
	if err != nil {
		return fmt.Errorf("list app localizations: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintBetaAppLocalizations(all)
	}

	return printer.PrintBetaAppLocalizations(resp.Data)
}

func runTFAppLocalizationsGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	locID := args[0]

	resp, err := apiClient.ReadBetaAppLocalizationInformation(ctx, locID, nil)
	if err != nil {
		return fmt.Errorf("get app localization: %w", err)
	}

	return printer.PrintBetaAppLocalization(resp.Data)
}

func runTFBuildLocalizationsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListBetaBuildLocalizations(ctx, nil)
	if err != nil {
		return fmt.Errorf("list build localizations: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintBetaBuildLocalizations(all)
	}

	return printer.PrintBetaBuildLocalizations(resp.Data)
}

func runTFBuildLocalizationsGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	locID := args[0]

	resp, err := apiClient.ReadBetaBuildLocalizationInformation(ctx, locID, nil)
	if err != nil {
		return fmt.Errorf("get build localization: %w", err)
	}

	return printer.PrintBetaBuildLocalization(resp.Data)
}

func runTFPreReleaseVersionsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListPrereleaseVersions(ctx, nil)
	if err != nil {
		return fmt.Errorf("list pre-release versions: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintPreReleaseVersions(all)
	}

	return printer.PrintPreReleaseVersions(resp.Data)
}

func runTFPreReleaseVersionsGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	versionID := args[0]

	resp, err := apiClient.ReadPrereleaseVersionInformation(ctx, versionID, nil)
	if err != nil {
		return fmt.Errorf("get pre-release version: %w", err)
	}

	return printer.PrintPreReleaseVersion(resp.Data)
}

func runTFBetaDescriptionSet(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	appID, _ := cmd.Flags().GetString("app")
	locale, _ := cmd.Flags().GetString("locale")
	description, _ := cmd.Flags().GetString("description")
	feedbackEmail, _ := cmd.Flags().GetString("feedback-email")
	marketingURL, _ := cmd.Flags().GetString("marketing-url")
	privacyPolicyURL, _ := cmd.Flags().GetString("privacy-policy-url")

	req := asc.BetaAppLocalizationCreateRequest{
		Data: asc.BetaAppLocalizationCreateRequestData{
			Type: asc.BetaAppLocalizationCreateRequestDataTypeBetaapplocalizations,
			Attributes: asc.BetaAppLocalizationCreateRequestDataAttributes{
				Locale:           locale,
				Description:      &description,
				FeedbackEmail:    &feedbackEmail,
				MarketingURL:     &marketingURL,
				PrivacyPolicyURL: &privacyPolicyURL,
			},
			Relationships: asc.BetaAppLocalizationCreateRequestDataRelationships{
				App: asc.BetaAppLocalizationCreateRequestDataRelationshipsApp{
					Data: asc.BetaAppLocalizationCreateRequestDataRelationshipsAppData{
						ID:   appID,
						Type: asc.BetaAppLocalizationCreateRequestDataRelationshipsAppDataTypeApps,
					},
				},
			},
		},
	}

	resp, err := apiClient.CreateaBetaAppLocalization(ctx, req)
	if err != nil {
		return fmt.Errorf("set beta description: %w", err)
	}

	printer.PrintMessage("Beta app description set for locale %s", locale)
	return printer.PrintBetaAppLocalization(resp.Data)
}

func runTFSubmitForReview(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	buildID := args[0]

	req := asc.BetaAppReviewSubmissionCreateRequest{
		Data: asc.BetaAppReviewSubmissionCreateRequestData{
			Type: asc.BetaAppReviewSubmissionCreateRequestDataTypeBetaappreviewsubmissions,
			Relationships: asc.BetaAppReviewSubmissionCreateRequestDataRelationships{
				Build: asc.BetaAppReviewSubmissionCreateRequestDataRelationshipsBuild{
					Data: asc.BetaAppReviewSubmissionCreateRequestDataRelationshipsBuildData{
						ID:   buildID,
						Type: asc.BetaAppReviewSubmissionCreateRequestDataRelationshipsBuildDataTypeBuilds,
					},
				},
			},
		},
	}

	resp, err := apiClient.SubmitanAppforBetaReview(ctx, req)
	if err != nil {
		return fmt.Errorf("submit for review: %w", err)
	}

	state := deref(resp.Data.Attributes.BetaReviewState)
	printer.PrintMessage("Build %s submitted for beta app review (state: %s)", buildID, state)
	return nil
}

func runTFEncryptionList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListAppEncryptionDeclarations(ctx, nil)
	if err != nil {
		return fmt.Errorf("list encryption declarations: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintAppEncryptionDeclarations(all)
	}

	return printer.PrintAppEncryptionDeclarations(resp.Data)
}
