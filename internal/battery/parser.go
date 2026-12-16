package battery

import (
	"fmt"
	"strconv"
	"strings"
)

// Parse converts the output of "adb shell dumpsys battery" into Info.
//
// Unknown fields are ignored. Known numeric fields must contain valid integers;
// otherwise Parse returns an error identifying the malformed field.
func Parse(raw string) (Info, error) {
	var info Info

	for _, line := range strings.Split(raw, "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "level":
			level, err := parseIntField(key, value)
			if err != nil {
				return Info{}, err
			}
			info.Level = level
		case "status":
			status, err := parseIntField(key, value)
			if err != nil {
				return Info{}, err
			}
			info.Status = Status(status)
		case "health":
			health, err := parseIntField(key, value)
			if err != nil {
				return Info{}, err
			}
			info.Health = Health(health)
		case "temperature":
			temperature, err := parseIntField(key, value)
			if err != nil {
				return Info{}, err
			}
			info.Temperature = float64(temperature) / 10
		case "voltage":
			voltage, err := parseIntField(key, value)
			if err != nil {
				return Info{}, err
			}
			info.Voltage = voltage
		}
	}

	return info, nil
}

func parseIntField(key, value string) (int, error) {
	number, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s value %q: %w", key, value, err)
	}
	return number, nil
}
