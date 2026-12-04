//go:build linux

package outputhandler

import (
	"os"

	"golang.org/x/sys/unix"
)

func enableTerminalProcessing() (bool, error) {
	_, err := unix.IoctlGetTermios(
		int(os.Stdout.Fd()),
		unix.TCGETS,
	)
	if err != nil {
		if err == unix.ENOTTY {
			return false, nil
		}
		return false, err
	}

	if os.Getenv("TERM") == "dumb" {
		return false, nil
	}

	return true, nil
}

func restoreTerminalProcessing() {
	// Linuxon nincs szükség konzolmód-visszaállításra.
}

var knownEnvironments = []RunningEnvironment{
	{
		Name:                 "VS Code",
		ExeName:              "code",
		AddsCSICursorSupport: true,
		AddsCSIColorSupport:  true,
		AddsEmojiSupport:     true,
	},
	{
		Name:                 "VSCodium",
		ExeName:              "codium",
		AddsCSICursorSupport: true,
		AddsCSIColorSupport:  true,
		AddsEmojiSupport:     true,
	},
}

var knownTerminals = []TerminalInfo{
	{
		Name:             "bash",
		ExeName:          "bash",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "zsh",
		ExeName:          "zsh",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "fish",
		ExeName:          "fish",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "sh",
		ExeName:          "sh",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "GNOME Terminal",
		ExeName:          "gnome-terminal-server",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "Konsole",
		ExeName:          "konsole",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "XTerm",
		ExeName:          "xterm",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "Alacritty",
		ExeName:          "alacritty",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "Kitty",
		ExeName:          "kitty",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
	{
		Name:             "WezTerm",
		ExeName:          "wezterm",
		CSICursorSupport: true,
		CSIColorSupport:  true,
		EmojiSupport:     true,
	},
}
