# Architecture

DroidScope follows a clean, layered architecture with clear separation of concerns.

## High-Level Structure

```
cmd/droidscope/
    main.go              # Entry point, signal handling, dependency wiring

internal/
    adb/                 # ADB runner abstraction and device discovery
    battery/             # Battery information parsing and service
    device/              # Core service coordinating all sections
    system/              # System info (RAM, CPU, uptime) parsing
    storage/             # Storage info parsing
    network/             # Network info parsing
    monitor/             # Live monitoring loop
    output/              # Text/JSON/CSV renderers
    ui/
        cli/             # Cobra CLI commands
        tui/             # Bubble Tea terminal UI
    version/             # Version/build metadata
```

## Layered Design

### 1. ADB Layer (`internal/adb`)

Abstracts ADB execution:

- **`Runner` interface** — Contract for executing ADB commands
- **`ExecRunner`** — Real implementation using `exec.CommandContext`
- **`Client`** — Higher-level operations on top of Runner

```go
type Runner interface {
    Run(ctx context.Context, args ...string) (string, error)
}
```

### 2. Service Layer (`internal/*`)

Each domain (battery, system, storage, network) has:

- **Parser** — Parses ADB output into structured types
- **Service** — Coordinates collection with the ADB runner

Example (battery):

```
battery/
    parser.go        # dumpsys battery parsing
    service.go       # Service struct with Get(), GetFor()
```

### 3. Device Service (`internal/device`)

Coordinates all section services:

```go
type Service struct {
    adb     *adb.Client
    battery *battery.Service
    system  *system.Service
    storage *storage.Service
    network *network.Service
}
```

Provides:
- `Inspect(ctx, serial)` — Full device report
- `Resolve(ctx, serial)` — Device selection logic
- Section-specific getters (`BatteryFor`, `SystemFor`, etc.)

### 4. Output Layer (`internal/output`)

Renderers for different formats:

- **Text** — Human-readable with sections
- **JSON** — Structured output for automation
- **CSV** — Tabular format for spreadsheets

All output is format-agnostic—no logic in renderers.

### 5. UI Layer (`internal/ui`)

#### CLI (`internal/ui/cli`)

Cobra commands thin wrapper around services:

- **`root.go`** — Command tree with flags
- **`deps.go`** — Dependency injection for testability
- **Commands:** devices, inspect, battery, system, storage, network, monitor, tui

#### TUI (`internal/ui/tui`)

Bubble Tea UI:

- **View model** — `model` struct with state
- **Messages** — Async updates (`fetchMsg`, `tickMsg`)
- **Rendering** — Pure view functions (no side effects)

## Data Flow

```
CLI Command → Service → ADB → Parser → Output
                 ↑
             Device Service (coordinator)
```

### Example: `droidscope battery`

1. **CLI** (`root.go`) — Parses flags, calls `resolve()` to get service/serial
2. **Service** (`device.Service.BatteryFor`) — Calls `battery.Service.GetFor`
3. **Battery Service** — Runs ADB command `dumpsys battery`
4. **Parser** — Parses output into `battery.Info` struct
5. **Output** — Renders `battery.Info` as text/JSON/CSV

### Example: `droidscope monitor`

1. **CLI** — Sets up `monitor.Run()` with interval
2. **Monitor** (`monitor.go`) — Loop: Collect → Emit → Sleep
3. **Collector** — Calls `svc.Inspect(ctx, serial)` each interval
4. **Output** — Text (repeated), JSON-lines, or CSV stream

## Testing Strategy

### Unit Tests (No ADB Required)

- **Parsers** — Test against sample ADB output
- **Services** — Use `adb.MockRunner` to simulate responses
- **Output** — Verify rendered text/JSON/CSV

### Integration Tests

- **CLI** — Test command parsing, help, version
- **Multi-device selection** — Verify `Resolve()` behavior

### Example Test Pattern

```go
func TestBatteryParser(t *testing.T) {
    output := `dumpsys battery data...`
    info := ParseBattery(output)
    assert.Equal(t, 85, info.Level)
}
```

## Key Design Decisions

### 1. Separation of ADB from Business Logic

ADB is a transport mechanism. Parsers are pure functions operating on strings.

### 2. Error Handling

- Individual section failures don't abort the whole report
- Errors recorded in `Report.Errors` map
- Partial data remains usable

### 3. Testability

- All services injectable via dependencies
- `ExecRunner` wrapper allows mocking
- No global state in core packages

### 4. Output Consistency

- Single source of truth: `device.Report`
- All renderers use the same struct
- CLI and TUI share the same service layer

## Extension Points

Adding a new section (e.g., "camera"):

1. Create `internal/camera/parser.go` and `service.go`
2. Add field to `device.Report`
3. Update `device.Service` to include camera service
4. Add CLI command in `internal/ui/cli/root.go`
