package ansi

import (
	"strconv"
)

const (
	// SaveCursorPos saves the cursor position.
	SaveCursorPos = Escape + "7"

	// RestoreCursorPos restores the cursor position.
	RestoreCursorPos = Escape + "8"

	// HideCursor hides the cursor.
	HideCursor = CSI + "?25l"

	// ShowCursor shows the cursor.
	ShowCursor = CSI + "?25h"
)

var (
	// CursorTopLeft moves the cursor to the top left corner of screen.
	CursorTopLeft = CursorPosition(1, 1)

	// CursorLineBegin moves the cursor to beginning of the row (line).
	CursorLineBegin = CursorHorizontalAbsolute(1)

	// CursorNextLine moves the cursor down one row (line).
	CursorNextLine = CursorNextLineN(1)

	// CursorPreviousLine moves the cursor up one row (line).
	CursorPreviousLine = CursorPreviousLineN(1)
)

// CursorUp moves the cursor up n rows (lines).
//
// If n is less than 1, it returns an empty string.
func CursorUp(n int) string {
	if n < 1 {
		return ""
	}

	if n == 1 {
		return CSI + "A"
	}

	return CSI + strconv.Itoa(n) + "A"
}

// CursorDown moves the cursor down n rows (lines).
//
// If n is less than 1, it returns an empty string.
func CursorDown(n int) string {
	if n < 1 {
		return ""
	}

	if n == 1 {
		return CSI + "B"
	}

	return CSI + strconv.Itoa(n) + "B"
}

// CursorForward moves the cursor forward n columns.
//
// If n is less than 1, it returns an empty string.
func CursorForward(n int) string {
	if n < 1 {
		return ""
	}

	if n == 1 {
		return CSI + "C"
	}

	return CSI + strconv.Itoa(n) + "C"
}

// CursorBackward moves the cursor backward n columns.
//
// If n is less than 1, it returns an empty string.
func CursorBackward(n int) string {
	if n < 1 {
		return ""
	}

	if n == 1 {
		return CSI + "D"
	}

	return CSI + strconv.Itoa(n) + "D"
}

// CursorNextLineN moves the cursor down n rows (lines).
//
// If n is less than 1, it returns an empty string.
func CursorNextLineN(n int) string {
	if n < 1 {
		return ""
	}

	if n == 1 {
		return CSI + "E"
	}

	return CSI + strconv.Itoa(n) + "E"
}

// CursorPreviousLineN moves the cursor up n rows (lines).
//
// If n is less than 1, it returns an empty string.
func CursorPreviousLineN(n int) string {
	if n < 1 {
		return ""
	}

	if n == 1 {
		return CSI + "F"
	}

	return CSI + strconv.Itoa(n) + "F"
}

// CursorHorizontalAbsolute moves the cursor to the nth column.
//
// If n is less than 1, it returns an empty string.
func CursorHorizontalAbsolute(n int) string {
	if n < 1 {
		return ""
	}

	if n == 1 {
		return CSI + "G"
	}

	return CSI + strconv.Itoa(n) + "G"
}

// CursorPosition moves the cursor to the specified position of row (line) and
// column.
//
// If either row or column are less than 1, it returns an empty string.
func CursorPosition(row, column int) string {
	if row < 1 || column < 1 {
		return ""
	}

	if row == 1 && column == 1 {
		return CSI + "H"
	}

	return CSI + strconv.Itoa(row) + ";" + strconv.Itoa(column) + "H"
}
