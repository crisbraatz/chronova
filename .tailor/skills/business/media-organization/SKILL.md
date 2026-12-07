---
name: chronova-media-organization
description: Apply Chronova's capture ordering, local processing, preview, duplicate, and folder consolidation rules.
license: MIT
---

# Chronova media organization

Chronova helps people organize photo and video collections across local folders. The user launches `chronova` and navigates an English-language terminal interface. The initial target is up to 10,000 media files per run. Organizing a collection does not require a network service.

## Glossary

- **Selected folder** is the directory chosen by the user. It defines the root of a collection and the destination for folder consolidation.
- **Capture time** is the timestamp that drives chronological order. Prefer embedded capture metadata and use the filesystem creation time when available as a fallback.
- **Analysis** is the read-only report for the selected folder. It counts photos, videos, extra identical copies, and subfolders that directly contain media.
- **Duplicate group** is a set of files with identical bytes. A group of N files contributes N minus one duplicate copies. When removal is confirmed, retain one verified copy.
- **Folder consolidation** moves the retained media in descendant folders into one chronological sequence in the selected folder.

## Business rules

- Analyze only after the user selects a folder and activates **Analyze selected folder**. Allow cancellation, and identify incomplete counts when parts of the collection cannot be read.
- Identify media from file content. Count only supported photo and video formats, and require evidence of a video stream when a container can also hold audio alone.
- Count a subfolder only if it directly contains media. Show its relative path and the physical distance to the deepest eligible descendant, including intermediate levels.
- Analysis leaves the collection unchanged. Require deliberate confirmation before changing files. Calculate sequence numbering at confirmation from the retained media count per folder or across the consolidated root. Preserve the original extensions, use the relative path to break capture-time ties, and place undated items last.
- Keep media in their current directories by default. Make duplicate removal and folder consolidation separate, opt-in decisions in the terminal interface.
- Confirm duplicate removal with a horizontal Yes or No choice, defaulting to No. Keep the first copy by original path and verify an identical retained file at its final path before deleting a duplicate.
- Preserve unrelated empty folders and folders containing other entries. Keep non-media files in place. After successful consolidation, remove only affected folders that became empty.
- Preserve occupied destinations and completed operations. Report each item that still needs attention with its original path, current path, and reason. Restore an individual staged item to its original folder. When its name is taken, add `-restored` before the extension and use a numbered variant if needed.
- Apply changes only to the directory identified during analysis. Preserve media without filename extensions and keep them extensionless after numbering.
- Process file contents and metadata on the user's computer.

## Terminal presentation

- Keep the product description on the main menu. Show paths inline with their labels. Separate page titles, content, and keyboard controls with blank lines when the terminal has room.
- Use plain table headings and notes. Put empty or incomplete states below the table header. Wrap keyboard shortcuts in brackets and use `[Tab] Switch tabs` in the report.
- Show the Chronova mark, title, percentage bar, and processed count during organization. Use tables for the summary and recovery details. Start recovery reasons with a capital letter and omit terminal periods.
- Place the update-ready message directly below the logo. Automatic update checks use the managed installation and leave collections untouched.
