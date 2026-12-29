// Package system collects memory, CPU and runtime information via ADB.
package system

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/SMHO179/DroidScope/internal/adb"
)

// Info describes system resources. Unavailable values are nil pointers / empty
// strings and are omitted from JSON, distinguishing them from a real zero.
type Info struct {
	TotalRAMKB     *int64   `json:"total_ram_kb,omitempty"`
	AvailableRAMKB *int64   `json:"available_ram_kb,omitempty"`
	UsedRAMKB      *int64   `json:"used_ram_kb,omitempty"`
	MemoryUsagePct *float64 `json:"memory_usage_percent,omitempty"`
	CPUArch        string   `json:"cpu_architecture,omitempty"`
	Processor      string   `json:"processor,omitempty"`
	Kernel         string   `json:"kernel,omitempty"`
	UptimeSeconds  *float64 `json:"uptime_seconds,omitempty"`
	AndroidVersion string   `json:"android_version,omitempty"`
}

// Service queries system information.
type Service struct{ runner adb.Runner }

func NewService(r adb.Runner) *Service { return &Service{runner: r} }

// Get returns system info for serial (empty = default device). Individual
// probes that fail leave their fields unset rather than failing the whole call.
func (s *Service) Get(ctx context.Context, serial string) (Info, error) {
	var info Info
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "cat", "/proc/meminfo")...); err == nil {
		ParseMeminfo(out, &info)
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "cat", "/proc/uptime")...); err == nil {
		if f := strings.Fields(out); len(f) > 0 {
			if v, err := strconv.ParseFloat(f[0], 64); err == nil {
				info.UptimeSeconds = &v
			}
		}
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "uname", "-m")...); err == nil {
		info.CPUArch = strings.TrimSpace(out)
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "uname", "-r")...); err == nil {
		info.Kernel = strings.TrimSpace(out)
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "getprop", "ro.build.version.release")...); err == nil {
		info.AndroidVersion = strings.TrimSpace(out)
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "cat", "/proc/cpuinfo")...); err == nil {
		info.Processor = parseProcessor(out)
	}
	if info.CPUArch == "" {
		if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "getprop", "ro.product.cpu.abi")...); err == nil {
			info.CPUArch = strings.TrimSpace(out)
		}
	}
	return info, nil
}

// ParseMeminfo fills memory fields from /proc/meminfo content.
func ParseMeminfo(raw string, info *Info) {
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		v, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			info.TotalRAMKB = &v
		case "MemAvailable:":
			info.AvailableRAMKB = &v
		}
	}
	if info.TotalRAMKB != nil && info.AvailableRAMKB != nil && *info.TotalRAMKB > 0 {
		used := *info.TotalRAMKB - *info.AvailableRAMKB
		info.UsedRAMKB = &used
		pct := float64(used) * 100 / float64(*info.TotalRAMKB)
		info.MemoryUsagePct = &pct
	}
}

func parseProcessor(raw string) string {
	// /proc/cpuinfo also has a "processor : 0" index line on ARM, which is
	// not a processor name; prefer Hardware / Model / model name.
	var fallback string
	for _, line := range strings.Split(raw, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key := strings.TrimSpace(strings.ToLower(k))
		s := strings.TrimSpace(v)
		if s == "" {
			continue
		}
		if key == "hardware" || key == "model" {
			return s
		}
		if key == "model name" && fallback == "" {
			fallback = s
		}
	}
	return fallback
}

// AvailableMemory is a small helper kept for tests/callers.
func AvailableMemory(info Info) (int64, bool) {
	if info.AvailableRAMKB == nil {
		return 0, false
	}
	return *info.AvailableRAMKB, true
}

var _ = fmt.Sprintf
