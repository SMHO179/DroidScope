// Package monitor repeatedly collects inspection snapshots until the
// context is cancelled (e.g. Ctrl+C).
package monitor

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/SMHO179/DroidScope/internal/device"
)

// Collector produces one snapshot.
type Collector interface {
	Collect(ctx context.Context) (device.Report, error)
}

// CollectorFunc adapts a function to Collector.
type CollectorFunc func(ctx context.Context) (device.Report, error)

func (f CollectorFunc) Collect(ctx context.Context) (device.Report, error) { return f(ctx) }

// Snapshot is one monitoring sample.
type Snapshot struct {
	At     time.Time
	Report device.Report
	Err    error // non-nil for transient failures; monitoring continues
}

// Run polls c every interval (first sample immediately) and sends snapshots
// to emit until ctx is cancelled. A non-positive interval is rejected.
// Transient collection errors are reported as Snapshots with Err set.
func Run(ctx context.Context, c Collector, interval time.Duration, emit func(Snapshot)) error {
	if interval <= 0 {
		return errors.New("monitor interval must be positive (e.g. --interval 2s)")
	}
	if c == nil {
		return errors.New("monitor collector is nil")
	}
	for {
		snap, err := func() (Snapshot, error) {
			r, err := c.Collect(ctx)
			return Snapshot{At: time.Now().UTC(), Report: r, Err: err}, nil
		}()
		_ = err
		if emit != nil {
			emit(snap)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("monitor stopped: %w", ctx.Err())
		case <-time.After(interval):
		}
	}
}
