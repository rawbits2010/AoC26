package outputhandler

import (
	"fmt"
	"os"
)

// holds result of environment detection
type RunningEnvironment struct {
	Name                 string
	ExeName              string
	AddsCSICursorSupport bool
	AddsCSIColorSupport  bool
	AddsEmojiSupport     bool
}

// holds result of terminal detection
type TerminalInfo struct {
	Name             string
	ExeName          string
	CSICursorSupport bool
	CSIColorSupport  bool
	EmojiSupport     bool
}

// holds info of the terminal process
type ProcessInfo struct {
	ExeName   string
	ProcessId uint32
	ParentPID uint32
}

// GetTerminalInfo detects the terminal and the runner of the terminal.
// It is used internally to figure out the available features.
func GetTerminalInfo() (*TerminalInfo, *RunningEnvironment, error) {
	processes, err := GetProcesses()
	if err != nil {
		return nil, nil, fmt.Errorf("error enumerating processes: %w", err)
	}

	currPID := uint32(os.Getppid())

	var terminal TerminalInfo
	var terminalFound bool

	var env RunningEnvironment
	var envFound bool

	for currPID != 0 {
		procInfo, ok := (*processes)[currPID]
		if !ok {
			break
		}

		if !terminalFound {
			for _, ti := range knownTerminals {
				if ti.ExeName == procInfo.ExeName {
					terminal = ti
					terminalFound = true
					break
				}
			}
		}

		if !envFound {
			for _, e := range knownEnvironments {
				if e.ExeName == procInfo.ExeName {
					env = e
					envFound = true
					break
				}
			}
		}

		currPID = procInfo.ParentPID
	}

	return &terminal, &env, nil
}
