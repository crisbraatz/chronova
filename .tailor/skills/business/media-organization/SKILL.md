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
- **Duplicate group** is a set of files with identical bytes. A group of N files contributes N minus one duplicate copies. In the future removal workflow, retain one verified copy.
- **Folder consolidation** moves the retained media in descendant folders into one chronological sequence in the selected folder.

## Business rules

- Analyze only after the user selects a folder and activates **Analyze selected folder**. Allow cancellation, and identify incomplete counts when parts of the collection cannot be read.
- Identify media from file content. Count only supported photo and video formats, and require evidence of a video stream when a container can also hold audio alone.
- Count a subfolder only if it directly contains media. Show its relative path and the physical distance to the deepest eligible descendant, including intermediate levels.
- Analysis leaves the collection unchanged. In the future execution workflow, require deliberate confirmation before changing files. Calculate sequence numbering at confirmation from the retained media count per folder or across the consolidated root.
- Keep media in their current directories by default. Make duplicate removal and folder consolidation separate, opt-in decisions in the terminal interface.
- Confirm duplicate removal with the user and verify an identical copy remains before deleting a duplicate.
- Preserve unrelated empty folders and folders containing other entries. Keep non-media files in place. After successful consolidation, remove only affected folders that became empty.
- Preserve occupied destinations. If applying a plan fails, report incomplete changes and what still needs attention.
- Process file contents and metadata on the user's computer.
