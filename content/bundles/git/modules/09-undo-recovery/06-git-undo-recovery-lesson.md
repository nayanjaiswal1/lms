---
kind: lesson
stable_key: git/undo-recovery/lesson
course: git
section: undo-recovery
section_title: Undo and Recovery
section_position: 9
title: 'Lab: Undo Anything'
position: 6
estimated_minutes: 60
source:
  - Pro Git book, ch. 7.3 "Stashing and Cleaning", ch. 7.7 "Reset Demystified"
  - git-restore(1), git-reset(1), git-revert(1), git-reflog(1), git-cherry-pick(1), git-stash(1) manual pages
---

## Why this matters

`~/work/ledger` is a small accounting repo in a messy state: a junk line in
`ledger.txt`, a secret file staged by accident, a typo in a commit message, and
two feature branches. You will use every undo from this section, in the order
you would meet them on the job.

```bash
cd ~/work/ledger
git status
git log --oneline --graph --all
```

## Part 1: uncommitted changes

**Task 1.** Throw away the uncommitted `GARBAGE` line in `ledger.txt`.

[[lab-task:1]]

**Task 2.** Unstage `secret.txt` but keep it on disk.

[[lab-task:2]]

Expected `git status -s` afterwards:

```
?? secret.txt
```

## Part 2: reset

**Task 3.** The last commit says `Add Marsh entries`. Use `reset --soft` and
recommit as `Add March entries` (still four commits).

[[lab-task:3]]

**Task 4.** Step back to `Add February entries` with a **mixed** reset so the
March line stays as an unstaged edit.

[[lab-task:4]]

Expected `git status -s`:

```
 M ledger.txt
```

**Task 5.** Commit March again (`Add March entries`), then add `april.txt`
containing `Apr: 200` as `Add April entries`.

[[lab-task:5]]

**Task 6.** Throw away both commits and their changes with `reset --hard`.

[[lab-task:6]]

Expected: `HEAD is now at 4be2c19 Add February entries`.

## Part 3: recover

**Task 7.** You needed April after all. Find it in the reflog and move `main`
back to it.

[[lab-task:7]]

Expected `git reflog` top lines:

```
4be2c19 HEAD@{0}: reset: moving to HEAD~2
a91d6f3 HEAD@{1}: commit: Add April entries
```

## Part 4: shared-history undo

Pretend `main` is already pushed from here on, so no more resets.

**Task 8.** Revert `Add March entries` (keep April).

[[lab-task:8]]

**Task 9.** Merge `feature/bonus` with `--no-ff` and the message
`Merge feature/bonus`.

[[lab-task:9]]

**Task 10.** The bonus feature must come out: revert the merge commit, keeping
the main side (`-m 1`).

[[lab-task:10]]

Expected:

```
[main 7ad03ce] Revert "Merge feature/bonus"
 1 file changed, 1 deletion(-)
 delete mode 100644 bonus.txt
```

## Part 5: copy and park

**Task 11.** Bring only `Add audit summary` from `feature/audit` onto `main`.

[[lab-task:11]]

Check: `git log -1 --format='%an'` prints `Priya Auditor`.

**Task 12.** Append `WIP total` to `ledger.txt` and stash it with the message
`wip total`.

[[lab-task:12]]

Expected `git stash list`:

```
stash@{0}: On main: wip total
```

**Task 13.** Bring the stash back and drop it in one step.

[[lab-task:13]]

## Remember

| Situation | Command |
|---|---|
| Discard an uncommitted edit | `git restore <file>` |
| Unstage | `git restore --staged <file>` |
| Redo local commits | `git reset --soft` / `--mixed` |
| Drop local commits | `git reset --hard` (then reflog if wrong) |
| Undo a pushed commit | `git revert` (`-m 1` for merges) |
| Copy one commit | `git cherry-pick` |
| Park unfinished work | `git stash push -m` / `pop` |
