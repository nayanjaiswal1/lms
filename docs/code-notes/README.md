# Code notes

Design notes that used to be code comments. The code has no comments; the why lives here.

- One file per package or folder, mirroring the tree: `backend/internal/<pkg>.md`, `frontend/<dir>.md`
  (`frontend/_root.md` for top-level files).
- Inside a file: `## file`, then `### <the line of code the note sits above>`.
- `ponytail:` notes mark a deliberate simplification and name its ceiling. `/ponytail-debt` can harvest them here.
- Change the code, update or delete its note in the same PR. Feature-level behaviour belongs in the feature doc
  (`docs/<feature>.md`), not here.
