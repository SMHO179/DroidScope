# DroidScope

![Go](https://img.shields.io/badge/Go-00ADD8?style=flat&logo=go&logoColor=white)
![ADB](https://img.shields.io/badge/ADB-3DDC84?style=flat&logo=android&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-Android-3DDC84?style=flat&logo=android&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-blue?style=flat)

A complete Android device inspection and monitoring toolkit built with Go and
ADB — detailed device/battery/system/storage/network information, multi-device
support, live monitoring, JSON/CSV export, a professional CLI and an
interactive terminal UI. **No root required.**

Current version: **1.0.0** (see [CHANGELOG.md](CHANGELOG.md)).

### Features

- **Device inspection** — manufacturer, brand, model, Android/SDK version,
  build ID/fingerprint, security patch, kernel, CPU architecture & ABIs,
  display resolution/density, serial number (unavailable values are omitted,
  never faked)
- **Battery** — level, status, health, temperature, voltage, technology,
  power source
- **System** — total/available/used RAM + usage %, CPU, kernel, uptime
- **Storage** — internal (`/data`) total/used/available and usage %
- **Network** — interfaces & IPs, default route, Wi-Fi state
- **Multi-device** — list devices, select with `--device <serial>`; never
  silently picks an arbitrary device
- **Live monitoring** — configurable interval, Ctrl+C to stop, tolerates
  transient disconnects
- **Export** — valid JSON (`--json`) and CSV (`--format csv`), no decorations
- **TUI** — Bubble Tea dashboard with device selector and live monitor view

### Screenshots

Captured from DroidScope v1.0.0 running against a real Android 13 device
over ADB (serial number, model, build ID, product/device names and IP
addresses redacted):

![droidscope inspect output](docs/screenshots/cli-inspect.png)

![droidscope devices and battery output](docs/screenshots/cli-devices-battery.png)

![droidscope tui dashboard](docs/screenshots/tui-dashboard.png)

### Requirements

- [Go](https://go.dev/dl/) 1.27+ (to build), or a prebuilt binary
- [Android Debug Bridge (ADB)](https://developer.android.com/tools/adb) on `PATH`
  (override with the `DROIDSCOPE_ADB` environment variable)
- An Android device with USB debugging enabled

### Installation

#### From Source

```bash
git clone https://github.com/SMHO179/DroidScope.git
cd DroidScope
go build -o droidscope ./cmd/droidscope
# or: go install ./cmd/droidscope
```

#### Prebuilt Binaries

Prebuilt Windows/Linux/macOS binaries are attached to GitHub releases when a
`v*` tag is pushed (built by GitHub Actions; runtime behaviour is verified on
Windows — other platforms are cross-compile/CI verified, see Limitations).

Download and install:

```bash
# macOS (arm64)
curl -L https://github.com/SMHO179/DroidScope/releases/latest/download/droidscope-darwin-arm64 \
  -o droidscope && chmod +x droidscope

# macOS (amd64)
curl -L https://github.com/SMHO179/DroidScope/releases/latest/download/droidscope-darwin-amd64 \
  -o droidscope && chmod +x droidscope

# Linux (amd64)
curl -L https://github.com/SMHO179/DroidScope/releases/latest/download/droidscope-linux-amd64 \
  -o droidscope && chmod +x droidscope

# Windows (amd64)
curl -L https://github.com/SMHO179/DroidScope/releases/latest/download/droidscope-windows-amd64.exe \
  -o droidscope.exe
```

Verify checksums:

```bash
curl -L https://github.com/SMHO179/DroidScope/releases/latest/download/SHA256SUMS.txt \
  -o SHA256SUMS.txt
sha256sum -c SHA256SUMS.txt
```

### Usage

```bash
droidscope devices                    # list connected devices (serial, state, model)
droidscope inspect                    # full inspection of the only ready device
droidscope inspect --device SERIAL    # inspect a specific device
droidscope battery --json             # battery only, machine-readable
droidscope system
droidscope storage --format csv
droidscope network
droidscope monitor --interval 2s      # live monitoring (Ctrl+C stops)
droidscope monitor --json             # JSON-lines stream
droidscope tui                        # interactive UI (default in a terminal)
droidscope --version
droidscope --help
```

Global flags: `--device <serial>`, `--json`, `--format text|json|csv`,
`--timeout 30s`, `--version`. `monitor` also takes `--interval`.

If several devices are connected and no `--device` is given, DroidScope exits
with an error listing the connected serials instead of guessing.

#### JSON example (abridged, `--json`)

```json
{
  "serial": "XXXXXXXXXXXX",
  "device": { "manufacturer": "samsung", "model": "SM-XXXXX", "android_version": "13", "sdk_version": 33 },
  "battery": { "level": 87, "status": "Charging", "health": "Good", "temperature_c": 31.5, "voltage_mv": 4321, "technology": "Li-ion", "power_source": "USB" },
  "storage": { "total_bytes": 53248770048, "usage_percent": 59, "mount_point": "/data/user/0" },
  "network": { "wifi_state": "disabled" }
}
```

Field names are stable; fields Android does not expose are **omitted**.

#### CSV example (`--format csv`)

```csv
section,field,value
report,serial,XXXXXXXXXXXX
device,model,SM-XXXXX
battery,level_percent,87
```

### TUI controls

| Key | Action |
|---|---|
| `1`–`7` | Dashboard / Device / Battery / System / Storage / Network / Monitor |
| `Tab`, `←`/`→`, `h`/`l` | Switch view |
| `↑`/`↓`, `j`/`k`, `Enter` | Pick a device in the selector |
| `r` | Refresh |
| `q` / `Ctrl+C` | Quit |

### Architecture

```text
cmd/droidscope/        entry point, signal context, dependency wiring
internal/
  adb/                 Runner abstraction, `devices -l` parsing, device selection
  device/              identity info (getprop/wm/uname) + Report facade
  battery/             dumpsys battery parser + service
  system/ storage/ network/   focused ADB-backed services (pure parsers)
  monitor/             polling loop over a Collector (context-aware)
  output/              text / JSON / CSV rendering (no logic)
  ui/cli/              Cobra commands (thin, over services)
  ui/tui/              Bubble Tea UI (renders service data only)
  version/             single source of truth for Version/Build
  ui/                  legacy plain-text CLI renderer
```

Services take an `adb.Runner`, so tests use fakes — no physical device needed.

### Testing

```bash
go test ./...
go vet ./...
gofmt -l .
```

Unit tests cover parsers, multi-device selection, JSON/CSV serialization,
monitoring behaviour and the CLI command tree (help/version/devices/battery).

### Troubleshooting

- **`adb` not found** — install Android platform-tools and ensure `adb` is on
  `PATH` (or set `DROIDSCOPE_ADB`).
- **No devices connected** — enable USB debugging, connect the device, accept
  the prompt on it, run `adb devices`.
- **Device unauthorized/offline** — unlock the device and accept the debugging
  prompt; for offline devices reconnect or run
  `adb kill-server && adb start-server`.
- **Multiple devices error** — pass `--device <serial>` (see `droidscope devices`).

### Known limitations

- Values vary by OEM/Android version; unavailable fields are omitted.
- Network MAC addresses are not reported (restricted on modern Android).
- Storage figures describe the `/data` filesystem, not per-app usage.
- Verified at runtime on Windows with a physical Samsung device; Linux/macOS
  builds are CI/cross-compile verified only.

### Contributing

Issues and pull requests are welcome. Please run `gofmt -w .`, `go vet ./...`
and `go test ./...` before submitting, and add tests for parser/service changes.

---

**DroidScope** is an open-source project licensed under the [MIT License](LICENSE).
