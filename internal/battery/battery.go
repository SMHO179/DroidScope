// Package battery provides the battery domain model and ADB-backed battery
// information retrieval.
package battery

import "encoding/json"

// MarshalJSON renders Status as its human-readable string.
func (s Status) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

// MarshalJSON renders Health as its human-readable string.
func (h Health) MarshalJSON() ([]byte, error) { return json.Marshal(h.String()) }

// Status represents the charging status reported by Android.
type Status int

const (
	// StatusUnknown indicates an unknown or unsupported charging status.
	StatusUnknown Status = 0
	// StatusCharging indicates that the device is charging.
	StatusCharging Status = 2
	// StatusDischarging indicates that the device is discharging.
	StatusDischarging Status = 3
	// StatusNotCharging indicates that the device is not charging.
	StatusNotCharging Status = 4
	// StatusFull indicates that the battery is full.
	StatusFull Status = 5
)

// String returns a human-readable representation of the charging status.
func (s Status) String() string {
	switch s {
	case StatusCharging:
		return "Charging"
	case StatusDischarging:
		return "Discharging"
	case StatusNotCharging:
		return "Not Charging"
	case StatusFull:
		return "Full"
	default:
		return "Unknown"
	}
}

// Health represents the battery health reported by Android.
type Health int

const (
	// HealthUnknown indicates an unknown or unsupported battery health.
	HealthUnknown Health = 0
	// HealthGood indicates that the battery is in good health.
	HealthGood Health = 2
	// HealthOverheat indicates that the battery is overheating.
	HealthOverheat Health = 3
	// HealthDead indicates that the battery is dead.
	HealthDead Health = 4
	// HealthOverVoltage indicates an over-voltage condition.
	HealthOverVoltage Health = 5
	// HealthUnspecifiedFailure indicates an unspecified battery failure.
	HealthUnspecifiedFailure Health = 6
	// HealthCold indicates that the battery is too cold.
	HealthCold Health = 7
)

// String returns a human-readable representation of the battery health.
func (h Health) String() string {
	switch h {
	case HealthGood:
		return "Good"
	case HealthOverheat:
		return "Overheat"
	case HealthDead:
		return "Dead"
	case HealthOverVoltage:
		return "Over Voltage"
	case HealthUnspecifiedFailure:
		return "Unspecified Failure"
	case HealthCold:
		return "Cold"
	default:
		return "Unknown"
	}
}

// Info describes the current state of a device battery.
// Fields that Android does not expose are left at their zero value and
// omitted from JSON output.
type Info struct {
	// Level is the remaining battery percentage.
	Level int `json:"level,omitempty"`
	// Scale is the reported full-scale value (usually 100).
	Scale int `json:"scale,omitempty"`
	// Status is the charging status.
	Status Status `json:"status"`
	// Health is the battery health.
	Health Health `json:"health"`
	// Temperature is the battery temperature in degrees Celsius.
	Temperature float64 `json:"temperature_c,omitempty"`
	// Voltage is the battery voltage in millivolts.
	Voltage int `json:"voltage_mv,omitempty"`
	// Technology is the battery chemistry, e.g. "Li-ion" (may be empty).
	Technology string `json:"technology,omitempty"`
	// Present reports whether Android reports a battery present.
	Present bool `json:"present"`
	// PowerSource is "AC", "USB", "Wireless", or "Battery" when known.
	PowerSource string `json:"power_source,omitempty"`
}
