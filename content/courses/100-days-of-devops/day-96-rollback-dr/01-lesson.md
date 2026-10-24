---
kind: lesson
id_key: 100-days/day-96/lesson
course: 100-days-of-devops
section: day-96-rollback-dr
section_title: "Day 96: Rollback and DR runbooks"
section_position: 115
title: "Day 96: Roll back safely and rehearse disaster recovery"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-sre:1
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-96
    mkdir -p "$D/.orig"
    if [ ! -e "$D/.seeded" ]; then
      cat > "$D/health.sh" <<'EOF2'
    #!/bin/bash
    # usage: health.sh RELEASE_DIR   exit 0 when the release reports itself healthy
    [ "$(cat "$1/STATUS" 2>/dev/null)" = healthy ]
    EOF2
      chmod +x "$D/health.sh"; cp "$D/health.sh" "$D/.orig/health.sh"
      # a release tree to practise on: v1.3 is live and broken, v1.2 is broken too, v1.1 is the one to go back to
      for r in v1.0:healthy v1.1:healthy v1.2:broken v1.3:broken; do mkdir -p "$D/app/releases/${r%%:*}"; echo "${r#*:}" > "$D/app/releases/${r%%:*}/STATUS"; done
      ln -sfn releases/v1.3 "$D/app/current"
      # nightly backups, the newest one is corrupt (the disk filled up while it was written)
      mkdir -p "$D/dr/backups" "$D/dr/src"
      cd "$D/dr/backups"
      for ts in 20260302T020000 20260303T020000 20260304T020000 20260305T020000; do
        rm -rf ../src/*; mkdir -p ../src/db; echo "rows as of $ts" > ../src/db/state.txt; echo "$ts" > ../src/VERSION
        tar -czf "data-$ts.tar.gz" -C ../src . ; sha256sum "data-$ts.tar.gz" > "data-$ts.tar.gz.sha256"
      done
      head -c 40 /dev/urandom >> data-20260305T020000.tar.gz
      rm -rf ../src
      cat > "$D/README.txt" <<'EOF2'
    Day 96: rollback and disaster recovery.
      app/releases/*/STATUS   each release says healthy or broken, app/current points at the live one
      health.sh RELEASE_DIR   exits 0 for a healthy release
      dr/backups/             nightly archives data-<YYYYMMDDTHHMMSS>.tar.gz with a .sha256 file each
    You write rollback.sh and dr-restore.sh here.
    EOF2
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: rollback
    title: Script a safe rollback
    points: 25
    is_stateful: true
    description: |
      In `/home/labuser/work/day-96/app/` every directory under `releases/` is a release, and `current` is a symlink to the live one. `./health.sh RELEASE_DIR` exits 0 when a release is healthy.

      Write `/home/labuser/work/day-96/rollback.sh` (executable). Usage: `./rollback.sh [ROOT]` (default `./app`, run from the script's directory):

      - find the **newest release older than the current one** that passes `health.sh` (releases are ordered by version: `v1.10` is newer than `v1.9`) and switch `current` to it **atomically** (never remove the link first, never leave a moment without a valid `current`);
      - print `rolled back OLD -> NEW` and exit 0;
      - if there is no healthy older release, change nothing, print a message to stderr and exit 1;
      - never roll forward, never delete a release, leave no temporary files in `ROOT`.
    verification_script: |
      cd /home/labuser/work/day-96 || exit 1
      [ -x rollback.sh ] || { echo "rollback.sh is missing or not executable"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cp rollback.sh "$T/"; cp .orig/health.sh "$T/health.sh"
      mk() { # mk ROOT CURRENT name:status...
        local root=$1 cur=$2; shift 2
        mkdir -p "$root/releases"
        for s in "$@"; do mkdir -p "$root/releases/${s%%:*}"; echo "${s#*:}" > "$root/releases/${s%%:*}/STATUS"; done
        ln -sfn "releases/$cur" "$root/current"
      }
      run() { (cd "$T" && ./rollback.sh "$1" 2>&1); }
      want() { # want ROOT expected-current expected-exit
        local out rc; out=$(run "$1"); rc=$?
        [ "$rc" = "$3" ] || { echo "$4: expected exit $3, got $rc ($out)"; exit 1; }
        [ "$(basename "$(readlink "$1/current")")" = "$2" ] || { echo "$4: current points at $(readlink "$1/current"), expected releases/$2"; exit 1; }
        [ -d "$1/current/" ] || { echo "$4: current is a dangling link"; exit 1; }
      }
      mk "$T/a" v2.0 v1.2:healthy v1.9:healthy v1.10:healthy v2.0:broken
      want "$T/a" v1.10 0 "newest healthy older release (v1.10 is newer than v1.9: use version order)"
      ln -sfn releases/v2.0 "$T/a/current"
      run "$T/a" | grep -q "rolled back v2.0 -> v1.10" || { echo "print: rolled back OLD -> NEW (for example: rolled back v2.0 -> v1.10)"; exit 1; }
      [ "$(ls "$T/a" | sort | tr '\n' ' ')" = "current releases " ] || { echo "rollback.sh left extra files in the release root: $(ls "$T/a" | tr '\n' ' ')"; exit 1; }
      [ "$(ls "$T/a/releases" | wc -l)" = 4 ] || { echo "rollback.sh must never delete releases"; exit 1; }
      mk "$T/b" v2.0 v1.2:healthy v1.9:broken v1.10:broken v2.0:broken
      want "$T/b" v1.2 0 "skip broken releases"
      mk "$T/c" v2.0 v1.2:broken v1.9:broken v1.10:broken v2.0:broken
      want "$T/c" v2.0 1 "no healthy release: leave current alone and exit 1"
      mk "$T/d" v1.2 v1.2:healthy v1.9:healthy v2.0:healthy
      want "$T/d" v1.2 1 "oldest release has nothing to go back to"
      mk "$T/e" v1.9 v1.2:healthy v1.9:healthy v1.10:healthy v2.0:healthy
      want "$T/e" v1.2 0 "only older releases count (never roll forward)"
    hint_context: |
      Hint 1: `ls releases | sort -V -r` lists releases newest first in version order (a plain `sort` puts `v1.10` before `v1.2`). Skip entries until you have passed the current one.
      Hint 2: Test each candidate with `"$here/health.sh" "$root/releases/$r"` where `here` is the directory of the script, and take the first that passes.
      Hint 3: Atomic switch: `ln -sfn releases/NEW "$root/current.tmp" && mv -T "$root/current.tmp" "$root/current"`. `mv` of a symlink is a single `rename`, so readers always see either the old or the new target.
    explanation_context: |
      A rollback is the most frequently needed and least rehearsed procedure. Three details decide whether it works under stress: pick a target that is actually healthy (the previous release may be broken too), use version order rather than text order, and switch atomically so no request sees a missing or half written path. The unconditional `ln -sfn` on the live link works in practice but is not atomic on every system; creating a temporary link and renaming it over `current` is. The check builds several release trees, including a broken previous release, no healthy release, the oldest release and a middle release, and expects the correct result in each.
    solution_script: |
      cd /home/labuser/work/day-96
      cat > rollback.sh <<'EOF2'
      #!/bin/bash
      here=$(dirname "$(readlink -f "$0")"); root=${1:-./app}
      cur=$(basename "$(readlink "$root/current")") || exit 1
      target=; seen=0
      while read -r r; do
        [ "$r" = "$cur" ] && { seen=1; continue; }
        [ "$seen" = 1 ] && "$here/health.sh" "$root/releases/$r" && { target=$r; break; }
      done < <(ls "$root/releases" | sort -V -r)
      [ -n "$target" ] || { echo "no healthy older release to roll back to" >&2; exit 1; }
      ln -sfn "releases/$target" "$root/current.tmp" && mv -T "$root/current.tmp" "$root/current"
      echo "rolled back $cur -> $target"
      EOF2
      chmod +x rollback.sh
  - id_key: dr-restore
    title: Script a disaster recovery restore
    points: 25
    is_stateful: true
    description: |
      `dr/backups/` holds nightly archives `data-YYYYMMDDTHHMMSS.tar.gz`, each with a `.sha256` file next to it (`sha256sum` format). Last night's disk filled up and the newest archive is corrupt.

      Write `/home/labuser/work/day-96/dr-restore.sh` (executable). Usage: `./dr-restore.sh BACKUP_DIR TARGET_DIR INCIDENT_TIME` where `INCIDENT_TIME` uses the same compact format (UTC):

      - choose the **newest archive whose checksum verifies** and extract it into `TARGET_DIR` (create it);
      - print three lines: `restored=<archive file name>`, `rpo_minutes=<whole minutes between that backup and the incident>`, `rto_seconds=<whole seconds the restore took>`;
      - refuse (non-zero exit, target untouched) if `TARGET_DIR` already contains files; exit 1 with `no valid backup` and restore nothing when no archive verifies.
    verification_script: |
      cd /home/labuser/work/day-96 || exit 1
      [ -x dr-restore.sh ] || { echo "dr-restore.sh is missing or not executable"; exit 1; }
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cp dr-restore.sh "$T/"
      mkb() { # mkb DIR ts... : creates archives with different content and sha256 files
        local d=$1; shift; mkdir -p "$d" "$T/src"
        for ts in "$@"; do rm -rf "$T/src"; mkdir -p "$T/src/db"; echo "state of $ts" > "$T/src/db/rows.txt"; echo "$ts" > "$T/src/VERSION"
          tar -czf "$d/data-$ts.tar.gz" -C "$T/src" .; (cd "$d" && sha256sum "data-$ts.tar.gz" > "data-$ts.tar.gz.sha256"); done
      }
      mkb "$T/b1" 20260302T020000 20260303T020000 20260304T020000 20260305T020000
      printf 'x' >> "$T/b1/data-20260305T020000.tar.gz"
      out=$(cd "$T" && ./dr-restore.sh b1 t1 20260305T143717 2>&1); rc=$?
      [ "$rc" = 0 ] || { echo "dr-restore.sh must exit 0 when a valid backup exists (exit $rc): $out"; exit 1; }
      echo "$out" | grep -qx 'restored=data-20260304T020000.tar.gz' || { echo "restore the newest backup whose checksum verifies, and print restored=<file name> (the newest one here is corrupt)"; exit 1; }
      want=$(python3 -c "
      from datetime import datetime as d
      f='%Y%m%dT%H%M%S'; print(int((d.strptime('20260305T143717',f)-d.strptime('20260304T020000',f)).total_seconds()//60))")
      echo "$out" | grep -qx "rpo_minutes=$want" || { echo "print rpo_minutes=<whole minutes between the restored backup and the incident time> (expected $want)"; exit 1; }
      echo "$out" | grep -qE '^rto_seconds=[0-9]+$' || { echo "print rto_seconds=<whole seconds the restore took>"; exit 1; }
      [ "$(cat "$T/t1/VERSION" 2>/dev/null)" = 20260304T020000 ] && [ "$(cat "$T/t1/db/rows.txt")" = "state of 20260304T020000" ] || { echo "the restored files do not match the chosen backup"; exit 1; }
      mkdir -p "$T/t2"; echo precious > "$T/t2/keep.txt"
      (cd "$T" && ./dr-restore.sh b1 t2 20260305T143717 >/dev/null 2>&1) && { echo "dr-restore.sh must refuse to restore into a target that is not empty"; exit 1; }
      [ "$(cat "$T/t2/keep.txt")" = precious ] && [ ! -e "$T/t2/VERSION" ] || { echo "a refused restore must not touch the target"; exit 1; }
      mkb "$T/b2" 20260301T020000 20260302T020000
      for f in "$T"/b2/*.tar.gz; do printf 'x' >> "$f"; done
      (cd "$T" && ./dr-restore.sh b2 t3 20260303T000000 >"$T/o3" 2>&1); rc=$?
      [ "$rc" = 1 ] || { echo "when no backup verifies, exit 1 (got $rc)"; exit 1; }
      grep -q 'no valid backup' "$T/o3" || { echo "print: no valid backup"; exit 1; }
      [ -z "$(ls -A "$T/t3" 2>/dev/null)" ] || { echo "nothing may be restored when no backup verifies"; exit 1; }
    hint_context: |
      Hint 1: `sha256sum -c --status FILE.sha256` run **inside** the backup directory returns 0 when the archive matches. Try archives from newest to oldest (`ls | sort -r`) and stop at the first that verifies.
      Hint 2: Convert the compact timestamps with `date -u -d "2026-03-04 02:00:00" +%s` and subtract; divide by 60. Take the start time at the very top of the script for the RTO.
      Hint 3: `tar -xzf ARCHIVE -C TARGET`. Check that `TARGET` is empty before extracting, with `[ -n "$(ls -A "$target")" ]`.
    explanation_context: |
      Disaster recovery is a procedure, and a procedure must be executable. Two numbers describe it. The **RPO** (recovery point objective) is how much data you lose: the time between the last good backup and the incident, here computed from the chosen archive. The **RTO** (recovery time objective) is how long you are down, here measured. A corrupt newest backup is the classic surprise: a script that blindly takes the newest file restores garbage or fails during the outage. Verifying checksums first and falling back to the previous backup turns that surprise into a longer RPO instead of a failed recovery. Refusing to restore over existing files protects whatever survived.
    solution_script: |
      cd /home/labuser/work/day-96
      cat > dr-restore.sh <<'EOF2'
      #!/bin/bash
      # usage: dr-restore.sh BACKUP_DIR TARGET_DIR INCIDENT_TIME(YYYYMMDDTHHMMSS)
      backups=$1; target=$2; incident=$3; start=$(date +%s)
      if [ -d "$target" ] && [ -n "$(ls -A "$target")" ]; then echo "target $target is not empty" >&2; exit 2; fi
      chosen=
      for f in $(ls "$backups"/data-*.tar.gz | sort -r); do
        if (cd "$backups" && sha256sum -c --status "$(basename "$f").sha256" 2>/dev/null); then chosen=$f; break; fi
      done
      [ -n "$chosen" ] || { echo "no valid backup"; exit 1; }
      mkdir -p "$target" && tar -xzf "$chosen" -C "$target" || exit 1
      ts=$(basename "$chosen" .tar.gz); ts=${ts#data-}
      epoch() { date -u -d "${1:0:4}-${1:4:2}-${1:6:2} ${1:9:2}:${1:11:2}:${1:13:2}" +%s; }
      echo "restored=$(basename "$chosen")"
      echo "rpo_minutes=$(( ($(epoch "$incident") - $(epoch "$ts")) / 60 ))"
      echo "rto_seconds=$(( $(date +%s) - start ))"
      EOF2
      chmod +x dr-restore.sh
---

Deploys go wrong and disks die. What matters then is not how good your plan looks but how quickly a tired person can run it correctly. Today you write the two procedures as scripts, so they can be tested, rehearsed and trusted: **rollback** for a bad release and **disaster recovery** from backups. Files are in `/home/labuser/work/day-96/`; `README.txt` explains the layout.

## Rolling back a release

The fastest, safest recovery from a bad release is to go back to the last release that worked. That only works if older releases are kept on disk (or in the registry), if you can tell which of them are healthy, and if switching is atomic and cheap. The classic layout keeps each release in its own directory and a `current` symlink that points at the live one; a deploy or a rollback only moves the link.

```text
app/releases/v1.9/  app/releases/v1.10/  app/releases/v2.0/
app/current -> releases/v2.0
```

Three details matter. Sort by **version**, not by text (`sort -V`). Gate on a **health check** so you do not roll back to another broken release. Switch **atomically**: create the new link under a temporary name and `mv -T` it over `current`, since `rename(2)` replaces the target in one step.

```bash
ln -sfn releases/v1.10 app/current.tmp && mv -T app/current.tmp app/current
```

[[lab-task:1]]

## Disaster recovery: RPO, RTO and verified backups

Disaster recovery covers the failures a rollback cannot: lost data, a destroyed host or zone. Two numbers define it. **RPO** (recovery point objective) is the data you can afford to lose, set by how often you back up. **RTO** (recovery time objective) is the downtime you can afford, set by how fast you can restore. Both must be measured, not assumed, which is why a restore script should print them.

```bash
cd backups && sha256sum -c --status data-20260304T020000.tar.gz.sha256 && echo valid
```

Never trust the newest backup blindly. Verify its checksum and fall back to the previous one if it is damaged; the price is a larger RPO, which is far better than a failed recovery. Write procedures as **runbooks**: numbered steps with the exact commands, the owner, the expected output and what to do if a step fails. Runbooks that are scripts can be run in a drill, and a drill is the only honest test of an RTO.

[[lab-task:2]]

```knowledge-check
{ "questions": [
  { "id": "d96-q1", "type": "mcq",
    "prompt": "The previous release is also broken. What should an automated rollback do?",
    "options": [
      {"id": "a", "text": "Check each older release with a health check and go to the newest healthy one, or stop and report if there is none"},
      {"id": "b", "text": "Always go to the previous release"},
      {"id": "c", "text": "Delete the broken releases and redeploy the newest"},
      {"id": "d", "text": "Roll forward to a newer release"}
    ],
    "correct": "a",
    "explanation": "Blind rollback can land on another broken version. A health gate picks a safe target and a clear failure when no safe target exists tells the operator to escalate." },
  { "id": "d96-q2", "type": "mcq",
    "prompt": "A restore drill takes 45 minutes but the agreed RTO is 30 minutes. What does that show?",
    "options": [
      {"id": "a", "text": "The recovery procedure does not meet the objective: speed it up (automation, warm standby) or renegotiate the RTO"},
      {"id": "b", "text": "Nothing: drills are not representative"},
      {"id": "c", "text": "The RPO is too high"},
      {"id": "d", "text": "The backups are corrupt"}
    ],
    "correct": "a",
    "explanation": "RTO is a promise about downtime. A drill that exceeds it exposes a gap before a real disaster does." }
] }
```
