package ansi

// Style formatting.
const (
	// Bold applies bold or increased intensity formatting.
	Bold = CSI + "1m"

	// Dim applies dim, decreased intensity, or dim formatting.
	Dim = CSI + "2m"

	// Italic applies italicized text formatting.
	Italic = CSI + "3m"

	// Underline applies underlined text formatting.
	Underline = CSI + "4m"

	// SlowBlink applies slow blinking text formatting.
	SlowBlink = CSI + "5m"

	// RapidBlink applies rapid blinking text formatting.
	RapidBlink = CSI + "6m"

	// Reverse applies reversed colors formatting. Not widely supported.
	Reverse = CSI + "7m"

	// Hide applies hide text formatting. Not widely supported.
	Hide = CSI + "8m"

	// Strike applies strikethrough text formatting.
	Strike = CSI + "9m"

	// DoubleUnderline applies double underlined text formatting.
	DoubleUnderline = CSI + "21m"
)

// Reset formatting.
const (
	// Reset applies reset all formatting.
	Reset = CSI + "0m"

	// ResetIntensity resets bold or faint formatting.
	ResetIntensity = CSI + "22m"

	// ResetItalic resets italic formatting.
	ResetItalic = CSI + "23m"

	// ResetUnderline resets underline formatting.
	ResetUnderline = CSI + "24m"

	// ResetBlink resets blink formatting.
	ResetBlink = CSI + "25m"

	// ResetReverse resets reverse formatting.
	ResetReverse = CSI + "27m"

	// ResetHide resets hide formatting.
	ResetHide = CSI + "28m"

	// ResetStrike resets strikethrough formatting.
	ResetStrike = CSI + "29m"

	// ResetFg resets foreground color to default of the terminal.
	ResetFg = CSI + "39m"

	// ResetBg resets background color to default of the terminal.
	ResetBg = CSI + "49m"

	// ResetFramed resets framed formatting.
	ResetFramed = CSI + "54m"

	// ResetOverlined resets overlined formatting.
	ResetOverlined = CSI + "55m"
)

// Additional text formatting.
const (
	// Framed applies framed text formatting.
	Framed = CSI + "51m"

	// Encircled applies encircled text formatting.
	Encircled = CSI + "52m"

	// Overlined applies overlined text formatting.
	Overlined = CSI + "53m"

	// IdeogramRight applies right underline formatting.
	IdeogramRight = CSI + "73m"
)
