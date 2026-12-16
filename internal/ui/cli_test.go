package ui

import (
	"bytes"
	"errors"
	"testing"

	"github.com/SMHO179/DroidScope/internal/battery"
)

func newTestCLI() (*CLI, *bytes.Buffer) {
	var out bytes.Buffer
	return NewCLI(&out, "0.3.0", "2026-12-16"), &out
}

func TestCLIHeader(t *testing.T) {
	cli, out := newTestCLI()

	cli.Header()

	want := "================================\n" +
		"       DroidScope v0.3.0\n" +
		"================================\n" +
		"Developed by: @SMHO179\n" +
		"Language: Go\n" +
		"Build: 2026-12-16\n"

	if out.String() != want {
		t.Fatalf("Header() output = %q, want %q", out.String(), want)
	}
}

func TestCLIADBAvailable(t *testing.T) {
	cli, out := newTestCLI()

	cli.ADBAvailable("Android Debug Bridge version 1.0.41\n")

	want := "\n[ ADB ]\n" +
		"Status: Available\n" +
		"Android Debug Bridge version 1.0.41\n"

	if out.String() != want {
		t.Fatalf("ADBAvailable() output = %q, want %q", out.String(), want)
	}
}

func TestCLIADBUnavailable(t *testing.T) {
	cli, out := newTestCLI()

	cli.ADBUnavailable(errors.New("adb not found"))

	want := "\nADB Status: Not Available\n" +
		"Error: adb not found\n"

	if out.String() != want {
		t.Fatalf("ADBUnavailable() output = %q, want %q", out.String(), want)
	}
}

func TestCLIBattery(t *testing.T) {
	cli, out := newTestCLI()

	cli.Battery(battery.Info{
		Level:       87,
		Status:      battery.StatusCharging,
		Health:      battery.HealthGood,
		Temperature: 31.5,
		Voltage:     4321,
	})

	want := "\n[ BATTERY ]\n" +
		"Level:       87%\n" +
		"Status:      Charging\n" +
		"Health:      Good\n" +
		"Temperature: 31.5 C\n" +
		"Voltage:     4321 mV\n"

	if out.String() != want {
		t.Fatalf("Battery() output = %q, want %q", out.String(), want)
	}
}

func TestCLIBatteryError(t *testing.T) {
	cli, out := newTestCLI()

	cli.BatteryError(errors.New("device disconnected"))

	want := "Battery Scan Failed: device disconnected\n"

	if out.String() != want {
		t.Fatalf("BatteryError() output = %q, want %q", out.String(), want)
	}
}

func TestCLIFooter(t *testing.T) {
	cli, out := newTestCLI()

	cli.Footer()

	want := "\n================================\n" +
		"Scan completed successfully.\n"

	if out.String() != want {
		t.Fatalf("Footer() output = %q, want %q", out.String(), want)
	}
}
