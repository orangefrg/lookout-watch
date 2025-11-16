package sysinfo

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

type CPUUsage struct {
	Total  float64
	User   float64
	System float64
	Idle   float64
}

type RAMUsage struct {
	Total     uint64 // in KB
	Available uint64 // in KB
	Used      uint64 // in KB
	Free      uint64 // in KB
	Percent   float64
}

type DiskUsage struct {
	Device     string
	MountPoint string
	Total      uint64 // in bytes
	Used       uint64 // in bytes
	Available  uint64 // in bytes
	Percent    float64
}

func GetCPUUsage() (*CPUUsage, error) {
	data, err := os.ReadFile("/proc/stat")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc/stat: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	if !scanner.Scan() {
		return nil, fmt.Errorf("failed to read CPU line from /proc/stat")
	}

	line := scanner.Text()
	if !strings.HasPrefix(line, "cpu ") {
		return nil, fmt.Errorf("invalid CPU line format")
	}

	fields := strings.Fields(line)
	if len(fields) < 8 {
		return nil, fmt.Errorf("insufficient CPU fields")
	}

	// Parse CPU times
	user, _ := strconv.ParseUint(fields[1], 10, 64)
	nice, _ := strconv.ParseUint(fields[2], 10, 64)
	system, _ := strconv.ParseUint(fields[3], 10, 64)
	idle, _ := strconv.ParseUint(fields[4], 10, 64)
	iowait, _ := strconv.ParseUint(fields[5], 10, 64)
	irq, _ := strconv.ParseUint(fields[6], 10, 64)
	softirq, _ := strconv.ParseUint(fields[7], 10, 64)

	// Calculate total time
	total := user + nice + system + idle + iowait + irq + softirq

	if total == 0 {
		return &CPUUsage{}, nil
	}

	// Calculate percentages
	userTotal := user + nice
	systemTotal := system + irq + softirq

	return &CPUUsage{
		Total:  float64(total-idle) / float64(total) * 100,
		User:   float64(userTotal) / float64(total) * 100,
		System: float64(systemTotal) / float64(total) * 100,
		Idle:   float64(idle) / float64(total) * 100,
	}, nil
}

func GetRAMUsage() (*RAMUsage, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc/meminfo: %w", err)
	}

	usage := &RAMUsage{}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}

		switch fields[0] {
		case "MemTotal:":
			usage.Total = value
		case "MemFree:":
			usage.Free = value
		case "MemAvailable:":
			usage.Available = value
		}
	}

	if usage.Total == 0 {
		return nil, fmt.Errorf("failed to read memory information")
	}

	if usage.Available > 0 {
		usage.Used = usage.Total - usage.Available
	} else {
		usage.Used = usage.Total - usage.Free
		usage.Available = usage.Free
	}

	usage.Percent = float64(usage.Used) / float64(usage.Total) * 100

	return usage, nil
}

func GetDiskUsage() ([]DiskUsage, error) {
	mounts, err := os.ReadFile("/proc/mounts")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc/mounts: %w", err)
	}

	var disks []DiskUsage
	scanner := bufio.NewScanner(strings.NewReader(string(mounts)))

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		device := fields[0]
		mountPoint := fields[1]

		if strings.HasPrefix(device, "/dev/") {
			stat, err := getDiskStat(mountPoint)
			if err != nil {
				continue
			}

			disks = append(disks, *stat)
		}
	}

	return disks, nil
}

func (c *CPUUsage) String() string {
	return fmt.Sprintf("CPU: %.2f%%", c.Total)
}

func (r *RAMUsage) String() string {
	return fmt.Sprintf("RAM: %.2f%%", r.Percent)
}

func (d *DiskUsage) String() string {
	return fmt.Sprintf("%s (%s): %.2f%%", d.Device, d.MountPoint, d.Percent)
}

func getDiskStat(mountPoint string) (*DiskUsage, error) {
	cmd := exec.Command("df", "-B1", mountPoint)
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run df: %w", err)
	}

	lines := strings.Split(string(output), "\n")
	if len(lines) < 2 {
		return nil, fmt.Errorf("invalid df output")
	}

	fields := strings.Fields(lines[1])
	if len(fields) < 4 {
		return nil, fmt.Errorf("insufficient df fields")
	}

	total, _ := strconv.ParseUint(fields[1], 10, 64)
	used, _ := strconv.ParseUint(fields[2], 10, 64)
	available, _ := strconv.ParseUint(fields[3], 10, 64)

	percent := float64(used) / float64(total) * 100

	device := fields[0]

	return &DiskUsage{
		Device:     device,
		MountPoint: mountPoint,
		Total:      total,
		Used:       used,
		Available:  available,
		Percent:    percent,
	}, nil
}
