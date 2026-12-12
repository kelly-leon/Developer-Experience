//go:build windows

package portkill

import (
	"encoding/csv"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strconv"
	"strings"
)

func KillPort(port int) error {
	cmd := exec.Command("netstat", "-ano")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to run netstat: %v", err)
	}

	lines := strings.Split(string(out), "\n")
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[3] != "LISTENING" {
			continue
		}
		localPort, err := endpointPort(fields[1])
		if err != nil || localPort != port {
			continue
		}
		pid, err := strconv.Atoi(fields[len(fields)-1])
		if err != nil || pid < 1 {
			continue
		}
		return KillPID(pid)
	}
	return fmt.Errorf("no process found listening on port %d", port)
}

func ListPorts() error {
	netstatOutput, err := exec.Command("netstat", "-ano").Output()
	if err != nil {
		return fmt.Errorf("failed to run netstat: %w", err)
	}
	tasklistOutput, err := exec.Command("tasklist", "/FO", "CSV", "/NH").Output()
	if err != nil {
		return fmt.Errorf("failed to run tasklist: %w", err)
	}

	processNames, err := parseTasklist(tasklistOutput)
	if err != nil {
		return fmt.Errorf("failed to parse tasklist output: %w", err)
	}

	processByPort := make(map[int]Process)
	ipv4ByPort := make(map[int]bool)
	for _, line := range strings.Split(string(netstatOutput), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 || fields[3] != "LISTENING" {
			continue
		}
		port, err := endpointPort(fields[1])
		if err != nil {
			continue
		}
		if port < 1000 || port >= 49152 {
			continue
		}
		pid, err := strconv.Atoi(fields[len(fields)-1])
		if err != nil || pid < 1 {
			continue
		}
		name := processNames[pid]
		if name == "" {
			name = "Unknown"
		}
		if name == "System" || name == "svchost.exe" || name == "lsass.exe" {
			continue
		}
		isIPv4 := !strings.HasPrefix(fields[1], "[")
		_, exists := processByPort[port]
		if !exists || (isIPv4 && !ipv4ByPort[port]) {
			processByPort[port] = Process{Port: port, PID: pid, Name: name}
			ipv4ByPort[port] = isIPv4
		}
	}

	processes := make([]Process, 0, len(processByPort))
	for _, process := range processByPort {
		processes = append(processes, process)
	}
	sort.Slice(processes, func(i, j int) bool {
		return processes[i].Port < processes[j].Port
	})
	printPorts(processes)
	return nil
}

func KillPID(pid int) error {
	if err := exec.Command("taskkill", "/PID", strconv.Itoa(pid), "/F").Run(); err != nil {
		return fmt.Errorf("failed to kill PID %d: %w", pid, err)
	}
	return nil
}

func KillName(name string) error {
	if !strings.HasSuffix(strings.ToLower(name), ".exe") {
		name += ".exe"
	}
	if err := exec.Command("taskkill", "/IM", name, "/F").Run(); err != nil {
		return fmt.Errorf("failed to kill process %q: %w", name, err)
	}
	return nil
}

func endpointPort(endpoint string) (int, error) {
	colon := strings.LastIndex(endpoint, ":")
	if colon < 0 {
		return 0, fmt.Errorf("invalid endpoint %q", endpoint)
	}
	return strconv.Atoi(endpoint[colon+1:])
}

func parseTasklist(output []byte) (map[int]string, error) {
	processNames := make(map[int]string)
	reader := csv.NewReader(strings.NewReader(string(output)))
	for {
		record, err := reader.Read()
		if err == io.EOF {
			return processNames, nil
		}
		if err != nil {
			return nil, err
		}
		if len(record) < 2 {
			continue
		}
		pid, err := strconv.Atoi(record[1])
		if err != nil {
			continue
		}
		processNames[pid] = record[0]
	}
}
