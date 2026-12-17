# Chronova

## Business

Chronova helps people with locally stored photo and video collections organize them by capture time. The terminal interface is in English and targets collections of up to 10,000 media files per run. The project is open source under the MIT license. See the [media organization rules](skills/business/media-organization/SKILL.md).

## Platforms and environments

Chronova is an interactive terminal application. The user opens it with the bare `chronova` executable and navigates within the interface. Development and testing run locally. Production consists of stable binaries for Linux AMD64, macOS AMD64 and ARM64, and Windows AMD64.

## Stack

- [Go 1.27.5](decisions/0001-use-go.md) for development, builds and tests.
- [Bubble Tea 2.4.1](decisions/0002-use-bubble-tea.md) for the terminal event loop and rendering.
- `gofmt`, `go vet`, and the standard Go test runner for validation. OSV-Scanner 2.8.0 and Gitleaks 8.30.1 check dependencies and secrets.
- x/ansi 0.12.1 and x/term 0.2.2 handle terminal output and capabilities. x/sys 0.51.0 provides native system calls.

## Architecture

[One Go module and executable](decisions/0003-use-one-modular-executable.md). The command entry point owns startup and error reporting. The terminal model handles navigation and cancellation. Collection analysis, format detection, capture metadata, and media organization run locally in separate packages. The updater runs in the background and manages release files outside the collection.

## Delivery and repository

The public GitHub repository uses a solo workflow. Save on branches and open a PR to `main`. The [repository policy](../docs/repository.md) requires `verify` to confirm all four CI jobs succeeded, allows self-merge, blocks force pushes and deletion, and reserves release tags for the maintainer. Local Go checks and scans passed on macOS. All four targets packaged locally. Check the PR for current remote results.

GitHub Actions runs [CI](../.github/workflows/ci.yml). Stable tags trigger the [release workflow](../.github/workflows/release.yml), which verifies the release commit, builds the platform archives with license notices, and publishes SHA-256 checksums in GitHub Releases. The 1.0.0 release includes [one-command installers](../README.md#install) and automatic checks for stable releases. See the [publishing guide](../docs/deploy.md).

## Brand

See the [terminal design](design.md) and [accessibility guide](../ACCESSIBILITY.md).

The approved Chronova mark uses three ascending frames on a shared baseline. The wordmark uses custom vector lettering. The terminal uses its configured monospace typeface. The brand includes an [icon](../brand/chronova-icon.svg), logos for [light](../brand/chronova-logo-light.svg) and [dark](../brand/chronova-logo-dark.svg) backgrounds, and an [Open Graph image](../brand/chronova.png).

| Role | Color |
| --- | --- |
| Ink | `#14272D` |
| Panel | `#21393E` |
| Paper | `#F0F6F2` |
| Slate | `#587174` |
| Mint | `#82DFBE` |
| Amber | `#F4BC73` |

## Features

- [Media organization](features/media-organization.md) (2026-12-07) applies capture-ordered names, optional consolidation and duplicate removal, and individual recovery.
- [Folder analysis](features/folder-analysis.md) (2026-12-07) reports media, exact duplicates and nested folders without changing files.

## Pending

No inherited warnings or readability debt are recorded.

## History

- 2026-12-06 · `tailor-new-project` · Scaffold Chronova and configure validation and release packaging.
- 2026-12-07 · `tailor-add-feature` · Deliver read-only folder analysis and update the product presentation.
- 2026-12-07 · `tailor-add-feature` · Deliver media organization and recovery with one-command installation and automatic updates for 1.0.0.
- 2026-12-07 · `tailor-change-feature` · Correct Windows renaming and validate analyzed-folder identity against the analysis report.
- 2026-12-17 · `tailor-update-stack` · Update Go, terminal dependencies and OSV-Scanner. Record repository policy and feature verification.
- 2026-12-17 · `tailor-update-skills` · Refresh Go, Go style and Bubble Tea references.
