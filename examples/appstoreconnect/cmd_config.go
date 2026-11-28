package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage CLI configuration",
	Long:  `Initialize, view, and modify CLI configuration.`,
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize configuration interactively",
	RunE:  runConfigInit,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Display current configuration",
	RunE:  runConfigShow,
}

var configSetCmd = &cobra.Command{
	Use:   "set <key> <value>",
	Short: "Set a configuration value",
	Args:  cobra.ExactArgs(2),
	RunE:  runConfigSet,
}

func init() {
	configCmd.AddCommand(configInitCmd)
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configSetCmd)
}

func runConfigInit(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("App Store Connect CLI Configuration")
	fmt.Println("====================================")
	fmt.Println()
	fmt.Println("You'll need API credentials from App Store Connect.")
	fmt.Println("See: https://developer.apple.com/documentation/appstoreconnectapi/creating-api-keys-for-app-store-connect-api")
	fmt.Println()

	// Profile name
	fmt.Print("Profile name [default]: ")
	profileName, _ := reader.ReadString('\n')
	profileName = strings.TrimSpace(profileName)
	if profileName == "" {
		profileName = "default"
	}

	// Key ID
	fmt.Print("API Key ID: ")
	keyID, _ := reader.ReadString('\n')
	keyID = strings.TrimSpace(keyID)
	if keyID == "" {
		return fmt.Errorf("API Key ID is required")
	}

	// Issuer ID
	fmt.Print("Issuer ID: ")
	issuerID, _ := reader.ReadString('\n')
	issuerID = strings.TrimSpace(issuerID)
	if issuerID == "" {
		return fmt.Errorf("Issuer ID is required")
	}

	// Key path
	defaultKeyPath := fmt.Sprintf("~/.appstoreconnect/keys/AuthKey_%s.p8", keyID)
	fmt.Printf("Private key path [%s]: ", defaultKeyPath)
	keyPath, _ := reader.ReadString('\n')
	keyPath = strings.TrimSpace(keyPath)
	if keyPath == "" {
		keyPath = defaultKeyPath
	}

	// Create config
	config := &Config{
		DefaultProfile: profileName,
		Profiles: map[string]ConfigProfile{
			profileName: {
				KeyID:    keyID,
				IssuerID: issuerID,
				KeyPath:  keyPath,
			},
		},
		Defaults: ConfigDefaults{
			OutputFormat: "table",
			PageSize:     100,
		},
	}

	// Determine config path
	configPath := flagConfigPath
	if configPath == "" {
		configPath = DefaultConfigPath()
	}

	// Create key directory if needed
	if strings.HasPrefix(keyPath, "~/.appstoreconnect/keys/") {
		home, _ := os.UserHomeDir()
		keyDir := filepath.Join(home, ".appstoreconnect", "keys")
		if err := os.MkdirAll(keyDir, 0700); err != nil {
			return fmt.Errorf("create keys directory: %w", err)
		}
		fmt.Printf("\nCreated keys directory: %s\n", keyDir)
	}

	// Save config
	if err := SaveConfig(config, configPath); err != nil {
		return err
	}

	fmt.Printf("\nConfiguration saved to: %s\n", configPath)
	fmt.Println()
	fmt.Println("Next steps:")
	fmt.Printf("1. Download your API key from App Store Connect\n")
	fmt.Printf("2. Save it to: %s\n", strings.Replace(keyPath, "~", "$HOME", 1))
	fmt.Println("3. Test with: asc apps list --limit 1")

	return nil
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	configPath := flagConfigPath
	if configPath == "" {
		configPath = DefaultConfigPath()
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No configuration file found.")
			fmt.Println("Run 'asc config init' to create one.")
			return nil
		}
		return fmt.Errorf("read config: %w", err)
	}

	fmt.Printf("Configuration file: %s\n\n", configPath)

	// Parse and redisplay (to handle any sensitive data masking in future)
	var config Config
	if err := yaml.Unmarshal(data, &config); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}

	// Re-marshal with indentation
	output, err := yaml.Marshal(&config)
	if err != nil {
		return fmt.Errorf("format config: %w", err)
	}

	fmt.Println(string(output))

	// Show environment overrides if present
	if v := os.Getenv("ASC_KEY_ID"); v != "" {
		fmt.Println("Environment overrides:")
		fmt.Printf("  ASC_KEY_ID=%s\n", v)
	}
	if v := os.Getenv("ASC_ISSUER_ID"); v != "" {
		if os.Getenv("ASC_KEY_ID") == "" {
			fmt.Println("Environment overrides:")
		}
		fmt.Printf("  ASC_ISSUER_ID=%s\n", v)
	}
	if v := os.Getenv("ASC_KEY_PATH"); v != "" {
		if os.Getenv("ASC_KEY_ID") == "" && os.Getenv("ASC_ISSUER_ID") == "" {
			fmt.Println("Environment overrides:")
		}
		fmt.Printf("  ASC_KEY_PATH=%s\n", v)
	}

	return nil
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key := args[0]
	value := args[1]

	configPath := flagConfigPath
	if configPath == "" {
		configPath = DefaultConfigPath()
	}

	// Load existing config
	config, _, err := LoadConfig(configPath, "")
	if err != nil {
		return err
	}

	// Determine which profile to modify
	profileName := flagProfile
	if profileName == "" {
		profileName = config.DefaultProfile
	}
	if profileName == "" {
		profileName = "default"
	}

	// Ensure profile exists
	if config.Profiles == nil {
		config.Profiles = make(map[string]ConfigProfile)
	}
	p := config.Profiles[profileName]

	// Set value
	switch key {
	case "key_id":
		p.KeyID = value
	case "issuer_id":
		p.IssuerID = value
	case "key_path":
		p.KeyPath = value
	case "output_format":
		config.Defaults.OutputFormat = value
	case "page_size":
		var pageSize int
		if _, err := fmt.Sscanf(value, "%d", &pageSize); err != nil {
			return fmt.Errorf("invalid page_size: %w", err)
		}
		config.Defaults.PageSize = pageSize
	case "default_profile":
		config.DefaultProfile = value
	default:
		return fmt.Errorf("unknown configuration key: %s", key)
	}

	config.Profiles[profileName] = p

	// Save
	if err := SaveConfig(config, configPath); err != nil {
		return err
	}

	fmt.Printf("Set %s = %s\n", key, value)
	return nil
}
