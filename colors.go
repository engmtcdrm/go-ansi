package ansi

import "strconv"

// ANSI color codes.
const (
	ANSIBlack = iota
	ANSIRed
	ANSIGreen
	ANSIYellow
	ANSIBlue
	ANSIMagenta
	ANSICyan
	ANSIWhite
	ANSIBrightBlack
	ANSIBrightRed
	ANSIBrightGreen
	ANSIBrightYellow
	ANSIBrightBlue
	ANSIBrightMagenta
	ANSIBrightCyan
	ANSIBrightWhite
)

// Foreground colors.
const (
	// Black applies black foreground color.
	Black = CSI + "30m"

	// Red applies red foreground color.
	Red = CSI + "31m"

	// Green applies green foreground color.
	Green = CSI + "32m"

	// Yellow applies yellow foreground color.
	Yellow = CSI + "33m"

	// Blue applies blue foreground color.
	Blue = CSI + "34m"

	// Magenta applies magenta foreground color.
	Magenta = CSI + "35m"

	// Cyan applies cyan foreground color.
	Cyan = CSI + "36m"

	// White applies white foreground color.
	White = CSI + "37m"

	// Default applies default foreground color.
	Default = CSI + "39m"
)

// Background colors.
const (
	// BlackBg applies black background color.
	BlackBg = CSI + "40m"

	// RedBg applies red background color.
	RedBg = CSI + "41m"

	// GreenBg applies green background color.
	GreenBg = CSI + "42m"

	// YellowBg applies yellow background color.
	YellowBg = CSI + "43m"

	// BlueBg applies blue background color.
	BlueBg = CSI + "44m"

	// MagentaBg applies magenta background color.
	MagentaBg = CSI + "45m"

	// CyanBg applies cyan background color.
	CyanBg = CSI + "46m"

	// WhiteBg applies white background color.
	WhiteBg = CSI + "47m"

	// DefaultBg applies default background color.
	DefaultBg = CSI + "49m"
)

// Intense foreground colors.
const (
	// IntenseBlack applies intense black foreground color.
	IntenseBlack = CSI + "90m"

	// IntenseRed applies intense red foreground color.
	IntenseRed = CSI + "91m"

	// IntenseGreen applies intense green foreground color.
	IntenseGreen = CSI + "92m"

	// IntenseYellow applies intense yellow foreground color.
	IntenseYellow = CSI + "93m"

	// IntenseBlue applies intense blue foreground color.
	IntenseBlue = CSI + "94m"

	// IntenseMagenta applies intense magenta foreground color.
	IntenseMagenta = CSI + "95m"

	// IntenseCyan applies intense cyan foreground color.
	IntenseCyan = CSI + "96m"

	// IntenseWhite applies intense white foreground color.
	IntenseWhite = CSI + "97m"
)

// Intense background colors.
const (
	// IntenseBlackBg applies intense black background color.
	IntenseBlackBg = CSI + "100m"

	// IntenseRedBg applies intense red background color.
	IntenseRedBg = CSI + "101m"

	// IntenseGreenBg applies intense green background color.
	IntenseGreenBg = CSI + "102m"

	// IntenseYellowBg applies intense yellow background color.
	IntenseYellowBg = CSI + "103m"

	// IntenseBlueBg applies intense blue background color.
	IntenseBlueBg = CSI + "104m"

	// IntenseMagentaBg applies intense magenta background color.
	IntenseMagentaBg = CSI + "105m"

	// IntenseCyanBg applies intense cyan background color.
	IntenseCyanBg = CSI + "106m"

	// IntenseWhiteBg applies intense white background color.
	IntenseWhiteBg = CSI + "107m"
)

// Foreground8Bit sets the 8-bit foreground color.
//
// color must be between 0 and 255 otherwise it will return an empty string.
func Foreground8Bit(color int) string {
	if !colorInRange(color) {
		return ""
	}

	return CSI + "38;5;" + strconv.Itoa(color) + "m"
}

// Background8Bit sets the 8-bit background color.
//
// color must be between 0 and 255 otherwise it will return an empty string.
func Background8Bit(color int) string {
	if !colorInRange(color) {
		return ""
	}

	return CSI + "48;5;" + strconv.Itoa(color) + "m"
}

// Foreground24Bit sets the 24-bit foreground color.
//
// r, g, b must be between 0 and 255 otherwise it will return an empty string.
func Foreground24Bit(r, g, b int) string {
	if !colorInRange(r) || !colorInRange(g) || !colorInRange(b) {
		return ""
	}

	return CSI + "38;2;" + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m"
}

// Background24Bit sets the 24-bit background color.
//
// r, g, b must be between 0 and 255 otherwise it will return an empty string.
func Background24Bit(r, g, b int) string {
	if !colorInRange(r) || !colorInRange(g) || !colorInRange(b) {
		return ""
	}

	return CSI + "48;2;" + strconv.Itoa(r) + ";" + strconv.Itoa(g) + ";" + strconv.Itoa(b) + "m"
}
