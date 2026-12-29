package battery

import (
	"context"
	"fmt"

	"github.com/SMHO179/DroidScope/internal/adb"
)

// Service retrieves battery information from a connected Android device.
type Service struct {
	runner adb.Runner
}

// NewService creates a Service that uses runner to execute ADB commands.
func NewService(runner adb.Runner) *Service {
	return &Service{runner: runner}
}

// Get retrieves and parses the current battery information from the default device.
func (s *Service) Get(ctx context.Context) (Info, error) { return s.GetFor(ctx, "") }

// GetFor retrieves battery information from the device with the given serial
// (empty = default device; callers should resolve ambiguity beforehand).
func (s *Service) GetFor(ctx context.Context, serial string) (Info, error) {
	output, err := s.runner.Run(ctx, adb.ShellArgs(serial, "dumpsys", "battery")...)
	if err != nil {
		return Info{}, fmt.Errorf("read battery: %w", err)
	}
	info, err := Parse(output)
	if err != nil {
		return Info{}, fmt.Errorf("parse battery: %w", err)
	}
	return info, nil
}
