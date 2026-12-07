<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/chronova-logo-dark.svg">
    <img src="brand/chronova-logo-light.svg" alt="Chronova" width="420">
  </picture>
</p>

<h1 align="center">Know what’s in your photo and video folders</h1>

<p align="center">
  <a href="https://github.com/crisbraatz/chronova/actions/workflows/ci.yml"><img src="https://github.com/crisbraatz/chronova/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status"></a>
  <a href="https://go.dev/dl/#go1.27.4"><img src="https://img.shields.io/badge/Go-1.27.4-007D9C" alt="Go 1.27.4"></a>
  <a href="#platforms-and-releases"><img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Linux%20%7C%20Windows-21393E" alt="macOS, Linux, and Windows"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-357358" alt="MIT license"></a>
</p>

**See what’s in a collection, where it lives, and how many exact copies it contains.** Chronova reads photos and videos across a folder tree and gives you a breakdown right in your terminal. Browse to a folder or paste its path, then choose **Analyze selected folder** when you’re ready.

- **Inventory a mixed collection.** See how many photos and videos you have and which formats they use, even when names have missing or misleading extensions.
- **Measure duplication.** Count byte-identical copies across folders, separately for photos and videos.
- **Understand the folder layout.** Find the subfolders that directly contain media and see how deeply the media folders are nested.

Analysis is local and read-only. Your files and folders stay in place.

## Run from source

Install [Go 1.27.4](https://go.dev/dl/#go1.27.4) and run from a checkout of this repository:

```sh
go run ./cmd/chronova
```

If you have the executable installed, open it by running `chronova` in an interactive terminal.

## Analyze a collection

1. Select **Change folder** to browse directories or choose **Enter or paste a path**. Confirm the folder and check its path on the main screen.
2. Choose **Analyze selected folder**. Press **Esc** during the scan to return to your folder selection.
3. Switch between the results with **Tab** or the left and right arrow keys. Use the up and down arrow keys to scroll long lists.

| Tab | What you see |
| --- | --- |
| **Summary** | Photo and video totals, duplicate copies by media type, and the number of subfolders with media. |
| **Formats** | File and duplicate counts for each recognized format. |
| **Folders** | Relative paths for subfolders that directly contain media, and the number of levels down to their deepest subfolder that also directly contains media. |

Three byte-identical files count as three media files and two duplicates. If Chronova cannot read part of the collection, the report marks the totals as incomplete.

## Supported media

Chronova identifies formats from their file structure. For video containers that can also hold audio, it looks for evidence of a video stream. Files outside the supported formats are excluded from the report.

| Media | Recognized formats |
| --- | --- |
| Photos | JPEG, PNG, GIF, WebP, AVIF, HEIC/HEIF, BMP, TIFF, JPEG XL (container files) |
| Camera RAW | DNG, CR2, CR3, RAF, ORF, RW2 |
| Videos | MP4, MOV, M4V, 3GP, AVI, MKV, WebM, MPEG-TS (including MTS and M2TS), WMV, FLV |

## Platforms and releases

The release workflow packages Chronova for macOS (Apple Silicon and Intel), Linux (x64), and Windows (x64). See [GitHub Releases](https://github.com/crisbraatz/chronova/releases) and the [publishing guide](docs/deploy.md) for archives and checksum verification.

## Project resources

| Resource | Where to go |
| --- | --- |
| Development and validation | [Contributing](CONTRIBUTING.md) |
| Questions and bug reports | [Support](SUPPORT.md) |
| Private vulnerability reports | [Security policy](SECURITY.md) |
| Community expectations | [Code of conduct](CODE_OF_CONDUCT.md) |
| Release notes | [Changelog](CHANGELOG.md) |

## License

[MIT](LICENSE)
