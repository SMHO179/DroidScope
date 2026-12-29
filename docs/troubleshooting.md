# Troubleshooting

Common issues and how to resolve them.

## ADB Not Found

**Error:** `failed to locate ADB on PATH`

**Solution:**
- Install Android SDK Platform Tools and add `adb` to your PATH
- Or set the `DROIDSCOPE_ADB` environment variable:
  ```bash
  export DROIDSCOPE_ADB=/path/to/adb
  ```

## No Devices Detected

**Error:** `no devices/emulators found`

**Verify:**
1. USB debugging is enabled on your device
2. Device appears in `adb devices`
3. Accept the debugging prompt if it appears

**Fix:**
```bash
adb kill-server
adb start-server
adb devices
```

## Multiple Devices Required Serial

**Error:** `multiple devices/emulators found; use --device flag`

**Solution:**
```bash
droidscope devices
droidscope inspect --device SERIAL
```

## Command Timeout

**Error:** `context deadline exceeded`

**Solution:** Increase timeout for slow devices:
```bash
droidscope inspect --timeout 60s
```

## Insufficient Permissions

**Error:** `permission denied` for some commands

**Note:** DroidScope uses `adb shell` commands that require normal user permissions. If ADB requires `root` access for specific commands, the service may return partial data.

## TUI Display Issues

**Symptoms:** Garbled output, missing colors, unresponsive

**Fix:**
- Update your terminal emulator
- Ensure `TERM` is set correctly:
  ```bash
  echo $TERM  # Should be something like xterm-256color
  ```
- Try running with simpler output:
  ```bash
  droidscope tui --format text
  ```

## Build from Source Failures

**Error:** `go: cannot find main module` or version mismatch

**Solution:**
- Ensure Go 1.27+ is installed
- Run inside the repository root:
  ```bash
  go version
  go build ./cmd/droidscope
  ```

## Memory/Performance Issues

**Symptoms:** Slow updates, UI lag in monitor/TUI mode

**Fix:**
- Increase interval to reduce polling:
  ```bash
  droidscope monitor --interval 5s
  ```
- On slow devices, use `--timeout` to prevent hanging:
  ```bash
  droidscope inspect --timeout 15s
  ```

## Platform-Specific Notes

### Windows

- Use PowerShell or CMD with Administrator privileges if ADB requires it
- Ensure `adb.exe` is on PATH (not just in SDK folder)

### macOS

- For arm64 builds, ensure Rosetta is installed if using x86_64 ADB:
  ```bash
  softwareupdate --install-rosetta
  ```

### Linux

- Add your user to `plugdev` group for ADB:
  ```bash
  sudo usermod -a -G plugdev $USER
  # Log out and back in for changes to take effect
  ```
- Create udev rules if devices appear as `offline`:
  ```bash
  # Example for Samsung devices
  echo 'SUBSYSTEM==\"usb\", ATTR{idVendor}==\"04e8\", MODE=\"0666\", GROUP=\"plugdev\"' | sudo tee /etc/udev/rules.d/51-android.rules
  sudo udevadm control --reload-rules && sudo udevadm trigger
  ```

## Getting Help

If the above doesn't resolve your issue:

1. Check `droidscope --version` for your version
2. Run with `--json` and share the output
3. Include your OS, Go version, and ADB version:
   ```bash
   go version
   adb version
   ```

Open an issue on GitHub with these details.