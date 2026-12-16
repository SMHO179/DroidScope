package battery

import "testing"

func TestStatusString(t *testing.T) {
	tests := []struct {
		status Status
		want   string
	}{
		{StatusUnknown, "Unknown"},
		{StatusCharging, "Charging"},
		{StatusDischarging, "Discharging"},
		{StatusNotCharging, "Not Charging"},
		{StatusFull, "Full"},
		{Status(99), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("Status(%d).String() = %q, want %q", tt.status, got, tt.want)
		}
	}
}

func TestHealthString(t *testing.T) {
	tests := []struct {
		health Health
		want   string
	}{
		{HealthUnknown, "Unknown"},
		{HealthGood, "Good"},
		{HealthOverheat, "Overheat"},
		{HealthDead, "Dead"},
		{HealthOverVoltage, "Over Voltage"},
		{HealthUnspecifiedFailure, "Unspecified Failure"},
		{HealthCold, "Cold"},
		{Health(99), "Unknown"},
	}

	for _, tt := range tests {
		if got := tt.health.String(); got != tt.want {
			t.Errorf("Health(%d).String() = %q, want %q", tt.health, got, tt.want)
		}
	}
}
