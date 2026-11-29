package main

import (
	"fmt"

	"github.com/spf13/cobra"
)

var territoriesCmd = &cobra.Command{
	Use:   "territories",
	Short: "List App Store territories",
	Long:  `List all available App Store territories and their currencies.`,
}

var territoriesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all territories",
	RunE:  runTerritoriesList,
}

func init() {
	addListFlags(territoriesListCmd)
	territoriesCmd.AddCommand(territoriesListCmd)
}

func runTerritoriesList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListTerritories(ctx, nil)
	if err != nil {
		return fmt.Errorf("list territories: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintTerritories(all)
	}

	return printer.PrintTerritories(resp.Data)
}
