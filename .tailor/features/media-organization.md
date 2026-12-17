# Media organization

## Problem

People with local photo and video collections want consistent names in capture order. They also need to preserve their folder layout or consolidate their media, optionally remove exact copies, and recover an individual file if an operation stops partway.

## Solution

Chronova organizes supported media in place with chronological numbering. Folder consolidation and exact duplicate removal are independent options and start disabled. Analysis is read-only, and Chronova calculates numbering when the user confirms execution.

## Flow

1. Select a folder and choose **Analyze selected folder**. Use **Summary**, **Formats**, and **Folders** to review the selection.
2. Use **Organize media** in the report footer. Choose whether to consolidate folders or remove exact duplicates.
3. Choose **Apply changes**. If duplicate removal is enabled, use the arrow keys to select **Yes** or **No**. **No** is selected by default.
4. Follow the percentage bar and processed count. Review the final counts for renames, moves, removed duplicate copies, and removed empty folders.
5. Open an item that needs review to see its original path, current path, and reason. Use **Restore file** on a staged item to return it to its original folder.

## Acceptance criteria

- AC-1 Given an analysis, when the user opens its report, then no files change and no numbered filename preview is shown.
- AC-2 Given confirmed execution, when Chronova plans its names, then Chronova sorts by embedded capture time or filesystem creation time when available, and undated files sort last. Ties use the original relative path. Numbering starts at one, uses the digit width of the retained per-scope count, and preserves each extension.
- AC-3 Given consolidation is off, when Chronova applies the plan, then each media folder gets its own sequence. Given consolidation is on, the selected root gets one sequence and only affected folders that become empty can be removed. Non-media content and unrelated empty folders remain in place.
- AC-4 Given exact duplicate removal is confirmed, when a copy is eligible for deletion, then Chronova keeps the first copy by original path and verifies that the retained file at its final path still matches before deleting any copy.
- AC-5 Given an occupied destination or another item-level error, when the operation proceeds, then Chronova preserves occupied files, keeps completed changes, and reports remaining items individually.
- AC-6 Given a staged file, when the user restores it to an occupied original name, then Chronova tries `-restored` before the extension, followed by numbered variants as needed. Details show the resulting path and reason. If restoration is unavailable, details retain the last known path.
- AC-7 Given a stable installation from either installer, when the user opens `chronova`, then it checks for a stable update in the background at most once every 24 hours. It verifies the archive checksum before activation, keeps the current release if an update fails, and displays the reopen message immediately below the logo when a new release is ready.

## Verification ledger

| Criterion | Method | Evidence | Verdict |
| --- | --- | --- | --- |
| AC-1 | automated | `TestOrganizationOptionsAndDuplicateConfirmation`, `TestReportFitsAndKeepsPartialResultsVisible` | passed |
| AC-2 | automated | `TestCyclePreservesIdentityAndDates`, `TestNumberingUsesRetainedCountInEachScope`, `TestReadFallsBackToCreationOnly` | passed |
| AC-3 | automated | `TestConsolidationOnlyRemovesAffectedMediaFolders`, `TestNumberingUsesRetainedCountInEachScope` | passed |
| AC-4 | automated | `TestConflictsAndDuplicateReverification` | passed |
| AC-5 | automated | `TestConflictsAndDuplicateReverification`, `TestProgressViewAndPerItemDetails` | passed |
| AC-6 | automated | `TestRestoreOnlyOneStagedFile`, `TestProgressViewAndPerItemDetails` | passed |
| AC-7 | automated | `TestCheckStagesVerifiedReleaseAndThrottlesFailures`, `TestUpdateNoticeAppearsDirectlyBelowLogo` | passed |
| AC-7 | human | Run both installers and reopen after a stable update on each supported OS. | pending |

## Implementation and data

`internal/terminal` owns navigation, confirmation, progress, and item details. `internal/collection` identifies eligible files and exact duplicates. `internal/capturetime` reads capture timestamps, and `internal/organize` applies the plan and restores staged items using root-scoped operations. Media content and metadata stay on the device. See the [backup and recovery guide](../../docs/recovery.md).

`install.sh` and `install.ps1` install the launcher and a versioned binary for the current user. `internal/update` downloads releases from GitHub into the managed installation. It stores the last update attempt and active release locally, and they are independent of any selected collection.

## History

- 2026-12-07 · Added and approved the organization and recovery workflow. Prepared one-command installation and background updates for Chronova 1.0.0.
- 2026-12-07 · Corrected Windows renaming of extensionless media and verified that organization rejects a replacement for the analyzed folder.
