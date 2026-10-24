---
kind: lesson
id_key: 100-days/day-01/lesson
course: 100-days-of-devops
section: day-01-filesystem
section_title: "Day 1: Filesystem hierarchy and navigation"
section_position: 1
title: "Day 1: Find your way around a Linux filesystem"
position: 0
estimated_minutes: 40
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 45
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-01
    mkdir -p "$D/maze" "$D/logs-copy/nested"
    if [ ! -e "$D/.seeded" ]; then
      names=(alpha beta gamma delta omega sigma kappa theta)
      # one needle hidden four levels deep, plus decoy branches; names are random per session
      p="$D/maze"
      for i in 1 2 3 4; do p="$p/${names[RANDOM % 8]}-$RANDOM"; done
      mkdir -p "$p"
      echo "you found it" > "$p/needle.txt"
      for i in 1 2 3 4 5; do
        q="$D/maze/${names[RANDOM % 8]}-$RANDOM/${names[RANDOM % 8]}-$RANDOM"
        mkdir -p "$q"
        echo "decoy" > "$q/decoy.txt"
      done
      head -c 5000 /dev/zero | tr '\0' 'a' > "$D/logs-copy/app1.log"
      head -c 5000 /dev/zero | tr '\0' 'b' > "$D/logs-copy/app2.log"
      head -c 200  /dev/zero | tr '\0' 'c' > "$D/logs-copy/db.log"
      head -c 8000 /dev/zero | tr '\0' 'd' > "$D/logs-copy/web.log"
      head -c 5000 /dev/zero | tr '\0' 'e' > "$D/logs-copy/notes.txt"
      head -c 3000 /dev/zero | tr '\0' 'f' > "$D/logs-copy/nested/old.log"
      touch -d '45 days ago' "$D/logs-copy/app1.log"
      touch -d '5 days ago'  "$D/logs-copy/app2.log"
      touch -d '60 days ago' "$D/logs-copy/db.log"
      touch -d '90 days ago' "$D/logs-copy/web.log"
      touch -d '50 days ago' "$D/logs-copy/notes.txt"
      touch -d '35 days ago' "$D/logs-copy/nested/old.log"
      touch "$D/.seeded"
    fi
  files:
  - path: day-01/releases/v1/app.txt
    content: |
      app version 1
  - path: day-01/releases/v2/app.txt
    content: |
      app version 2
  - path: day-01/data/report.txt
    content: |
      quarterly numbers go here
  tasks:
  - id_key: read-the-system
    title: Read facts from /etc and the root of the tree
    points: 10
    is_stateful: true
    description: |
      Create `/home/labuser/work/day-01/fs.txt` with exactly three lines, each `key=value`:

      - `shell=` the login shell recorded for the user `labuser` in `/etc/passwd`
      - `version=` the `VERSION_ID` from `/etc/os-release`
      - `etc_dirs=` how many sub-directories sit directly inside `/etc` (not deeper)
    verification_script: |
      #!/bin/bash
      f=/home/labuser/work/day-01/fs.txt
      [ -f "$f" ] || exit 1
      shell=$(getent passwd labuser | cut -d: -f7)
      ver=$(. /etc/os-release; echo "$VERSION_ID")
      n=$(find /etc -mindepth 1 -maxdepth 1 -type d | wc -l)
      grep -qxF "shell=$shell" "$f" || exit 1
      grep -qxF "version=$ver" "$f" || exit 1
      grep -qxF "etc_dirs=$n" "$f" || exit 1
      [ "$(grep -c . "$f")" -eq 3 ]
    hint_context: |
      Hint 1: `/etc/passwd` has one line per user and the shell is the last colon-separated field.
      Hint 2: `grep '^labuser:' /etc/passwd`, `cat /etc/os-release`, and `find` with `-maxdepth 1 -type d` can count directories.
      Hint 3: `find /etc -mindepth 1 -maxdepth 1 -type d | wc -l` gives the count; redirect each answer with `>>` into fs.txt.
    explanation_context: '`/etc` holds system-wide configuration as plain text, which is why you could read the shell and the OS version straight from it. `find` with `-mindepth 1 -maxdepth 1` limits the search to the direct children, so the count excludes `/etc` itself and anything deeper.'
    solution_script: |
      D=/home/labuser/work/day-01
      {
        echo "shell=$(grep '^labuser:' /etc/passwd | cut -d: -f7)"
        echo "version=$(. /etc/os-release; echo $VERSION_ID)"
        echo "etc_dirs=$(find /etc -mindepth 1 -maxdepth 1 -type d | wc -l)"
      } > $D/fs.txt
  - id_key: find-needle
    title: Navigate a deep tree to find a file
    points: 10
    is_stateful: true
    description: |
      Somewhere under `/home/labuser/work/day-01/maze/` a single file named `needle.txt` is hidden several directories deep. The directory names are random, so you have to look. Write its **absolute path** (one line, nothing else) into `/home/labuser/work/day-01/found.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-01
      [ -f "$D/found.txt" ] || exit 1
      line=$(head -n1 "$D/found.txt" | tr -d '[:space:]')
      [[ "$line" == /* ]] || exit 1
      real=$(find "$D/maze" -name needle.txt -type f | head -n1)
      [ -n "$real" ] && [ "$(realpath "$line")" = "$(realpath "$real")" ]
    hint_context: |
      Hint 1: you do not need to `cd` through every folder; one command can search a whole tree.
      Hint 2: `find <start-dir> -name <filename>`.
      Hint 3: `find /home/labuser/work/day-01/maze -name needle.txt > /home/labuser/work/day-01/found.txt`
    explanation_context: '`find` walks a directory tree and tests every entry against your conditions. Because it prints paths starting from the directory you gave it, giving an absolute start directory gives you absolute paths for free.'
    solution_script: |
      D=/home/labuser/work/day-01
      find $D/maze -name needle.txt > $D/found.txt
  - id_key: find-old-logs
    title: Filter files by name, size and age
    points: 15
    is_stateful: true
    description: |
      The folder `/home/labuser/work/day-01/logs-copy/` holds a mix of files. List every file that is **all three** of: named `*.log`, bigger than 1 KiB, and last modified more than 30 days ago. Search sub-directories too. Write one path per line into `/home/labuser/work/day-01/old-logs.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-01
      [ -f "$D/old-logs.txt" ] || exit 1
      want=$(find "$D/logs-copy" -type f -name '*.log' -size +1k -mtime +30 | sort)
      got=$(while read -r l; do [ -z "$l" ] && continue; [[ "$l" == /* ]] || l="$D/$l"; realpath -m "$l"; done < "$D/old-logs.txt" | sort)
      [ -n "$want" ] && [ "$want" = "$got" ]
    hint_context: |
      Hint 1: `find` accepts several tests at once and requires all of them.
      Hint 2: the tests are `-name`, `-size` and `-mtime`; a leading `+` means "more than".
      Hint 3: `find logs-copy -type f -name '*.log' -size +1k -mtime +30`
    explanation_context: 'Each `find` test narrows the result, and tests joined together mean AND. Matching on size and age is how admins hunt for old logs eating disk space before deleting or archiving them.'
    solution_script: |
      D=/home/labuser/work/day-01
      find $D/logs-copy -type f -name '*.log' -size +1k -mtime +30 > $D/old-logs.txt
  - id_key: make-links
    title: Create a symbolic link and a hard link
    points: 15
    is_stateful: true
    description: |
      In `/home/labuser/work/day-01/`:

      1. Create a symbolic link named `current` that points at the `releases/v2` directory.
      2. Create a hard link named `report-link.txt` to the file `data/report.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-01
      [ -L "$D/current" ] || exit 1
      [ "$(realpath "$D/current")" = "$(realpath "$D/releases/v2")" ] || exit 1
      [ -f "$D/report-link.txt" ] && [ ! -L "$D/report-link.txt" ] || exit 1
      [ "$(stat -c %i "$D/report-link.txt")" = "$(stat -c %i "$D/data/report.txt")" ] || exit 1
      [ "$(stat -c %h "$D/data/report.txt")" -ge 2 ]
    hint_context: |
      Hint 1: both use the same command, `ln`; one of them needs an extra flag.
      Hint 2: `ln -s TARGET LINKNAME` makes a symbolic link; without `-s` you get a hard link.
      Hint 3: `ln -s releases/v2 current` and `ln data/report.txt report-link.txt`, run inside day-01.
    explanation_context: 'A symbolic link is a tiny file holding a path, so it can point at directories and break if the target moves. A hard link is a second name for the same inode, which is why the link count went up and why copying the file would not have passed this check.'
    solution_script: |
      cd /home/labuser/work/day-01
      ln -sfn releases/v2 current
      ln -f data/report.txt report-link.txt
---

Welcome to day 1. Before you can automate anything on a server you need to be able to move around it without a map. This lesson gives you the map, then the tools to navigate it quickly.

## One tree, everything is a file

Linux has a single directory tree that starts at `/` (called root, not to be confused with the root user). There are no drive letters. Extra disks and network shares are *mounted* onto a directory somewhere in the tree. Most of what you touch, such as configuration, devices and even running-process information, appears as a file you can read.

The Filesystem Hierarchy Standard gives each top-level directory a job:

| Path | What lives there |
|---|---|
| `/etc` | System-wide configuration, mostly plain text |
| `/home` | One folder per normal user (`/root` is the admin's) |
| `/var` | Data that changes while the system runs: logs, caches, spools |
| `/usr` | Installed programs and libraries (`/usr/bin`, `/usr/lib`) |
| `/bin`, `/sbin` | On modern systems these are links into `/usr` |
| `/tmp` | Scratch space, cleared on reboot |
| `/proc`, `/sys` | Windows into the kernel, generated on the fly |
| `/dev` | Device files such as disks and terminals |

When something breaks, this table tells you where to look first: config in `/etc`, logs in `/var/log`, the program itself under `/usr`.

```bash
cat /etc/os-release       # which distribution am I on?
ls /var/log               # what logs exist?
getent passwd labuser     # one line from the user database
```

[[lab-task:1]]

## Paths: absolute, relative and the shortcuts

Every file has an **absolute path** that starts with `/` and works from anywhere, such as `/var/log/syslog`. A **relative path** does not start with `/` and is resolved from your current directory, which `pwd` prints.

A few shortcuts save a lot of typing:

- `.` is the current directory and `..` is its parent
- `~` is your home directory
- `cd -` jumps back to the previous directory
- `ls -la` shows hidden entries (names starting with a dot) and permissions
- `tree -L 2` draws a folder as an outline, two levels deep

```bash
pwd                      # /home/labuser/work
cd day-01/maze           # relative: down from where I am
cd /etc                  # absolute: works from anywhere
cd ~/work                # ~ expands to /home/labuser
```

Typing long directory names is slow, so press Tab to complete them. When you have no idea where something is, stop clicking through folders and search instead.

[[lab-task:2]]

## Searching with find

`find START TESTS...` walks everything below START and prints entries that pass every test. The tests you will use most:

| Test | Meaning |
|---|---|
| `-name 'pattern'` | name matches a glob (quote it so the shell does not expand it) |
| `-type f` / `-type d` | regular file / directory |
| `-size +1k` | larger than 1 KiB (`-size -1M` is smaller than 1 MiB) |
| `-mtime +30` | modified more than 30 days ago (`-mtime -1`: within the last day) |

```bash
find /var/log -name '*.log' -size +10M          # big logs
find ~ -type f -mtime -1                        # files I touched today
find . -type d -name node_modules               # where are dependency folders?
```

`find` can also run a command on each match (`-exec`) or delete (`-delete`). Always run it once without the action to see what it matches before you let it remove things.

[[lab-task:3]]

## Links: two ways to have one file in two places

A **hard link** is another name for the same data on disk. Both names are equal; the data disappears only when the last name is removed. Hard links cannot cross filesystems and cannot point at directories.

A **symbolic link** (symlink) is a small file that stores a path. It can point at directories or at things that do not exist yet. If the target moves, the link breaks.

```bash
ln data.txt alias.txt           # hard link: same inode
ln -s releases/v2 current       # symlink: current -> releases/v2
ls -li data.txt alias.txt       # same inode number, link count 2
readlink current                # prints releases/v2
```

Symlinks are everywhere in DevOps. Deployment tools keep releases in folders like `v1`, `v2` and flip a single `current` symlink so a release or a rollback is one instant command.

[[lab-task:4]]

## Check yourself

```knowledge-check
{
 "questions": [
  {
   "id": "d01-fhs-q1",
   "type": "mcq",
   "prompt": "A web server is filling the disk with files that grow over time. Which top-level directory is the most likely place to find them?",
   "options": [
    {
     "id": "a",
     "text": "/etc"
    },
    {
     "id": "b",
     "text": "/var"
    },
    {
     "id": "c",
     "text": "/usr/bin"
    },
    {
     "id": "d",
     "text": "/dev"
    }
   ],
   "correct": "b",
   "explanation": "/var is for variable data such as logs, caches and queues. /etc holds configuration, /usr/bin holds programs, and /dev holds device files."
  },
  {
   "id": "d01-paths-q1",
   "type": "mcq",
   "prompt": "You are in /home/labuser/work/day-01 and run `cd ../..`. Where do you end up?",
   "options": [
    {
     "id": "a",
     "text": "/home/labuser"
    },
    {
     "id": "b",
     "text": "/home"
    },
    {
     "id": "c",
     "text": "/"
    },
    {
     "id": "d",
     "text": "/home/labuser/work/day-01/.."
    }
   ],
   "correct": "a",
   "explanation": "Each `..` goes up one level: day-01 to work, then work to /home/labuser."
  },
  {
   "id": "d01-find-q1",
   "type": "mcq",
   "prompt": "What does `find /srv -type f -mtime +7` print?",
   "options": [
    {
     "id": "a",
     "text": "Directories under /srv changed in the last 7 days"
    },
    {
     "id": "b",
     "text": "Regular files under /srv last modified more than 7 days ago"
    },
    {
     "id": "c",
     "text": "Files under /srv smaller than 7 KiB"
    },
    {
     "id": "d",
     "text": "Only files directly in /srv that are 7 days old exactly"
    }
   ],
   "correct": "b",
   "explanation": "-type f restricts to files, +7 on -mtime means older than 7 days, and find searches subdirectories by default."
  }
 ]
}
```
