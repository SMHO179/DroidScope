# Quick Start Guide

Get up and running with DroidScope in minutes.

## Prerequisites

- Android device with USB debugging enabled
- ADB installed and on your PATH

## First Steps

### 1. Connect Your Device

Enable **USB debugging** on your Android device (Settings → Developer options), then connect via USB and accept the debugging prompt.

Verify connection:
```bash
adb devices
```

### 2. List Connected Devices

```bash
droidscope devices
# Output: SERIAL  state  MODEL
```

### 3. Full Device Inspection

```bash
droidscope inspect
```

This displays device identity, battery, system, storage, and network information.

### 4. Monitor in Real-Time

```bash
droidscope monitor --interval 2s
# Press Ctrl+C to stop
```

### 5. Launch the TUI

```bash
droidscope tui
```

Use the keyboard controls described in [TUI Guide](./tui-guide.md).

## Common Commands

| Command | Description |
|---------|-------------|
| `droidscope devices` | List connected devices |
| `droidscope inspect` | Full device inspection |
| `droidscope battery` | Battery information |
| `droidscope system` | System info (RAM, CPU, uptime) |
| `droidscope storage` | Storage information |
| `droidscope network` | Network information |
| `droidscope monitor` | Live monitoring |

## Output Formats

```bash
# Text format (default)
droidscope battery

# JSON output
droidscope battery --json

# CSV output
droidscope system --format csv
```

## Multi-Device Support

When multiple devices are connected, specify the serial:

```bash
droidscope devices
droidscope inspect --device SERIAL
```

## Next Steps

- Read the [CLI Reference](./cli-reference.md) for all available flags
- Learn TUI controls in [TUI Guide](./tui-guide.md)
- Explore [Architecture](./architecture.md) for technical details
- See [Troubleshooting](./troubleshooting.md) if you encounter issues
