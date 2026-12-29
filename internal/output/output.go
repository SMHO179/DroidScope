// Package output renders inspection data as text, JSON or CSV.
// JSON/CSV output contains no ANSI escapes or terminal decorations.
package output

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/SMHO179/DroidScope/internal/device"
)

// Format selects a renderer.
type Format string

const (
	Text Format = "text"
	JSON Format = "json"
	CSV  Format = "csv"
)

// ParseFormat validates a --format/--output value ("json" shortcut accepted).
func ParseFormat(s string) (Format, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", "text", "human":
		return Text, nil
	case "json":
		return JSON, nil
	case "csv":
		return CSV, nil
	default:
		return "", fmt.Errorf("unsupported output format %q (expected text, json or csv)", s)
	}
}

// WriteJSON writes v as indented JSON followed by a newline.
func WriteJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// WriteCSVInspect writes section,field,value rows for a report.
func WriteCSVInspect(w io.Writer, r device.Report) error {
	cw := csv.NewWriter(w)
	if err := cw.Write([]string{"section", "field", "value"}); err != nil {
		return err
	}
	rows := InspectRows(r)
	for _, row := range rows {
		if err := cw.Write(row[:]); err != nil {
			return err
		}
	}
	cw.Flush()
	return cw.Error()
}

// InspectRows flattens a report into CSV rows.
func InspectRows(r device.Report) [][3]string {
	add := func(section, field, value string) [3]string { return [3]string{section, field, value} }
	rows := [][3]string{
		add("report", "serial", r.Serial),
		add("report", "collected_at", r.CollectedAt.Format(time.RFC3339)),
	}
	d := r.Device
	strs := []struct{ k, v string }{
		{"serial_number", d.SerialNumber}, {"manufacturer", d.Manufacturer}, {"brand", d.Brand},
		{"model", d.Model}, {"device_name", d.DeviceName}, {"product_name", d.ProductName},
		{"android_version", d.AndroidVersion}, {"build_id", d.BuildID},
		{"build_fingerprint", d.BuildFingerprint}, {"security_patch_level", d.SecurityPatchLevel},
		{"kernel_version", d.KernelVersion}, {"cpu_architecture", d.CPUArchitecture},
		{"supported_abis", d.SupportedABIs}, {"display_resolution", d.DisplayResolution},
		{"display_density", d.DisplayDensity},
	}
	for _, s := range strs {
		if s.v != "" {
			rows = append(rows, add("device", s.k, s.v))
		}
	}
	if d.SDKVersion != nil {
		rows = append(rows, add("device", "sdk_version", strconv.Itoa(*d.SDKVersion)))
	}
	b := r.Battery
	rows = append(rows,
		add("battery", "level_percent", strconv.Itoa(b.Level)),
		add("battery", "status", b.Status.String()),
		add("battery", "health", b.Health.String()),
		add("battery", "technology", b.Technology),
		add("battery", "power_source", b.PowerSource),
	)
	if b.Temperature != 0 {
		rows = append(rows, add("battery", "temperature_c", strconv.FormatFloat(b.Temperature, 'f', 1, 64)))
	}
	if b.Voltage != 0 {
		rows = append(rows, add("battery", "voltage_mv", strconv.Itoa(b.Voltage)))
	}
	if r.System.TotalRAMKB != nil {
		rows = append(rows, add("system", "total_ram_kb", strconv.FormatInt(*r.System.TotalRAMKB, 10)))
	}
	if r.System.AvailableRAMKB != nil {
		rows = append(rows, add("system", "available_ram_kb", strconv.FormatInt(*r.System.AvailableRAMKB, 10)))
	}
	if r.System.MemoryUsagePct != nil {
		rows = append(rows, add("system", "memory_usage_percent", strconv.FormatFloat(*r.System.MemoryUsagePct, 'f', 1, 64)))
	}
	if r.System.UptimeSeconds != nil {
		rows = append(rows, add("system", "uptime_seconds", strconv.FormatFloat(*r.System.UptimeSeconds, 'f', 1, 64)))
	}
	if r.Storage.TotalBytes != nil {
		rows = append(rows, add("storage", "total_bytes", strconv.FormatInt(*r.Storage.TotalBytes, 10)))
	}
	if r.Storage.AvailableBytes != nil {
		rows = append(rows, add("storage", "available_bytes", strconv.FormatInt(*r.Storage.AvailableBytes, 10)))
	}
	if r.Storage.UsagePercent != nil {
		rows = append(rows, add("storage", "usage_percent", strconv.FormatFloat(*r.Storage.UsagePercent, 'f', 1, 64)))
	}
	rows = append(rows, add("network", "wifi_state", r.Network.WiFiState))
	for _, iface := range r.Network.Interfaces {
		rows = append(rows, add("network", "interface:"+iface.Name, strings.Join(iface.IPv4, ",")))
	}
	for k, v := range r.Errors {
		rows = append(rows, add("error", k, v))
	}
	return rows
}

// WriteTextInspect renders a human-readable report.
func WriteTextInspect(w io.Writer, r device.Report) error {
	fmt.Fprintf(w, "Device: %s (%s)\n", r.Serial, r.CollectedAt.Format(time.RFC3339))
	fmt.Fprintln(w, "\n[ DEVICE ]")
	d := r.Device
	for _, kv := range [][2]string{
		{"Manufacturer", d.Manufacturer}, {"Brand", d.Brand}, {"Model", d.Model},
		{"Device name", d.DeviceName}, {"Product", d.ProductName},
		{"Android", d.AndroidVersion}, {"Build ID", d.BuildID},
		{"Fingerprint", d.BuildFingerprint}, {"Security patch", d.SecurityPatchLevel},
		{"Kernel", d.KernelVersion}, {"CPU", d.CPUArchitecture}, {"ABIs", d.SupportedABIs},
		{"Display", d.DisplayResolution}, {"Density", d.DisplayDensity},
	} {
		if kv[1] != "" {
			fmt.Fprintf(w, "%-16s %s\n", kv[0]+":", kv[1])
		}
	}
	if d.SDKVersion != nil {
		fmt.Fprintf(w, "%-16s %d\n", "SDK:", *d.SDKVersion)
	}
	fmt.Fprintln(w, "\n[ BATTERY ]")
	b := r.Battery
	fmt.Fprintf(w, "Level:       %d%%\nStatus:      %s\nHealth:      %s\n", b.Level, b.Status, b.Health)
	if b.Temperature != 0 {
		fmt.Fprintf(w, "Temperature: %.1f C\n", b.Temperature)
	}
	if b.Voltage != 0 {
		fmt.Fprintf(w, "Voltage:     %d mV\n", b.Voltage)
	}
	if b.Technology != "" {
		fmt.Fprintf(w, "Technology:  %s\n", b.Technology)
	}
	if b.PowerSource != "" {
		fmt.Fprintf(w, "Power:       %s\n", b.PowerSource)
	}
	fmt.Fprintln(w, "\n[ SYSTEM ]")
	if r.System.TotalRAMKB != nil {
		fmt.Fprintf(w, "Total RAM:   %d kB\n", *r.System.TotalRAMKB)
	}
	if r.System.AvailableRAMKB != nil {
		fmt.Fprintf(w, "Available:   %d kB\n", *r.System.AvailableRAMKB)
	}
	if r.System.MemoryUsagePct != nil {
		fmt.Fprintf(w, "RAM used:    %.1f%%\n", *r.System.MemoryUsagePct)
	}
	if r.System.UptimeSeconds != nil {
		fmt.Fprintf(w, "Uptime:      %.0f s\n", *r.System.UptimeSeconds)
	}
	if r.System.Processor != "" {
		fmt.Fprintf(w, "Processor:   %s\n", r.System.Processor)
	}
	fmt.Fprintln(w, "\n[ STORAGE ]")
	if r.Storage.TotalBytes != nil {
		fmt.Fprintf(w, "Total:       %d bytes\nUsed:        %d bytes\nAvailable:   %d bytes\nUsage:       %.1f%% (%s)\n",
			*r.Storage.TotalBytes, val(*r.Storage.UsedBytes), val(*r.Storage.AvailableBytes), valf(r.Storage.UsagePercent), r.Storage.MountPoint)
	} else {
		fmt.Fprintln(w, "Unavailable (see errors below)")
	}
	fmt.Fprintln(w, "\n[ NETWORK ]")
	if r.Network.WiFiState != "" {
		fmt.Fprintf(w, "Wi-Fi:       %s\n", r.Network.WiFiState)
	}
	if r.Network.DefaultRoute != "" {
		fmt.Fprintf(w, "Default:     %s\n", r.Network.DefaultRoute)
	}
	for _, iface := range r.Network.Interfaces {
		fmt.Fprintf(w, "%s (%s): %v\n", iface.Name, iface.State, iface.IPv4)
	}
	if len(r.Errors) > 0 {
		fmt.Fprintln(w, "\n[ ERRORS ]")
		for k, v := range r.Errors {
			fmt.Fprintf(w, "%s: %s\n", k, v)
		}
	}
	return nil
}

// WriteTextSection renders only one section (battery/system/storage/network).
func WriteTextSection(w io.Writer, name string, r device.Report) error {
	switch name {
	case "battery":
		fmt.Fprintln(w, "[ BATTERY ]")
		b := r.Battery
		fmt.Fprintf(w, "Level:       %d%%\nStatus:      %s\nHealth:      %s\n", b.Level, b.Status, b.Health)
		if b.Scale != 0 {
			fmt.Fprintf(w, "Scale:       %d\n", b.Scale)
		}
		if b.Technology != "" {
			fmt.Fprintf(w, "Technology:  %s\n", b.Technology)
		}
		if b.PowerSource != "" {
			fmt.Fprintf(w, "Power:       %s\n", b.PowerSource)
		}
		if b.Temperature != 0 {
			fmt.Fprintf(w, "Temperature: %.1f C\n", b.Temperature)
		}
		if b.Voltage != 0 {
			fmt.Fprintf(w, "Voltage:     %d mV\n", b.Voltage)
		}
	case "system":
		fmt.Fprintln(w, "[ SYSTEM ]")
		s := r.System
		if s.TotalRAMKB != nil {
			fmt.Fprintf(w, "Total RAM:   %d kB\n", *s.TotalRAMKB)
		}
		if s.AvailableRAMKB != nil {
			fmt.Fprintf(w, "Available:   %d kB\n", *s.AvailableRAMKB)
		}
		if s.UsedRAMKB != nil {
			fmt.Fprintf(w, "Used:        %d kB\n", *s.UsedRAMKB)
		}
		if s.MemoryUsagePct != nil {
			fmt.Fprintf(w, "RAM used:    %.1f%%\n", *s.MemoryUsagePct)
		}
		if s.UptimeSeconds != nil {
			fmt.Fprintf(w, "Uptime:      %.0f s\n", *s.UptimeSeconds)
		}
		if s.Kernel != "" {
			fmt.Fprintf(w, "Kernel:      %s\n", s.Kernel)
		}
		if s.CPUArch != "" {
			fmt.Fprintf(w, "CPU arch:    %s\n", s.CPUArch)
		}
		if s.Processor != "" {
			fmt.Fprintf(w, "Processor:   %s\n", s.Processor)
		}
		if s.AndroidVersion != "" {
			fmt.Fprintf(w, "Android:     %s\n", s.AndroidVersion)
		}
	case "storage":
		fmt.Fprintln(w, "[ STORAGE ]")
		st := r.Storage
		if st.TotalBytes == nil {
			fmt.Fprintln(w, "Unavailable")
			break
		}
		fmt.Fprintf(w, "Total:       %d bytes\nUsed:        %d bytes\nAvailable:   %d bytes\n", *st.TotalBytes, val(*st.UsedBytes), val(*st.AvailableBytes))
		if st.UsagePercent != nil {
			fmt.Fprintf(w, "Usage:       %.1f%%\n", *st.UsagePercent)
		}
		fmt.Fprintf(w, "Filesystem:  %s\nMount:       %s\n", st.Filesystem, st.MountPoint)
	case "network":
		fmt.Fprintln(w, "[ NETWORK ]")
		if r.Network.WiFiState != "" {
			fmt.Fprintf(w, "Wi-Fi:       %s\n", r.Network.WiFiState)
		}
		if r.Network.DefaultRoute != "" {
			fmt.Fprintf(w, "Default:     %s\n", r.Network.DefaultRoute)
		}
		for _, iface := range r.Network.Interfaces {
			fmt.Fprintf(w, "%s (%s): %v\n", iface.Name, iface.State, iface.IPv4)
		}
	}
	return nil
}

func val(v int64) int64 { return v }
func valf(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

// MonitorCSVHeader is the header for streamed monitoring CSV.
var MonitorCSVHeader = []string{"timestamp", "serial", "battery_level", "battery_status", "ram_used_percent", "storage_used_percent", "wifi_state"}

// WriteMonitorCSVRow writes one monitoring sample.
func WriteMonitorCSVRow(w *csv.Writer, ts time.Time, r device.Report) error {
	return w.Write([]string{
		ts.Format(time.RFC3339), r.Serial, strconv.Itoa(r.Battery.Level), r.Battery.Status.String(),
		ftoa(r.System.MemoryUsagePct), ftoa(r.Storage.UsagePercent), r.Network.WiFiState,
	})
}

func ftoa(p *float64) string {
	if p == nil {
		return ""
	}
	return strconv.FormatFloat(*p, 'f', 1, 64)
}
