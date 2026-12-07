# Back up and recover a collection

Chronova organizes an existing folder tree by renaming files, optionally moving files to the selected root, and optionally removing exact duplicate copies. Keep a separate backup of the selected folder before applying changes.

## Before applying changes

1. Copy the whole selected folder to a separate backup location. Include subfolders and any other files you want to preserve.
2. Open a few photos and videos in the backup. Check that the folder structure and expected contents are present.
3. In Chronova, confirm that **Folder** points to the collection you intend to organize. Try the workflow on a small copy first.
4. Keep the backup until you have reviewed the result. Pause import, sync, and editing tools that might change the selected folder during the operation.

## Restore an individual item

Open an unresolved item from the operation summary. It shows the original path, the current path, and why processing stopped for that item. If Chronova left the file at a temporary path, use **Restore file** to move it back to its original folder. If the original name is occupied, Chronova adds `-restored` before the extension. If that name is also occupied, it tries `-restored-2`, then the next number. **Current path** shows where the file was restored, and **Reason** explains any name change. The action preserves occupied files and completed changes.

If restoration is still blocked, keep the file at its current location. Copy it or restore it from the backup to a free location, then check its contents before deleting any extra copies. If the terminal closes before you can record a temporary path, look within the selected folder tree for files or directories whose names start with `.chronova-stage-`. Compare their contents with the backup before changing them.

## Recover an entire collection

Keep the organized folder available for inspection. Restore the backup as a separate folder and verify it before replacing any files. Use the backup for deleted duplicates or for recovering the original folder layout after a completed operation.
