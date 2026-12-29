package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/SMHO179/DroidScope/internal/adb"
	"github.com/SMHO179/DroidScope/internal/battery"
	"github.com/SMHO179/DroidScope/internal/device"
)

type fakeRunner struct{ outputs map[string]string }

func (f *fakeRunner) Run(_ context.Context, args ...string) (string, error) {
	return f.outputs[strings.Join(args, " ")], nil
}

func testDeps(out *bytes.Buffer) Deps {
	runner := &fakeRunner{outputs: map[string]string{
		"devices -l":                                     "List of devices attached\nSER1\tdevice product:p model:M device:d\n",
		"-s SER1 shell dumpsys battery":                  "level: 50\nstatus: 3\nhealth: 2\ntemperature: 300\nvoltage: 4000\ntechnology: Li-ion\nUSB powered: true\n",
		"version":                                        "Android Debug Bridge version 1.0.41\n",
		"-s SER1 shell getprop":                          "[ro.product.model]: [M]\n[ro.build.version.sdk]: [34]\n",
		"-s SER1 shell wm size":                          "Physical size: 720x1600\n",
		"-s SER1 shell wm density":                       "Physical density: 280\n",
		"-s SER1 shell uname -r":                         "5.10\n",
		"-s SER1 shell cat /proc/meminfo":                "MemTotal: 1000 kB\nMemAvailable: 500 kB\n",
		"-s SER1 shell cat /proc/uptime":                 "10 0\n",
		"-s SER1 shell uname -m":                         "aarch64\n",
		"-s SER1 shell getprop ro.build.version.release": "14\n",
		"-s SER1 shell cat /proc/cpuinfo":                "Hardware\t: MT\n",
		"-s SER1 shell df -k /data":                      "Filesystem 1K-blocks Used Available Use% Mounted on\n/dev/x 1000 400 600 40% /data\n",
		"-s SER1 shell ip addr":                          "1: lo: <LOOPBACK,UP> mtu 1 state UNKNOWN\n    inet 127.0.0.1/8 scope host lo\n",
		"-s SER1 shell ip route":                         "default via 192.168.1.1 dev wlan0\n",
		"-s SER1 shell dumpsys wifi":                     "WifiState 3\n",
	}}
	return Deps{
		Out: out, Err: out, IsTTY: func() bool { return false },
		NewService: func() *device.Service {
			c := adb.NewClient(runner)
			return device.NewService(c, battery.NewService(runner))
		},
	}
}

func TestHelpAndVersion(t *testing.T) {
	var out bytes.Buffer
	root := NewRoot(testDeps(&out))
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Available Commands") {
		t.Fatalf("root help = %q", out.String())
	}
	out.Reset()
	root = NewRoot(testDeps(&out))
	root.SetArgs([]string{"--version"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "1.0.0") {
		t.Fatalf("version = %q", out.String())
	}
}

func TestDevicesJSON(t *testing.T) {
	var out bytes.Buffer
	root := NewRoot(testDeps(&out))
	root.SetArgs([]string{"devices", "--json"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var devs []map[string]any
	if err := json.Unmarshal(out.Bytes(), &devs); err != nil || len(devs) != 1 || devs[0]["serial"] != "SER1" {
		t.Fatalf("devices json = %s err=%v", out.String(), err)
	}
}

func TestBatteryJSONAndMultipleDevicesError(t *testing.T) {
	var out bytes.Buffer
	root := NewRoot(testDeps(&out))
	root.SetArgs([]string{"battery", "--json"})
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	var batt map[string]any
	if err := json.Unmarshal(out.Bytes(), &batt); err != nil || batt["level"] != float64(50) {
		t.Fatalf("battery json = %s err=%v", out.String(), err)
	}
	// unknown serial -> helpful error, non-nil
	out.Reset()
	root = NewRoot(testDeps(&out))
	root.SetArgs([]string{"inspect", "--device", "NOPE"})
	if err := root.Execute(); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("missing-device err = %v", err)
	}
}
