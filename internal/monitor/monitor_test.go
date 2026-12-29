package monitor

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SMHO179/DroidScope/internal/device"
)

func TestRunCollectsUntilCancelled(t *testing.T) {
	var n atomic.Int32
	c := CollectorFunc(func(ctx context.Context) (device.Report, error) {
		n.Add(1)
		return device.Report{Serial: "S"}, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 55*time.Millisecond)
	defer cancel()
	var got int32
	err := Run(ctx, c, 10*time.Millisecond, func(s Snapshot) {
		if s.Err != nil {
			t.Errorf("unexpected err %v", s.Err)
		}
		atomic.AddInt32(&got, 1)
	})
	if err == nil {
		t.Fatal("want cancellation error")
	}
	if got < 2 {
		t.Fatalf("snapshots = %d", got)
	}
}

func TestRunTransientErrorContinues(t *testing.T) {
	var n atomic.Int32
	c := CollectorFunc(func(ctx context.Context) (device.Report, error) {
		if n.Add(1) == 1 {
			return device.Report{}, errors.New("device disconnected briefly")
		}
		return device.Report{Serial: "S"}, nil
	})
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Millisecond)
	defer cancel()
	var errs, oks int32
	_ = Run(ctx, c, 10*time.Millisecond, func(s Snapshot) {
		if s.Err != nil {
			atomic.AddInt32(&errs, 1)
		} else {
			atomic.AddInt32(&oks, 1)
		}
	})
	if errs != 1 || oks < 1 {
		t.Fatalf("errs=%d oks=%d", errs, oks)
	}
}

func TestRunRejectsBadInterval(t *testing.T) {
	err := Run(context.Background(), CollectorFunc(func(context.Context) (device.Report, error) {
		return device.Report{}, nil
	}), 0, nil)
	if err == nil {
		t.Fatal("want error for zero interval")
	}
}
