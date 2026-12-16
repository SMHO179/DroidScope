// Command droidscope inspects Android devices through ADB.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/SMHO179/DroidScope/internal/adb"
	"github.com/SMHO179/DroidScope/internal/battery"
	"github.com/SMHO179/DroidScope/internal/device"
	"github.com/SMHO179/DroidScope/internal/ui"
)

// These values can be overridden at build time with -ldflags.
var (
	version = "0.3.0"
	build   = "2026-12-16"
)

const operationTimeout = 30 * time.Second

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	if err := run(ctx, os.Stdout); err != nil {
		os.Exit(1)
	}
}

func run(ctx context.Context, out io.Writer) error {
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()

	adbClient := adb.NewClient(adb.ExecRunner{Path: "adb"})
	batteryService := battery.NewService(adbClient)
	deviceService := device.NewService(adbClient, batteryService)
	cli := ui.NewCLI(out, version, build)

	cli.Header()

	adbVersion, err := deviceService.ADBVersion(ctx)
	if err != nil {
		cli.ADBUnavailable(err)
		return err
	}
	cli.ADBAvailable(adbVersion)

	info, err := deviceService.Battery(ctx)
	if err != nil {
		cli.BatteryError(err)
		return err
	}

	cli.Battery(info)
	cli.Footer()

	return nil
}
