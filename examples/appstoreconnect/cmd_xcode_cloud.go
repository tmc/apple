package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var xcodeCloudCmd = &cobra.Command{
	Use:     "xcode-cloud",
	Aliases: []string{"xc", "ci"},
	Short:   "Manage Xcode Cloud CI/CD",
	Long:    `Manage Xcode Cloud products, workflows, repositories, and build runs.`,
}

// Products
var xcProductsCmd = &cobra.Command{
	Use:   "products",
	Short: "Manage Xcode Cloud products",
}

var xcProductsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List Xcode Cloud products",
	RunE:  runXCProductsList,
}

var xcProductsGetCmd = &cobra.Command{
	Use:   "get <product-id>",
	Short: "Get product details",
	Args:  cobra.ExactArgs(1),
	RunE:  runXCProductsGet,
}

// Repositories
var xcReposCmd = &cobra.Command{
	Use:     "repos",
	Aliases: []string{"repositories"},
	Short:   "Manage source control repositories",
}

var xcReposListCmd = &cobra.Command{
	Use:   "list",
	Short: "List connected repositories",
	RunE:  runXCReposList,
}

var xcReposGetCmd = &cobra.Command{
	Use:   "get <repo-id>",
	Short: "Get repository details",
	Args:  cobra.ExactArgs(1),
	RunE:  runXCReposGet,
}

// Workflows
var xcWorkflowsCmd = &cobra.Command{
	Use:   "workflows",
	Short: "Manage Xcode Cloud workflows",
}

var xcWorkflowsListCmd = &cobra.Command{
	Use:   "list <product-id>",
	Short: "List workflows for a product",
	Args:  cobra.ExactArgs(1),
	RunE:  runXCWorkflowsList,
}

// Build Runs
var xcBuildsCmd = &cobra.Command{
	Use:     "builds",
	Aliases: []string{"runs"},
	Short:   "Manage Xcode Cloud build runs",
}

var xcBuildsListCmd = &cobra.Command{
	Use:   "list <product-id>",
	Short: "List build runs for a product",
	Args:  cobra.ExactArgs(1),
	RunE:  runXCBuildsList,
}

var xcBuildsGetCmd = &cobra.Command{
	Use:   "get <build-run-id>",
	Short: "Get build run details",
	Args:  cobra.ExactArgs(1),
	RunE:  runXCBuildsGet,
}

func init() {
	// Products
	addListFlags(xcProductsListCmd)
	xcProductsCmd.AddCommand(xcProductsListCmd)
	xcProductsCmd.AddCommand(xcProductsGetCmd)

	// Repositories
	addListFlags(xcReposListCmd)
	xcReposCmd.AddCommand(xcReposListCmd)
	xcReposCmd.AddCommand(xcReposGetCmd)

	// Workflows
	addListFlags(xcWorkflowsListCmd)
	xcWorkflowsCmd.AddCommand(xcWorkflowsListCmd)

	// Build Runs
	addListFlags(xcBuildsListCmd)
	xcBuildsCmd.AddCommand(xcBuildsListCmd)
	xcBuildsCmd.AddCommand(xcBuildsGetCmd)

	// Main command
	xcodeCloudCmd.AddCommand(xcProductsCmd)
	xcodeCloudCmd.AddCommand(xcReposCmd)
	xcodeCloudCmd.AddCommand(xcWorkflowsCmd)
	xcodeCloudCmd.AddCommand(xcBuildsCmd)
}

func runXCProductsList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListAllXcodeCloudProducts(ctx, nil)
	if err != nil {
		return fmt.Errorf("list products: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintCIProducts(all)
	}

	return printer.PrintCIProducts(resp.Data)
}

func runXCProductsGet(cmd *cobra.Command, args []string) error {
	productID := args[0]
	ctx := getContext()

	resp, err := apiClient.ReadXcodeCloudProductInformation(ctx, productID, nil)
	if err != nil {
		return fmt.Errorf("get product: %w", err)
	}

	return printer.PrintCIProduct(resp.Data)
}

func runXCReposList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListAllGitRepositories(ctx, nil)
	if err != nil {
		return fmt.Errorf("list repositories: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintSCMRepositories(all)
	}

	return printer.PrintSCMRepositories(resp.Data)
}

func runXCReposGet(cmd *cobra.Command, args []string) error {
	repoID := args[0]
	ctx := getContext()

	resp, err := apiClient.ReadGitRepositoryInformation(ctx, repoID, nil)
	if err != nil {
		return fmt.Errorf("get repository: %w", err)
	}

	return printer.PrintSCMRepository(resp.Data)
}

func runXCWorkflowsList(cmd *cobra.Command, args []string) error {
	productID := args[0]
	ctx := getContext()

	resp, err := apiClient.ListAllWorkflowsforanXcodeCloudProduct(ctx, productID, nil)
	if err != nil {
		return fmt.Errorf("list workflows: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintCIWorkflows(all)
	}

	return printer.PrintCIWorkflows(resp.Data)
}

func runXCBuildsList(cmd *cobra.Command, args []string) error {
	productID := args[0]
	ctx := getContext()

	resp, err := apiClient.ListAllXcodeCloudBuildsforanXcodeCloudProduct(ctx, productID, nil)
	if err != nil {
		return fmt.Errorf("list build runs: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintCIBuildRuns(all)
	}

	return printer.PrintCIBuildRuns(resp.Data)
}

func runXCBuildsGet(cmd *cobra.Command, args []string) error {
	runID := args[0]
	ctx := getContext()

	resp, err := apiClient.ReadXcodeCloudBuildInformation(ctx, runID, nil)
	if err != nil {
		return fmt.Errorf("get build run: %w", err)
	}

	return printer.PrintCIBuildRun(resp.Data)
}
