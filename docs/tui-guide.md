# TUI Guide

DroidScope includes an interactive terminal UI built with Bubble Tea.

## Launching the TUI

```bash
droidscope tui
# or simply: droidscope (auto-enters TUI in a terminal)
```

If multiple devices are connected, a device selector appears first.

## Views

The TUI has 7 views, accessible by number (1-7) or Tab/arrow keys:

| # | View | Description |
|---|------|-------------|
| 1 | **Dashboard** | Quick summary (battery %, RAM, storage, Wi-Fi) |
| 2 | **Device** | Identity info (manufacturer, model, Android version, build) |
| 3 | **Battery** | Level, status, health, temperature, voltage, technology |
| 4 | **System** | RAM, CPU, kernel, uptime |
| 5 | **Storage** | Total, used, available bytes and usage % |
| 6 | **Network** | Interfaces, IPs, Wi-Fi state |
| 7 | **Monitor** | Live data updates at configured interval |

## Navigation

### Keyboard Controls

| Key | Action |
|-----|--------|
| `1`–`7` | Switch to view 1-7 |
| `Tab`, `→`, `l` | Next view (circular) |
| `Shift+Tab`, `←`, `h` | Previous view |
| `↑`, `k` | Move up in device selector |
| `↓`, `j` | Move down in device selector |
| `Enter` | Select device in selector |
| `r` | Refresh current view |
| `q`, `Ctrl+C` | Quit |

### Device Selector

When multiple devices are connected:
- Use `↑`/`↓` or `k`/`j` to navigate
- Press `Enter` to select
- The TUI switches to the Dashboard view automatically

## Monitor View

The monitor view (view 7) refreshes at a configurable interval:

```bash
droidscope tui --interval 5s  # Refresh every 5 seconds
```

The refresh interval cannot be changed within the TUI—restart with a different `--interval` value.

## Status Indicators

- **Loading…** — Data is being fetched
- **refreshing…** — Monitor view updating
- **Error: message** — Displayed when a section fails

## Example Workflow

1. Launch: `droidscope tui`
2. If device selector appears, press `Enter` (auto-selects single device) or use arrow keys + `Enter`
3. View Dashboard (default) or press `2` to see device info
4. Press `r` to manually refresh
5. Press `7` to enter Monitor view for live data
6. Press `q` to quit

## TUI Tips

- The TUI respects your terminal's color scheme
- Use `Ctrl+C` anywhere to quit immediately
- Monitor view continues updating until you quit
- All data comes from the same service layer as CLI commands—consistent output
