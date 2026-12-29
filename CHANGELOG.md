# Changelog

All notable changes to DroidScope are documented here, following
[Semantic Versioning](https://semver.org/) and
[Keep a Changelog](https://keepachangelog.com/) conventions.

## [1.0.0] - 2026-12-29

First stable release. Previous version was 0.3.0 (tag `v0.3.0`).

### Added

- Multi-device discovery (`droidscope devices`) with explicit `--device <serial>`
  selection; never silently inspects an arbitrary device when several are
  connected. Unauthorized/offline devices produce actionable errors.
- Full device inspection (`inspect`): manufacturer, brand, model, device/product
  name, Android/SDK version, build ID/fingerprint, security patch, kernel, CPU
  architecture, supported ABIs, display resolution/density and serial number
  from system properties, `wm` and `uname`. Unavailable values are omitted,
  not reported as empty/zero.
- Battery: technology, power source (AC/USB/Wireless), scale alongside the
  existing level/status/health/temperature/voltage parsing.
- System information: total/available/used RAM and usage %, CPU architecture,
  processor, kernel and uptime.
- Storage: internal (`/data`) total/used/available bytes and usage % via `df -k`.
- Network: interfaces with IPv4/IPv6, default route and Wi-Fi enablement
  (no root, no MAC addresses).
- Live monitoring (`monitor --interval`) with context cancellation, Ctrl+C
  handling and transient-error tolerance; text, JSON-lines and CSV streaming.
- Interactive Bubble Tea TUI (`tui`, or running `droidscope` in a terminal):
  device selector, dashboard and device/battery/system/storage/network/monitor
  views; keyboard navigation (1-7, Tab/arrows, r refresh, q quit); loading and
  error states.
- Machine-readable output: `--json` and `--format json|csv` on all commands,
  with no ANSI escapes or decorations in JSON/CSV mode.
- Cobra-based CLI (`devices`, `inspect`, `battery`, `system`, `storage`,
  `network`, `monitor`, `tui`) with consistent help, `--device`, `--json`,
  `--format`, `--timeout`, `--interval` and `--version`.
- Single version source in `internal/version` (settable via `-ldflags`).
- CI builds for Windows, Linux and macOS; tests, vet and formatting checks.

### Changed

- Battery parser now also extracts `technology`, `scale`, `present` and the
  power source from `dumpsys battery` (existing parser tests updated
  accordingly).
- CI release metadata now reads the version from `internal/version` and
  passes it with `-X .../internal/version.Version` instead of `main.version`.

### Notes / limitations

- Cross-compilation and CI are verified for Windows/Linux/macOS build targets;
  runtime behaviour was verified on Windows against one physical device.
- Some properties (e.g. security patch, Wi-Fi state) are unavailable on some
  OEM/Android combinations and are omitted rather than guessed.
- MAC addresses are intentionally not reported (restricted by Android).
