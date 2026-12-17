# Changelog

## 1.0.1

### Changed

- Build with Go 1.27.5 and update Bubble Tea to 2.4.1, x/ansi to 0.12.1 and x/sys to 0.51.0.
- Check dependencies with OSV-Scanner 2.8.0 in CI.
- Refresh Tailor 2.0.0 project guidance and record verification evidence for folder analysis and media organization.

## 1.0.0

### Added

- Interactive folder selection and read-only analysis with counts by media type, format, exact duplicates, and subfolder depth.
- Capture-ordered renaming with optional folder consolidation and exact duplicate removal.
- Progress with a final summary and individual file recovery. Chronova uses a `-restored` suffix if the original name is occupied.
- One-command installation on macOS, Linux, and Windows, with automatic updates checked in the background.
