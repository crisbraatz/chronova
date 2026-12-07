<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="brand/chronova-logo-dark.svg">
    <img src="brand/chronova-logo-light.svg" alt="Chronova" width="420">
  </picture>
</p>

<h1 align="center">Organize your photos and videos by capture time</h1>

<p align="center">
  <a href="https://github.com/crisbraatz/chronova/releases"><img src="https://img.shields.io/github/v/release/crisbraatz/chronova" alt="GitHub release"></a>
  <a href="https://github.com/crisbraatz/chronova/actions/workflows/ci.yml"><img src="https://github.com/crisbraatz/chronova/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI status"></a>
  <a href="#install"><img src="https://img.shields.io/badge/platforms-macOS%20%7C%20Linux%20%7C%20Windows-21393E" alt="macOS, Linux, and Windows"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-357358" alt="MIT license"></a>
</p>

**Turn scattered photo and video folders into a chronological collection.** Chronova gives you an inventory before you make changes, then renames your media in capture order. Keep your folder structure or gather the collection into one folder. Remove byte-identical copies when you want to reclaim space.

Type `chronova` to open the interactive terminal interface. The app processes your collection locally.

## Install

### macOS and Linux

Run this command on Apple Silicon, Intel macOS or x64 Linux.

```sh
curl -fsSL https://raw.githubusercontent.com/crisbraatz/chronova/main/install.sh | sh
```

Open a new terminal and type `chronova`.

### Windows

Run this command in PowerShell on x64 Windows.

```powershell
irm https://raw.githubusercontent.com/crisbraatz/chronova/main/install.ps1 | iex
```

Type `chronova` to start.

### Automatic updates

Chronova checks GitHub for a new stable release in the background when you open the app, at most once every 24 hours. When an update is ready, a message below the logo asks you to close and reopen Chronova. If the check or download fails, you can keep using the installed version.

## Organize a collection

1. Open Chronova, choose **Change folder**, then browse or paste the folder path.
2. Choose **Analyze selected folder**. Review **Summary**, **Formats**, and **Folders** to see counts, file formats, exact duplicates, and subfolder depth.
3. Choose **Organize media**. Enable **Remove exact duplicates** or **Move media to the selected folder** as needed. To renumber within each existing folder, leave both options off.
4. Check your backup before choosing **Apply changes**. If duplicate removal is enabled, use the left or right arrow key to select **Yes** to confirm permanent deletion. **No** is selected by default.
5. Watch the progress bar and review the operation summary. If an item needs attention, open its details to see its original and current paths.

Numbering uses the final number of retained items. A folder with 89 files becomes `01` through `89`. A collection consolidated into one folder with 6,789 files becomes `0001` through `6789`. Chronova preserves each file's original extension. It uses supported embedded capture dates, falls back to the file's creation date when available, and places undated files last.

Analysis leaves the collection in place. Organization preserves other files and existing destinations. If one item fails, completed changes stay in place. See [backup and recovery](docs/recovery.md) for how to restore unresolved items or recover the original collection.

## Supported media

Chronova identifies formats from file content and checks for video streams in containers that can also hold audio. Duplicate counts represent extra byte-identical copies. Three identical files count as three media files and two duplicates.

| Media | Recognized formats |
| --- | --- |
| Photos | JPEG, PNG, GIF, WebP, AVIF, HEIC/HEIF, BMP, TIFF, JPEG XL (container files) |
| Camera RAW | DNG, CR2, CR3, RAF, ORF, RW2 |
| Videos | MP4, MOV, M4V, 3GP, AVI, MKV, WebM, MPEG-TS (including MTS and M2TS), WMV, FLV |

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
