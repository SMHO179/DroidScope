package battery

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeRunner struct {
	output string
	err    error
	args   []string
	ctx    context.Context
}

func (f *fakeRunner) Run(ctx context.Context, args ...string) (string, error) {
	f.ctx = ctx
	f.args = append([]string(nil), args...)
	return f.output, f.err
}

func TestServiceGet(t *testing.T) {
	runner := &fakeRunner{output: validBatteryDump}
	service := NewService(runner)

	type contextKey struct{}
	ctx := context.WithValue(context.Background(), contextKey{}, "request-context")

	info, err := service.Get(ctx)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if info.Level != 87 {
		t.Fatalf("Get() level = %d, want 87", info.Level)
	}
	if info.Status != StatusCharging {
		t.Fatalf("Get() status = %v, want %v", info.Status, StatusCharging)
	}
	if info.Health != HealthGood {
		t.Fatalf("Get() health = %v, want %v", info.Health, HealthGood)
	}
	if info.Temperature != 31.5 {
		t.Fatalf("Get() temperature = %v, want 31.5", info.Temperature)
	}
	if info.Voltage != 4321 {
		t.Fatalf("Get() voltage = %d, want 4321", info.Voltage)
	}

	wantArgs := []string{"shell", "dumpsys", "battery"}
	if len(runner.args) != len(wantArgs) {
		t.Fatalf("Get() args = %v, want %v", runner.args, wantArgs)
	}
	for i := range wantArgs {
		if runner.args[i] != wantArgs[i] {
			t.Fatalf("Get() args = %v, want %v", runner.args, wantArgs)
		}
	}

	if runner.ctx != ctx {
		t.Fatal("Get() did not pass the caller context to the runner")
	}
}

func TestServiceGetRunnerError(t *testing.T) {
	runnerErr := errors.New("adb failed")
	service := NewService(&fakeRunner{err: runnerErr})

	_, err := service.Get(context.Background())
	if err == nil {
		t.Fatal("Get() error = nil, want an error")
	}
	if !errors.Is(err, runnerErr) {
		t.Fatalf("Get() error = %v, want wrapped runner error", err)
	}
	if !strings.Contains(err.Error(), "read battery") {
		t.Fatalf("Get() error = %q, want battery context", err)
	}
}

func TestServiceGetParseError(t *testing.T) {
	service := NewService(&fakeRunner{output: "level: invalid"})

	_, err := service.Get(context.Background())
	if err == nil {
		t.Fatal("Get() error = nil, want an error")
	}
	if !strings.Contains(err.Error(), "parse battery") {
		t.Fatalf("Get() error = %q, want parse context", err)
	}
}
