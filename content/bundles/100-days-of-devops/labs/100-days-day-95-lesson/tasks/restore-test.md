A backup you have never restored is a hope. Write `/home/labuser/work/day-95/restore-test.sh` (executable): `./restore-test.sh [BACKUP_DIR]` (default: `backups/` next to the script) with `shop.dump` and `shop.manifest` in that directory. It must:

- restore the dump into a **scratch database** (never touching `shop`), then check every table in the manifest against the restored data (count and md5);
- print `RESTORE OK` and exit 0 if everything matches;
- print `RESTORE FAILED: <reason>` and exit 1 for anything wrong: missing files, a truncated or empty dump, a manifest that does not match;
- always drop the scratch database before exiting, success or not.

The check runs it against a good backup and against four broken ones, and also verifies that the live database was not changed and no scratch database is left.
