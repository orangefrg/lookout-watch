package sysinfo

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

func getSystemBootTime() time.Time {
	statData, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}
	}

	scanner := bufio.NewScanner(strings.NewReader(string(statData)))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "btime ") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				btime, err := strconv.ParseInt(fields[1], 10, 64)
				if err == nil {
					return time.Unix(btime, 0)
				}
			}
		}
	}

	return time.Time{}
}

func getClockTicks() int64 {
	clockTicks := int64(100) // Default value
	cmd := exec.Command("getconf", "CLK_TCK")
	output, err := cmd.Output()
	if err == nil {
		ticks, err := strconv.ParseInt(strings.TrimSpace(string(output)), 10, 64)
		if err == nil && ticks > 0 {
			clockTicks = ticks
		}
	}
	return clockTicks
}
