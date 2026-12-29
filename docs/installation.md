# Installation

DroidScope is a Go-based Android device inspection toolkit that works on Windows, Linux, and macOS.

## Requirements

- **Go 1.27+** (to build from source)
- **Android Debug Bridge (ADB)** on your PATH, or set `DROIDSCOPE_ADB` environment variable
- An Android device with USB debugging enabled

## Building from Source

```bash
git clone https://github.com/SMHO179/DroidScope.git
cd DroidScope
go build -o droidscope ./cmd/droidscope
# or: go install ./cmd/droidscope
```

## Prebuilt Binaries

Prebuilt binaries are available on [GitHub Releases](https://github.com/SMHO179/DroidScope/releases) for:

| Platform | Architecture | Artifact Name |
|----------|-------------|---------------|
| Windows | amd64 | `droidscope-1.0.0-windows-amd64.exe` |
| Linux | amd64 | `droidscope-1.0.0-linux-amd64` |
| macOS | amd64 | `droidscope-1.0.0-darwin-amd64` |
| macOS | arm64 | `droidscope-1.0.0-darwin-arm64` |

### Installation Steps

1. Download the appropriate binary for your platform from the [releases page](https://github.com/SMHO179/DroidScope/releases)
2. Make the binary executable (Linux/macOS):
   ```bash
   chmod +x droidscope-1.0.0-*
   ```
3. Move to a directory in your PATH:
   ```bash
   # Example for Linux/macOS
   sudo mv droidscope-1.0.0-<platform> /usr/local/bin/droidscope
   
   # Example for Windows (PowerShell)
   # Copy to C:\Windows\System32\ or another directory in your PATH
   ```

### Verifying Checksums

Each release includes a `SHA256SUMS.txt` file. Verify downloaded binaries:

```bash
# Download SHA256SUMS.txt and the binary
sha256sum -c SHA256SUMS.txt    # Linux/macOS
# or
Get-FileHash -Algorithm SHA256 droidscope-1.0.0-windows-amd64.exe  # Windows PowerShell
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `DROIDSCOPE_ADB` | Path to ADB executable (overrides default `adb` on PATH) |

## Testing Installation

```bash
droidscope --version
droidscope devices
```

If no devices are listed, ensure your Android device is connected with USB debugging enabled and run `adb devices` to verify ADB recognizes it.
