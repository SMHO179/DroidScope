package battery

import (
	"strings"
	"testing"
)

const validBatteryDump = `Current Battery Service state:
  AC powered: false
  USB powered: true
  Wireless powered: false
  status: 2
  health: 2
  present: true
  level: 87
  scale: 100
  voltage: 4321
  temperature: 315
  technology: Li-ion
`

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    Info
		wantErr string
	}{
		{
			name: "valid dump",
			raw:  validBatteryDump,
			want: Info{
				Level:       87,
				Scale:       100,
				Status:      StatusCharging,
				Health:      HealthGood,
				Temperature: 31.5,
				Voltage:     4321,
				Technology:  "Li-ion",
				Present:     true,
				PowerSource: "USB",
			},
		},
		{
			name: "CRLF line endings",
			raw:  strings.ReplaceAll(validBatteryDump, "\n", "\r\n"),
			want: Info{
				Level:       87,
				Scale:       100,
				Status:      StatusCharging,
				Health:      HealthGood,
				Temperature: 31.5,
				Voltage:     4321,
				Technology:  "Li-ion",
				Present:     true,
				PowerSource: "USB",
			},
		},
		{
			name: "battery level regression",
			raw:  "level: 87",
			want: Info{Level: 87},
		},
		{
			name: "missing fields",
			raw:  "Current Battery Service state:",
			want: Info{},
		},
		{
			name: "empty input",
			raw:  "",
			want: Info{},
		},
		{
			name: "unknown status and health values",
			raw:  "status: 99\nhealth: 99",
			want: Info{
				Status: Status(99),
				Health: Health(99),
			},
		},
		{
			name: "scale/present/technology parsed",
			raw:  "scale: 100\npresent: true\ntechnology: Li-ion",
			want: Info{Scale: 100, Present: true, Technology: "Li-ion"},
		},
		{
			name: "malformed lines ignored",
			raw:  "no colon here\n:\n",
			want: Info{},
		},
		{
			name:    "invalid level",
			raw:     "level: abc",
			wantErr: "level",
		},
		{
			name:    "invalid status",
			raw:     "status: charging",
			wantErr: "status",
		},
		{
			name:    "invalid health",
			raw:     "health: good",
			wantErr: "health",
		},
		{
			name:    "invalid temperature",
			raw:     "temperature: hot",
			wantErr: "temperature",
		},
		{
			name:    "invalid voltage",
			raw:     "voltage: high",
			wantErr: "voltage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.raw)

			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Parse() error = nil, want error containing %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse() error = %q, want error containing %q", err, tt.wantErr)
				}
				return
			}

			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("Parse() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
