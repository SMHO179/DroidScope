# CLI Reference

DroidScope provides a comprehensive command-line interface built with Cobra.

## Usage

```bash
droidscope [command] [flags]
```

## Commands

### `devices`

Lists all connected Android devices.

```bash
droidscope devices [--json] [--format text\|json\|csv]
```

**Output:**
- Text: `SERIAL  STATE  MODEL`
- JSON: Array of device objects
- CSV: `serial,state,model,product,device`

**Example:**
```bash
$ droidscope devices
RZ8N804Z4YQ  device  SM-G998B
```

---

### `inspect`

Performs a full device inspection (device, battery, system, storage, network).

```bash
droidscope inspect [--device SERIAL] [--json] [--format text\|json\|csv]
```

---

### `battery`

Displays battery information.

```bash
droidscope battery [--device SERIAL] [--json] [--format text\|json\|csv]
```

---

### `system`

Displays system information (RAM, CPU, kernel, uptime).

```bash
droidscope system [--device SERIAL] [--json] [--format text\|json\|csv]
```

---

### `storage`

Displays internal storage information.

```bash
droidscope storage [--device SERIAL] [--json] [--format text\|json\|csv]
```

---

### `network`

Displays network information (interfaces, IPs, Wi-Fi state).

```bash
droidscope network [--device SERIAL] [--json] [--format text\|json\|csv]
```

---

### `monitor`

Live monitoring mode. Polls device information at a configurable interval.

```bash
droidscope monitor [--device SERIAL] [--interval 2s] [--json] [--format text\|json\|csv]
```

**Flags:**
- `--interval duration` — Refresh interval (default: `2s`)

**Controls:**
- Press `Ctrl+C` to stop

**Output:**
- Text: Human-readable, updates each interval
- JSON: JSON-lines format (one JSON object per line)
- CSV: CSV stream with header `timestamp,serial,battery_level,battery_status,ram_used_percent,storage_used_percent,wifi_state`

---

### `tui`

Launches the interactive terminal UI.

```bash
droidscope tui [--device SERIAL]
```

See the [TUI Guide](./tui-guide.md) for controls.

---

## Global Flags

| Flag | Description |
|------|-------------|
| `--device SERIAL` | Device serial to inspect (required when multiple devices connected) |
| `--json` | Output machine-readable JSON (shorthand for `--format json`) |
| `--format text\|json\|csv` | Output format (overrides `--json`) |
| `--timeout duration` | Per-command timeout (default: `30s`) |
| `--version` | Show version information |
| `--help` | Show command help |

## Flags by Command

| Flag | Applies To | Description |
|------|-----------|-------------|
| `--interval` | `monitor` | Polling interval |
| `--device` | All | Device serial selection |

## Environment Variables

| Variable | Description |
|----------|-------------|
| `DROIDSCOPE_ADB` | Path to ADB executable |

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | Error (device not found, ADB unavailable, command error) |

## Examples

### List devices in JSON
```bash
droidscope devices --json
```

### Inspect specific device with CSV output
```bash
droidscope inspect --device RZ8N804Z4YQ --format csv
```

### Monitor battery every 5 seconds
```bash
droidscope monitor --interval 5s
```

### JSON output for all commands
```bash
droidscope battery --json
droidscope system --json
droidscope storage --json
```

### Custom ADB path
```bash
DROIDSCOPE_ADB=/path/to/adb droidscope devices
```
