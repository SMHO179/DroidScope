package main

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

var version = "0.2.0"
var build = "2026-12-01"

// اطلاعات مربوط به باتری گوشی
type BatteryInfo struct {
	Level       int
	Status      int
	Health      int
	Temperature float64
	Voltage     int
}

// دستور ADB رو اجرا می‌کنه و خروجی رو برمی‌گردونه
func runADB(args ...string) (string, error) {
	cmd := exec.Command("adb", args...)

	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("ADB Error: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return string(output), nil
}

// بررسی می‌کنه که ADB در دسترس باشه
func adb() (string, error) {
	return runADB("version")
}

// اطلاعات باتری رو از خروجی ADB استخراج می‌کنه
func parseBattery(data string) (BatteryInfo, error) {
	var info BatteryInfo

	for _, line := range strings.Split(data, "\n") {
		parts := strings.SplitN(line, ":", 2)

		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		switch key {
		case "level":
			info.Level, _ = strconv.Atoi(value)

		case "status":
			info.Status, _ = strconv.Atoi(value)

		case "health":
			info.Health, _ = strconv.Atoi(value)

		case "temperature":
			temp, err := strconv.Atoi(value)
			if err != nil {
				return info, fmt.Errorf("invalid temperature: %w", err)
			}
			info.Temperature = float64(temp) / 10

		case "voltage":
			info.Voltage, _ = strconv.Atoi(value)
		}
	}

	return info, nil
}

// اطلاعات باتری گوشی رو با ADB می‌گیره
func battery() (BatteryInfo, error) {
	output, err := runADB("shell", "dumpsys", "battery")
	if err != nil {
		return BatteryInfo{}, err
	}

	return parseBattery(output)
}

// کد وضعیت باتری رو به متن قابل فهم تبدیل می‌کنه
func batteryStatus(status int) string {
	switch status {
	case 2:
		return "Charging"
	case 3:
		return "Discharging"
	case 4:
		return "Not Charging"
	case 5:
		return "Full"
	default:
		return "Unknown"
	}
}

// کد سلامت باتری رو به متن قابل فهم تبدیل می‌کنه
func batteryHealth(health int) string {
	switch health {
	case 2:
		return "Good"
	case 3:
		return "Overheat"
	case 4:
		return "Dead"
	case 5:
		return "Over Voltage"
	case 6:
		return "Unspecified Failure"
	case 7:
		return "Cold"
	default:
		return "Unknown"
	}
}

func start() {
	fmt.Println("================================")
	fmt.Println("       DroidScope v" + version)
	fmt.Println("================================")
	fmt.Println("Developed by: @SMHO179")
	fmt.Println("Language: Go")
	fmt.Println("Build:", build)

	// اول مطمئن می‌شیم ADB درست کار می‌کنه
	adbVersion, err := adb()
	if err != nil {
		fmt.Println("\nADB Status: Not Available")
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("\n[ ADB ]")
	fmt.Println("Status: Available")
	fmt.Print(adbVersion)

	// اطلاعات باتری رو از گوشی می‌گیریم
	info, err := battery()
	if err != nil {
		fmt.Println("Battery Scan Failed:", err)
		return
	}

	fmt.Println("\n[ BATTERY ]")
	fmt.Printf("Level:       %d%%\n", info.Level)
	fmt.Printf("Status:      %s\n", batteryStatus(info.Status))
	fmt.Printf("Health:      %s\n", batteryHealth(info.Health))
	fmt.Printf("Temperature: %.1f C\n", info.Temperature)
	fmt.Printf("Voltage:     %d mV\n", info.Voltage)

	fmt.Println("\n================================")
	fmt.Println("Scan completed successfully.")
}

// نقطه شروع برنامه
func main() {
	start()
}
