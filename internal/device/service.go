// Package device coordinates device information modules behind a single
// service.
package device

import (
	"context"

	"github.com/SMHO179/DroidScope/internal/adb"
	"github.com/SMHO179/DroidScope/internal/battery"
)

// Service provides a single entry point for device information.
type Service struct {
	adb     *adb.Client
	battery *battery.Service
}

// NewService creates a device Service using the supplied ADB client and
// battery service.
func NewService(adbClient *adb.Client, batteryService *battery.Service) *Service {
	return &Service{
		adb:     adbClient,
		battery: batteryService,
	}
}

// ADBVersion returns the ADB version output, verifying that ADB is available.
func (s *Service) ADBVersion(ctx context.Context) (string, error) {
	return s.adb.Version(ctx)
}

// Battery returns the current battery information.
func (s *Service) Battery(ctx context.Context) (battery.Info, error) {
	return s.battery.Get(ctx)
}
