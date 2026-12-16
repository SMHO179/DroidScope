// Package adb provides a small, context-aware wrapper around the Android
// Debug Bridge command-line tool.
package adb

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Runner executes an ADB command and returns its combined output.
//
// Implementations must respect the supplied context and return an error when
// the command cannot be started or exits unsuccessfully.
type Runner interface {
	Run(ctx context.Context, args ...string) (string, error)
}

// ExecRunner executes ADB commands using the operating system's ADB binary.
type ExecRunner struct {
	// Path is the ADB executable to run. An empty Path uses "adb" from PATH.
	Path string
}

// Run executes ADB with the supplied arguments.
func (r ExecRunner) Run(ctx context.Context, args ...string) (string, error) {
	path := r.Path
	if path == "" {
		path = "adb"
	}

	cmd := exec.CommandContext(ctx, path, args...)
	output, err := cmd.CombinedOutput()
	if err == nil {
		return string(output), nil
	}

	command := strings.Join(args, " ")
	if ctxErr := ctx.Err(); ctxErr != nil {
		return "", fmt.Errorf("run adb %s: %w", command, ctxErr)
	}
	if errors.Is(err, exec.ErrNotFound) {
		return "", fmt.Errorf("adb executable %q not found: %w", path, err)
	}

	detail := strings.TrimSpace(string(output))
	if detail == "" {
		return "", fmt.Errorf("run adb %s: %w", command, err)
	}

	return "", fmt.Errorf("run adb %s: %w: %s", command, err, detail)
}

// Client provides higher-level ADB operations on top of a Runner.
type Client struct {
	runner Runner
}

// NewClient creates a Client that uses runner to execute ADB commands.
func NewClient(runner Runner) *Client {
	return &Client{runner: runner}
}

// Run executes an arbitrary ADB command.
func (c *Client) Run(ctx context.Context, args ...string) (string, error) {
	return c.runner.Run(ctx, args...)
}

// Version returns the output of "adb version" and verifies that ADB is
// available.
func (c *Client) Version(ctx context.Context) (string, error) {
	return c.Run(ctx, "version")
}
