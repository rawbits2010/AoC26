// outputhandler package provides some basic CSI functionality
// along with basic terminal detection.
//
// NOTE: This package is not meant to be feature complete or
// optimal in any way. It is here to spice up the solutions a bit.
package outputhandler

import (
	"fmt"
	"strconv"
)

// manually provided terminal capabilities
var detectedTerminal TerminalInfo

// manually provided extended terminal capabilities
var detectedEnvironment RunningEnvironment

// turns processing on and off according to detectation
var terminalCommandProcessing = true

// prevents from multiple initializations
var isInited = false

// Initialize checks for terminal features - as best as it can.
// Call this once in the begining.
func Initialize() {

	if isInited {
		return
	}

	var err error
	terminalCommandProcessing, err = enableTerminalProcessing()
	if err != nil {
		fmt.Printf("Warning: couldn't enable terminal command processing: %v\n", err)
		terminalCommandProcessing = false
	}

	terminal, env, err := GetTerminalInfo()
	if err != nil {
		fmt.Printf("Warning: couldn't get terminal information: %v\n", err)
		return
	}

	detectedTerminal = *terminal
	detectedEnvironment = *env

	isInited = true
}

// Reset sets the terminal mode back to how Initialize() found it.
func Reset() {
	fmt.Print(GetReset())
	restoreTerminalProcessing()
}

// TerminalColor is the actual terminal color values for bash
type TerminalColor string

const (
	DefaultColor  TerminalColor = "DefaultColor"
	Red           TerminalColor = "Red"
	Green         TerminalColor = "Green"
	Yellow        TerminalColor = "Yellow"
	Blue          TerminalColor = "Blue"
	Magenta       TerminalColor = "Magenta"
	Cyan          TerminalColor = "Cyan"
	BrightRed     TerminalColor = "BrightRed"
	BrightGreen   TerminalColor = "BrightGreen"
	BrightYellow  TerminalColor = "BrightYellow"
	BrightBlue    TerminalColor = "BrightBlue"
	BrightMagenta TerminalColor = "BrightMagenta"
	BrightCyan    TerminalColor = "BrightCyan"
	White         TerminalColor = "White"
	Gray          TerminalColor = "Gray"
	DarkGray      TerminalColor = "DarkGray"
	Black         TerminalColor = "Black"
)

var colorCodeBases = map[TerminalColor]int{
	DefaultColor:  39,
	Red:           31,
	Green:         32,
	Yellow:        33,
	Blue:          34,
	Magenta:       35,
	Cyan:          36,
	BrightRed:     91,
	BrightGreen:   92,
	BrightYellow:  93,
	BrightBlue:    94,
	BrightMagenta: 95,
	BrightCyan:    96,
	White:         97,
	Gray:          37,
	DarkGray:      90,
	Black:         30,
}

// returns the color code as foreground color
func getFGCode(color TerminalColor) string {
	return strconv.Itoa(colorCodeBases[color])
}

// returns the color code as background color
func getBGCode(color TerminalColor) string {
	return strconv.Itoa(colorCodeBases[color] + 10)
}

// CanUseColors can be used to determine if colors are enabled in terminal.
// Although not even close to accurate. :)
func CanUseColors() bool {
	return terminalCommandProcessing &&
		(detectedTerminal.CSIColorSupport || detectedEnvironment.AddsCSIColorSupport)
}

// CanUseCursorControl can be used to determine if cursor control processing
// is enabled in terminal.
// Although not even close to accurate. :)
func CanUseCursorControl() bool {
	return terminalCommandProcessing &&
		(detectedTerminal.CSICursorSupport || detectedEnvironment.AddsCSICursorSupport)
}

// CanUseEmojis can be used to determine if emojis are displayed correctly
// in terminal.
// Although not even close to accurate. :)
func CanUseEmojis() bool {
	return detectedTerminal.EmojiSupport || detectedEnvironment.AddsEmojiSupport
}

// GetTerminalColor returns the format string for the requested foreground color.
// Resets background to default color.
// Note: some terminals may not make use of / correctly implement CSI.
// This will just omit the color change code in that case as per detection.
func GetForeground(color TerminalColor) string {
	if !CanUseColors() {
		return ""
	}
	return "\033[" + getFGCode(color) + ";" + getBGCode(DefaultColor) + "m"
}

// GetBackground returns the format string for the requested background color.
// Resets foreground to default color.
// Using bright colors might make the foreground color black in some terminals.
// Note: some terminals may not make use of / correctly implement CSI.
// This will just omit the color change code in that case as per detection.
func GetBackground(color TerminalColor) string {
	if !CanUseColors() {
		return ""
	}
	return "\033[" + getFGCode(DefaultColor) + ";" + getBGCode(color) + "m"
}

// GetColor returns the format string for the requested foreground and
// background color.
// Using bright background colors might make the foreground color black in some
// terminals.
// Note: some terminals may not make use of / correctly implement CSI.
// This will just omit the color change code in that case as per detection.
func GetColor(foregroundColor TerminalColor, backgroundColor TerminalColor) string {
	if !CanUseColors() {
		return ""
	}
	return "\033[" + getFGCode(foregroundColor) + ";" + getBGCode(backgroundColor) + "m"
}

// GetReset returns the format string that resets the every format setting.
// Note: some terminals may not make use of / correctly implement CSI.
// This will just omit the color change code in that case as per detection.
func GetReset() string {
	if !CanUseColors() {
		return ""
	}
	return "\033[0m"
}
