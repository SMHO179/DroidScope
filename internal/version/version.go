// Package version holds the single source of truth for release metadata.
// Values can be overridden at build time:
//
//	go build -ldflags "-X github.com/SMHO179/DroidScope/internal/version.Version=1.0.0 -X github.com/SMHO179/DroidScope/internal/version.Build=2026-12-29"
package version

// Version is the DroidScope release version (without the leading "v").
var Version = "1.0.0"

// Build identifies the build (date or commit). Overridden via -ldflags.
var Build = "dev"

// String returns a short human-readable version string, e.g. "1.0.0 (build dev)".
func String() string { return Version + " (build " + Build + ")" }
