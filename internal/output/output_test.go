package output

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/SMHO179/DroidScope/internal/battery"
	"github.com/SMHO179/DroidScope/internal/device"
)

func sampleReport() device.Report {
	sdk := 33
	return device.Report{
		Serial: "SER,with\"comma", CollectedAt: time.Date(2026, 12, 29, 0, 0, 0, 0, time.UTC),
		Device:  device.Info{SerialNumber: "SER", Manufacturer: "samsung", SDKVersion: &sdk},
		Battery: battery.Info{Level: 87, Status: battery.StatusCharging, Health: battery.HealthGood, Temperature: 31.5, Voltage: 4321, Technology: "Li-ion"},
	}
}

func TestJSONNoANSIAndValid(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteJSON(&buf, sampleReport()); err != nil {
		t.Fatal(err)
	}
	if strings.ContainsRune(buf.String(), '\x1b') {
		t.Fatal("JSON contains ANSI escapes")
	}
	var decoded map[string]any
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, buf.String())
	}
	batt := decoded["battery"].(map[string]any)
	if batt["status"] != "Charging" || batt["level"] != float64(87) {
		t.Fatalf("battery JSON = %v", batt)
	}
	// unavailable manufacturer omitted rather than empty string? present here;
	// check a missing field is omitted
	if _, ok := decoded["device"].(map[string]any)["brand"]; ok {
		t.Fatal("missing brand should be omitted")
	}
}

func TestCSVHeadersAndEscaping(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteCSVInspect(&buf, sampleReport()); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if rows[0][0] != "section" || rows[0][1] != "field" || rows[0][2] != "value" {
		t.Fatalf("header = %v", rows[0])
	}
	foundSerial := false
	for _, r := range rows {
		if len(r) == 3 && r[0] == "report" && r[1] == "serial" && r[2] == "SER,with\"comma" {
			foundSerial = true
		}
	}
	if !foundSerial {
		t.Fatalf("serial with comma/quote not round-tripped: %v", rows)
	}
}

func TestParseFormat(t *testing.T) {
	for in, want := range map[string]Format{"": Text, "json": JSON, "CSV": CSV, "human": Text} {
		got, err := ParseFormat(in)
		if err != nil || got != want {
			t.Fatalf("ParseFormat(%q) = %v %v", in, got, err)
		}
	}
	if _, err := ParseFormat("yaml"); err == nil {
		t.Fatal("yaml should error")
	}
}

func TestTextSection(t *testing.T) {
	var buf bytes.Buffer
	if err := WriteTextSection(&buf, "battery", sampleReport()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "87%") || strings.Contains(buf.String(), "STORAGE") {
		t.Fatalf("section text = %q", buf.String())
	}
}
