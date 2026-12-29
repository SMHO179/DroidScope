// Command droidscope inspects Android devices through ADB.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/SMHO179/DroidScope/internal/adb"
	"github.com/SMHO179/DroidScope/internal/battery"
	"github.com/SMHO179/DroidScope/internal/device"
	"github.com/SMHO179/DroidScope/internal/ui/cli"
	"github.com/SMHO179/DroidScope/internal/ui/tui"
)

func main() { os.Exit(runMain()) }

func runMain() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	newService := func() *device.Service {
		adbClient := adb.NewClient(adb.ExecRunner{Path: envADB()})
		return device.NewService(adbClient, battery.NewService(adbClient.Runner()))
	}
	isTTY := func() bool {
		fi, err := os.Stdout.Stat()
		return err == nil && fi.Mode()&os.ModeCharDevice != 0
	}
	root := cli.NewRoot(cli.Deps{
		NewService: newService,
		Out:        os.Stdout,
		Err:        os.Stderr,
		IsTTY:      isTTY,
		RunTUI:     tui.Run,
	})
	root.SetContext(ctx)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 1
	}
	return 0
}

// envADB returns $DROIDSCOPE_ADB or "adb".
func envADB() string {
	if v := os.Getenv("DROIDSCOPE_ADB"); v != "" {
		return v
	}
	return "adb"
}
