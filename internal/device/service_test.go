package device

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/SMHO179/DroidScope/internal/adb"
	"github.com/SMHO179/DroidScope/internal/battery"
)

type fakeRunner struct {
	outputs map[string]string
	errs    map[string]error
}

func (f *fakeRunner) Run(_ context.Context, args ...string) (string, error) {
	key := strings.Join(args, " ")
	if err := f.errs[key]; err != nil {
		return "", err
	}
	return f.outputs[key], nil
}

func newTestService(runner adb.Runner) *Service {
	adbClient := adb.NewClient(runner)
	batteryService := battery.NewService(runner)
	return NewService(adbClient, batteryService)
}

func TestServiceADBVersion(t *testing.T) {
	const version = "Android Debug Bridge version 1.0.41\n"
	service := newTestService(&fakeRunner{
		outputs: map[string]string{"version": version},
	})

	got, err := service.ADBVersion(context.Background())
	if err != nil {
		t.Fatalf("ADBVersion() error = %v", err)
	}
	if got != version {
		t.Fatalf("ADBVersion() = %q, want %q", got, version)
	}
}

func TestServiceBattery(t *testing.T) {
	service := newTestService(&fakeRunner{
		outputs: map[string]string{
			"shell dumpsys battery": "level: 87\nstatus: 2\nhealth: 2\ntemperature: 315\nvoltage: 4321\n",
		},
	})

	info, err := service.Battery(context.Background())
	if err != nil {
		t.Fatalf("Battery() error = %v", err)
	}
	want := battery.Info{
		Level:       87,
		Status:      battery.StatusCharging,
		Health:      battery.HealthGood,
		Temperature: 31.5,
		Voltage:     4321,
	}
	if info != want {
		t.Fatalf("Battery() = %+v, want %+v", info, want)
	}
}

func TestServiceADBVersionError(t *testing.T) {
	runnerErr := errors.New("adb unavailable")
	service := newTestService(&fakeRunner{
		errs: map[string]error{"version": runnerErr},
	})

	_, err := service.ADBVersion(context.Background())
	if !errors.Is(err, runnerErr) {
		t.Fatalf("ADBVersion() error = %v, want wrapped runner error", err)
	}
}

func TestServiceBatteryError(t *testing.T) {
	runnerErr := errors.New("device disconnected")
	service := newTestService(&fakeRunner{
		errs: map[string]error{"shell dumpsys battery": runnerErr},
	})

	_, err := service.Battery(context.Background())
	if !errors.Is(err, runnerErr) {
		t.Fatalf("Battery() error = %v, want wrapped runner error", err)
	}
}
