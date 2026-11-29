package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var usersCmd = &cobra.Command{
	Use:   "users",
	Short: "Manage users and invitations",
	Long:  `List users, invite new users, and manage user roles.`,
}

var usersListCmd = &cobra.Command{
	Use:   "list",
	Short: "List users",
	RunE:  runUsersList,
}

var usersInviteCmd = &cobra.Command{
	Use:   "invite",
	Short: "Invite a new user",
	RunE:  runUsersInvite,
}

var usersRemoveCmd = &cobra.Command{
	Use:   "remove <user-id>",
	Short: "Remove a user",
	Args:  cobra.ExactArgs(1),
	RunE:  runUsersRemove,
}

func init() {
	// users list
	addListFlags(usersListCmd)
	usersListCmd.Flags().String("email", "", "filter by email/username")
	usersListCmd.Flags().StringSlice("roles", nil, "filter by roles")

	// users invite
	usersInviteCmd.Flags().String("email", "", "user email (required)")
	usersInviteCmd.Flags().String("first-name", "", "first name (required)")
	usersInviteCmd.Flags().String("last-name", "", "last name (required)")
	usersInviteCmd.Flags().StringSlice("roles", nil, "user roles (required): ADMIN, FINANCE, ACCOUNT_HOLDER, SALES, MARKETING, APP_MANAGER, DEVELOPER, ACCESS_TO_REPORTS, CUSTOMER_SUPPORT, CREATE_APPS")
	usersInviteCmd.Flags().Bool("all-apps", true, "access to all apps")
	usersInviteCmd.Flags().Bool("provisioning", false, "provisioning allowed")
	usersInviteCmd.Flags().StringSlice("apps", nil, "specific app IDs (if not all-apps)")
	usersInviteCmd.MarkFlagRequired("email")
	usersInviteCmd.MarkFlagRequired("first-name")
	usersInviteCmd.MarkFlagRequired("last-name")
	usersInviteCmd.MarkFlagRequired("roles")

	usersCmd.AddCommand(usersListCmd)
	usersCmd.AddCommand(usersInviteCmd)
	usersCmd.AddCommand(usersRemoveCmd)
}

func runUsersList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListUsers(ctx, nil)
	if err != nil {
		return fmt.Errorf("list users: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintUsers(all)
	}

	return printer.PrintUsers(resp.Data)
}

func runUsersInvite(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	email, _ := cmd.Flags().GetString("email")
	firstName, _ := cmd.Flags().GetString("first-name")
	lastName, _ := cmd.Flags().GetString("last-name")
	roles, _ := cmd.Flags().GetStringSlice("roles")
	allApps, _ := cmd.Flags().GetBool("all-apps")
	provisioning, _ := cmd.Flags().GetBool("provisioning")
	appIDs, _ := cmd.Flags().GetStringSlice("apps")

	userRoles := make([]asc.UserRole, len(roles))
	for i, r := range roles {
		userRoles[i] = asc.UserRole(r)
	}

	req := asc.UserInvitationCreateRequest{
		Data: asc.UserInvitationCreateRequestData{
			Type: asc.UserInvitationCreateRequestDataTypeUserinvitations,
			Attributes: asc.UserInvitationCreateRequestDataAttributes{
				Email:               email,
				FirstName:           firstName,
				LastName:            lastName,
				Roles:               userRoles,
				AllAppsVisible:      &allApps,
				ProvisioningAllowed: &provisioning,
			},
		},
	}

	if len(appIDs) > 0 && !allApps {
		appRels := make([]asc.UserInvitationCreateRequestDataRelationshipsVisibleAppsData, len(appIDs))
		for i, id := range appIDs {
			appRels[i] = asc.UserInvitationCreateRequestDataRelationshipsVisibleAppsData{
				ID:   id,
				Type: asc.UserInvitationCreateRequestDataRelationshipsVisibleAppsDataType("apps"),
			}
		}
		req.Data.Relationships = &asc.UserInvitationCreateRequestDataRelationships{
			VisibleApps: &asc.UserInvitationCreateRequestDataRelationshipsVisibleApps{
				Data: appRels,
			},
		}
	}

	_, err := apiClient.InviteaUser(ctx, req)
	if err != nil {
		if apiErr, ok := err.(*asc.APIError); ok {
			if hint := errorHint(apiErr, "inviteUser"); hint != "" {
				return fmt.Errorf("%w%s", err, hint)
			}
		}
		return err
	}

	printer.PrintMessage("Invitation sent to %s", email)
	return nil
}

func runUsersRemove(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	userID := args[0]

	if err := apiClient.RemoveaUserAccount(ctx, userID); err != nil {
		return fmt.Errorf("remove user: %w", err)
	}

	printer.PrintMessage("User %s removed", userID)
	return nil
}
