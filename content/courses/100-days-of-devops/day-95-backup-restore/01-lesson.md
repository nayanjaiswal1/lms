---
kind: lesson
id_key: 100-days/day-95/lesson
course: 100-days-of-devops
section: day-95-backup-restore
section_title: "Day 95: Backup and restore"
section_position: 113
title: "Day 95: Back up PostgreSQL and prove you can restore it"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sre:1
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-95
    export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495
    mkdir -p "$D/backups" "$D/sock" "$D/.orig"
    # One PostgreSQL server in the student's own directory, on a unix socket, no root needed.
    if [ ! -f "$D/pg/PG_VERSION" ]; then
      initdb -D "$D/pg" -U labuser --auth=trust -E UTF8 --locale=C.UTF-8 >/dev/null
      cat >> "$D/pg/postgresql.conf" <<CFG
    port = 5495
    listen_addresses = ''
    unix_socket_directories = '$D/sock'
    fsync = off
    shared_buffers = 32MB
    max_connections = 20
    CFG
    fi
    pg_ctl -D "$D/pg" status >/dev/null 2>&1 || pg_ctl -D "$D/pg" -l "$D/pg.log" -w -t 30 start >/dev/null
    if ! psql -d postgres -Atc "select 1 from pg_database where datname='shop'" | grep -q 1; then
      createdb shop
      psql -d shop -v ON_ERROR_STOP=1 -q <<'SQL'
    create table customers (id int primary key, name text not null, email text not null);
    insert into customers select g, 'customer ' || g, 'c' || g || '@example.com' from generate_series(1, 200) g;
    create table orders (id int primary key, customer_id int not null references customers(id), total numeric(10,2) not null, status text not null);
    insert into orders select g, 1 + (g * 7) % 200, ((g * 37) % 50000) / 100.0 + 1, (array['new','paid','shipped'])[1 + g % 3] from generate_series(1, 3000) g;
    SQL
      for t in orders customers; do
        psql -d shop -Atc "select count(*) || ' ' || md5(string_agg(t::text, '|' order by id)) from $t t" > "$D/.orig/$t.sum"
      done
    fi
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/oops.sh" <<'EOF2'
    #!/bin/bash
    # Simulates a bad afternoon: business goes on after the backup, then somebody deletes the wrong rows.
    D=$(dirname "$(readlink -f "$0")"); export PGHOST=$D/sock PGPORT=5495
    [ -s "$D/backups/shop.dump" ] || { echo "No backup in backups/shop.dump. Take a backup first, then run oops.sh."; exit 1; }
    psql -d shop -v ON_ERROR_STOP=1 -q <<'SQL'
    insert into customers select g, 'customer ' || g, 'c' || g || '@example.com' from generate_series(201, 205) g on conflict (id) do nothing;
    delete from orders where total > 100;
    SQL
    touch "$D/.oops-ran"
    echo "Oops: orders now has $(psql -d shop -Atc 'select count(*) from orders') rows (it had 3000) and 5 new customers signed up after the backup."
    EOF2
      chmod +x "$D/oops.sh"
      cat > "$D/README.txt" <<'EOF2'
    Day 95: a PostgreSQL server runs in this directory (socket in ./sock, port 5495, database "shop").
    Connect with:  export PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop  and then  psql
    If it is not running:  pg_ctl -D pg -l pg.log start
    oops.sh is the accident, run it only when your backup exists.
    EOF2
      grep -q 'day-95/sock' /home/labuser/.bashrc 2>/dev/null || echo 'export PGHOST=/home/labuser/work/day-95/sock PGPORT=5495 PGDATABASE=shop  # day 95' >> /home/labuser/.bashrc
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: backup
    title: Write the backup script
    points: 25
    is_stateful: true
    description: |
      A PostgreSQL server runs inside `/home/labuser/work/day-95/` (see `README.txt` for the connection variables). The database `shop` holds `customers` and `orders`.

      Write `/home/labuser/work/day-95/backup.sh` (executable). Each run, relative to the script's own directory, it must:

      1. write a **custom format** dump of `shop` to `backups/shop.dump` (write to a temporary name and `mv` it, so a crash never leaves a half written dump under the real name);
      2. write `backups/shop.manifest` with exactly two lines, one per table, `TABLE COUNT MD5`, where MD5 is `select md5(string_agg(t::text, '|' order by id)) from TABLE t`:

      ```
      orders 3000 <md5>
      customers 200 <md5>
      ```

      Run it once yourself so that `backups/shop.dump` exists. The check runs your script itself from a copy, restores the dump into a scratch database and compares it with the manifest and with the original data.
    verification_script: |
      D=/home/labuser/work/day-95
      export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495 PGDATABASE=shop
      pg_isready -q || { echo "PostgreSQL is not running: start it with: pg_ctl -D $D/pg -l $D/pg.log start"; exit 1; }
      sum() { psql -d "$1" -Atc "select '$2 ' || count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $2 t"; }
      T=$(mktemp -d); trap 'dropdb --if-exists v95_t1 >/dev/null 2>&1; rm -rf "$T"' EXIT
      [ -s "$D/backups/shop.dump" ] || { echo "run ./backup.sh once in this directory so that backups/shop.dump exists"; exit 1; }
      [ -x "$D/backup.sh" ] || { echo "backup.sh is missing or not executable"; exit 1; }
      cp "$D/backup.sh" "$T/"
      (cd "$T" && ./backup.sh >/dev/null 2>&1) || { echo "backup.sh failed"; exit 1; }
      [ -s "$T/backups/shop.dump" ] || { echo "backup.sh must write backups/shop.dump next to itself"; exit 1; }
      pg_restore -l "$T/backups/shop.dump" >/dev/null 2>&1 || { echo "backups/shop.dump is not a custom format dump (pg_dump -Fc)"; exit 1; }
      [ -s "$T/backups/shop.manifest" ] || { echo "backup.sh must also write backups/shop.manifest"; exit 1; }
      dropdb --if-exists v95_t1 >/dev/null 2>&1; createdb v95_t1
      pg_restore -d v95_t1 --exit-on-error "$T/backups/shop.dump" >/dev/null 2>&1 || { echo "the dump does not restore cleanly"; exit 1; }
      for t in orders customers; do
        got=$(sum v95_t1 $t); want="$t $(cat "$D/.orig/$t.sum")"
        [ "$got" = "$want" ] || { echo "the dump of $t is not the healthy data (expected '$want', restored '$got'): take the backup before oops.sh runs"; exit 1; }
        grep -qx "$want" "$T/backups/shop.manifest" || { echo "shop.manifest has no line '$t <count> <md5>' that matches the data"; exit 1; }
      done
      [ "$(wc -l < "$T/backups/shop.manifest")" = 2 ] || { echo "shop.manifest must have exactly two lines, one per table"; exit 1; }
    hint_context: |
      Hint 1: `pg_dump -Fc -f FILE shop` writes the custom format. The connection comes from the `PGHOST`, `PGPORT` and `PGDATABASE` variables, so no password or host is needed.
      Hint 2: Get the manifest line from SQL: `psql -Atc "select 'orders ' || count(*) || ' ' || md5(string_agg(t::text, '|' order by id)) from orders t"`.
      Hint 3: `cd "$(dirname "$(readlink -f "$0")")"` makes the script work from any directory. Dump to `backups/shop.dump.tmp`, then `mv` it over `backups/shop.dump`.
    explanation_context: |
      A backup is only useful if it is complete, consistent and recent, and you can tell. The custom format (`-Fc`) is compressed, can be restored table by table, and is verified by `pg_restore -l`; a plain SQL dump cannot be restored selectively. Writing under a temporary name and renaming makes the dump atomic. The manifest records what the data looked like at backup time (row counts and a content hash), which is what lets a later restore test prove the backup is intact without comparing against a live database that keeps changing.
    solution_script: |
      cd /home/labuser/work/day-95
      export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop
      cat > backup.sh <<'EOF2'
      #!/bin/bash
      set -euo pipefail
      cd "$(dirname "$(readlink -f "$0")")"; mkdir -p backups
      export PGDATABASE=${PGDATABASE:-shop}
      pg_dump -Fc -f backups/shop.dump.tmp "$PGDATABASE" && mv backups/shop.dump.tmp backups/shop.dump
      : > backups/shop.manifest.tmp
      for t in orders customers; do
        psql -Atc "select '$t ' || count(*) || ' ' || md5(string_agg(t::text, '|' order by id)) from $t t" >> backups/shop.manifest.tmp
      done
      mv backups/shop.manifest.tmp backups/shop.manifest
      EOF2
      chmod +x backup.sh
      ./backup.sh
  - id_key: recover
    title: Recover only the damaged table
    points: 25
    is_stateful: true
    description: |
      Now the accident. Run `./oops.sh`: after your backup, 5 new customers sign up, and then somebody runs a `DELETE` that removes most of the `orders` rows (it only runs once a backup exists).

      Bring `orders` back to exactly its original content **without losing the 5 customers who signed up after the backup**. That rules out restoring the whole database over the live one: restore only the table `orders` from `backups/shop.dump`.
    verification_script: |
      D=/home/labuser/work/day-95
      export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495 PGDATABASE=shop
      pg_isready -q || { echo "PostgreSQL is not running: start it with: pg_ctl -D $D/pg -l $D/pg.log start"; exit 1; }
      sum() { psql -d "$1" -Atc "select '$2 ' || count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $2 t"; }
      [ -e "$D/.oops-ran" ] || { echo "run ./oops.sh (after your backup exists) so there is something to recover from"; exit 1; }
      got=$(sum shop orders); want="orders $(cat "$D/.orig/orders.sum")"
      [ "$got" = "$want" ] || { echo "orders is not back to its original content (expected '$want', found '$got')"; exit 1; }
      n=$(psql -d shop -Atc "select count(*) from customers")
      [ "$n" = 205 ] || { echo "customers has $n rows, expected 205: the 5 customers who signed up after the backup must survive (restore only orders)"; exit 1; }
      first=$(psql -d shop -Atc "select count(*) || ' ' || md5(string_agg(t::text, '|' order by id)) from customers t where id <= 200")
      orig=$(sed 's/^[0-9]* //' "$D/.orig/customers.sum")
      [ "${first#* }" = "$orig" ] || { echo "the first 200 customers changed"; exit 1; }
    hint_context: |
      Hint 1: `pg_restore` can restore a single table with `-t orders`, and just its rows with `--data-only` (the table itself still exists).
      Hint 2: The damaged table still has rows, so empty it first (`truncate orders`) or the restore will fail on duplicate keys. Connect with `-d shop`.
      Hint 3: `psql -c 'truncate orders'` then `pg_restore -d shop --data-only -t orders backups/shop.dump`.
    explanation_context: |
      A restore is a surgical operation, not a time machine. Everything that happened after the backup (new customers here) exists only in the live database, so overwriting it all throws that work away; this is the difference between your recovery point (the backup time) and what is still recoverable from the live system. Restoring one table, or restoring into a scratch database and copying rows back, keeps the good changes. The check compares a content hash of `orders` with the original and counts the surviving customers.
    solution_script: |
      cd /home/labuser/work/day-95
      export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop
      ./oops.sh >/dev/null
      psql -q -c 'truncate orders'
      pg_restore -d shop --data-only -t orders backups/shop.dump
  - id_key: restore-test
    title: Automate the restore test
    points: 25
    is_stateful: true
    description: |
      A backup you have never restored is a hope. Write `/home/labuser/work/day-95/restore-test.sh` (executable): `./restore-test.sh [BACKUP_DIR]` (default: `backups/` next to the script) with `shop.dump` and `shop.manifest` in that directory. It must:

      - restore the dump into a **scratch database** (never touching `shop`), then check every table in the manifest against the restored data (count and md5);
      - print `RESTORE OK` and exit 0 if everything matches;
      - print `RESTORE FAILED: <reason>` and exit 1 for anything wrong: missing files, a truncated or empty dump, a manifest that does not match;
      - always drop the scratch database before exiting, success or not.

      The check runs it against a good backup and against four broken ones, and also verifies that the live database was not changed and no scratch database is left.
    verification_script: |
      D=/home/labuser/work/day-95
      export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$D/sock PGPORT=5495 PGDATABASE=shop
      pg_isready -q || { echo "PostgreSQL is not running: start it with: pg_ctl -D $D/pg -l $D/pg.log start"; exit 1; }
      sum() { psql -d "$1" -Atc "select '$2 ' || count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $2 t"; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      [ -x "$D/restore-test.sh" ] || { echo "restore-test.sh is missing or not executable"; exit 1; }
      cp "$D/restore-test.sh" "$T/"
      mk() { mkdir -p "$1"; pg_dump -Fc -f "$1/shop.dump" shop; : > "$1/shop.manifest"; for t in orders customers; do sum shop $t >> "$1/shop.manifest"; done; }
      mk "$T/good"
      live_before=$(sum shop orders)
      (cd "$T" && ./restore-test.sh good) >"$T/out" 2>&1 || { echo "a good backup must pass: ./restore-test.sh <dir> exits 0 (output: $(tail -n1 "$T/out"))"; exit 1; }
      grep -q 'RESTORE OK' "$T/out" || { echo "print RESTORE OK when the test passes"; exit 1; }
      cp -r "$T/good" "$T/trunc"; head -c $(( $(stat -c%s "$T/good/shop.dump") / 2 )) "$T/good/shop.dump" > "$T/trunc/shop.dump"
      cp -r "$T/good" "$T/tamper"; sed -i '1s/ [0-9]* / 1 /' "$T/tamper/shop.manifest"
      cp -r "$T/good" "$T/empty"; : > "$T/empty/shop.dump"
      cp -r "$T/good" "$T/nomanifest"; rm "$T/nomanifest/shop.manifest"
      for bad in trunc tamper empty nomanifest; do
        (cd "$T" && ./restore-test.sh "$bad") >"$T/out" 2>&1 && { echo "a broken backup ($bad) must fail the restore test with a non-zero exit"; exit 1; }
        grep -q 'RESTORE FAILED' "$T/out" || { echo "print RESTORE FAILED for a broken backup ($bad)"; exit 1; }
      done
      [ "$(sum shop orders)" = "$live_before" ] || { echo "the restore test changed the live database"; exit 1; }
      left=$(psql -d postgres -Atc "select count(*) from pg_database where datname not in ('postgres','template0','template1','shop')")
      [ "$left" = 0 ] || { echo "the restore test left a scratch database behind: drop it when done"; exit 1; }
    hint_context: |
      Hint 1: `createdb`, `pg_restore -d SCRATCH --exit-on-error FILE` and `dropdb`. Use a unique name such as `restore_test_$$`.
      Hint 2: `trap 'dropdb --if-exists "$scratch"' EXIT` guarantees the cleanup on every exit path. Read the manifest with `while read -r table count md5; do ... done < manifest`.
      Hint 3: Compute `count || ' ' || md5(...)` in the scratch database with the same SQL as in `backup.sh` and compare it with `"$count $md5"`.
    explanation_context: |
      The only proof that a backup works is a restore, so make it a routine: restore into a scratch place, compare against something recorded at backup time, and fail loudly. The cases matter: a truncated file, an empty file and a missing manifest happen in real life (full disk, interrupted copy, a rotation job deleting the wrong file). A test that only passes is useless, which is why the check feeds it broken backups too. Run this on a schedule and alert when it fails: the day you need the backup is the wrong day to discover it is bad.
    solution_script: |
      cd /home/labuser/work/day-95
      export PATH=/usr/lib/postgresql/16/bin:$PATH PGHOST=$PWD/sock PGPORT=5495 PGDATABASE=shop
      cat > restore-test.sh <<'EOF2'
      #!/bin/bash
      # usage: restore-test.sh [BACKUP_DIR]   restores the dump into a scratch database and checks it against the manifest
      dir=${1:-$(dirname "$(readlink -f "$0")")/backups}; scratch=restore_test_$$
      fail() { echo "RESTORE FAILED: $1"; exit 1; }
      cleanup() { dropdb --if-exists "$scratch" >/dev/null 2>&1; }
      trap cleanup EXIT
      [ -s "$dir/shop.dump" ] || fail "no dump"
      [ -s "$dir/shop.manifest" ] || fail "no manifest"
      createdb "$scratch" 2>/dev/null || fail "cannot create the scratch database"
      pg_restore -d "$scratch" --exit-on-error "$dir/shop.dump" >/dev/null 2>&1 || fail "pg_restore reported errors"
      while read -r table count md5; do
        got=$(psql -d "$scratch" -Atc "select count(*) || ' ' || coalesce(md5(string_agg(t::text, '|' order by id)), '') from $table t" 2>/dev/null) || fail "table $table is missing"
        [ "$got" = "$count $md5" ] || fail "table $table differs from the manifest"
      done < "$dir/shop.manifest"
      echo "RESTORE OK"
      EOF2
      chmod +x restore-test.sh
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
