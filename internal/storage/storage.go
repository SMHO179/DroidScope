// Package storage collects internal (/data) filesystem capacity via ADB.
package storage

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/SMHO179/DroidScope/internal/adb"
)

// Info describes the data filesystem. Values are bytes; unavailable fields are nil.
type Info struct {
	TotalBytes     *int64   `json:"total_bytes,omitempty"`
	UsedBytes      *int64   `json:"used_bytes,omitempty"`
	AvailableBytes *int64   `json:"available_bytes,omitempty"`
	UsagePercent   *float64 `json:"usage_percent,omitempty"`
	Filesystem     string   `json:"filesystem,omitempty"`
	MountPoint     string   `json:"mount_point,omitempty"`
}

// Service queries storage information.
type Service struct{ runner adb.Runner }

func NewService(r adb.Runner) *Service { return &Service{runner: r} }

// Get returns /data capacity for serial. It tries `df -k /data` and falls back
// to `df -k /data/user/0` (some devices restrict the former).
func (s *Service) Get(ctx context.Context, serial string) (Info, error) {
	for _, path := range []string{"/data", "/data/user/0"} {
		out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "df", "-k", path)...)
		if err != nil {
			continue
		}
		if info, err := ParseDF(out); err == nil && info.TotalBytes != nil {
			return info, nil
		}
	}
	return Info{}, fmt.Errorf("read storage: `df -k /data` failed or returned unparseable output (device may restrict df)")
}

// ParseDF parses `df -k` output (1K-blocks). It selects the last data row.
func ParseDF(raw string) (Info, error) {
	lines := strings.Split(strings.TrimSpace(raw), "\n")
	if len(lines) < 2 {
		return Info{}, fmt.Errorf("df output has no data rows: %q", raw)
	}
	var info Info
	for _, line := range lines[1:] {
		f := strings.Fields(line)
		if len(f) < 6 {
			continue
		}
		total, e1 := strconv.ParseInt(f[1], 10, 64)
		used, e2 := strconv.ParseInt(f[2], 10, 64)
		avail, e3 := strconv.ParseInt(f[3], 10, 64)
		if e1 != nil || e2 != nil || e3 != nil {
			continue
		}
		t, u, a := total*1024, used*1024, avail*1024
		pctStr := strings.TrimSuffix(f[4], "%")
		var pct *float64
		if p, err := strconv.ParseFloat(pctStr, 64); err == nil {
			pct = &p
		} else if total > 0 {
			v := float64(used) * 100 / float64(total)
			pct = &v
		}
		info = Info{TotalBytes: &t, UsedBytes: &u, AvailableBytes: &a, UsagePercent: pct, Filesystem: f[0], MountPoint: strings.Join(f[5:], " ")}
	}
	if info.TotalBytes == nil {
		return Info{}, fmt.Errorf("no parseable df row in %q", raw)
	}
	return info, nil
}
