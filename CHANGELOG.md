# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v2.0.0] - 2026-12-24

### Changed

- **BREAKING:** Renamed `Default` to `ResetFg` for easier understanding. ([#14](https://github.com/engmtcdrm/go-ansi/pull/14))
- **BREAKING:** Renamed `DefaultBg` to `ResetBg` for easier understanding. ([#14](https://github.com/engmtcdrm/go-ansi/pull/14))

## [v1.1.0] - 2026-07-05

### Added

- `StripRunes` function strips ANSI escape sequences from `[]rune` input type.
- `EscapeLength` function returns the length of a valid 7-bit ANSI escape sequence at the start of input.
- `EscapeLength8Bit` function returns the byte length of a valid 8-bit C1 ANSI sequence at the start of input.

### Changed

- `Strip` function now supports `[]byte` input types along with `string` input type.

### Removed

- Removed the following deprecated functions:
    - `StripCodes` is deprecated and will be removed in the future. Use `Strip` instead.
    - `Faint` is deprecated and will be removed in the future. Use `Dim` instead.
    - `Hidden` is deprecated and will be removed in the future. Use `Hide` instead.
    - `ResetHidden` is deprecated and will be removed in the future. Use `ResetHide` instead.
    - `ScrollUpN` is deprecated and will be removed in the future. Use `ScrollUp` instead.
    - `ScrollDownN` is deprecated and will be removed in the future. Use `ScrollDown` instead.

## [v1.0.4] - 2026-06-21

### Fixed

- Fixed `SaveCursorPos` and `RestoreCursorPos` using `CSI` instead of `Escape`.

## [v1.0.3] - 2026-06-21

### Added

- Added `Escape` character constant.

### Changed

- `CSI` constant is now exported.
- `SaveCursorPos` now uses DEC sequence instead of SCO sequence.
- `RestoreCursorPos` now DEC sequence instead of SCO sequence
- `Cursor*` functions now exit early if `n == 1` to reduce writing `1` in the sequence since it is not needed to function the same, e.g. `\x1b[A` is functionaly the same as `\x1b[1A`.

## [v1.0.2] - 2026-05-18

### Added

- Added `Strip` function to replace `StripCodes` function.
- Added `Dim` constant to replace `Faint` constant.
- Added `Hide` constant to replace `Hidden` constant.
- Added `ResetHide` constant to replace `ResetHidden` constant.
- Added `ScrollUp` function to replace `ScrollUpN` function.
- Added `ScrollDown` function to replace `ScrollDownN` function.

### Deprecated

- `StripCodes` is deprecated and will be removed in the future. Use `Strip` instead.
- `Faint` is deprecated and will be removed in the future. Use `Dim` instead.
- `Hidden` is deprecated and will be removed in the future. Use `Hide` instead.
- `ResetHidden` is deprecated and will be removed in the future. Use `ResetHide` instead.
- `ScrollUpN` is deprecated and will be removed in the future. Use `ScrollUp` instead.
- `ScrollDownN` is deprecated and will be removed in the future. Use `ScrollDown` instead.

## [v1.0.1] - 2025-01-02

### Added

- Added additional csi for `StripCodes` func

### Changed

- Updated documentation in `README.md`
- Renamed `ScrollNext` to `ScrollUp1`
- Renamed `ScrollPrev` to `ScrollDown1`
- Moved `DoubleUnderline` under Text Formatting

## [v1.0.0] - 2024-12-30

Initial release testing versioning in go. This version is identical to v0.1.0 and was removed.

## [v0.1.0] - 2024-12-30

Initial release
