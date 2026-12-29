// Package device coordinates device information modules behind a single service.
package device

import (
	"context"
	"strings"
	"time"

	"github.com/SMHO179/DroidScope/internal/adb"
	"github.com/SMHO179/DroidScope/internal/battery"
	"github.com/SMHO179/DroidScope/internal/network"
	"github.com/SMHO179/DroidScope/internal/storage"
	"github.com/SMHO179/DroidScope/internal/system"
)

// Report is a full inspection snapshot. Section errors are recorded instead
// of failing the whole report, so partial data remains usable.
type Report struct {
	Serial      string            `json:"serial"`
	CollectedAt time.Time         `json:"collected_at"`
	Device      Info              `json:"device"`
	Battery     battery.Info      `json:"battery"`
	System      system.Info       `json:"system"`
	Storage     storage.Info      `json:"storage"`
	Network     network.Info      `json:"network"`
	Errors      map[string]string `json:"errors,omitempty"`
}

// Service provides a single entry point for device information.
type Service struct {
	adb     *adb.Client
	battery *battery.Service
	system  *system.Service
	storage *storage.Service
	network *network.Service
	runner  adb.Runner
}

// NewService creates a device Service. The remaining section services are
// derived from the ADB client's runner.
func NewService(adbClient *adb.Client, batteryService *battery.Service) *Service {
	r := adbClient.Runner()
	return &Service{
		adb:     adbClient,
		battery: batteryService,
		system:  system.NewService(r),
		storage: storage.NewService(r),
		network: network.NewService(r),
		runner:  r,
	}
}

// ADBVersion returns the ADB version output, verifying that ADB is available.
func (s *Service) ADBVersion(ctx context.Context) (string, error) {
	return s.adb.Version(ctx)
}

// Devices lists connected devices.
func (s *Service) Devices(ctx context.Context) ([]adb.Device, error) { return s.adb.Devices(ctx) }

// Resolve selects a device by serial (empty = only ready device). It fails on
// ambiguity instead of silently picking an arbitrary device.
func (s *Service) Resolve(ctx context.Context, serial string) (adb.Device, error) {
	d, _, err := s.adb.Resolve(ctx, serial)
	return d, err
}

// Battery returns current battery information from the default device.
func (s *Service) Battery(ctx context.Context) (battery.Info, error) {
	return s.battery.Get(ctx)
}

// BatteryFor returns battery information for a serial.
func (s *Service) BatteryFor(ctx context.Context, serial string) (battery.Info, error) {
	return s.battery.GetFor(ctx, serial)
}

// SystemFor returns system information for a serial.
func (s *Service) SystemFor(ctx context.Context, serial string) (system.Info, error) {
	return s.system.Get(ctx, serial)
}

// StorageFor returns storage information for a serial.
func (s *Service) StorageFor(ctx context.Context, serial string) (storage.Info, error) {
	return s.storage.Get(ctx, serial)
}

// NetworkFor returns network information for a serial.
func (s *Service) NetworkFor(ctx context.Context, serial string) (network.Info, error) {
	return s.network.Get(ctx, serial)
}

// DeviceInfo collects identity/build/display info for a serial.
func (s *Service) DeviceInfo(ctx context.Context, serial string) (Info, error) {
	info := Info{}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "getprop")...); err == nil {
		info = InfoFromProps(ParseGetprop(out))
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "wm", "size")...); err == nil {
		info.DisplayResolution = ParseWMSize(out)
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "wm", "density")...); err == nil {
		info.DisplayDensity = ParseWMDensity(out)
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "uname", "-r")...); err == nil {
		info.KernelVersion = strings.TrimSpace(out)
	}
	if info.SerialNumber == "" && serial != "" {
		info.SerialNumber = serial
	}
	return info, nil
}

// Inspect collects a full report for a serial. Section failures are recorded
// in Report.Errors; only context/runner plumbing errors abort early sections.
func (s *Service) Inspect(ctx context.Context, serial string) Report {
	rep := Report{Serial: serial, CollectedAt: time.Now().UTC(), Errors: map[string]string{}}
	if v, err := s.DeviceInfo(ctx, serial); err == nil {
		rep.Device = v
	} else {
		rep.Errors["device"] = err.Error()
	}
	if v, err := s.battery.GetFor(ctx, serial); err == nil {
		rep.Battery = v
	} else {
		rep.Errors["battery"] = err.Error()
	}
	if v, err := s.system.Get(ctx, serial); err == nil {
		rep.System = v
	} else {
		rep.Errors["system"] = err.Error()
	}
	if v, err := s.storage.Get(ctx, serial); err == nil {
		rep.Storage = v
	} else {
		rep.Errors["storage"] = err.Error()
	}
	if v, err := s.network.Get(ctx, serial); err == nil {
		rep.Network = v
	} else {
		rep.Errors["network"] = err.Error()
	}
	if len(rep.Errors) == 0 {
		rep.Errors = nil
	}
	return rep
}
