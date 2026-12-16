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

// Get retrieves and parses the current battery information.
func (s *Service) Get(ctx context.Context) (Info, error) {
	output, err := s.runner.Run(ctx, "shell", "dumpsys", "battery")
	if err != nil {
		return Info{}, fmt.Errorf("read battery: %w", err)
	}

	info, err := Parse(output)
	if err != nil {
		return Info{}, fmt.Errorf("parse battery: %w", err)
	}

	return info, nil
}
