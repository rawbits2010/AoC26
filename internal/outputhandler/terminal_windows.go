//go:build windows

package outputhandler

import (
	"os"

	"golang.org/x/sys/windows"
)

var origTerminalMode uint32
var terminalModeSaved bool

func enableTerminalProcessing() (bool, error) {
	fd := windows.Handle(os.Stdout.Fd())

	if err := windows.GetConsoleMode(fd, &origTerminalMode); err != nil {
		return false, err
	}

	terminalModeSaved = true

	if err := windows.SetConsoleMode(
		fd,
		origTerminalMode|windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING,
	); err != nil {
		return false, err
	}

	return true, nil
}

func restoreTerminalProcessing() {
	if !terminalModeSaved {
		return
	}

	fd := windows.Handle(os.Stdout.Fd())
	_ = windows.SetConsoleMode(fd, origTerminalMode)
}

var knownEnvironments = []RunningEnvironment{
	{
		Name:                 "File Explorer",
		ExeName:              "explorer.exe",
		AddsCSICursorSupport: false,
		AddsCSIColorSupport:  false,
		AddsEmojiSupport:     false,
	},
	{
		Name:                 "VS Code",
		ExeName:              "Code.exe",
		AddsCSICursorSupport: true,
		AddsCSIColorSupport:  true,
		AddsEmojiSupport:     true,
	},
}

var knownTerminals = []TerminalInfo{
	{
		Name:             "Delve",
		ExeName:          "dlv.exe",
		CSICursorSupport: false,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "bash",
		ExeName:          "bash.exe",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "Command Prompt",
		ExeName:          "cmd.exe",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     false,
	},
	{
		Name:             "PowerShell",
		ExeName:          "powershell.exe",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     false,
	},
	{
		Name:             "Windows Terminal",
		ExeName:          "wt.exe",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
}
