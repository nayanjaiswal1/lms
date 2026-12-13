---
kind: lesson
stable_key: git/troubleshooting/lab-fix-it
course: git
section: troubleshooting
section_title: Troubleshooting Playbook
section_position: 13
title: 'Lab: Four Git Emergencies'
position: 2
estimated_minutes: 40
source:
  - git-reset(1), git-rm(1), git-reflog(1), git-fsck(1), git-stash(1) manual pages
---

## Why this matters

These are the emergencies people actually post in team chat. The repository
`~/work/fixit` has all four. Before each fix, run the P-U-S check from the
playbook: **P**ushed? **U**ncommitted? **S**tatus?

```bash
cd ~/work/fixit
git status
git log --oneline --graph --all
```

Expected:

```
* 9c1d2e3 (HEAD -> main) Add report totals
* 4b5a6f7 Add report header
* 2e3f4a5 (origin/main) Add settings
* 1a2b3c4 Initial app
```

## Task 1: commits on the wrong branch

The two report commits are not pushed and belong on `feature/report`.

```
 before: main: ...---S---R1---R2   (origin/main = S)
 after : main: ...---S             feature/report: ...---S---R1---R2
```

[[lab-task:1]]

## Task 2: a committed .env

`.env` was pushed in `Add settings` (assume the key has been rotated). Untrack
it, keep the file, ignore it, commit `Stop tracking .env`.

[[lab-task:2]]

Check: `git status` no longer mentions `.env`, and `cat .env` still works.

## Task 3: a deleted branch

`feature/export` was force-deleted. Find its commit in the reflog and recreate
the branch.

[[lab-task:3]]

Expected reflog line to look for:

```
5d6e7f8 HEAD@{6}: commit: Add CSV export
```

## Task 4: a dropped stash

A stash named `idea` was dropped. Stashes are not in HEAD's reflog, so search
for dangling commits:

```bash
git fsck --no-reflogs --unreachable
git show -s <hash>          # look for "On main: idea"
git stash apply <hash>
```

[[lab-task:4]]

Check: `tail -1 notes.txt` prints `half-finished idea`.

## Remember

- Label first (`git branch`), then move (`reset`).
- Untracking does not remove history; rotation does the real fix.
- Reflog for branches and commits; `fsck --unreachable` for stashes.
