package sysinfo

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type PortInfo struct {
	Protocol string
	Port     int
	State    string
	PID      int
	Process  string
	Proc     *Process
}

func GetOpenPorts(processes []Process) ([]PortInfo, error) {
	var ports []PortInfo

	tcpPorts, err := readPortsFromProc("/proc/net/tcp", "tcp")
	if err == nil {
		ports = append(ports, tcpPorts...)
	}

	udpPorts, err := readPortsFromProc("/proc/net/udp", "udp")
	if err == nil {
		ports = append(ports, udpPorts...)
	}
	if len(processes) == 0 {
		processes, err = GetProcesses()
		if err != nil {
			return nil, err
		}
	}
	populatePortProcesses(ports, processes)

	return ports, nil
}

func (p *PortInfo) String() string {
	sb := strings.Builder{}
	sb.WriteString(fmt.Sprintf("%s:%d ", p.Protocol, p.Port))
	sb.WriteString(fmt.Sprintf("(%s) ", p.State))
	if p.Proc != nil {
		sb.WriteString(p.Proc.ShortString())
	} else {
		sb.WriteString(fmt.Sprintf("PID: %d (%s)", p.PID, p.Process))
	}
	return sb.String()
}

func populatePortProcesses(ports []PortInfo, processes []Process) {
	processMap := make(map[int]*Process)
	for i := range processes {
		processMap[processes[i].PID] = &processes[i]
	}

	for i := range ports {
		if proc, exists := processMap[ports[i].PID]; exists {
			ports[i].Proc = proc
		}
	}
}

func readPortsFromProc(path, protocol string) ([]PortInfo, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", path, err)
	}

	var ports []PortInfo
	scanner := bufio.NewScanner(strings.NewReader(string(data)))

	scanner.Scan()

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		localAddr := fields[1]
		parts := strings.Split(localAddr, ":")
		if len(parts) != 2 {
			continue
		}

		portHex := parts[1]
		port, err := strconv.ParseUint(portHex, 16, 32)
		if err != nil {
			continue
		}

		state := ""
		if len(fields) > 3 {
			stateHex := fields[3]
			stateNum, _ := strconv.ParseUint(stateHex, 16, 32)
			state = tcpStateToString(uint8(stateNum))
		}

		inode := ""
		if len(fields) > 9 {
			inode = fields[9]
		}

		pid := 0
		process := ""
		if inode != "" {
			pid, process = findProcessByInode(inode)
		}

		ports = append(ports, PortInfo{
			Protocol: protocol,
			Port:     int(port),
			State:    state,
			PID:      pid,
			Process:  process,
		})
	}

	return ports, nil
}

func tcpStateToString(state uint8) string {
	states := map[uint8]string{
		0x01: "ESTABLISHED",
		0x02: "SYN_SENT",
		0x03: "SYN_RECV",
		0x04: "FIN_WAIT1",
		0x05: "FIN_WAIT2",
		0x06: "TIME_WAIT",
		0x07: "CLOSE",
		0x08: "CLOSE_WAIT",
		0x09: "LAST_ACK",
		0x0A: "LISTEN",
		0x0B: "CLOSING",
	}
	if name, ok := states[state]; ok {
		return name
	}
	return "UNKNOWN"
}
