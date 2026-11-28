package main

import (
	"strings"

	asc "github.com/tmc/apple/appstoreconnectapi"
)

// errorHint returns a contextual hint for common API errors.
// The caller provides the operation context so the hint can be specific.
func errorHint(apiErr *asc.APIError, operation string) string {
	switch operation {
	case "createBetaGroup":
		if apiErr.IsForbidden() {
			return "\nHint: Creating an external beta group requires at least one build uploaded to App Store Connect.\nUpload a build via Xcode or `xcodebuild` first, then retry."
		}
	case "addBetaTester":
		if apiErr.IsConflict() {
			for _, e := range apiErr.Errors {
				if strings.Contains(e.Detail, "betaGroups") || strings.Contains(e.Detail, "builds") {
					return "\nHint: Adding a beta tester requires a beta group or build relationship.\nCreate a group first: asc testers groups create --app <app-id> --name <group-name>\nThen: asc testers add --email <email> --groups <group-id>"
				}
			}
		}
	case "inviteUser":
		if apiErr.IsForbidden() {
			return "\nHint: Inviting users requires an API key with Admin or App Manager role.\nCheck your key's permissions at https://appstoreconnect.apple.com/access/integrations/api"
		}
	}
	return ""
}

// ErrNotConfigured is returned when credentials are not configured.
type ErrNotConfigured struct {
	Message string
}

func (e *ErrNotConfigured) Error() string {
	return e.Message
}

// ErrInvalidCredentials is returned when credentials are invalid.
type ErrInvalidCredentials struct {
	Message string
}

func (e *ErrInvalidCredentials) Error() string {
	return e.Message
}
