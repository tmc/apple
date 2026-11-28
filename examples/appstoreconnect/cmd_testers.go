package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var testersCmd = &cobra.Command{
	Use:   "testers",
	Short: "Manage TestFlight beta testers",
	Long:  `List, add, and remove TestFlight beta testers and groups.`,
}

var testersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List beta testers",
	RunE:  runTestersList,
}

var testersAddCmd = &cobra.Command{
	Use:   "add",
	Short: "Add a beta tester",
	RunE:  runTestersAdd,
}

var testersRemoveCmd = &cobra.Command{
	Use:   "remove <tester-id>",
	Short: "Remove a beta tester",
	Args:  cobra.ExactArgs(1),
	RunE:  runTestersRemove,
}

var groupsCmd = &cobra.Command{
	Use:   "groups",
	Short: "Manage beta groups",
}

var groupsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List beta groups",
	RunE:  runGroupsList,
}

var groupsCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a beta group",
	RunE:  runGroupsCreate,
}

var groupsAddBuildCmd = &cobra.Command{
	Use:   "add-build <group-id> <build-id>",
	Short: "Add a build to a beta group",
	Args:  cobra.ExactArgs(2),
	RunE:  runGroupsAddBuild,
}

func init() {
	// testers list
	addListFlags(testersListCmd)
	testersListCmd.Flags().String("group", "", "filter by group ID")
	testersListCmd.Flags().String("app", "", "filter by app ID")
	testersListCmd.Flags().String("email", "", "filter by email")

	// testers add
	testersAddCmd.Flags().String("email", "", "tester email (required)")
	testersAddCmd.Flags().String("first-name", "", "tester first name")
	testersAddCmd.Flags().String("last-name", "", "tester last name")
	testersAddCmd.Flags().StringSlice("groups", nil, "group IDs to add tester to")
	testersAddCmd.MarkFlagRequired("email")

	// groups list
	addListFlags(groupsListCmd)
	groupsListCmd.Flags().String("app", "", "filter by app ID")

	// groups create
	groupsCreateCmd.Flags().String("name", "", "group name (required)")
	groupsCreateCmd.Flags().String("app", "", "app ID (required)")
	groupsCreateCmd.Flags().Bool("feedback", true, "enable feedback")
	groupsCreateCmd.MarkFlagRequired("name")
	groupsCreateCmd.MarkFlagRequired("app")

	// Build command tree
	groupsCmd.AddCommand(groupsListCmd)
	groupsCmd.AddCommand(groupsCreateCmd)
	groupsCmd.AddCommand(groupsAddBuildCmd)

	testersCmd.AddCommand(testersListCmd)
	testersCmd.AddCommand(testersAddCmd)
	testersCmd.AddCommand(testersRemoveCmd)
	testersCmd.AddCommand(groupsCmd)
}

func runTestersList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	params := &asc.ListBetaTestersParams{}

	groupID, _ := cmd.Flags().GetString("group")
	if groupID != "" {
		params.FilterBetaGroups = &groupID
	}

	appID, _ := cmd.Flags().GetString("app")
	if appID != "" {
		params.FilterApps = &appID
	}

	email, _ := cmd.Flags().GetString("email")
	if email != "" {
		params.FilterEmail = &email
	}

	resp, err := apiClient.ListBetaTesters(ctx, params)
	if err != nil {
		return fmt.Errorf("list beta testers: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintBetaTesters(all)
	}

	return printer.PrintBetaTesters(resp.Data)
}

func runTestersAdd(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	email, _ := cmd.Flags().GetString("email")
	firstName, _ := cmd.Flags().GetString("first-name")
	lastName, _ := cmd.Flags().GetString("last-name")
	groups, _ := cmd.Flags().GetStringSlice("groups")

	req := asc.BetaTesterCreateRequest{
		Data: asc.BetaTesterCreateRequestData{
			Type: asc.BetaTesterCreateRequestDataTypeBetatesters,
			Attributes: asc.BetaTesterCreateRequestDataAttributes{
				Email: email,
			},
		},
	}

	if firstName != "" {
		req.Data.Attributes.FirstName = &firstName
	}
	if lastName != "" {
		req.Data.Attributes.LastName = &lastName
	}

	if len(groups) > 0 {
		groupRels := make([]asc.BetaTesterCreateRequestDataRelationshipsBetaGroupsData, len(groups))
		for i, g := range groups {
			groupRels[i] = asc.BetaTesterCreateRequestDataRelationshipsBetaGroupsData{
				ID:   g,
				Type: asc.BetaTesterCreateRequestDataRelationshipsBetaGroupsDataTypeBetagroups,
			}
		}
		req.Data.Relationships = &asc.BetaTesterCreateRequestDataRelationships{
			BetaGroups: &asc.BetaTesterCreateRequestDataRelationshipsBetaGroups{
				Data: groupRels,
			},
		}
	}

	resp, err := apiClient.CreateaBetaTester(ctx, req)
	if err != nil {
		if apiErr, ok := err.(*asc.APIError); ok {
			if hint := errorHint(apiErr, "addBetaTester"); hint != "" {
				return fmt.Errorf("%w%s", err, hint)
			}
		}
		return err
	}

	printer.PrintMessage("Beta tester %s added", email)
	return printer.PrintBetaTester(resp.Data)
}

func runTestersRemove(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	testerID := args[0]

	if err := apiClient.DeleteaBetaTester(ctx, testerID); err != nil {
		return err
	}

	printer.PrintMessage("Beta tester %s removed", testerID)
	return nil
}

func runGroupsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	params := &asc.ListBetaGroupsParams{}

	appID, _ := cmd.Flags().GetString("app")
	if appID != "" {
		params.FilterApp = &appID
	}

	resp, err := apiClient.ListBetaGroups(ctx, params)
	if err != nil {
		return fmt.Errorf("list beta groups: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintBetaGroups(all)
	}

	return printer.PrintBetaGroups(resp.Data)
}

func runGroupsCreate(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	name, _ := cmd.Flags().GetString("name")
	appID, _ := cmd.Flags().GetString("app")
	feedback, _ := cmd.Flags().GetBool("feedback")

	req := asc.BetaGroupCreateRequest{
		Data: asc.BetaGroupCreateRequestData{
			Type: asc.BetaGroupCreateRequestDataTypeBetagroups,
			Attributes: asc.BetaGroupCreateRequestDataAttributes{
				Name:            name,
				FeedbackEnabled: &feedback,
			},
			Relationships: asc.BetaGroupCreateRequestDataRelationships{
				App: asc.BetaGroupCreateRequestDataRelationshipsApp{
					Data: asc.BetaGroupCreateRequestDataRelationshipsAppData{
						ID:   appID,
						Type: asc.BetaGroupCreateRequestDataRelationshipsAppDataTypeApps,
					},
				},
			},
		},
	}

	resp, err := apiClient.CreateaBetaGroup(ctx, req)
	if err != nil {
		if apiErr, ok := err.(*asc.APIError); ok {
			if hint := errorHint(apiErr, "createBetaGroup"); hint != "" {
				return fmt.Errorf("%w%s", err, hint)
			}
		}
		return err
	}

	printer.PrintMessage("Beta group '%s' created", name)
	return printer.PrintBetaGroup(resp.Data)
}

func runGroupsAddBuild(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	groupID := args[0]
	buildID := args[1]

	err := apiClient.AddBuildstoaBetaGroup(ctx, groupID, asc.BetaGroupBuildsLinkagesRequest{
		Data: []asc.BetaGroupBuildsLinkagesRequestData{
			{
				ID:   buildID,
				Type: asc.BetaGroupBuildsLinkagesRequestDataTypeBuilds,
			},
		},
	})
	if err != nil {
		return err
	}

	printer.PrintMessage("Build %s added to group %s", buildID, groupID)
	return nil
}
