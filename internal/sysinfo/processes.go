package sysinfo

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Process struct {
	PID        int
	PPID       int
	User       string
	Command    string
	CPU        float64
	Memory     float64
	StartTime  time.Time
	ReadBytes  uint64
	WriteBytes uint64
	ReadChars  uint64
	WriteChars uint64
	Parent     *Process
}

func GetProcesses() ([]Process, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("failed to read /proc: %w", err)
	}

	var processes []Process

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		proc, err := getProcessInfo(pid)
		if err != nil {
			continue
		}

		processes = append(processes, *proc)
	}
	populateProcessParents(processes)
	sort.Slice(processes, func(i, j int) bool {
		return processes[i].PID < processes[j].PID
	})

	return processes, nil
}

func (p *Process) ShortString() string {
	return fmt.Sprintf("PID: %d (parent %d) (%s) by uid: %s", p.PID, p.PPID, p.Command, p.User)
}

func (p *Process) String() string {
	// Format start time
	startTimeStr := "unknown"
	if !p.StartTime.IsZero() {
		startTimeStr = p.StartTime.Format("2006-01-02 15:04:05")
	}

	// Format I/O metrics
	readMB := float64(p.ReadBytes) / (1024 * 1024)
	writeMB := float64(p.WriteBytes) / (1024 * 1024)

	parentInfo := fmt.Sprintf("parent %d", p.PPID)
	if p.Parent != nil {
		parentInfo = fmt.Sprintf("parent %d (%s)", p.PPID, p.Parent.Command)
	}

	return fmt.Sprintf("%d (%s): %s, %.2fMB, started %s, read %.2fMB, wrote %.2fMB",
		p.PID, parentInfo, p.Command, p.Memory, startTimeStr, readMB, writeMB)
}

func getProcessStartTime(starttimeTicks int64) time.Time {
	// Get system boot time
	bootTime := getSystemBootTime()
	if bootTime.IsZero() {
		return time.Time{}
	}

	// Get clock ticks per second
	clockTicks := getClockTicks()
	if clockTicks == 0 {
		clockTicks = 100
	}

	secondsSinceBoot := float64(starttimeTicks) / float64(clockTicks)
	return bootTime.Add(time.Duration(secondsSinceBoot) * time.Second)
}

func populateProcessParents(processes []Process) {
	processMap := make(map[int]*Process)
	for i := range processes {
		processMap[processes[i].PID] = &processes[i]
	}

	for i := range processes {
		if parent, exists := processMap[processes[i].PPID]; exists {
			processes[i].Parent = parent
		}
	}
}

func findProcessByInode(inode string) (int, string) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return 0, ""
	}

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		pid, err := strconv.Atoi(entry.Name())
		if err != nil {
			continue
		}

		fdPath := fmt.Sprintf("/proc/%d/fd", pid)
		fds, err := os.ReadDir(fdPath)
		if err != nil {
			continue
		}

		for _, fd := range fds {
			link, err := os.Readlink(fmt.Sprintf("/proc/%d/fd/%s", pid, fd.Name()))
			if err != nil {
				continue
			}

			if strings.Contains(link, "socket:["+inode+"]") {
				cmdline, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
				process := strings.ReplaceAll(string(cmdline), "\x00", " ")
				if process == "" {
					stat, _ := os.ReadFile(fmt.Sprintf("/proc/%d/stat", pid))
					fields := strings.Fields(string(stat))
					if len(fields) > 1 {
						process = fields[1]
					}
				}
				return pid, strings.TrimSpace(process)
			}
		}
	}

	return 0, ""
}

func getProcessInfo(pid int) (*Process, error) {
	proc := &Process{PID: pid}

	statPath := fmt.Sprintf("/proc/%d/stat", pid)
	statData, err := os.ReadFile(statPath)
	if err != nil {
		return nil, err
	}

	statFields := strings.Fields(string(statData))
	if len(statFields) < 22 {
		return nil, fmt.Errorf("invalid stat format")
	}

	ppid, _ := strconv.Atoi(statFields[3])
	proc.PPID = ppid

	cmd := statFields[1]
	if len(cmd) > 2 {
		cmd = cmd[1 : len(cmd)-1]
	}
	proc.Command = cmd

	// Parse start time (field 22, in clock ticks since boot)
	// Convert to actual datetime by getting boot time
	if len(statFields) > 21 {
		starttimeTicks, _ := strconv.ParseInt(statFields[21], 10, 64)
		proc.StartTime = getProcessStartTime(starttimeTicks)
	} else {
		proc.StartTime = time.Time{} // Zero time if not available
	}

	statusPath := fmt.Sprintf("/proc/%d/status", pid)
	statusData, err := os.ReadFile(statusPath)
	if err != nil {
		return proc, nil
	}

	scanner := bufio.NewScanner(strings.NewReader(string(statusData)))
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		switch fields[0] {
		case "Uid:":
			if len(fields) > 1 {
				uid := fields[1]
				proc.User = uid
			}
		case "VmRSS:":
			if len(fields) > 1 {
				memKB, _ := strconv.ParseFloat(fields[1], 64)
				proc.Memory = memKB / 1024
			}
		}
	}

	// Read I/O statistics from /proc/PID/io
	ioPath := fmt.Sprintf("/proc/%d/io", pid)
	ioData, err := os.ReadFile(ioPath)
	if err == nil {
		ioScanner := bufio.NewScanner(strings.NewReader(string(ioData)))
		for ioScanner.Scan() {
			line := ioScanner.Text()
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}

			value, err := strconv.ParseUint(fields[1], 10, 64)
			if err != nil {
				continue
			}

			switch fields[0] {
			case "read_bytes:":
				proc.ReadBytes = value
			case "write_bytes:":
				proc.WriteBytes = value
			case "rchar:":
				proc.ReadChars = value
			case "wchar:":
				proc.WriteChars = value
			}
		}
	}

	return proc, nil
}
