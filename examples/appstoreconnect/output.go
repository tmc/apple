package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/olekukonko/tablewriter"
	asc "github.com/tmc/apple/appstoreconnectapi"
	"gopkg.in/yaml.v3"
)

// OutputFormat represents the output format.
type OutputFormat string

const (
	FormatTable OutputFormat = "table"
	FormatJSON  OutputFormat = "json"
	FormatYAML  OutputFormat = "yaml"
	FormatWide  OutputFormat = "wide"
)

// ParseOutputFormat parses an output format string.
func ParseOutputFormat(s string) OutputFormat {
	switch strings.ToLower(s) {
	case "json":
		return FormatJSON
	case "yaml":
		return FormatYAML
	case "wide":
		return FormatWide
	default:
		return FormatTable
	}
}

// Printer handles formatted output.
type Printer struct {
	format OutputFormat
	writer io.Writer
}

// NewPrinter creates a new printer with the given format.
func NewPrinter(format OutputFormat) *Printer {
	return &Printer{
		format: format,
		writer: os.Stdout,
	}
}

// PrintJSON outputs data as JSON.
func (p *Printer) PrintJSON(data interface{}) error {
	enc := json.NewEncoder(p.writer)
	enc.SetIndent("", "  ")
	return enc.Encode(data)
}

// PrintYAML outputs data as YAML.
func (p *Printer) PrintYAML(data interface{}) error {
	enc := yaml.NewEncoder(p.writer)
	enc.SetIndent(2)
	return enc.Encode(data)
}

// PrintTable outputs data as a table.
func (p *Printer) PrintTable(headers []string, rows [][]string) {
	table := tablewriter.NewWriter(p.writer)
	table.SetHeader(headers)
	table.SetBorder(false)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")
	table.SetNoWhiteSpace(true)
	table.AppendBulk(rows)
	table.Render()
}

// PrintApps prints a list of apps.
func (p *Printer) PrintApps(apps []asc.App) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(apps)
	case FormatYAML:
		return p.PrintYAML(apps)
	case FormatWide:
		headers := []string{"ID", "NAME", "BUNDLE ID", "SKU", "LOCALE"}
		rows := make([][]string, len(apps))
		for i, app := range apps {
			rows[i] = []string{
				app.ID,
				deref(app.Attributes.Name),
				deref(app.Attributes.BundleID),
				deref(app.Attributes.SKU),
				deref(app.Attributes.PrimaryLocale),
			}
		}
		p.PrintTable(headers, rows)
	default:
		headers := []string{"ID", "NAME", "BUNDLE ID"}
		rows := make([][]string, len(apps))
		for i, app := range apps {
			rows[i] = []string{
				app.ID,
				deref(app.Attributes.Name),
				deref(app.Attributes.BundleID),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintApp prints a single app.
func (p *Printer) PrintApp(app asc.App) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(app)
	case FormatYAML:
		return p.PrintYAML(app)
	default:
		fmt.Fprintf(p.writer, "ID:       %s\n", app.ID)
		fmt.Fprintf(p.writer, "Name:     %s\n", deref(app.Attributes.Name))
		fmt.Fprintf(p.writer, "Bundle:   %s\n", deref(app.Attributes.BundleID))
		fmt.Fprintf(p.writer, "SKU:      %s\n", deref(app.Attributes.SKU))
		fmt.Fprintf(p.writer, "Locale:   %s\n", deref(app.Attributes.PrimaryLocale))
	}
	return nil
}

// PrintBuilds prints a list of builds.
func (p *Printer) PrintBuilds(builds []asc.Build) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(builds)
	case FormatYAML:
		return p.PrintYAML(builds)
	case FormatWide:
		headers := []string{"ID", "VERSION", "STATE", "UPLOADED", "EXPIRES", "EXPIRED"}
		rows := make([][]string, len(builds))
		for i, b := range builds {
			uploaded := ""
			if b.Attributes.UploadedDate != nil {
				uploaded = b.Attributes.UploadedDate.Format("2006-01-02")
			}
			expires := ""
			if b.Attributes.ExpirationDate != nil {
				expires = b.Attributes.ExpirationDate.Format("2006-01-02")
			}
			expired := "No"
			if deref(b.Attributes.Expired) {
				expired = "Yes"
			}
			rows[i] = []string{
				b.ID,
				deref(b.Attributes.Version),
				string(deref(b.Attributes.ProcessingState)),
				uploaded,
				expires,
				expired,
			}
		}
		p.PrintTable(headers, rows)
	default:
		headers := []string{"ID", "VERSION", "STATE", "UPLOADED"}
		rows := make([][]string, len(builds))
		for i, b := range builds {
			uploaded := ""
			if b.Attributes.UploadedDate != nil {
				uploaded = b.Attributes.UploadedDate.Format("2006-01-02")
			}
			rows[i] = []string{
				b.ID,
				deref(b.Attributes.Version),
				string(deref(b.Attributes.ProcessingState)),
				uploaded,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintBuild prints a single build.
func (p *Printer) PrintBuild(build asc.Build) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(build)
	case FormatYAML:
		return p.PrintYAML(build)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", build.ID)
		fmt.Fprintf(p.writer, "Version:    %s\n", deref(build.Attributes.Version))
		fmt.Fprintf(p.writer, "State:      %s\n", string(deref(build.Attributes.ProcessingState)))
		if build.Attributes.UploadedDate != nil {
			fmt.Fprintf(p.writer, "Uploaded:   %s\n", build.Attributes.UploadedDate.Format("2006-01-02 15:04"))
		}
		if build.Attributes.ExpirationDate != nil {
			fmt.Fprintf(p.writer, "Expires:    %s\n", build.Attributes.ExpirationDate.Format("2006-01-02"))
		}
		fmt.Fprintf(p.writer, "Expired:    %v\n", deref(build.Attributes.Expired))
		if deref(build.Attributes.MinOsVersion) != "" {
			fmt.Fprintf(p.writer, "Min OS:     %s\n", deref(build.Attributes.MinOsVersion))
		}
	}
	return nil
}

// PrintVersions prints a list of app versions.
func (p *Printer) PrintVersions(versions []asc.AppStoreVersion) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(versions)
	case FormatYAML:
		return p.PrintYAML(versions)
	default:
		headers := []string{"ID", "VERSION", "PLATFORM", "STATE"}
		rows := make([][]string, len(versions))
		for i, v := range versions {
			rows[i] = []string{
				v.ID,
				deref(v.Attributes.VersionString),
				string(deref(v.Attributes.Platform)),
				string(deref(v.Attributes.AppStoreState)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintVersion prints a single app version.
func (p *Printer) PrintVersion(version asc.AppStoreVersion) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(version)
	case FormatYAML:
		return p.PrintYAML(version)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", version.ID)
		fmt.Fprintf(p.writer, "Version:    %s\n", deref(version.Attributes.VersionString))
		fmt.Fprintf(p.writer, "Platform:   %s\n", string(deref(version.Attributes.Platform)))
		fmt.Fprintf(p.writer, "State:      %s\n", string(deref(version.Attributes.AppStoreState)))
		if deref(version.Attributes.ReleaseType) != "" {
			fmt.Fprintf(p.writer, "Release:    %s\n", string(deref(version.Attributes.ReleaseType)))
		}
		if version.Attributes.CreatedDate != nil {
			fmt.Fprintf(p.writer, "Created:    %s\n", version.Attributes.CreatedDate.Format("2006-01-02"))
		}
	}
	return nil
}

// PrintCertificates prints a list of certificates.
func (p *Printer) PrintCertificates(certs []asc.Certificate) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(certs)
	case FormatYAML:
		return p.PrintYAML(certs)
	default:
		headers := []string{"ID", "NAME", "TYPE", "EXPIRES"}
		rows := make([][]string, len(certs))
		for i, c := range certs {
			expires := ""
			if c.Attributes.ExpirationDate != nil {
				expires = c.Attributes.ExpirationDate.Format("2006-01-02")
			}
			rows[i] = []string{
				c.ID,
				deref(c.Attributes.Name),
				string(deref(c.Attributes.CertificateType)),
				expires,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintCertificate prints a single certificate.
func (p *Printer) PrintCertificate(cert asc.Certificate) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(cert)
	case FormatYAML:
		return p.PrintYAML(cert)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", cert.ID)
		fmt.Fprintf(p.writer, "Name:       %s\n", deref(cert.Attributes.Name))
		fmt.Fprintf(p.writer, "Type:       %s\n", string(deref(cert.Attributes.CertificateType)))
		fmt.Fprintf(p.writer, "Serial:     %s\n", deref(cert.Attributes.SerialNumber))
		if cert.Attributes.ExpirationDate != nil {
			fmt.Fprintf(p.writer, "Expires:    %s\n", cert.Attributes.ExpirationDate.Format("2006-01-02"))
		}
	}
	return nil
}

// PrintDevices prints a list of devices.
func (p *Printer) PrintDevices(devices []asc.Device) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(devices)
	case FormatYAML:
		return p.PrintYAML(devices)
	case FormatWide:
		headers := []string{"ID", "NAME", "UDID", "PLATFORM", "CLASS", "STATUS", "MODEL"}
		rows := make([][]string, len(devices))
		for i, d := range devices {
			rows[i] = []string{
				d.ID,
				deref(d.Attributes.Name),
				deref(d.Attributes.Udid),
				string(deref(d.Attributes.Platform)),
				string(deref(d.Attributes.DeviceClass)),
				string(deref(d.Attributes.Status)),
				deref(d.Attributes.Model),
			}
		}
		p.PrintTable(headers, rows)
	default:
		headers := []string{"ID", "NAME", "PLATFORM", "STATUS"}
		rows := make([][]string, len(devices))
		for i, d := range devices {
			rows[i] = []string{
				d.ID,
				deref(d.Attributes.Name),
				string(deref(d.Attributes.Platform)),
				string(deref(d.Attributes.Status)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintDevice prints a single device.
func (p *Printer) PrintDevice(device asc.Device) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(device)
	case FormatYAML:
		return p.PrintYAML(device)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", device.ID)
		fmt.Fprintf(p.writer, "Name:       %s\n", deref(device.Attributes.Name))
		fmt.Fprintf(p.writer, "UDID:       %s\n", deref(device.Attributes.Udid))
		fmt.Fprintf(p.writer, "Platform:   %s\n", string(deref(device.Attributes.Platform)))
		fmt.Fprintf(p.writer, "Class:      %s\n", string(deref(device.Attributes.DeviceClass)))
		fmt.Fprintf(p.writer, "Status:     %s\n", string(deref(device.Attributes.Status)))
		if deref(device.Attributes.Model) != "" {
			fmt.Fprintf(p.writer, "Model:      %s\n", deref(device.Attributes.Model))
		}
		if device.Attributes.AddedDate != nil {
			fmt.Fprintf(p.writer, "Added:      %s\n", device.Attributes.AddedDate.Format("2006-01-02"))
		}
	}
	return nil
}

// PrintBundleIDs prints a list of bundle IDs.
func (p *Printer) PrintBundleIDs(bundles []asc.BundleID) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(bundles)
	case FormatYAML:
		return p.PrintYAML(bundles)
	default:
		headers := []string{"ID", "NAME", "IDENTIFIER", "PLATFORM"}
		rows := make([][]string, len(bundles))
		for i, b := range bundles {
			rows[i] = []string{
				b.ID,
				deref(b.Attributes.Name),
				deref(b.Attributes.Identifier),
				string(deref(b.Attributes.Platform)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintBundleID prints a single bundle ID.
func (p *Printer) PrintBundleID(bundle asc.BundleID) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(bundle)
	case FormatYAML:
		return p.PrintYAML(bundle)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", bundle.ID)
		fmt.Fprintf(p.writer, "Name:       %s\n", deref(bundle.Attributes.Name))
		fmt.Fprintf(p.writer, "Identifier: %s\n", deref(bundle.Attributes.Identifier))
		fmt.Fprintf(p.writer, "Platform:   %s\n", string(deref(bundle.Attributes.Platform)))
		if deref(bundle.Attributes.SeedID) != "" {
			fmt.Fprintf(p.writer, "Seed ID:    %s\n", deref(bundle.Attributes.SeedID))
		}
	}
	return nil
}

// PrintProfiles prints a list of provisioning profiles.
func (p *Printer) PrintProfiles(profiles []asc.Profile) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(profiles)
	case FormatYAML:
		return p.PrintYAML(profiles)
	default:
		headers := []string{"ID", "NAME", "TYPE", "STATE", "EXPIRES"}
		rows := make([][]string, len(profiles))
		for i, prof := range profiles {
			expires := ""
			if prof.Attributes.ExpirationDate != nil {
				expires = prof.Attributes.ExpirationDate.Format("2006-01-02")
			}
			rows[i] = []string{
				prof.ID,
				deref(prof.Attributes.Name),
				string(deref(prof.Attributes.ProfileType)),
				string(deref(prof.Attributes.ProfileState)),
				expires,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintProfile prints a single provisioning profile.
func (p *Printer) PrintProfile(prof asc.Profile) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(prof)
	case FormatYAML:
		return p.PrintYAML(prof)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", prof.ID)
		fmt.Fprintf(p.writer, "Name:       %s\n", deref(prof.Attributes.Name))
		fmt.Fprintf(p.writer, "Type:       %s\n", string(deref(prof.Attributes.ProfileType)))
		fmt.Fprintf(p.writer, "State:      %s\n", string(deref(prof.Attributes.ProfileState)))
		fmt.Fprintf(p.writer, "UUID:       %s\n", deref(prof.Attributes.UUID))
		fmt.Fprintf(p.writer, "Platform:   %s\n", string(deref(prof.Attributes.Platform)))
		if prof.Attributes.CreatedDate != nil {
			fmt.Fprintf(p.writer, "Created:    %s\n", prof.Attributes.CreatedDate.Format("2006-01-02"))
		}
		if prof.Attributes.ExpirationDate != nil {
			fmt.Fprintf(p.writer, "Expires:    %s\n", prof.Attributes.ExpirationDate.Format("2006-01-02"))
		}
	}
	return nil
}

// PrintBetaTesters prints a list of beta testers.
func (p *Printer) PrintBetaTesters(testers []asc.BetaTester) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(testers)
	case FormatYAML:
		return p.PrintYAML(testers)
	default:
		headers := []string{"ID", "EMAIL", "FIRST NAME", "LAST NAME", "STATE"}
		rows := make([][]string, len(testers))
		for i, t := range testers {
			rows[i] = []string{
				t.ID,
				deref(t.Attributes.Email),
				deref(t.Attributes.FirstName),
				deref(t.Attributes.LastName),
				string(deref(t.Attributes.State)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintBetaTester prints a single beta tester.
func (p *Printer) PrintBetaTester(tester asc.BetaTester) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(tester)
	case FormatYAML:
		return p.PrintYAML(tester)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", tester.ID)
		fmt.Fprintf(p.writer, "Email:      %s\n", deref(tester.Attributes.Email))
		fmt.Fprintf(p.writer, "First Name: %s\n", deref(tester.Attributes.FirstName))
		fmt.Fprintf(p.writer, "Last Name:  %s\n", deref(tester.Attributes.LastName))
		fmt.Fprintf(p.writer, "State:      %s\n", string(deref(tester.Attributes.State)))
		if deref(tester.Attributes.InviteType) != "" {
			fmt.Fprintf(p.writer, "Invite:     %s\n", string(deref(tester.Attributes.InviteType)))
		}
	}
	return nil
}

// PrintBetaGroups prints a list of beta groups.
func (p *Printer) PrintBetaGroups(groups []asc.BetaGroup) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(groups)
	case FormatYAML:
		return p.PrintYAML(groups)
	default:
		headers := []string{"ID", "NAME", "INTERNAL", "PUBLIC LINK"}
		rows := make([][]string, len(groups))
		for i, g := range groups {
			internal := "No"
			if deref(g.Attributes.IsInternalGroup) {
				internal = "Yes"
			}
			publicLink := "-"
			if deref(g.Attributes.PublicLinkEnabled) {
				publicLink = "Enabled"
			}
			rows[i] = []string{
				g.ID,
				deref(g.Attributes.Name),
				internal,
				publicLink,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintBetaGroup prints a single beta group.
func (p *Printer) PrintBetaGroup(group asc.BetaGroup) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(group)
	case FormatYAML:
		return p.PrintYAML(group)
	default:
		fmt.Fprintf(p.writer, "ID:           %s\n", group.ID)
		fmt.Fprintf(p.writer, "Name:         %s\n", deref(group.Attributes.Name))
		fmt.Fprintf(p.writer, "Internal:     %v\n", deref(group.Attributes.IsInternalGroup))
		fmt.Fprintf(p.writer, "Feedback:     %v\n", deref(group.Attributes.FeedbackEnabled))
		fmt.Fprintf(p.writer, "Public Link:  %v\n", deref(group.Attributes.PublicLinkEnabled))
		if deref(group.Attributes.PublicLink) != "" {
			fmt.Fprintf(p.writer, "Public URL:   %s\n", deref(group.Attributes.PublicLink))
		}
		if group.Attributes.CreatedDate != nil {
			fmt.Fprintf(p.writer, "Created:      %s\n", group.Attributes.CreatedDate.Format("2006-01-02"))
		}
	}
	return nil
}

// PrintUsers prints a list of users.
func (p *Printer) PrintUsers(users []asc.User) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(users)
	case FormatYAML:
		return p.PrintYAML(users)
	default:
		headers := []string{"ID", "USERNAME", "NAME", "ROLES"}
		rows := make([][]string, len(users))
		for i, u := range users {
			name := deref(u.Attributes.FirstName) + " " + deref(u.Attributes.LastName)
			var roleStrs []string
			for _, r := range u.Attributes.Roles {
				roleStrs = append(roleStrs, string(r))
			}
			roles := strings.Join(roleStrs, ", ")
			rows[i] = []string{
				u.ID,
				deref(u.Attributes.Username),
				name,
				roles,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintUser prints a single user.
func (p *Printer) PrintUser(user asc.User) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(user)
	case FormatYAML:
		return p.PrintYAML(user)
	default:
		var roleStrs []string
		for _, r := range user.Attributes.Roles {
			roleStrs = append(roleStrs, string(r))
		}
		fmt.Fprintf(p.writer, "ID:           %s\n", user.ID)
		fmt.Fprintf(p.writer, "Username:     %s\n", deref(user.Attributes.Username))
		fmt.Fprintf(p.writer, "First Name:   %s\n", deref(user.Attributes.FirstName))
		fmt.Fprintf(p.writer, "Last Name:    %s\n", deref(user.Attributes.LastName))
		fmt.Fprintf(p.writer, "Roles:        %s\n", strings.Join(roleStrs, ", "))
		fmt.Fprintf(p.writer, "All Apps:     %v\n", deref(user.Attributes.AllAppsVisible))
		fmt.Fprintf(p.writer, "Provisioning: %v\n", deref(user.Attributes.ProvisioningAllowed))
	}
	return nil
}

// PrintCapabilities prints a list of capabilities.
func (p *Printer) PrintCapabilities(caps []asc.BundleIdCapability) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(caps)
	case FormatYAML:
		return p.PrintYAML(caps)
	default:
		headers := []string{"ID", "CAPABILITY TYPE"}
		rows := make([][]string, len(caps))
		for i, c := range caps {
			rows[i] = []string{
				c.ID,
				string(deref(c.Attributes.CapabilityType)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintMessage prints a simple message.
func (p *Printer) PrintMessage(format string, args ...interface{}) {
	fmt.Fprintf(p.writer, format+"\n", args...)
}

// PrintDiagnosticSignatures prints a list of diagnostic signatures.
func (p *Printer) PrintDiagnosticSignatures(signatures []asc.DiagnosticSignature) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(signatures)
	case FormatYAML:
		return p.PrintYAML(signatures)
	default:
		headers := []string{"ID", "TYPE", "SIGNATURE", "WEIGHT"}
		rows := make([][]string, len(signatures))
		for i, s := range signatures {
			rows[i] = []string{
				s.ID,
				string(deref(s.Attributes.DiagnosticType)),
				truncateString(deref(s.Attributes.Signature), 40),
				fmt.Sprintf("%.2f", deref(s.Attributes.Weight)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintDiagnosticSignature prints a single diagnostic signature.
func (p *Printer) PrintDiagnosticSignature(sig asc.DiagnosticSignature) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(sig)
	case FormatYAML:
		return p.PrintYAML(sig)
	default:
		fmt.Fprintf(p.writer, "ID:        %s\n", sig.ID)
		fmt.Fprintf(p.writer, "Type:      %s\n", string(deref(sig.Attributes.DiagnosticType)))
		fmt.Fprintf(p.writer, "Signature: %s\n", deref(sig.Attributes.Signature))
		fmt.Fprintf(p.writer, "Weight:    %.2f\n", deref(sig.Attributes.Weight))
	}
	return nil
}

// PrintDiagnosticLogs prints a list of diagnostic logs.
// Note: generated DiagnosticLog has no Attributes field.
func (p *Printer) PrintDiagnosticLogs(logs []asc.DiagnosticLog) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(logs)
	case FormatYAML:
		return p.PrintYAML(logs)
	default:
		headers := []string{"ID"}
		rows := make([][]string, len(logs))
		for i, l := range logs {
			rows[i] = []string{l.ID}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintAnalyticsReportRequests prints a list of analytics report requests.
func (p *Printer) PrintAnalyticsReportRequests(requests []asc.AnalyticsReportRequest) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(requests)
	case FormatYAML:
		return p.PrintYAML(requests)
	default:
		headers := []string{"ID", "ACCESS TYPE", "INACTIVE"}
		rows := make([][]string, len(requests))
		for i, r := range requests {
			inactive := "No"
			if deref(r.Attributes.StoppedDueToInactivity) {
				inactive = "Yes"
			}
			rows[i] = []string{
				r.ID,
				string(deref(r.Attributes.AccessType)),
				inactive,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintAnalyticsReportRequest prints a single analytics report request.
func (p *Printer) PrintAnalyticsReportRequest(req asc.AnalyticsReportRequest) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(req)
	case FormatYAML:
		return p.PrintYAML(req)
	default:
		fmt.Fprintf(p.writer, "ID:                      %s\n", req.ID)
		fmt.Fprintf(p.writer, "Access Type:             %s\n", string(deref(req.Attributes.AccessType)))
		fmt.Fprintf(p.writer, "Stopped Due To Inactivity: %v\n", deref(req.Attributes.StoppedDueToInactivity))
	}
	return nil
}

// PrintAnalyticsReports prints a list of analytics reports.
func (p *Printer) PrintAnalyticsReports(reports []asc.AnalyticsReport) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(reports)
	case FormatYAML:
		return p.PrintYAML(reports)
	default:
		headers := []string{"ID", "NAME", "CATEGORY"}
		rows := make([][]string, len(reports))
		for i, r := range reports {
			rows[i] = []string{
				r.ID,
				deref(r.Attributes.Name),
				string(deref(r.Attributes.Category)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintAnalyticsReportInstances prints a list of analytics report instances.
func (p *Printer) PrintAnalyticsReportInstances(instances []asc.AnalyticsReportInstance) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(instances)
	case FormatYAML:
		return p.PrintYAML(instances)
	default:
		headers := []string{"ID", "PROCESSING DATE", "GRANULARITY"}
		rows := make([][]string, len(instances))
		for i, inst := range instances {
			rows[i] = []string{
				inst.ID,
				deref(inst.Attributes.ProcessingDate),
				string(deref(inst.Attributes.Granularity)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintAnalyticsReportSegments prints a list of analytics report segments.
func (p *Printer) PrintAnalyticsReportSegments(segments []asc.AnalyticsReportSegment) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(segments)
	case FormatYAML:
		return p.PrintYAML(segments)
	default:
		headers := []string{"ID", "SIZE", "URL"}
		rows := make([][]string, len(segments))
		for i, seg := range segments {
			rows[i] = []string{
				seg.ID,
				fmt.Sprintf("%d", deref(seg.Attributes.SizeInBytes)),
				truncateString(deref(seg.Attributes.URL), 50),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// truncateString truncates a string to maxLen characters.
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

// PrintTerritories prints a list of territories.
func (p *Printer) PrintTerritories(territories []asc.Territory) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(territories)
	case FormatYAML:
		return p.PrintYAML(territories)
	default:
		headers := []string{"ID", "CURRENCY"}
		rows := make([][]string, len(territories))
		for i, t := range territories {
			rows[i] = []string{t.ID, deref(t.Attributes.Currency)}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintCIProducts prints a list of CI products.
func (p *Printer) PrintCIProducts(products []asc.CiProduct) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(products)
	case FormatYAML:
		return p.PrintYAML(products)
	default:
		headers := []string{"ID", "NAME", "TYPE", "CREATED"}
		rows := make([][]string, len(products))
		for i, prod := range products {
			created := ""
			if prod.Attributes.CreatedDate != nil {
				created = prod.Attributes.CreatedDate.Format("2006-01-02")
			}
			rows[i] = []string{
				prod.ID,
				deref(prod.Attributes.Name),
				string(deref(prod.Attributes.ProductType)),
				created,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintCIProduct prints a single CI product.
func (p *Printer) PrintCIProduct(prod asc.CiProduct) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(prod)
	case FormatYAML:
		return p.PrintYAML(prod)
	default:
		fmt.Fprintf(p.writer, "ID:      %s\n", prod.ID)
		fmt.Fprintf(p.writer, "Name:    %s\n", deref(prod.Attributes.Name))
		fmt.Fprintf(p.writer, "Type:    %s\n", string(deref(prod.Attributes.ProductType)))
		if prod.Attributes.CreatedDate != nil {
			fmt.Fprintf(p.writer, "Created: %s\n", prod.Attributes.CreatedDate.Format("2006-01-02 15:04"))
		}
	}
	return nil
}

// PrintSCMRepositories prints a list of SCM repositories.
func (p *Printer) PrintSCMRepositories(repos []asc.ScmRepository) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(repos)
	case FormatYAML:
		return p.PrintYAML(repos)
	default:
		headers := []string{"ID", "OWNER", "NAME", "HTTP URL"}
		rows := make([][]string, len(repos))
		for i, r := range repos {
			rows[i] = []string{
				r.ID,
				deref(r.Attributes.OwnerName),
				deref(r.Attributes.RepositoryName),
				truncateString(deref(r.Attributes.HttpCloneURL), 40),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintSCMRepository prints a single SCM repository.
func (p *Printer) PrintSCMRepository(repo asc.ScmRepository) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(repo)
	case FormatYAML:
		return p.PrintYAML(repo)
	default:
		fmt.Fprintf(p.writer, "ID:       %s\n", repo.ID)
		fmt.Fprintf(p.writer, "Owner:    %s\n", deref(repo.Attributes.OwnerName))
		fmt.Fprintf(p.writer, "Name:     %s\n", deref(repo.Attributes.RepositoryName))
		fmt.Fprintf(p.writer, "HTTP URL: %s\n", deref(repo.Attributes.HttpCloneURL))
		fmt.Fprintf(p.writer, "SSH URL:  %s\n", deref(repo.Attributes.SshCloneURL))
	}
	return nil
}

// PrintCIWorkflows prints a list of CI workflows.
func (p *Printer) PrintCIWorkflows(workflows []asc.CiWorkflow) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(workflows)
	case FormatYAML:
		return p.PrintYAML(workflows)
	default:
		headers := []string{"ID", "NAME", "ENABLED", "CLEAN"}
		rows := make([][]string, len(workflows))
		for i, w := range workflows {
			enabled := "No"
			if deref(w.Attributes.IsEnabled) {
				enabled = "Yes"
			}
			clean := "No"
			if deref(w.Attributes.Clean) {
				clean = "Yes"
			}
			rows[i] = []string{
				w.ID,
				deref(w.Attributes.Name),
				enabled,
				clean,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintCIBuildRuns prints a list of CI build runs.
func (p *Printer) PrintCIBuildRuns(runs []asc.CiBuildRun) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(runs)
	case FormatYAML:
		return p.PrintYAML(runs)
	default:
		headers := []string{"ID", "NUMBER", "STATUS", "PROGRESS", "STARTED"}
		rows := make([][]string, len(runs))
		for i, r := range runs {
			started := ""
			if r.Attributes.StartedDate != nil {
				started = r.Attributes.StartedDate.Format("2006-01-02 15:04")
			}
			rows[i] = []string{
				r.ID,
				fmt.Sprintf("%d", deref(r.Attributes.Number)),
				string(deref(r.Attributes.CompletionStatus)),
				string(deref(r.Attributes.ExecutionProgress)),
				started,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintCIBuildRun prints a single CI build run.
func (p *Printer) PrintCIBuildRun(run asc.CiBuildRun) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(run)
	case FormatYAML:
		return p.PrintYAML(run)
	default:
		fmt.Fprintf(p.writer, "ID:          %s\n", run.ID)
		fmt.Fprintf(p.writer, "Number:      %d\n", deref(run.Attributes.Number))
		fmt.Fprintf(p.writer, "Status:      %s\n", string(deref(run.Attributes.CompletionStatus)))
		fmt.Fprintf(p.writer, "Progress:    %s\n", string(deref(run.Attributes.ExecutionProgress)))
		fmt.Fprintf(p.writer, "Start Reason: %s\n", string(deref(run.Attributes.StartReason)))
		if run.Attributes.CreatedDate != nil {
			fmt.Fprintf(p.writer, "Created:     %s\n", run.Attributes.CreatedDate.Format("2006-01-02 15:04"))
		}
		if run.Attributes.StartedDate != nil {
			fmt.Fprintf(p.writer, "Started:     %s\n", run.Attributes.StartedDate.Format("2006-01-02 15:04"))
		}
		if run.Attributes.FinishedDate != nil {
			fmt.Fprintf(p.writer, "Finished:    %s\n", run.Attributes.FinishedDate.Format("2006-01-02 15:04"))
		}
		if run.Attributes.SourceCommit != nil {
			fmt.Fprintf(p.writer, "Commit:      %s\n", deref(run.Attributes.SourceCommit.CommitSha))
			if deref(run.Attributes.SourceCommit.Message) != "" {
				fmt.Fprintf(p.writer, "Message:     %s\n", truncateString(deref(run.Attributes.SourceCommit.Message), 60))
			}
		}
	}
	return nil
}

// PrintBetaAppLocalizations prints a list of beta app localizations.
func (p *Printer) PrintBetaAppLocalizations(localizations []asc.BetaAppLocalization) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(localizations)
	case FormatYAML:
		return p.PrintYAML(localizations)
	default:
		headers := []string{"ID", "LOCALE", "FEEDBACK EMAIL", "DESCRIPTION"}
		rows := make([][]string, len(localizations))
		for i, l := range localizations {
			rows[i] = []string{
				l.ID,
				deref(l.Attributes.Locale),
				deref(l.Attributes.FeedbackEmail),
				truncateString(deref(l.Attributes.Description), 30),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintBetaAppLocalization prints a single beta app localization.
func (p *Printer) PrintBetaAppLocalization(loc asc.BetaAppLocalization) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(loc)
	case FormatYAML:
		return p.PrintYAML(loc)
	default:
		fmt.Fprintf(p.writer, "ID:            %s\n", loc.ID)
		fmt.Fprintf(p.writer, "Locale:        %s\n", deref(loc.Attributes.Locale))
		fmt.Fprintf(p.writer, "Feedback Email: %s\n", deref(loc.Attributes.FeedbackEmail))
		if deref(loc.Attributes.MarketingURL) != "" {
			fmt.Fprintf(p.writer, "Marketing URL: %s\n", deref(loc.Attributes.MarketingURL))
		}
		if deref(loc.Attributes.PrivacyPolicyURL) != "" {
			fmt.Fprintf(p.writer, "Privacy URL:   %s\n", deref(loc.Attributes.PrivacyPolicyURL))
		}
		if deref(loc.Attributes.Description) != "" {
			fmt.Fprintf(p.writer, "Description:   %s\n", deref(loc.Attributes.Description))
		}
	}
	return nil
}

// PrintBetaBuildLocalizations prints a list of beta build localizations.
func (p *Printer) PrintBetaBuildLocalizations(localizations []asc.BetaBuildLocalization) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(localizations)
	case FormatYAML:
		return p.PrintYAML(localizations)
	default:
		headers := []string{"ID", "LOCALE", "WHAT'S NEW"}
		rows := make([][]string, len(localizations))
		for i, l := range localizations {
			rows[i] = []string{
				l.ID,
				deref(l.Attributes.Locale),
				truncateString(deref(l.Attributes.WhatsNew), 50),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintBetaBuildLocalization prints a single beta build localization.
func (p *Printer) PrintBetaBuildLocalization(loc asc.BetaBuildLocalization) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(loc)
	case FormatYAML:
		return p.PrintYAML(loc)
	default:
		fmt.Fprintf(p.writer, "ID:         %s\n", loc.ID)
		fmt.Fprintf(p.writer, "Locale:     %s\n", deref(loc.Attributes.Locale))
		fmt.Fprintf(p.writer, "What's New: %s\n", deref(loc.Attributes.WhatsNew))
	}
	return nil
}

// PrintPreReleaseVersions prints a list of pre-release versions.
func (p *Printer) PrintPreReleaseVersions(versions []asc.PrereleaseVersion) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(versions)
	case FormatYAML:
		return p.PrintYAML(versions)
	default:
		headers := []string{"ID", "VERSION", "PLATFORM"}
		rows := make([][]string, len(versions))
		for i, v := range versions {
			rows[i] = []string{
				v.ID,
				deref(v.Attributes.Version),
				string(deref(v.Attributes.Platform)),
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}

// PrintPreReleaseVersion prints a single pre-release version.
func (p *Printer) PrintPreReleaseVersion(ver asc.PrereleaseVersion) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(ver)
	case FormatYAML:
		return p.PrintYAML(ver)
	default:
		fmt.Fprintf(p.writer, "ID:       %s\n", ver.ID)
		fmt.Fprintf(p.writer, "Version:  %s\n", deref(ver.Attributes.Version))
		fmt.Fprintf(p.writer, "Platform: %s\n", string(deref(ver.Attributes.Platform)))
	}
	return nil
}

// PrintAppEncryptionDeclarations prints a list of encryption declarations.
func (p *Printer) PrintAppEncryptionDeclarations(decls []asc.AppEncryptionDeclaration) error {
	switch p.format {
	case FormatJSON:
		return p.PrintJSON(decls)
	case FormatYAML:
		return p.PrintYAML(decls)
	default:
		headers := []string{"ID", "PLATFORM", "STATE", "USES ENCRYPTION", "EXEMPT"}
		rows := make([][]string, len(decls))
		for i, d := range decls {
			uses := "No"
			if deref(d.Attributes.UsesEncryption) {
				uses = "Yes"
			}
			exempt := "No"
			if deref(d.Attributes.Exempt) {
				exempt = "Yes"
			}
			rows[i] = []string{
				d.ID,
				string(deref(d.Attributes.Platform)),
				string(deref(d.Attributes.AppEncryptionDeclarationState)),
				uses,
				exempt,
			}
		}
		p.PrintTable(headers, rows)
	}
	return nil
}
