//go:build windows

package outputhandler

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

func GetProcesses() (*map[uint32]ProcessInfo, error) {
	hSnapshot, err := windows.CreateToolhelp32Snapshot(
		windows.TH32CS_SNAPPROCESS,
		0,
	)
	if err != nil {
		return nil, fmt.Errorf("error in CreateToolhelp32Snapshot: %w", err)
	}
	defer windows.CloseHandle(hSnapshot)

	pe := windows.ProcessEntry32{}
	pe.Size = uint32(unsafe.Sizeof(pe))

	if err := windows.Process32First(hSnapshot, &pe); err != nil {
		return nil, fmt.Errorf("error in Process32First: %w", err)
	}

	processInfo := make(map[uint32]ProcessInfo)

	for {
		exeName := windows.UTF16ToString(pe.ExeFile[:])

		processInfo[pe.ProcessID] = ProcessInfo{
			ExeName:   exeName,
			ProcessId: pe.ProcessID,
			ParentPID: pe.ParentProcessID,
		}

		err := windows.Process32Next(hSnapshot, &pe)
		if err == windows.ERROR_NO_MORE_FILES {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error in Process32Next: %w", err)
		}
	}

	return &processInfo, nil
}
