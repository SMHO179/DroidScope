package device

import (
	"regexp"
	"strconv"
	"strings"
)

// Info describes hardware/build identity. Unavailable fields are empty/nil
// and omitted from JSON rather than reported as empty/zero values.
type Info struct {
	SerialNumber       string `json:"serial_number,omitempty"`
	Manufacturer       string `json:"manufacturer,omitempty"`
	Brand              string `json:"brand,omitempty"`
	Model              string `json:"model,omitempty"`
	DeviceName         string `json:"device_name,omitempty"`
	ProductName        string `json:"product_name,omitempty"`
	AndroidVersion     string `json:"android_version,omitempty"`
	SDKVersion         *int   `json:"sdk_version,omitempty"`
	BuildID            string `json:"build_id,omitempty"`
	BuildFingerprint   string `json:"build_fingerprint,omitempty"`
	SecurityPatchLevel string `json:"security_patch_level,omitempty"`
	KernelVersion      string `json:"kernel_version,omitempty"`
	CPUArchitecture    string `json:"cpu_architecture,omitempty"`
	SupportedABIs      string `json:"supported_abis,omitempty"`
	DisplayResolution  string `json:"display_resolution,omitempty"`
	DisplayDensity     string `json:"display_density,omitempty"`
}

var propRe = regexp.MustCompile(`^\[([^\]]+)\]:\s*\[(.*)\]\s*$`)

// ParseGetprop parses full `getprop` output.
func ParseGetprop(raw string) map[string]string {
	props := map[string]string{}
	for _, line := range strings.Split(raw, "\n") {
		m := propRe.FindStringSubmatch(strings.TrimSpace(line))
		if m != nil {
			props[m[1]] = m[2]
		}
	}
	return props
}

// InfoFromProps builds Info from a property map (empty values treated as unavailable).
func InfoFromProps(p map[string]string) Info {
	get := func(k string) string { return strings.TrimSpace(p[k]) }
	info := Info{
		SerialNumber:       firstNonEmpty(get("ro.serialno"), get("ro.boot.serialno")),
		Manufacturer:       get("ro.product.manufacturer"),
		Brand:              get("ro.product.brand"),
		Model:              get("ro.product.model"),
		DeviceName:         firstNonEmpty(get("ro.product.device"), get("ro.product.name")),
		ProductName:        get("ro.product.name"),
		AndroidVersion:     get("ro.build.version.release"),
		BuildID:            get("ro.build.id"),
		BuildFingerprint:   get("ro.build.fingerprint"),
		SecurityPatchLevel: get("ro.build.version.security_patch"),
		CPUArchitecture:    firstNonEmpty(get("ro.product.cpu.abi"), get("ro.product.cpu.abilist")),
		SupportedABIs:      get("ro.product.cpu.abilist"),
	}
	if v := get("ro.build.version.sdk"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			info.SDKVersion = &n
		}
	}
	return info
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// ParseWMSize extracts the effective display resolution from `wm size`.
var sizeRe = regexp.MustCompile(`(\d+x\d+)\s*$`)

// ParseWMSize returns "720x1600" preferring the override size when present.
func ParseWMSize(raw string) string {
	override, physical := "", ""
	for _, line := range strings.Split(raw, "\n") {
		m := sizeRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			continue
		}
		if strings.Contains(line, "Override") {
			override = m[1]
		} else {
			physical = m[1]
		}
	}
	if override != "" {
		return override
	}
	return physical
}

// ParseWMDensity extracts the effective density from `wm density`, e.g. "280".
func ParseWMDensity(raw string) string {
	override, physical := "", ""
	for _, line := range strings.Split(raw, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			continue
		}
		if strings.Contains(line, "Override") {
			override = f[len(f)-1]
		} else {
			physical = f[len(f)-1]
		}
	}
	if override != "" {
		return override
	}
	return physical
}
