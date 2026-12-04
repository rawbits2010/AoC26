//go:build linux

package outputhandler

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func GetProcesses() (*map[uint32]ProcessInfo, error) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, fmt.Errorf("error reading /proc: %w", err)
	}

	processInfo := make(map[uint32]ProcessInfo)

	for _, entry := range entries {
		pid, err := strconv.ParseUint(entry.Name(), 10, 32)
		if err != nil {
			continue
		}

		statData, err := os.ReadFile(
			filepath.Join("/proc", entry.Name(), "stat"),
		)
		if err != nil {
			continue
		}

		stat := string(statData)

		// The process name is enclosed in parentheses.
		// Use the last ')' because the name itself may contain ')'.
		endName := strings.LastIndex(stat, ")")
		if endName < 0 {
			continue
		}

		fields := strings.Fields(stat[endName+1:])
		if len(fields) < 2 {
			continue
		}

		// After the process name:
		// fields[0] = state
		// fields[1] = parent PID
		parentPID, err := strconv.ParseUint(fields[1], 10, 32)
		if err != nil {
			continue
		}

		exePath, err := os.Readlink(
			filepath.Join("/proc", entry.Name(), "exe"),
		)

		exeName := ""
		if err == nil {
			exeName = filepath.Base(exePath)
			exeName = strings.TrimSuffix(exeName, " (deleted)")
		} else {
			// Fallback to the process name from stat.
			exeName = strings.TrimSpace(stat[strings.Index(stat, "(")+1 : endName])
		}

		processInfo[uint32(pid)] = ProcessInfo{
			ExeName:   exeName,
			ProcessId: uint32(pid),
			ParentPID: uint32(parentPID),
		}
	}

	return &processInfo, nil
}
