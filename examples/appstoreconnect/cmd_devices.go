package main

import (
	"fmt"

	"github.com/spf13/cobra"
	asc "github.com/tmc/apple/appstoreconnectapi"
)

var devicesCmd = &cobra.Command{
	Use:   "devices",
	Short: "Manage registered devices",
	Long:  `List, register, and manage devices for development and testing.`,
}

var devicesListCmd = &cobra.Command{
	Use:   "list",
	Short: "List registered devices",
	RunE:  runDevicesList,
}

var devicesGetCmd = &cobra.Command{
	Use:   "get <device-id>",
	Short: "Get device details",
	Args:  cobra.ExactArgs(1),
	RunE:  runDevicesGet,
}

var devicesRegisterCmd = &cobra.Command{
	Use:   "register",
	Short: "Register a new device",
	RunE:  runDevicesRegister,
}

var devicesDisableCmd = &cobra.Command{
	Use:   "disable <device-id>",
	Short: "Disable a device",
	Args:  cobra.ExactArgs(1),
	RunE:  runDevicesDisable,
}

var devicesEnableCmd = &cobra.Command{
	Use:   "enable <device-id>",
	Short: "Enable a device",
	Args:  cobra.ExactArgs(1),
	RunE:  runDevicesEnable,
}

func init() {
	addListFlags(devicesListCmd)
	devicesListCmd.Flags().String("platform", "", "filter by platform (IOS, MAC_OS)")
	devicesListCmd.Flags().String("status", "", "filter by status (ENABLED, DISABLED)")
	devicesListCmd.Flags().String("name", "", "filter by name")
	devicesListCmd.Flags().String("udid", "", "filter by UDID")

	devicesRegisterCmd.Flags().String("name", "", "device name (required)")
	devicesRegisterCmd.Flags().String("udid", "", "device UDID (required)")
	devicesRegisterCmd.Flags().String("platform", "IOS", "platform: IOS, MAC_OS")
	devicesRegisterCmd.MarkFlagRequired("name")
	devicesRegisterCmd.MarkFlagRequired("udid")

	devicesCmd.AddCommand(devicesListCmd)
	devicesCmd.AddCommand(devicesGetCmd)
	devicesCmd.AddCommand(devicesRegisterCmd)
	devicesCmd.AddCommand(devicesDisableCmd)
	devicesCmd.AddCommand(devicesEnableCmd)
}

func runDevicesList(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	resp, err := apiClient.ListDevices(ctx, nil)
	if err != nil {
		return fmt.Errorf("list devices: %w", err)
	}

	if flagAll {
		all := resp.Data
		for resp.NextPageURL() != "" {
			if err := apiClient.GetURL(ctx, resp.NextPageURL(), resp); err != nil {
				break
			}
			all = append(all, resp.Data...)
		}
		return printer.PrintDevices(all)
	}

	return printer.PrintDevices(resp.Data)
}

func runDevicesGet(cmd *cobra.Command, args []string) error {
	ctx := getContext()
	deviceID := args[0]

	resp, err := apiClient.ReadDeviceInformation(ctx, deviceID, nil)
	if err != nil {
		return fmt.Errorf("get device: %w", err)
	}

	return printer.PrintDevice(resp.Data)
}

func runDevicesRegister(cmd *cobra.Command, args []string) error {
	ctx := getContext()

	name, _ := cmd.Flags().GetString("name")
	udid, _ := cmd.Flags().GetString("udid")
	platform, _ := cmd.Flags().GetString("platform")

	resp, err := apiClient.RegisteraNewDevice(ctx, asc.DeviceCreateRequest{
		Data: asc.DeviceCreateRequestData{
			Type: asc.DeviceCreateRequestDataTypeDevices,
			Attributes: asc.DeviceCreateRequestDataAttributes{
				Name:     name,
				Platform: asc.BundleIdPlatform(platform),
				Udid:     udid,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("register device: %w", err)
	}

	printer.PrintMessage("Device '%s' registered", name)
	return printer.PrintDevice(resp.Data)
}

func runDevicesDisable(cmd *cobra.Command, args []string) error {
	return updateDeviceStatus(args[0], asc.DeviceUpdateRequestDataAttributesStatusDisabled)
}

func runDevicesEnable(cmd *cobra.Command, args []string) error {
	return updateDeviceStatus(args[0], asc.DeviceUpdateRequestDataAttributesStatusEnabled)
}

func updateDeviceStatus(deviceID string, status asc.DeviceUpdateRequestDataAttributesStatus) error {
	ctx := getContext()

	_, err := apiClient.ModifyaRegisteredDevice(ctx, deviceID, asc.DeviceUpdateRequest{
		Data: asc.DeviceUpdateRequestData{
			ID:   deviceID,
			Type: asc.DeviceUpdateRequestDataTypeDevices,
			Attributes: &asc.DeviceUpdateRequestDataAttributes{
				Status: &status,
			},
		},
	})
	if err != nil {
		return fmt.Errorf("update device: %w", err)
	}

	printer.PrintMessage("Device %s %s", deviceID, string(status))
	return nil
}
