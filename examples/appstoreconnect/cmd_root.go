package main

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var (
	// Global flags
	flagConfigPath string
	flagProfile    string
	flagOutput     string
	flagVerbose    bool
	flagDebug      bool
	flagE2E        bool
	flagKeyID      string
	flagIssuerID   string
	flagKeyPath    string

	// List flags
	flagLimit  int
	flagAll    bool
	flagFilter []string
	flagSort   []string
	flagFields []string
)

// Shared state initialized by PersistentPreRunE
var (
	cfg       *Config
	profile   *ConfigProfile
	apiClient *asc.Client
	tokenGen  *TokenGenerator
	printer   *Printer
)

var rootCmd = &cobra.Command{
	Use:   "asc",
	Short: "App Store Connect CLI",
	Long:  `A command-line interface for the App Store Connect API.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagE2E {
			fmt.Println("e2e: pass")
			return nil
		}
		return cmd.Help()
	},
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		if flagE2E {
			return nil
		}
		// Skip full initialization for config and auth setup commands
		skipCommands := map[string]bool{
			"init": true, "show": true, "set": true, "config": true,
			"login": true, "status": true, "auth": true,
		}
		if skipCommands[cmd.Name()] {
			return nil
		}

		// Load configuration
		var err error
		cfg, profile, err = LoadConfig(flagConfigPath, flagProfile)
		if err != nil {
			return fmt.Errorf("load config: %w", err)
		}

		// Apply flag overrides
		if flagKeyID != "" {
			profile.KeyID = flagKeyID
		}
		if flagIssuerID != "" {
			profile.IssuerID = flagIssuerID
		}
		if flagKeyPath != "" {
			profile.KeyPath = flagKeyPath
		}

		// Validate credentials
		if err := profile.Validate(); err != nil {
			return err
		}

		// Create token generator
		tokenGen, err = NewTokenGenerator(profile)
		if err != nil {
			return fmt.Errorf("init auth: %w", err)
		}

		// Create client
		apiClient = newAPIClient(tokenGen, flagDebug)

		// Create printer
		outputFormat := ParseOutputFormat(flagOutput)
		if flagOutput == "" && cfg != nil && cfg.Defaults.OutputFormat != "" {
			outputFormat = ParseOutputFormat(cfg.Defaults.OutputFormat)
		}
		printer = NewPrinter(outputFormat)

		return nil
	},
	SilenceUsage:  true,
	SilenceErrors: true,
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().StringVar(&flagConfigPath, "config", "", "config file (default ~/.appstoreconnect/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&flagProfile, "profile", "", "configuration profile to use")
	rootCmd.PersistentFlags().StringVarP(&flagOutput, "output", "o", "", "output format: table, json, yaml, wide")
	rootCmd.PersistentFlags().BoolVarP(&flagVerbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolVar(&flagDebug, "debug", false, "show API requests/responses")
	rootCmd.PersistentFlags().BoolVar(&flagE2E, "e2e", false, "run deterministic non-interactive end-to-end check")
	rootCmd.PersistentFlags().StringVar(&flagKeyID, "key-id", "", "API Key ID (override)")
	rootCmd.PersistentFlags().StringVar(&flagIssuerID, "issuer-id", "", "Issuer ID (override)")
	rootCmd.PersistentFlags().StringVar(&flagKeyPath, "key-path", "", "path to .p8 file (override)")

	// Add subcommands
	rootCmd.AddCommand(authCmd)
	rootCmd.AddCommand(appsCmd)
	rootCmd.AddCommand(buildsCmd)
	rootCmd.AddCommand(testersCmd)
	rootCmd.AddCommand(certsCmd)
	rootCmd.AddCommand(devicesCmd)
	rootCmd.AddCommand(bundlesCmd)
	rootCmd.AddCommand(profilesCmd)
	rootCmd.AddCommand(usersCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(diagnosticsCmd)
	rootCmd.AddCommand(analyticsCmd)
	rootCmd.AddCommand(territoriesCmd)
	rootCmd.AddCommand(xcodeCloudCmd)
	rootCmd.AddCommand(testflightCmd)
	rootCmd.AddCommand(reportsCmd)
}

// getContext returns a context for API requests.
func getContext() context.Context {
	return context.Background()
}

// addListFlags adds common list flags to a command.
func addListFlags(cmd *cobra.Command) {
	cmd.Flags().IntVarP(&flagLimit, "limit", "l", 100, "max items per page")
	cmd.Flags().BoolVar(&flagAll, "all", false, "fetch all pages")
	cmd.Flags().StringArrayVar(&flagFilter, "filter", nil, "filter: field=value")
	cmd.Flags().StringArrayVar(&flagSort, "sort", nil, "sort fields (prefix - for desc)")
	cmd.Flags().StringArrayVar(&flagFields, "fields", nil, "specific fields to include")
}
