# Folder analysis

## Problem

People with photos and videos spread across folders need an inventory of their media, formats, duplicate copies, and folder layout before choosing how to organize them.

## Solution

Run a local, read-only scan of the selected folder tree. Identify supported formats by content and count duplicate copies only after checking that their bytes match. The report groups media by type and format and lists only subfolders that directly contain media. See the [supported format matrix](../../README.md#supported-media).

## Flow

1. Open `chronova`. Choose **Change folder** to browse directories or enter or paste a path.
2. Review the selected path and activate **Analyze selected folder**. Press **Esc** to cancel while the scan runs.
3. Review **Summary**, **Formats**, and **Folders**. Switch tabs and scroll with the keyboard. The results identify the analyzed folder and show analysis notes below the tables.

## Acceptance criteria

- Given a selected folder, when the user changes or confirms the path, then the terminal shows the selection and scan execution waits for **Analyze selected folder**.
- Given photo and video files, when the scan completes, then the report shows type and format totals and counts N minus one extra copies for a set of N identical files.
- Given nested directories, when results are shown, then only subfolders directly containing media appear. Each row shows the relative path and the physical depth to its deepest descendant containing media directly.
- Given canceled analysis, when the user returns to selection, then the selected folder remains available and stale results are discarded.
- Given read issues, when partial results are shown, then the report identifies the counts as incomplete. Analysis preserves input files and folders.

## Implementation and data

Terminal navigation is in `internal/terminal`, traversal and duplicate counting are in `internal/collection`, and format detection is in `internal/mediaformat`. Results remain in memory until the session ends.

## History

- 2026-12-07 · Added and approved the read-only folder analysis workflow.
