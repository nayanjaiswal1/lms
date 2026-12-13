---
kind: lesson
stable_key: 100-days/day-95/lesson
course: 100-days-of-devops
section: day-95-backup-restore
section_title: 'Day 95: Backup and restore'
section_position: 113
section_group: 'Block 10: Reliability and capstone (days 93 to 100)'
title: 'Day 95: Back up PostgreSQL and prove you can restore it'
estimated_minutes: 55
source:
  - original
---

Everyone has backups until the day they restore one. Today you take a PostgreSQL backup, recover from a realistic accident, and then automate the one habit that matters most: restoring the backup to prove it works. A PostgreSQL server is already running in `/home/labuser/work/day-95/`; `README.txt` lists how to connect.

## A backup you can trust

`pg_dump` writes a consistent snapshot of one database while it keeps running. Prefer the **custom format** (`-Fc`): it is compressed, `pg_restore -l` lists its contents, and `pg_restore` can restore selected tables. A plain SQL dump (`-Fp`) restores only by replaying everything.

```bash
pg_dump -Fc -f backups/shop.dump.tmp shop && mv backups/shop.dump.tmp backups/shop.dump
pg_restore -l backups/shop.dump | head
```

Make the file appear atomically (write a temporary name, then `mv`): a crash mid-dump must never leave a half written file under the real name. And record what the data looked like (row counts, a hash of the content) next to it, so that later you can tell whether a restored copy is complete. Two numbers define your plan: the **RPO** (how much data you can afford to lose, set by how often you back up) and the **RTO** (how long recovery may take).

[[lab-task:1]]

## Recover without destroying good data

Run `./oops.sh` to cause the accident. The backup is a picture of the past. Anything written after it exists only in the live database, so restoring the whole backup over the live database loses that work. Often the right move is narrower: restore the one damaged table.

```bash
pg_restore -d shop --data-only -t orders backups/shop.dump   # the table must be empty first
```

Or restore everything into a scratch database and copy the rows you need across with SQL. In a real incident you would first stop the writers, take a fresh dump of the damaged state for later analysis, and only then repair.

[[lab-task:2]]

## Prove it: the restore test

A backup that has never been restored is a hope. A restore test restores the latest backup somewhere harmless, checks it against what you recorded at backup time, and reports pass or fail. Run it on a schedule and alert on failure. It must be able to fail: test it against a truncated dump, an empty file, a missing manifest.

```bash
createdb restore_test_$$
pg_restore -d restore_test_$$ --exit-on-error backups/shop.dump
dropdb restore_test_$$
```

Always clean up the scratch database, even when the test fails, and never point the test at the live database. Keep copies of the backups off the machine they protect and test restoring from there too.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d95-q1", "type": "mcq",
    "prompt": "Backups run every night at 02:00 and the database is destroyed at 16:00. What is the worst case data loss, and what is that number called?",
    "options": [
      {"id": "a", "text": "About 14 hours of data: the recovery point objective (RPO) is set by the backup interval"},
      {"id": "b", "text": "Nothing: backups are continuous"},
      {"id": "c", "text": "About 14 hours: the recovery time objective (RTO)"},
      {"id": "d", "text": "One minute, the time pg_dump needs"}
    ],
    "correct": "a",
    "explanation": "Everything written since the last backup is lost, and that gap is the RPO. The RTO is a different number: how long the restore may take." },
  { "id": "d95-q2", "type": "mcq",
    "prompt": "Why restore into a scratch database instead of testing a backup by looking at its file size?",
    "options": [
      {"id": "a", "text": "Only a real restore proves the file is complete, readable and the data is intact"},
      {"id": "b", "text": "File sizes are not shown on Linux"},
      {"id": "c", "text": "A scratch database is faster than checking the size"},
      {"id": "d", "text": "Because pg_dump always produces empty files"}
    ],
    "correct": "a",
    "explanation": "A file can have a plausible size and still be truncated, corrupt or missing a table. A restore plus a comparison with recorded counts and hashes is the only real proof." }
] }
```
