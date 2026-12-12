//go:build !windows

package portkill

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

func KillPort(port int) error {
	cmd := exec.Command("lsof", "-tiTCP:"+strconv.Itoa(port), "-sTCP:LISTEN")
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to find a process listening on port %d: %w", port, err)
	}

	pids := strings.Fields(string(out))
	if len(pids) == 0 {
		return fmt.Errorf("no process found listening on port %d", port)
	}
	for _, pidText := range pids {
		pid, err := strconv.Atoi(pidText)
		if err != nil || pid < 1 {
			return fmt.Errorf("invalid PID returned by lsof: %q", pidText)
		}
		if err := KillPID(pid); err != nil {
			return err
		}
	}
	return nil
}

func ListPorts() error {
	out, err := exec.Command("lsof", "-iTCP", "-sTCP:LISTEN", "-P", "-n").Output()
	if err != nil {
		return fmt.Errorf("failed to run lsof: %w", err)
	}

	var processes []Process
	for _, line := range strings.Split(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 9 || fields[0] == "COMMAND" {
			continue
		}
		pid, err := strconv.Atoi(fields[1])
		if err != nil {
			continue
		}
		endpoint := fields[len(fields)-1]
		colon := strings.LastIndex(endpoint, ":")
		if colon < 0 {
			continue
		}
		portText := endpoint[colon+1:]
		port, err := strconv.Atoi(portText)
		if err != nil {
			continue
		}
		processes = append(processes, Process{Port: port, PID: pid, Name: fields[0]})
	}

	printPorts(processes)
	return nil
}

func KillPID(pid int) error {
	if err := exec.Command("kill", "-9", strconv.Itoa(pid)).Run(); err != nil {
		return fmt.Errorf("failed to kill PID %d: %w", pid, err)
	}
	return nil
}

func KillName(name string) error {
	if err := exec.Command("pkill", "-9", name).Run(); err != nil {
		return fmt.Errorf("failed to kill process %q: %w", name, err)
	}
	return nil
}
