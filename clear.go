package ansi

// Clear and cursor control.
const (
	// ClearFromCursorToEndScreen clears from the cursor to the end of the
	// screen.
	ClearFromCursorToEndScreen = CSI + "0J"

	// ClearFromCursorToBeginScreen clears from the cursor to the beginning of
	// the screen.
	ClearFromCursorToBeginScreen = CSI + "1J"

	// ClearScreen clears the entire screen.
	ClearScreen = CSI + "2J"

	// ClearToEnd clears from the cursor to the end of the row (line).
	ClearToEnd = CSI + "K"

	// ClearToBegin clears from the cursor to the beginning of the row (line).
	ClearToBegin = CSI + "1K"

	// ClearLine clears the entire row (line).
	ClearLine = CSI + "2K"

	// ClearLineReset clears the entire row (line) and move the cursor to the
	// start of the row (line).
	ClearLineReset = ClearLine + CSI + "1G"
)
