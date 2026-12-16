package adb

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

type fakeRunner struct {
	output string
	err    error
	args   []string
}

func (f *fakeRunner) Run(_ context.Context, args ...string) (string, error) {
	f.args = args
	return f.output, f.err
}

func TestClientVersion(t *testing.T) {
	runner := &fakeRunner{output: "Android Debug Bridge version 1.0.41\n"}
	client := NewClient(runner)

	output, err := client.Version(context.Background())
	if err != nil {
		t.Fatalf("Version() error = %v", err)
	}
	if output != runner.output {
		t.Fatalf("Version() output = %q, want %q", output, runner.output)
	}
	if len(runner.args) != 1 || runner.args[0] != "version" {
		t.Fatalf("Version() args = %v, want [version]", runner.args)
	}
}

func TestClientRunDelegates(t *testing.T) {
	runner := &fakeRunner{output: "device output"}
	client := NewClient(runner)

	output, err := client.Run(context.Background(), "shell", "getprop")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if output != runner.output {
		t.Fatalf("Run() output = %q, want %q", output, runner.output)
	}
	if len(runner.args) != 2 || runner.args[0] != "shell" || runner.args[1] != "getprop" {
		t.Fatalf("Run() args = %v, want [shell getprop]", runner.args)
	}
}

func TestExecRunnerMissingBinary(t *testing.T) {
	runner := ExecRunner{Path: "droidscope-adb-does-not-exist"}

	_, err := runner.Run(context.Background(), "version")
	if err == nil {
		t.Fatal("Run() error = nil, want an error")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Fatalf("Run() error = %q, want a not-found error", err)
	}
}

func TestExecRunnerSuccess(t *testing.T) {
	t.Setenv("GO_WANT_EXEC_RUNNER_HELPER", "1")

	runner := ExecRunner{Path: os.Args[0]}
	output, err := runner.Run(context.Background(), "-test.run=^TestExecRunnerHelperProcess$")
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !strings.Contains(output, "helper-ok") {
		t.Fatalf("Run() output = %q, want helper output", output)
	}
}

func TestExecRunnerContextCanceled(t *testing.T) {
	t.Setenv("GO_WANT_EXEC_RUNNER_HELPER", "1")

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	runner := ExecRunner{Path: os.Args[0]}
	_, err := runner.Run(ctx, "-test.run=^TestExecRunnerHelperProcess$", "sleep")
	if err == nil {
		t.Fatal("Run() error = nil, want a context error")
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Run() error = %v, want context.DeadlineExceeded", err)
	}
}

func TestExecRunnerHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_EXEC_RUNNER_HELPER") != "1" {
		return
	}

	if len(os.Args) > 0 && os.Args[len(os.Args)-1] == "sleep" {
		time.Sleep(5 * time.Second)
	}

	fmt.Print("helper-ok")
	os.Exit(0)
}
