---
kind: lesson
stable_key: 100-days/revision-1/lesson
course: 100-days-of-devops
section: revision-1
section_title: 'Revision & Test 1: days 1 to 5'
section_position: 6
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Revision 1: Linux foundations (days 1 to 5)'
estimated_minutes: 15
source:
  - original
---

Five days of Linux in one page. Skim the recap, redo any lab you found slow, then take the test.

## Day 1: Filesystem

- One tree from `/`. Config in `/etc`, changing data and logs in `/var`, programs in `/usr`, scratch in `/tmp`, kernel views in `/proc` and `/sys`.
- Absolute paths start with `/`; relative ones start from `pwd`. `..` is the parent, `~` is home.
- `find START -name ... -type ... -size ... -mtime ...` combines tests with AND.
- Hard link: another name for the same inode. Symlink: a stored path that can dangle.

## Day 2: Text tools

- `grep` filters lines (`-v`, `-i`, `-E`, `-c`), `cut` takes columns, `sort | uniq -c | sort -rn` builds frequency tables.
- `sed 's/old/new/g'` rewrites text; `-i` edits the file in place, so preview first.
- `awk` runs `condition { action }` on fields, with `BEGIN` and `END` blocks for set-up and totals.

## Day 3: Users, groups, sudo

- A user is a line in `/etc/passwd` (name, x, UID, GID, comment, home, shell); hashes live in `/etc/shadow`.
- One primary group (passwd) plus supplementary groups (`/etc/group`). `usermod -aG` appends.
- `useradd -r -d DIR -s SHELL -G GROUPS name` makes a system account.
- sudo rules: `WHO WHERE=(AS) TAGS: COMMAND`. Edit with `visudo`, keep rules in `/etc/sudoers.d/` at mode 0440, grant the narrowest command.

## Day 4: Permissions

- `rwx` for owner, group, others = 4, 2, 1 each. Directory `w` controls creating and deleting names; directory `x` controls entering.
- umask removes bits from 666 (files) and 777 (directories).
- setuid 4, setgid 2, sticky 1. Setgid dirs pass their group to new files; sticky dirs protect others' files.
- `setfacl -m u:NAME:perm` and `d:` default entries add named users; `getfacl` shows the mask and effective rights.

## Day 5: Processes

- `ps`, `pgrep`, `top`; states R, S, T, D, Z. `&` backgrounds a command, `$!` is its PID.
- Ctrl-Z stops, `bg` and `fg` resume, `jobs -l` lists.
- SIGTERM (15) asks, SIGKILL (9) forces and cannot be caught. Try TERM, wait, then KILL.
