package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os/exec"
	"strings"
)

const (
	keychainService = "com.appstoreconnect.cli"
	keychainLabel   = "App Store Connect CLI"
)

// KeychainCredentials holds credentials stored in keychain.
type KeychainCredentials struct {
	KeyID      string
	IssuerID   string
	PrivateKey []byte
}

// SaveToKeychain stores credentials in the macOS keychain.
func SaveToKeychain(profile string, creds *KeychainCredentials) error {
	account := formatAccount(profile)

	// Encode credentials as a single blob: keyID|issuerID|base64(privateKey)
	keyB64 := base64.StdEncoding.EncodeToString(creds.PrivateKey)
	data := fmt.Sprintf("%s|%s|%s", creds.KeyID, creds.IssuerID, keyB64)

	// Delete existing entry first (ignore errors)
	deleteFromKeychain(profile)

	// Add new entry
	cmd := exec.Command("security", "add-generic-password",
		"-a", account,
		"-s", keychainService,
		"-l", fmt.Sprintf("%s (%s)", keychainLabel, profile),
		"-w", data,
		"-U", // Update if exists
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("keychain add: %s", strings.TrimSpace(stderr.String()))
	}

	return nil
}

// LoadFromKeychain retrieves credentials from the macOS keychain.
func LoadFromKeychain(profile string) (*KeychainCredentials, error) {
	account := formatAccount(profile)

	cmd := exec.Command("security", "find-generic-password",
		"-a", account,
		"-s", keychainService,
		"-w", // Output password only
	)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if strings.Contains(errMsg, "could not be found") || strings.Contains(errMsg, "SecKeychainSearchCopyNext") {
			return nil, fmt.Errorf("no credentials found for profile '%s'", profile)
		}
		return nil, fmt.Errorf("keychain lookup: %s", errMsg)
	}

	// Parse credentials: keyID|issuerID|base64(privateKey)
	data := strings.TrimSpace(stdout.String())
	parts := strings.SplitN(data, "|", 3)
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid keychain data format")
	}

	privateKey, err := base64.StdEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("decode private key: %w", err)
	}

	return &KeychainCredentials{
		KeyID:      parts[0],
		IssuerID:   parts[1],
		PrivateKey: privateKey,
	}, nil
}

// DeleteFromKeychain removes credentials from the keychain.
func DeleteFromKeychain(profile string) error {
	return deleteFromKeychain(profile)
}

func deleteFromKeychain(profile string) error {
	account := formatAccount(profile)

	cmd := exec.Command("security", "delete-generic-password",
		"-a", account,
		"-s", keychainService,
	)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		errMsg := strings.TrimSpace(stderr.String())
		if strings.Contains(errMsg, "could not be found") {
			return nil // Not an error if it doesn't exist
		}
		return fmt.Errorf("keychain delete: %s", errMsg)
	}

	return nil
}

// KeychainProfileExists checks if credentials exist in keychain.
func KeychainProfileExists(profile string) bool {
	_, err := LoadFromKeychain(profile)
	return err == nil
}

// ListKeychainProfiles lists all stored profiles in keychain.
func ListKeychainProfiles() ([]string, error) {
	cmd := exec.Command("security", "dump-keychain")

	var stdout bytes.Buffer
	cmd.Stdout = &stdout

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("dump keychain: %w", err)
	}

	var profiles []string
	lines := strings.Split(stdout.String(), "\n")

	// Look for our service and extract accounts
	inGenericPassword := false
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "class: \"genp\"") {
			inGenericPassword = true
			continue
		}
		if inGenericPassword && strings.HasPrefix(line, "class:") {
			inGenericPassword = false
			continue
		}
		if inGenericPassword {
			// Look for svce (service) matching ours
			if strings.Contains(line, fmt.Sprintf("\"svce\"<blob>=\"%s\"", keychainService)) {
				// Find the account in nearby lines
				continue
			}
			// Extract account name
			if strings.Contains(line, "\"acct\"<blob>=") {
				// Parse account: "acct"<blob>="asc:profilename"
				start := strings.Index(line, "=\"")
				end := strings.LastIndex(line, "\"")
				if start > 0 && end > start+2 {
					account := line[start+2 : end]
					if strings.HasPrefix(account, "asc:") {
						profiles = append(profiles, strings.TrimPrefix(account, "asc:"))
					}
				}
			}
		}
	}

	return profiles, nil
}

func formatAccount(profile string) string {
	return "asc:" + profile
}

// GetPrivateKeyFromKeychain gets just the private key for a profile.
func GetPrivateKeyFromKeychain(profile string) ([]byte, error) {
	creds, err := LoadFromKeychain(profile)
	if err != nil {
		return nil, err
	}
	return creds.PrivateKey, nil
}
