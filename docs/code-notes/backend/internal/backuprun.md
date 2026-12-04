# backend/internal/backuprun

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## backuprun.go

### `package`

Package backuprun reads the backup_runs log written by the backup and
restore-drill scripts (docs/backup-dr.md).

### `const KindBackup, KindDrill`

Kinds recorded in backup_runs.kind.

### `func LastSuccess`

LastSuccess returns when the newest successful run of kind finished, or nil
when none has ever been recorded.
