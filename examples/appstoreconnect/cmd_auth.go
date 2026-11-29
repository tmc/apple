package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication",
	Long:  `Configure and test App Store Connect API authentication.`,
}

var authLoginCmd = &cobra.Command{
	Use:   "login",
	Short: "Configure authentication credentials",
	Long: `Set up authentication for App Store Connect API.

You'll need:
  - API Key ID (10 characters, e.g., ABC123DEFG)
  - Issuer ID (UUID from App Store Connect)
  - Private key file (.p8 downloaded from App Store Connect)

Get these from: https://appstoreconnect.apple.com/access/api

Credentials are stored in:
  - Keychain (default): Securely stored in macOS Keychain
  - Config file (--no-keychain): ~/.appstoreconnect/config.yaml`,
	RunE: runAuthLogin,
}

var authTestCmd = &cobra.Command{
	Use:   "test",
	Short: "Test authentication",
	Long:  `Verify credentials by making a test API call.`,
	RunE:  runAuthTest,
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status",
	RunE:  runAuthStatus,
}

var authTokenCmd = &cobra.Command{
	Use:   "token",
	Short: "Generate and display a JWT token",
	Long:  `Generate a JWT token for debugging or use with other tools.`,
	RunE:  runAuthToken,
}

var authLogoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Remove stored credentials",
	RunE:  runAuthLogout,
}

func init() {
	authLoginCmd.Flags().String("key-id", "", "API Key ID")
	authLoginCmd.Flags().String("issuer-id", "", "Issuer ID")
	authLoginCmd.Flags().String("key-file", "", "Path to .p8 private key file")
	authLoginCmd.Flags().String("profile", "default", "Profile name to save as")
	authLoginCmd.Flags().Bool("no-keychain", false, "Store in config file instead of Keychain")

	authLogoutCmd.Flags().String("profile", "default", "Profile to remove")
	authLogoutCmd.Flags().Bool("no-keychain", false, "Remove from config file instead of Keychain")

	authCmd.AddCommand(authLoginCmd)
	authCmd.AddCommand(authTestCmd)
	authCmd.AddCommand(authStatusCmd)
	authCmd.AddCommand(authTokenCmd)
	authCmd.AddCommand(authLogoutCmd)
}

func runAuthLogin(cmd *cobra.Command, args []string) error {
	reader := bufio.NewReader(os.Stdin)

	// Get values from flags or prompt
	keyID, _ := cmd.Flags().GetString("key-id")
	issuerID, _ := cmd.Flags().GetString("issuer-id")
	keyFile, _ := cmd.Flags().GetString("key-file")
	profileName, _ := cmd.Flags().GetString("profile")
	noKeychain, _ := cmd.Flags().GetBool("no-keychain")
	useKeychain := !noKeychain

	fmt.Println("App Store Connect Authentication Setup")
	fmt.Println("======================================")
	fmt.Println()
	fmt.Println("To create an API key:")
	fmt.Println("  1. Go to https://appstoreconnect.apple.com/access/integrations/api")
	fmt.Println("  2. Click the '+' button to generate a new key")
	fmt.Println("  3. Enter a name and select access level (Admin recommended)")
	fmt.Println("  4. Click 'Generate' and download the .p8 file (only available once!)")
	fmt.Println("  5. Copy the Key ID (10 chars) shown in the table")
	fmt.Println("  6. Copy the Issuer ID from the top of the page")
	fmt.Println()

	// Key ID
	if keyID == "" {
		fmt.Print("API Key ID: ")
		keyID, _ = reader.ReadString('\n')
		keyID = strings.TrimSpace(keyID)
	}
	if keyID == "" {
		return fmt.Errorf("API Key ID is required")
	}
	if len(keyID) != 10 {
		fmt.Printf("Warning: Key ID '%s' is %d characters (expected 10)\n", keyID, len(keyID))
	}

	// Issuer ID
	if issuerID == "" {
		fmt.Print("Issuer ID: ")
		issuerID, _ = reader.ReadString('\n')
		issuerID = strings.TrimSpace(issuerID)
	}
	if issuerID == "" {
		return fmt.Errorf("Issuer ID is required")
	}

	// Key file - try to auto-detect
	if keyFile == "" {
		keyFile = findKeyFile(keyID)
		if keyFile != "" {
			fmt.Printf("Found key file: %s\n", keyFile)
			fmt.Print("Use this file? [Y/n]: ")
			answer, _ := reader.ReadString('\n')
			answer = strings.TrimSpace(strings.ToLower(answer))
			if answer == "n" || answer == "no" {
				keyFile = ""
			}
		}
	}

	if keyFile == "" {
		fmt.Print("Path to .p8 key file: ")
		keyFile, _ = reader.ReadString('\n')
		keyFile = strings.TrimSpace(keyFile)
	}
	if keyFile == "" {
		return fmt.Errorf("private key file is required")
	}

	// Expand and validate key file
	keyFile = expandPath(keyFile)
	if _, err := os.Stat(keyFile); os.IsNotExist(err) {
		return fmt.Errorf("key file not found: %s", keyFile)
	}

	// Read and validate the key
	keyData, err := os.ReadFile(keyFile)
	if err != nil {
		return fmt.Errorf("read key file: %w", err)
	}

	if _, err := parsePrivateKey(keyData); err != nil {
		return fmt.Errorf("invalid private key: %w", err)
	}
	fmt.Println("✓ Private key validated")

	// Create profile for testing
	testProfile := &ConfigProfile{
		KeyID:      keyID,
		IssuerID:   issuerID,
		KeyContent: string(keyData), // Use content for testing
	}

	// Test authentication
	fmt.Println()
	fmt.Println("Testing authentication...")

	testTokenGen, err := NewTokenGenerator(testProfile)
	if err != nil {
		return fmt.Errorf("create token generator: %w", err)
	}

	testClient := newAPIClient(testTokenGen, false)
	resp, err := testClient.ListApps(getContext(), nil)
	if err != nil {
		fmt.Printf("✗ Authentication failed: %v\n", err)
		fmt.Println()
		fmt.Print("Save credentials anyway? [y/N]: ")
		answer, _ := reader.ReadString('\n')
		answer = strings.TrimSpace(strings.ToLower(answer))
		if answer != "y" && answer != "yes" {
			return fmt.Errorf("authentication failed, credentials not saved")
		}
	} else {
		fmt.Println("✓ Authentication successful")
		if len(resp.Data) > 0 {
			fmt.Printf("  Found %d app(s)\n", len(resp.Data))
		}
	}

	// Save credentials
	fmt.Println()

	if useKeychain {
		// Store in keychain
		creds := &KeychainCredentials{
			KeyID:      keyID,
			IssuerID:   issuerID,
			PrivateKey: keyData,
		}
		if err := SaveToKeychain(profileName, creds); err != nil {
			return fmt.Errorf("save to keychain: %w", err)
		}
		fmt.Printf("✓ Credentials stored in Keychain (profile: %s)\n", profileName)
	} else {
		// Store in config file
		configPath := flagConfigPath
		if configPath == "" {
			configPath = DefaultConfigPath()
		}

		existingCfg, _, _ := LoadConfig(configPath, "")
		if existingCfg == nil {
			existingCfg = &Config{
				Profiles: make(map[string]ConfigProfile),
				Defaults: ConfigDefaults{
					OutputFormat: "table",
					PageSize:     100,
				},
			}
		}

		// Store key path (not content) in config
		existingCfg.Profiles[profileName] = ConfigProfile{
			KeyID:    keyID,
			IssuerID: issuerID,
			KeyPath:  keyFile,
		}
		if existingCfg.DefaultProfile == "" {
			existingCfg.DefaultProfile = profileName
		}

		if err := SaveConfig(existingCfg, configPath); err != nil {
			return fmt.Errorf("save config: %w", err)
		}

		fmt.Printf("✓ Credentials saved to profile '%s'\n", profileName)
		fmt.Printf("  Config file: %s\n", configPath)
	}

	fmt.Println()
	fmt.Println("You can now use commands like:")
	fmt.Println("  asc apps list")
	fmt.Println("  asc devices list")
	fmt.Println("  asc profiles list")

	return nil
}

func runAuthTest(cmd *cobra.Command, args []string) error {
	fmt.Println("Testing authentication...")
	fmt.Println()

	// Show current config
	fmt.Printf("Key ID:    %s\n", profile.KeyID)
	fmt.Printf("Issuer ID: %s\n", maskUUID(profile.IssuerID))
	if profile.KeyPath != "" {
		fmt.Printf("Key Path:  %s\n", profile.KeyPath)
	} else {
		fmt.Println("Key:       (keychain/inline)")
	}
	fmt.Println()

	// Test API call
	resp, err := apiClient.ListApps(getContext(), nil)
	if err != nil {
		fmt.Printf("✗ Authentication failed: %v\n", err)
		return err
	}

	fmt.Println("✓ Authentication successful")
	fmt.Printf("  Found %d app(s)\n", len(resp.Data))

	if len(resp.Data) > 0 {
		fmt.Printf("  First app: %s (%s)\n", deref(resp.Data[0].Attributes.Name), deref(resp.Data[0].Attributes.BundleID))
	}

	return nil
}

func runAuthStatus(cmd *cobra.Command, args []string) error {
	configPath := flagConfigPath
	if configPath == "" {
		configPath = DefaultConfigPath()
	}

	cfg, currentProfile, err := LoadConfig(configPath, flagProfile)
	if err != nil {
		return err
	}

	fmt.Println("Authentication Status")
	fmt.Println("=====================")
	fmt.Println()

	// Config file
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		fmt.Printf("Config file:    %s (not found)\n", configPath)
	} else {
		fmt.Printf("Config file:    %s\n", configPath)
	}

	// Current profile
	profileName := flagProfile
	if profileName == "" {
		profileName = os.Getenv("ASC_PROFILE")
	}
	if profileName == "" {
		profileName = cfg.DefaultProfile
	}
	if profileName == "" {
		profileName = "(none)"
	}
	fmt.Printf("Active profile: %s\n", profileName)
	fmt.Println()

	// Credentials status
	fmt.Println("Credentials:")
	if currentProfile.KeyID != "" {
		fmt.Printf("  Key ID:     %s", currentProfile.KeyID)
		if os.Getenv("ASC_KEY_ID") != "" {
			fmt.Print(" (from ASC_KEY_ID)")
		}
		fmt.Println()
	} else {
		fmt.Println("  Key ID:     (not set)")
	}

	if currentProfile.IssuerID != "" {
		fmt.Printf("  Issuer ID:  %s", maskUUID(currentProfile.IssuerID))
		if os.Getenv("ASC_ISSUER_ID") != "" {
			fmt.Print(" (from ASC_ISSUER_ID)")
		}
		fmt.Println()
	} else {
		fmt.Println("  Issuer ID:  (not set)")
	}

	if currentProfile.KeyPath != "" {
		keyPath := expandPath(currentProfile.KeyPath)
		exists := "✓"
		if _, err := os.Stat(keyPath); os.IsNotExist(err) {
			exists = "✗ not found"
		}
		fmt.Printf("  Key file:   %s (%s)", currentProfile.KeyPath, exists)
		if os.Getenv("ASC_KEY_PATH") != "" {
			fmt.Print(" (from ASC_KEY_PATH)")
		}
		fmt.Println()
	} else if currentProfile.KeyContent != "" {
		fmt.Println("  Key:        (inline content)")
	} else {
		fmt.Println("  Key file:   (not set)")
	}

	// Config file profiles
	if len(cfg.Profiles) > 0 {
		fmt.Println()
		fmt.Println("Config profiles:")
		for name := range cfg.Profiles {
			marker := "  "
			if name == profileName {
				marker = "* "
			}
			fmt.Printf("%s%s\n", marker, name)
		}
	}

	// Keychain profiles
	keychainProfiles, _ := ListKeychainProfiles()
	if len(keychainProfiles) > 0 {
		fmt.Println()
		fmt.Println("Keychain profiles:")
		for _, name := range keychainProfiles {
			fmt.Printf("  %s\n", name)
		}
	}

	return nil
}

func runAuthToken(cmd *cobra.Command, args []string) error {
	token, err := tokenGen.Token()
	if err != nil {
		return err
	}

	fmt.Println(token)
	return nil
}

func runAuthLogout(cmd *cobra.Command, args []string) error {
	profileName, _ := cmd.Flags().GetString("profile")
	noKeychain, _ := cmd.Flags().GetBool("no-keychain")

	if !noKeychain {
		if err := DeleteFromKeychain(profileName); err != nil {
			return fmt.Errorf("remove from keychain: %w", err)
		}
		fmt.Printf("✓ Removed profile '%s' from Keychain\n", profileName)
	} else {
		configPath := flagConfigPath
		if configPath == "" {
			configPath = DefaultConfigPath()
		}

		cfg, _, err := LoadConfig(configPath, "")
		if err != nil {
			return err
		}

		if _, ok := cfg.Profiles[profileName]; !ok {
			return fmt.Errorf("profile '%s' not found", profileName)
		}

		delete(cfg.Profiles, profileName)
		if cfg.DefaultProfile == profileName {
			cfg.DefaultProfile = ""
			// Set a new default if profiles remain
			for name := range cfg.Profiles {
				cfg.DefaultProfile = name
				break
			}
		}

		if err := SaveConfig(cfg, configPath); err != nil {
			return fmt.Errorf("save config: %w", err)
		}

		fmt.Printf("✓ Removed profile '%s' from config\n", profileName)
	}

	return nil
}

// Helper functions

func findKeyFile(keyID string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	// Common locations for .p8 files
	locations := []string{
		filepath.Join(home, ".appstoreconnect", "keys", fmt.Sprintf("AuthKey_%s.p8", keyID)),
		filepath.Join(home, ".appstoreconnect", fmt.Sprintf("AuthKey_%s.p8", keyID)),
		filepath.Join(home, "Downloads", fmt.Sprintf("AuthKey_%s.p8", keyID)),
		filepath.Join(home, fmt.Sprintf("AuthKey_%s.p8", keyID)),
		filepath.Join(".", fmt.Sprintf("AuthKey_%s.p8", keyID)),
	}

	for _, loc := range locations {
		if _, err := os.Stat(loc); err == nil {
			return loc
		}
	}

	return ""
}

func expandPath(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, path[2:])
		}
	}
	return path
}

func maskUUID(uuid string) string {
	if len(uuid) < 8 {
		return uuid
	}
	// Show first 8 chars, mask the rest
	return uuid[:8] + "..." + uuid[len(uuid)-4:]
}
