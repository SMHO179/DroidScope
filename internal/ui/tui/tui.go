// Package tui is the interactive Bubble Tea interface. It only renders data
// supplied by internal/device services; it contains no ADB logic.
package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/SMHO179/DroidScope/internal/adb"
	"github.com/SMHO179/DroidScope/internal/device"
	"github.com/SMHO179/DroidScope/internal/version"
)

var (
	titleStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	headerStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39"))
	errStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	dimStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("244"))
	selStyle    = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
)

var views = []string{"Dashboard", "Device", "Battery", "System", "Storage", "Network", "Monitor"}

type fetchMsg struct {
	report device.Report
	err    error
}
type devicesMsg struct {
	devices []adb.Device
	err     error
}
type tickMsg time.Time

type model struct {
	ctx      context.Context
	svc      *device.Service
	serial   string
	devices  []adb.Device
	selIdx   int
	view     int // -1 = device selector, 0..len(views)-1
	report   *device.Report
	loading  bool
	err      error
	w, h     int
	interval time.Duration
}

// Run starts the TUI for serial (may be empty when exactly one device).
func Run(ctx context.Context, svc *device.Service, serial string) error {
	m := model{ctx: ctx, svc: svc, serial: serial, loading: true, interval: 2 * time.Second}
	if serial == "" {
		m.view = -1
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}

func (m model) Init() tea.Cmd {
	if m.view == -1 {
		return func() tea.Msg {
			devs, err := m.svc.Devices(m.ctx)
			return devicesMsg{devs, err}
		}
	}
	return m.fetchCmd()
}

func (m model) fetchCmd() tea.Cmd {
	return func() tea.Msg {
		sel, err := m.svc.Resolve(m.ctx, m.serial)
		if err != nil {
			return fetchMsg{err: err}
		}
		rep := m.svc.Inspect(m.ctx, sel.Serial)
		return fetchMsg{report: rep}
	}
}

func tickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			if m.view != -1 || msg.String() == "ctrl+c" {
				return m, tea.Quit
			}
			return m, tea.Quit
		case "1", "2", "3", "4", "5", "6", "7":
			if m.view >= 0 {
				m.view = int(msg.String()[0] - '1')
				m.loading = true
				cmd := m.fetchCmd()
				if m.view == 6 {
					return m, tea.Batch(cmd, tickCmd(m.interval))
				}
				return m, cmd
			}
		case "tab", "right", "l":
			if m.view >= 0 {
				m.view = (m.view + 1) % len(views)
				m.loading = true
				cmd := m.fetchCmd()
				if m.view == 6 {
					return m, tea.Batch(cmd, tickCmd(m.interval))
				}
				return m, cmd
			}
		case "shift+tab", "left", "h":
			if m.view >= 0 {
				m.view = (m.view - 1 + len(views)) % len(views)
				m.loading = true
				return m, m.fetchCmd()
			}
		case "up", "k":
			if m.selIdx > 0 {
				m.selIdx--
			}
		case "down", "j":
			if m.selIdx < len(m.devices)-1 {
				m.selIdx++
			}
		case "enter":
			if m.view == -1 && len(m.devices) > 0 {
				m.serial = m.devices[m.selIdx].Serial
				m.view = 0
				m.loading = true
				return m, m.fetchCmd()
			}
		case "r":
			if m.view >= 0 {
				m.loading = true
				return m, m.fetchCmd()
			}
		}
	case devicesMsg:
		m.loading = false
		m.err = msg.err
		m.devices = msg.devices
		ready := 0
		var only string
		for _, d := range msg.devices {
			if d.State == adb.StateDevice {
				ready++
				only = d.Serial
			}
		}
		if m.err == nil && ready == 1 {
			m.serial = only
			m.view = 0
			m.loading = true
			return m, m.fetchCmd()
		}
	case fetchMsg:
		m.loading = false
		m.err = msg.err
		if msg.err == nil {
			r := msg.report
			m.report = &r
		}
	case tickMsg:
		if m.view == 6 {
			return m, tea.Batch(m.fetchCmd(), tickCmd(m.interval))
		}
	}
	return m, nil
}

func (m model) View() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(fmt.Sprintf("DroidScope v%s — Android Device Inspection", version.Version)))
	b.WriteString("\n")
	if m.view == -1 {
		b.WriteString(headerStyle.Render("Select a device (↑/↓ + Enter)") + "\n\n")
		if m.loading {
			b.WriteString("Loading devices…\n")
		} else if m.err != nil {
			b.WriteString(errStyle.Render("Error: "+m.err.Error()) + "\n")
		}
		for i, d := range m.devices {
			cur := "  "
			if i == m.selIdx {
				cur = "▸ "
			}
			line := fmt.Sprintf("%s%s  %s  %s", cur, d.Serial, d.State, d.Model)
			if i == m.selIdx {
				line = selStyle.Render(line)
			}
			b.WriteString(line + "\n")
		}
		b.WriteString(dimStyle.Render("\nq / Ctrl+C quit"))
		return b.String()
	}
	// tab bar
	var tabs []string
	for i, v := range views {
		t := fmt.Sprintf("%d %s", i+1, v)
		if i == m.view {
			t = selStyle.Render("[" + t + "]")
		}
		tabs = append(tabs, t)
	}
	b.WriteString(strings.Join(tabs, "  ") + "\n\n")
	if m.loading && m.report == nil {
		b.WriteString("Loading…\n")
	} else if m.err != nil {
		b.WriteString(errStyle.Render("Error: "+m.err.Error()) + "\n")
	} else if m.report != nil {
		b.WriteString(m.renderView())
	}
	if m.loading {
		b.WriteString(dimStyle.Render("\nrefreshing…"))
	}
	b.WriteString(dimStyle.Render("\n\n1-7 views · Tab/←/→ switch · r refresh · q quit"))
	return b.String()
}

func (m model) renderView() string {
	r := m.report
	switch m.view {
	case 0: // dashboard
		return fmt.Sprintf("%s\nBattery: %d%% (%s) · RAM used: %s · Storage: %s · Wi-Fi: %s\nSerial: %s\nModel: %s · Android %s",
			headerStyle.Render("Dashboard"),
			r.Battery.Level, r.Battery.Status, pct(r.System.MemoryUsagePct), pct(r.Storage.UsagePercent),
			empty(r.Network.WiFiState, "unknown"), r.Serial, empty(r.Device.Model, "—"), empty(r.Device.AndroidVersion, "—"))
	case 1:
		return fmt.Sprintf("%s\n%s", headerStyle.Render("Device"), kv([][2]string{
			{"Manufacturer", r.Device.Manufacturer}, {"Brand", r.Device.Brand}, {"Model", r.Device.Model},
			{"Device", r.Device.DeviceName}, {"Product", r.Device.ProductName}, {"Android", r.Device.AndroidVersion},
			{"Build", r.Device.BuildID}, {"Fingerprint", r.Device.BuildFingerprint}, {"Kernel", r.Device.KernelVersion},
			{"Display", r.Device.DisplayResolution}, {"Density", r.Device.DisplayDensity},
		}))
	case 2:
		return fmt.Sprintf("%s\nLevel: %d%%\nStatus: %s\nHealth: %s\nTechnology: %s\nPower: %s\nTemperature: %.1f C\nVoltage: %d mV",
			headerStyle.Render("Battery"), r.Battery.Level, r.Battery.Status, r.Battery.Health,
			empty(r.Battery.Technology, "—"), empty(r.Battery.PowerSource, "—"), r.Battery.Temperature, r.Battery.Voltage)
	case 3:
		return fmt.Sprintf("%s\nTotal RAM: %s kB\nAvailable: %s kB\nUsed: %.1f%%\nUptime: %s s\nProcessor: %s\nKernel: %s",
			headerStyle.Render("System"), i64p(r.System.TotalRAMKB), i64p(r.System.AvailableRAMKB), pctF(r.System.MemoryUsagePct),
			f64p(r.System.UptimeSeconds), empty(r.System.Processor, "—"), empty(r.System.Kernel, "—"))
	case 4:
		return fmt.Sprintf("%s\nTotal: %s bytes\nUsed: %s bytes\nAvailable: %s bytes\nUsage: %.1f%%\nMount: %s",
			headerStyle.Render("Storage"), i64p(r.Storage.TotalBytes), i64p(r.Storage.UsedBytes), i64p(r.Storage.AvailableBytes), pctF(r.Storage.UsagePercent), empty(r.Storage.MountPoint, "—"))
	case 5:
		var sb strings.Builder
		sb.WriteString(headerStyle.Render("Network") + "\nWi-Fi: " + empty(r.Network.WiFiState, "unknown") + "\n")
		for _, iface := range r.Network.Interfaces {
			fmt.Fprintf(&sb, "%s (%s): %v\n", iface.Name, iface.State, iface.IPv4)
		}
		return sb.String()
	case 6:
		return fmt.Sprintf("%s (live, %s)\nBattery: %d%% · RAM: %s · Storage: %s · Wi-Fi: %s\nLast refreshed: %s",
			headerStyle.Render("Monitor"), m.interval, r.Battery.Level, pct(r.System.MemoryUsagePct),
			pct(r.Storage.UsagePercent), empty(r.Network.WiFiState, "unknown"), r.CollectedAt.Format("15:04:05"))
	}
	return ""
}

func kv(pairs [][2]string) string {
	var sb strings.Builder
	for _, p := range pairs {
		fmt.Fprintf(&sb, "%s: %s\n", p[0], empty(p[1], "—"))
	}
	return sb.String()
}
func empty(s, fb string) string {
	if s == "" {
		return fb
	}
	return s
}
func pct(p *float64) string {
	if p == nil {
		return "—"
	}
	return fmt.Sprintf("%.1f%%", *p)
}
func pctF(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}
func i64p(p *int64) string {
	if p == nil {
		return "—"
	}
	return fmt.Sprintf("%d", *p)
}
func f64p(p *float64) string {
	if p == nil {
		return "—"
	}
	return fmt.Sprintf("%.0f", *p)
}
