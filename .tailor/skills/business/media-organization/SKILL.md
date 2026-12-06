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
- **Preview** is the read-only plan for the current selection. It shows proposed renames, moves, duplicate removals, and known conflicts before any changes are applied.
- **Duplicate group** is a set of files with identical bytes. If duplicate removal is enabled, one copy remains and the preview identifies the copies proposed for removal.
- **Folder consolidation** moves the retained media in descendant folders into one chronological sequence in the selected folder.

## Business rules

- Analysis and preview leave the collection unchanged. Require deliberate confirmation before changing files.
- Keep media in their current directories by default. Make duplicate removal and folder consolidation separate, opt-in decisions in the terminal interface.
- Confirm duplicate removal with the user and verify an identical copy remains before deleting a duplicate.
- Preserve unrelated empty folders and folders containing other entries. After successful consolidation, remove only affected folders that became empty.
- Preserve occupied destinations. If applying a plan fails, report incomplete changes and what still needs attention.
- Process file contents and metadata on the user's computer.
