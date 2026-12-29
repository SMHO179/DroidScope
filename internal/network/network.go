// Package network collects interface, IP, route and Wi-Fi state via ADB.
// It works without root; values Android does not expose are left unset.
// MAC addresses are not reported (restricted on modern Android and not
// needed for inspection).
package network

import (
	"context"
	"fmt"
	"regexp"
	"strings"

	"github.com/SMHO179/DroidScope/internal/adb"
)

// Interface is one network interface from `ip addr`.
type Interface struct {
	Name  string   `json:"name"`
	State string   `json:"state,omitempty"`
	IPv4  []string `json:"ipv4,omitempty"`
	IPv6  []string `json:"ipv6,omitempty"`
}

// Info describes network connectivity.
type Info struct {
	Interfaces    []Interface `json:"interfaces,omitempty"`
	DefaultRoute  string      `json:"default_route,omitempty"`
	WiFiState     string      `json:"wifi_state,omitempty"` // enabled|disabled|unknown
	WiFiAvailable bool        `json:"wifi_available"`
}

// Service queries network information.
type Service struct{ runner adb.Runner }

func NewService(r adb.Runner) *Service { return &Service{runner: r} }

// Get returns network info for serial. Probe failures leave fields unset.
func (s *Service) Get(ctx context.Context, serial string) (Info, error) {
	var info Info
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "ip", "addr")...); err == nil {
		info.Interfaces = ParseIPAddr(out)
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "ip", "route")...); err == nil {
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "default") {
				info.DefaultRoute = strings.TrimSpace(line)
				break
			}
		}
	}
	if out, err := s.runner.Run(ctx, adb.ShellArgs(serial, "dumpsys", "wifi")...); err == nil {
		info.WiFiState = ParseWiFiState(out)
		info.WiFiAvailable = info.WiFiState != ""
	}
	if len(info.Interfaces) == 0 && info.WiFiState == "" {
		return info, fmt.Errorf("read network: `ip addr`/`dumpsys wifi` returned no usable output")
	}
	return info, nil
}

var ifaceRe = regexp.MustCompile(`^\d+:\s+([^:@\s]+)(?:@\S+)?:\s+<[^>]*>(?:.*state\s+(\S+))?`)

// ParseIPAddr parses `ip addr` output.
func ParseIPAddr(raw string) []Interface {
	var out []Interface
	var cur *Interface
	for _, line := range strings.Split(raw, "\n") {
		if m := ifaceRe.FindStringSubmatch(line); m != nil {
			if cur != nil {
				out = append(out, *cur)
			}
			cur = &Interface{Name: m[1], State: m[2]}
			continue
		}
		if cur == nil {
			continue
		}
		f := strings.Fields(line)
		for i, tok := range f {
			if tok == "inet" && i+1 < len(f) {
				cur.IPv4 = append(cur.IPv4, f[i+1])
			}
			if tok == "inet6" && i+1 < len(f) {
				cur.IPv6 = append(cur.IPv6, f[i+1])
			}
		}
	}
	if cur != nil {
		out = append(out, *cur)
	}
	return out
}

// ParseWiFiState extracts Wi-Fi enablement from `dumpsys wifi`.
// WifiState: 0=disabled, 3=enabled (ConnectivityManager.WIFI_STATE_*).
func ParseWiFiState(raw string) string {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "WifiState ") {
			switch strings.Fields(line)[1] {
			case "0":
				return "disabled"
			case "3":
				return "enabled"
			default:
				return "unknown"
			}
		}
		if strings.Contains(line, "Wi-Fi is disabled") {
			return "disabled"
		}
		if strings.Contains(line, "Wi-Fi is enabled") {
			return "enabled"
		}
	}
	return ""
}
