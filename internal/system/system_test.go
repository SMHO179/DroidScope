package system

import (
	"context"
	"strings"
	"testing"
)

type fakeRunner struct{ outputs map[string]string }

func (f *fakeRunner) Run(_ context.Context, args ...string) (string, error) {
	return f.outputs[strings.Join(args, " ")], nil
}

func TestParseMeminfo(t *testing.T) {
	var info Info
	ParseMeminfo("MemTotal:        3803516 kB\nMemFree: 1 kB\nMemAvailable:    1294056 kB\n", &info)
	if info.TotalRAMKB == nil || *info.TotalRAMKB != 3803516 || info.UsedRAMKB == nil || *info.UsedRAMKB != 3803516-1294056 {
		t.Fatalf("meminfo = %+v", info)
	}
	if info.MemoryUsagePct == nil || *info.MemoryUsagePct < 65.9 || *info.MemoryUsagePct > 66.1 {
		t.Fatalf("pct = %v", info.MemoryUsagePct)
	}
	// missing MemAvailable -> no used/pct (unavailable, not zero)
	var info2 Info
	ParseMeminfo("MemTotal: 100 kB\n", &info2)
	if info2.UsedRAMKB != nil || info2.MemoryUsagePct != nil {
		t.Fatalf("missing available should stay nil: %+v", info2)
	}
}

func TestParseProcessorSkipsIndex(t *testing.T) {
	if got := parseProcessor("processor\t: 0\nHardware\t: MT6769V/CT\n"); got != "MT6769V/CT" {
		t.Fatalf("processor = %q", got)
	}
	if got := parseProcessor("model name\t: Intel\n"); got != "Intel" {
		t.Fatalf("model name = %q", got)
	}
}

func TestGet(t *testing.T) {
	r := &fakeRunner{outputs: map[string]string{
		"shell cat /proc/meminfo":                "MemTotal: 1000 kB\nMemAvailable: 250 kB\n",
		"shell cat /proc/uptime":                 "123.5 999\n",
		"shell uname -m":                         "aarch64\n",
		"shell uname -r":                         "5.10\n",
		"shell getprop ro.build.version.release": "14\n",
		"shell cat /proc/cpuinfo":                "Hardware\t: MT6769\n",
	}}
	info, err := NewService(r).Get(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if info.CPUArch != "aarch64" || info.Processor != "MT6769" || info.UptimeSeconds == nil || *info.UptimeSeconds != 123.5 {
		t.Fatalf("Get = %+v", info)
	}
}
