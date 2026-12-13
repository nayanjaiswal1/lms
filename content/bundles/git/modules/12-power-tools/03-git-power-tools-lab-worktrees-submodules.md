---
kind: lesson
stable_key: git/power-tools/lab-worktrees-submodules
course: git
section: power-tools
section_title: 'Power Tools: Worktrees, Submodules and Large Repos'
section_position: 12
title: 'Lab: Hotfix in a Worktree, Add a Submodule, Shallow-Clone'
position: 3
estimated_minutes: 40
source:
  - git-worktree(1), git-submodule(1), git-clone(1) manual pages
---

## Why this matters

These three tools solve problems you will meet on bigger teams: an urgent fix
while your work is half done (worktree), a shared library pinned to a version
(submodule), and a slow clone (shallow). The repositories are ready under
`~/work/shop` and `~/srv/git`.

```bash
cd ~/work/shop
git status -s
```

Expected:

```
 M coupons.txt
```

That is your half-finished work. Leave it alone throughout this lab.

## Task 1: open a hotfix worktree

Add `~/work/shop-hotfix` with a new branch `hotfix/price` from `main`.

[[lab-task:1]]

Expected `git worktree list`:

```
/home/labuser/work/shop         1b2c3d4 [feature/coupons]
/home/labuser/work/shop-hotfix  5e6f7a8 [hotfix/price]
```

## Task 2: fix the price there

In `~/work/shop-hotfix`, set `price.txt` to `price=9.99` and commit
`Fix price rounding`.

[[lab-task:2]]

Check from the main folder: `git log --oneline -1 hotfix/price`.

## Task 3: remove the worktree

[[lab-task:3]]

## Task 4: add the UI library as a submodule

Add `/home/labuser/srv/git/ui-lib.git` at `vendor/ui-lib` and commit only the
submodule. Try it first without the `-c` option to see the security error:

```
fatal: transport 'file' not allowed
```

[[lab-task:4]]

Check: `git ls-tree HEAD vendor/ui-lib` shows mode `160000` and type `commit`.

## Task 5: shallow clone

Clone `big.git` into `~/work/big-shallow` with depth 1. Try a plain path first
and read the warning.

[[lab-task:5]]

Expected: `git -C ~/work/big-shallow log --oneline` prints a single commit.

## Remember

- Worktrees: parallel checkouts sharing one repository.
- Submodules pin another repo's exact commit; local paths need `protocol.file.allow`.
- Shallow clones need a real transfer (`file://` locally, or a server URL).
