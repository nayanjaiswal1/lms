`dr/backups/` holds nightly archives `data-YYYYMMDDTHHMMSS.tar.gz`, each with a `.sha256` file next to it (`sha256sum` format). Last night's disk filled up and the newest archive is corrupt.

Write `/home/labuser/work/day-96/dr-restore.sh` (executable). Usage: `./dr-restore.sh BACKUP_DIR TARGET_DIR INCIDENT_TIME` where `INCIDENT_TIME` uses the same compact format (UTC):

- choose the **newest archive whose checksum verifies** and extract it into `TARGET_DIR` (create it);
- print three lines: `restored=<archive file name>`, `rpo_minutes=<whole minutes between that backup and the incident>`, `rto_seconds=<whole seconds the restore took>`;
- refuse (non-zero exit, target untouched) if `TARGET_DIR` already contains files; exit 1 with `no valid backup` and restore nothing when no archive verifies.
