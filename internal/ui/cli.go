// Package ui renders DroidScope output for command-line users.
package ui

import (
	"fmt"
	"io"

	"github.com/SMHO179/DroidScope/internal/battery"
)

// CLI renders the command-line interface to an io.Writer.
type CLI struct {
	out     io.Writer
	version string
	build   string
}

// NewCLI creates a CLI that writes to out.
func NewCLI(out io.Writer, version, build string) *CLI {
	return &CLI{
		out:     out,
		version: version,
		build:   build,
	}
}

// Header prints the application header.
func (c *CLI) Header() {
	fmt.Fprintln(c.out, "================================")
	fmt.Fprintf(c.out, "       DroidScope v%s\n", c.version)
	fmt.Fprintln(c.out, "================================")
	fmt.Fprintln(c.out, "Developed by: @SMHO179")
	fmt.Fprintln(c.out, "Language: Go")
	fmt.Fprintf(c.out, "Build: %s\n", c.build)
}

// ADBAvailable prints the ADB availability section and its version output.
func (c *CLI) ADBAvailable(version string) {
	fmt.Fprintln(c.out, "\n[ ADB ]")
	fmt.Fprintln(c.out, "Status: Available")
	fmt.Fprint(c.out, version)
}

// ADBUnavailable prints an ADB availability failure.
func (c *CLI) ADBUnavailable(err error) {
	fmt.Fprintln(c.out, "\nADB Status: Not Available")
	fmt.Fprintf(c.out, "Error: %v\n", err)
}

// Battery prints battery information.
func (c *CLI) Battery(info battery.Info) {
	fmt.Fprintln(c.out, "\n[ BATTERY ]")
	fmt.Fprintf(c.out, "Level:       %d%%\n", info.Level)
	fmt.Fprintf(c.out, "Status:      %s\n", info.Status)
	fmt.Fprintf(c.out, "Health:      %s\n", info.Health)
	fmt.Fprintf(c.out, "Temperature: %.1f C\n", info.Temperature)
	fmt.Fprintf(c.out, "Voltage:     %d mV\n", info.Voltage)
	if info.Technology != "" {
		fmt.Fprintf(c.out, "Technology:  %s\n", info.Technology)
	}
	if info.PowerSource != "" {
		fmt.Fprintf(c.out, "Power:       %s\n", info.PowerSource)
	}
}

// BatteryError prints a battery retrieval failure.
func (c *CLI) BatteryError(err error) {
	fmt.Fprintf(c.out, "Battery Scan Failed: %v\n", err)
}

// Footer prints the successful completion footer.
func (c *CLI) Footer() {
	fmt.Fprintln(c.out, "\n================================")
	fmt.Fprintln(c.out, "Scan completed successfully.")
}
