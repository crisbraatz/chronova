# Chronova

## Business

Chronova helps people with locally stored photo and video collections organize them by capture time. The terminal interface is in English and targets collections of up to 10,000 media files per run. The project is open source under the MIT license. See the [media organization rules](skills/business/media-organization/SKILL.md).

## Platforms and environments

Chronova is an interactive terminal application. The user opens it with the bare `chronova` executable and navigates within the interface. Development and testing run locally. Production consists of stable binaries for Linux AMD64, macOS AMD64 and ARM64, and Windows AMD64.

## Stack

- [Go 1.27.4](decisions/0001-use-go.md) for development, builds and tests.
- [Bubble Tea 2.2.0](decisions/0002-use-bubble-tea.md) for the terminal event loop and rendering.
- `gofmt`, `go vet`, and the standard Go test runner for validation. OSV-Scanner and Gitleaks check dependencies and secrets.

## Architecture

[One Go module and executable](decisions/0003-use-one-modular-executable.md), with a boundary between terminal state and the planned file operations. The command entry point owns startup and error reporting. Media processing remains local.

## Delivery

GitHub Actions runs [CI](../.github/workflows/ci.yml). Stable tags trigger the [release workflow](../.github/workflows/release.yml), which verifies the release commit, builds the platform archives with license notices, and publishes SHA-256 checksums in GitHub Releases. See the [publishing guide](../docs/deploy.md).

## Brand

The approved Chronova mark uses three ascending frames on a shared baseline. The wordmark uses custom vector lettering. The terminal uses its configured monospace typeface. The brand includes an [icon](../brand/icon.svg) and logos for [light](../brand/logo.svg) and [dark](../brand/logo-dark.svg) backgrounds.

| Role | Color |
| --- | --- |
| Ink | `#14272D` |
| Panel | `#21393E` |
| Paper | `#F0F6F2` |
| Slate | `#587174` |
| Mint | `#82DFBE` |
| Amber | `#F4BC73` |

## Features

The foundation opens an interactive terminal session with a quit prompt.

## Pending

The first planned feature is choosing and analyzing a folder and previewing chronological names. Applying changes, optional exact duplicate removal, and optional consolidation of subfolder media follow the preview. Consolidation removes affected folders only after they become empty.

## History

- 2026-12-06 · `tailor-new-project` · Scaffold Chronova and configure validation and release packaging.
