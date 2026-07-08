# Database is source of truth; disk mirrors a per-user file tree

## Context

We store file bytes on the local filesystem, mirroring each user's folder tree under
`data/files/<user>/…` for transparency and easy backup. But we also need durable share
links (the product's headline feature) that survive renames and moves. Path-based links
break on rename; therefore every File and Folder has a stable ID and a row in the
database, and the **database is authoritative** for the tree — the disk is a mirror.

## Decision

- Every File/Folder is a DB row with a stable ID; listings and share links resolve
  through the DB, never through disk paths.
- The on-disk tree under `data/files/<user>/…` mirrors the DB and is kept in sync.
- The **app is the primary writer**: during normal use, DB and disk change together
  through one code path.
- A **hash-based reconcile** runs automatically (on startup, on an interval, and
  on-demand) as a safety net. It walks each user's tree, checks size+mtime first and
  hashes only when those differ, and reconciles any drift into the DB. Chosen over a
  filesystem watcher, which is fragile at scale and on network filesystems.

## Considered options

- **ID-addressed blobs** (`data/blobs/ab/cd/<uuid>`, no human tree on disk): rejected —
  loses the human-readable, back-up-with-a-file-manager transparency the user wants.
- **Disk as source of truth** (list by reading directories): rejected — share links
  would break on rename/move unless we added a stable ID anyway, which recreates the DB.
- **Continuous filesystem-watch sync / drop-in inbox**: deferred — turns move-vs-delete
  detection and ID assignment into hard problems; replaced by an explicit hash-based scan.

## Consequences

- Renames/moves are instant DB operations; the disk mirror is updated in the same path.
- Two users can hold identically named files with no conflict (separate user roots).
- If someone edits the disk directly, the change is reconciled on the next automatic
  scan rather than reflected instantly.
