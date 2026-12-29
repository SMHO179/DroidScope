// Package cli builds the Cobra command tree for DroidScope.
package cli

import (
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"time"

	"github.com/spf13/cobra"

	"github.com/SMHO179/DroidScope/internal/device"
	"github.com/SMHO179/DroidScope/internal/monitor"
	"github.com/SMHO179/DroidScope/internal/output"
	"github.com/SMHO179/DroidScope/internal/version"
)

// Deps are injected so commands are testable without a real device.
type Deps struct {
	NewService func() *device.Service
	Out        io.Writer
	Err        io.Writer
	IsTTY      func() bool
	RunTUI     func(ctx context.Context, svc *device.Service, serial string) error
	Timeout    time.Duration
}

type opts struct {
	device   string
	jsonOut  bool
	format   string
	interval time.Duration
	timeout  time.Duration
}

// NewRoot builds the root command.
func NewRoot(d Deps) *cobra.Command {
	if d.Out == nil {
		d.Out = io.Discard
	}
	if d.Err == nil {
		d.Err = io.Discard
	}
	if d.Timeout == 0 {
		d.Timeout = 30 * time.Second
	}
	o := &opts{interval: 2 * time.Second, timeout: d.Timeout}

	root := &cobra.Command{
		Use:   "droidscope",
		Short: "Android device inspection and monitoring toolkit",
		Long: `DroidScope inspects Android devices over ADB: identity, battery,
system, storage and network information, with text/JSON/CSV output,
live monitoring and an interactive terminal UI. No root required.`,
		Version:       version.Version,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if d.RunTUI != nil && (d.IsTTY == nil || d.IsTTY()) {
				return d.RunTUI(cmd.Context(), d.NewService(), o.device)
			}
			return cmd.Help()
		},
	}
	root.SetOut(d.Out)
	root.SetErr(d.Err)
	root.SetVersionTemplate("droidscope version {{.Version}} (build " + version.Build + ")\n")

	pf := root.PersistentFlags()
	pf.StringVar(&o.device, "device", "", "device serial to inspect (required when several are connected)")
	pf.BoolVar(&o.jsonOut, "json", false, "output machine-readable JSON (no decorations)")
	pf.StringVar(&o.format, "format", "", "output format: text, json or csv (overrides --json)")
	pf.DurationVar(&o.timeout, "timeout", d.Timeout, "per-command timeout")

	format := func() (output.Format, error) {
		if o.format != "" {
			return output.ParseFormat(o.format)
		}
		if o.jsonOut {
			return output.JSON, nil
		}
		return output.Text, nil
	}

	timeoutCtx := func(cmd *cobra.Command) (context.Context, context.CancelFunc) {
		if o.timeout > 0 {
			return context.WithTimeout(cmd.Context(), o.timeout)
		}
		return context.WithCancel(cmd.Context())
	}
	resolve := func(cmd *cobra.Command) (*device.Service, string, context.Context, context.CancelFunc, error) {
		ctx, cancel := timeoutCtx(cmd)
		svc := d.NewService()
		sel, err := svc.Resolve(ctx, o.device)
		if err != nil {
			cancel()
			return nil, "", nil, nil, err
		}
		return svc, sel.Serial, ctx, cancel, nil
	}

	root.AddCommand(
		&cobra.Command{
			Use:   "devices",
			Short: "List connected Android devices",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				ctx, cancel := timeoutCtx(cmd)
				defer cancel()
				svc := d.NewService()
				devs, err := svc.Devices(ctx)
				if err != nil {
					return err
				}
				f, err := format()
				if err != nil {
					return err
				}
				switch f {
				case output.JSON:
					return output.WriteJSON(d.Out, devs)
				case output.CSV:
					w := csv.NewWriter(d.Out)
					_ = w.Write([]string{"serial", "state", "model", "product", "device"})
					for _, dv := range devs {
						_ = w.Write([]string{dv.Serial, string(dv.State), dv.Model, dv.Product, dv.Device})
					}
					w.Flush()
					return w.Error()
				default:
					if len(devs) == 0 {
						fmt.Fprintln(d.Out, "No devices connected. Connect a device with USB debugging enabled and run `adb devices`.")
						return nil
					}
					for _, dv := range devs {
						fmt.Fprintf(d.Out, "%s\t%s\t%s\n", dv.Serial, dv.State, dv.Model)
					}
					return nil
				}
			},
		},
		inspectCmd(d, o, format, resolve),
		sectionCmd("battery", "Show battery information", d, o, format, resolve, func(svc *device.Service, ctx context.Context, serial string) (device.Report, error) {
			rep := device.Report{Serial: serial, CollectedAt: time.Now().UTC()}
			b, err := svc.BatteryFor(ctx, serial)
			rep.Battery = b
			return rep, err
		}),
		sectionCmd("system", "Show system (memory/CPU/uptime) information", d, o, format, resolve, func(svc *device.Service, ctx context.Context, serial string) (device.Report, error) {
			rep := device.Report{Serial: serial, CollectedAt: time.Now().UTC()}
			v, err := svc.SystemFor(ctx, serial)
			rep.System = v
			return rep, err
		}),
		sectionCmd("storage", "Show internal storage information", d, o, format, resolve, func(svc *device.Service, ctx context.Context, serial string) (device.Report, error) {
			rep := device.Report{Serial: serial, CollectedAt: time.Now().UTC()}
			v, err := svc.StorageFor(ctx, serial)
			rep.Storage = v
			return rep, err
		}),
		sectionCmd("network", "Show network information", d, o, format, resolve, func(svc *device.Service, ctx context.Context, serial string) (device.Report, error) {
			rep := device.Report{Serial: serial, CollectedAt: time.Now().UTC()}
			v, err := svc.NetworkFor(ctx, serial)
			rep.Network = v
			return rep, err
		}),
		&cobra.Command{
			Use:   "monitor",
			Short: "Live-monitor a device (Ctrl+C to stop)",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				svc := d.NewService()
				sel, err := svc.Resolve(cmd.Context(), o.device)
				if err != nil {
					return err
				}
				f, err := format()
				if err != nil {
					return err
				}
				collector := monitor.CollectorFunc(func(ctx context.Context) (device.Report, error) {
					return svc.Inspect(ctx, sel.Serial), nil
				})
				var cw *csv.Writer
				if f == output.CSV {
					cw = csv.NewWriter(d.Out)
					_ = cw.Write(output.MonitorCSVHeader)
					cw.Flush()
				}
				first := true
				err = monitor.Run(cmd.Context(), collector, o.interval, func(snap monitor.Snapshot) {
					if snap.Err != nil {
						if f == output.Text {
							fmt.Fprintf(d.Out, "%s error: %v\n", snap.At.Format("15:04:05"), snap.Err)
						}
						return
					}
					switch f {
					case output.JSON:
						_ = output.WriteJSON(d.Out, snap.Report)
					case output.CSV:
						_ = output.WriteMonitorCSVRow(cw, snap.At, snap.Report)
						cw.Flush()
					default:
						if !first {
							fmt.Fprintln(d.Out, "---")
						}
						first = false
						fmt.Fprintf(d.Out, "%s  battery %d%%  ", snap.At.Format("15:04:05"), snap.Report.Battery.Level)
						if snap.Report.System.MemoryUsagePct != nil {
							fmt.Fprintf(d.Out, "RAM %.1f%%  ", *snap.Report.System.MemoryUsagePct)
						}
						if snap.Report.Storage.UsagePercent != nil {
							fmt.Fprintf(d.Out, "storage %.1f%%  ", *snap.Report.Storage.UsagePercent)
						}
						fmt.Fprintf(d.Out, "Wi-Fi %s\n", snap.Report.Network.WiFiState)
					}
				})
				// Context cancellation (Ctrl+C) is a clean stop.
				if err != nil && cmd.Context().Err() != nil {
					return nil
				}
				return err
			},
		},
		&cobra.Command{
			Use:   "tui",
			Short: "Launch the interactive terminal UI",
			Args:  cobra.NoArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				if d.RunTUI == nil {
					return fmt.Errorf("terminal UI unavailable")
				}
				return d.RunTUI(cmd.Context(), d.NewService(), o.device)
			},
		},
	)
	for _, c := range root.Commands() {
		if c.Name() == "monitor" {
			c.Flags().DurationVar(&o.interval, "interval", 2*time.Second, "monitor refresh interval (e.g. 2s, 500ms)")
		}
	}
	return root
}

type resolver func(cmd *cobra.Command) (*device.Service, string, context.Context, context.CancelFunc, error)
type formatFunc func() (output.Format, error)

func inspectCmd(d Deps, o *opts, format formatFunc, resolve resolver) *cobra.Command {
	return &cobra.Command{
		Use:   "inspect",
		Short: "Full device inspection (device, battery, system, storage, network)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, serial, ctx, cancel, err := resolve(cmd)
			if err != nil {
				return err
			}
			defer cancel()
			rep := svc.Inspect(ctx, serial)
			f, err := format()
			if err != nil {
				return err
			}
			switch f {
			case output.JSON:
				return output.WriteJSON(d.Out, rep)
			case output.CSV:
				return output.WriteCSVInspect(d.Out, rep)
			default:
				return output.WriteTextInspect(d.Out, rep)
			}
		},
	}
}

func sectionCmd(name, short string, d Deps, o *opts, format formatFunc, resolve resolver,
	collect func(svc *device.Service, ctx context.Context, serial string) (device.Report, error)) *cobra.Command {
	return &cobra.Command{
		Use:   name,
		Short: short,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			svc, serial, ctx, cancel, err := resolve(cmd)
			if err != nil {
				return err
			}
			defer cancel()
			rep, err := collect(svc, ctx, serial)
			if err != nil {
				return err
			}
			f, err := format()
			if err != nil {
				return err
			}
			switch f {
			case output.JSON:
				// Emit only the relevant section for single-section commands,
				// wrapped with the serial for context.
				return output.WriteJSON(d.Out, sectionValue(name, rep))
			case output.CSV:
				return output.WriteCSVInspect(d.Out, rep)
			default:
				return output.WriteTextSection(d.Out, name, rep)
			}
		},
	}
}

func sectionValue(name string, rep device.Report) any {
	switch name {
	case "battery":
		return rep.Battery
	case "system":
		return rep.System
	case "storage":
		return rep.Storage
	case "network":
		return rep.Network
	}
	return rep
}
