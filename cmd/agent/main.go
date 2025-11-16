package main

import (
	"fmt"

	"github.com/orangefrg/lookout-watch/internal/sysinfo"
)

var (
	Version   = "dev"
	Commit    = "unknown"
	BuildDate = "unknown"
)

func main() {
	fmt.Println("Testing the agent")
	ufwStatus, err := sysinfo.GetUFWStatus()
	if err != nil {
		fmt.Println("Error getting UFW status:", err)
	}
	fmt.Println(ufwStatus.String())

	cpuUsage, err := sysinfo.GetCPUUsage()
	if err != nil {
		fmt.Println("Error getting CPU usage:", err)
	}
	fmt.Println(cpuUsage.String())

	ramUsage, err := sysinfo.GetRAMUsage()
	if err != nil {
		fmt.Println("Error getting RAM usage:", err)
	}
	fmt.Println(ramUsage.String())

	diskUsage, err := sysinfo.GetDiskUsage()
	if err != nil {
		fmt.Println("Error getting disk usage:", err)
	} else {
		fmt.Println("Disk usage:")
		for _, disk := range diskUsage {
			fmt.Println("\t- " + disk.String())
		}
	}

	processes, err := sysinfo.GetProcesses()
	if err != nil {
		fmt.Println("Error getting processes:", err)
	} else {
		fmt.Println("Processes:")
		for _, process := range processes {
			fmt.Println("\t- " + process.String())
		}
	}

	openPorts, err := sysinfo.GetOpenPorts(processes)
	if err != nil {
		fmt.Println("Error getting open ports:", err)
	} else {
		fmt.Println("Open ports:")
		for _, port := range openPorts {
			fmt.Println("\t- " + port.String())
		}
	}
	fmt.Println("Agent test completed successfully")
}
