package adb

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// DeviceState is the ADB-reported state of a device.
type DeviceState string

const (
	StateDevice       DeviceState = "device"
	StateUnauthorized DeviceState = "unauthorized"
	StateOffline      DeviceState = "offline"
	StateUnknown      DeviceState = ""
)

// Device describes one row of `adb devices -l`.
type Device struct {
	Serial  string      `json:"serial"`
	State   DeviceState `json:"state"`
	Model   string      `json:"model,omitempty"`
	Product string      `json:"product,omitempty"`
	Device  string      `json:"device_name,omitempty"`
	// Attributes are the remaining key:value tokens, kept for completeness.
	Attributes map[string]string `json:"attributes,omitempty"`
}

var (
	// ErrNoDevices is returned when no device is attached.
	ErrNoDevices = errors.New("no Android devices connected (connect a device with USB debugging enabled, then run `adb devices`)")
	// ErrMultipleDevices is returned when selection is ambiguous.
	ErrMultipleDevices = errors.New("multiple Android devices connected; select one with --device <serial> (see `droidscope devices`)")
	// ErrDeviceNotFound is returned for an unknown serial.
	ErrDeviceNotFound = errors.New("device not found")
	// ErrDeviceNotReady is returned for unauthorized/offline devices.
	ErrDeviceNotReady = errors.New("device is not ready for inspection")
)

// ShellArgs builds adb arguments targeting serial (empty = default device).
func ShellArgs(serial string, shellArgs ...string) []string {
	args := make([]string, 0, len(shellArgs)+3)
	if serial != "" {
		args = append(args, "-s", serial)
	}
	args = append(args, "shell")
	return append(args, shellArgs...)
}

// Args builds adb arguments targeting serial (empty = default device).
func Args(serial string, args ...string) []string {
	out := make([]string, 0, len(args)+2)
	if serial != "" {
		out = append(out, "-s", serial)
	}
	return append(out, args...)
}

// Runner exposes the underlying runner.
func (c *Client) Runner() Runner { return c.runner }

// Devices returns parsed `adb devices -l` output.
func (c *Client) Devices(ctx context.Context) ([]Device, error) {
	out, err := c.Run(ctx, "devices", "-l")
	if err != nil {
		return nil, fmt.Errorf("list devices: %w (is the ADB server running? try `adb start-server`)", err)
	}
	return ParseDevices(out), nil
}

// ParseDevices parses `adb devices -l` output. The header and blank lines are skipped.
func ParseDevices(raw string) []Device {
	var devices []Device
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of devices") || strings.HasPrefix(line, "*") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		d := Device{Serial: fields[0], State: DeviceState(fields[1])}
		for _, tok := range fields[2:] {
			k, v, ok := strings.Cut(tok, ":")
			if !ok {
				continue
			}
			switch k {
			case "model":
				d.Model = strings.ReplaceAll(v, "_", " ")
			case "product":
				d.Product = v
			case "device":
				d.Device = v
			default:
				if d.Attributes == nil {
					d.Attributes = map[string]string{}
				}
				d.Attributes[k] = v
			}
		}
		devices = append(devices, d)
	}
	return devices
}

// Select picks a device by serial (empty serial = the only ready device).
// It never silently picks an arbitrary device when several are connected.
func Select(devices []Device, serial string) (Device, error) {
	if serial != "" {
		for _, d := range devices {
			if d.Serial == serial {
				return checkReady(d)
			}
		}
		return Device{}, fmt.Errorf("%w: %s (run `droidscope devices` to list connected devices)", ErrDeviceNotFound, serial)
	}
	var ready []Device
	for _, d := range devices {
		if d.State == StateDevice {
			ready = append(ready, d)
		}
	}
	if len(ready) == 1 {
		return ready[0], nil
	}
	if len(ready) > 1 {
		serials := make([]string, len(ready))
		for i, d := range ready {
			serials[i] = d.Serial
		}
		return Device{}, fmt.Errorf("%w: connected serials: %s", ErrMultipleDevices, strings.Join(serials, ", "))
	}
	if len(devices) > 0 {
		return checkReady(devices[0])
	}
	return Device{}, ErrNoDevices
}

func checkReady(d Device) (Device, error) {
	switch d.State {
	case StateDevice:
		return d, nil
	case StateUnauthorized:
		return Device{}, fmt.Errorf("%w: %s is unauthorized; unlock the device and accept the USB-debugging prompt", ErrDeviceNotReady, d.Serial)
	case StateOffline:
		return Device{}, fmt.Errorf("%w: %s is offline; reconnect the device or restart ADB (`adb kill-server && adb start-server`)", ErrDeviceNotReady, d.Serial)
	default:
		return Device{}, fmt.Errorf("%w: %s is in state %q", ErrDeviceNotReady, d.Serial, d.State)
	}
}

// Resolve lists devices and selects one.
func (c *Client) Resolve(ctx context.Context, serial string) (Device, []Device, error) {
	devices, err := c.Devices(ctx)
	if err != nil {
		return Device{}, nil, err
	}
	sel, err := Select(devices, serial)
	return sel, devices, err
}
