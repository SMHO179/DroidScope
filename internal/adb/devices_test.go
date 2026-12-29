package adb

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const devicesOut = "List of devices attached\nXXXXXXXXXXXX\tdevice product:generic model:SM_XXXXX device:a22 transport_id:1\nemulator-5554\tunauthorized\n"

func TestParseDevices(t *testing.T) {
	devs := ParseDevices(devicesOut)
	if len(devs) != 2 || devs[0].Model != "SM XXXXX" || devs[1].State != StateUnauthorized {
		t.Fatalf("ParseDevices = %+v", devs)
	}
	if got := ParseDevices("List of devices attached\n\n"); len(got) != 0 {
		t.Fatalf("empty parse = %v", got)
	}
}

func TestSelect(t *testing.T) {
	devs := ParseDevices(devicesOut)
	if d, err := Select(devs, ""); err != nil || d.Serial != "XXXXXXXXXXXX" {
		t.Fatalf("Select() = %v %v", d, err)
	}
	if _, err := Select(devs, "emulator-5554"); !errors.Is(err, ErrDeviceNotReady) {
		t.Fatalf("unauthorized err = %v", err)
	}
	if _, err := Select(devs, "nope"); !errors.Is(err, ErrDeviceNotFound) {
		t.Fatalf("missing err = %v", err)
	}
	multi := []Device{{Serial: "a", State: StateDevice}, {Serial: "b", State: StateDevice}}
	if _, err := Select(multi, ""); !errors.Is(err, ErrMultipleDevices) {
		t.Fatalf("multi err = %v", err)
	}
	if _, err := Select(nil, ""); !errors.Is(err, ErrNoDevices) {
		t.Fatalf("none err = %v", err)
	}
	off := []Device{{Serial: "x", State: StateOffline}}
	if _, err := Select(off, ""); !errors.Is(err, ErrDeviceNotReady) || !strings.Contains(err.Error(), "offline") {
		t.Fatalf("offline err = %v", err)
	}
}

func TestClientDevices(t *testing.T) {
	r := &fakeRunner{output: devicesOut}
	devs, err := NewClient(r).Devices(context.Background())
	if err != nil || len(devs) != 2 {
		t.Fatalf("Devices() = %v %v", devs, err)
	}
	if strings.Join(r.args, " ") != "devices -l" {
		t.Fatalf("args = %v", r.args)
	}
}

func TestShellArgs(t *testing.T) {
	if got := ShellArgs("SER", "getprop"); strings.Join(got, " ") != "-s SER shell getprop" {
		t.Fatalf("ShellArgs = %v", got)
	}
	if got := ShellArgs("", "getprop"); strings.Join(got, " ") != "shell getprop" {
		t.Fatalf("ShellArgs empty = %v", got)
	}
}
