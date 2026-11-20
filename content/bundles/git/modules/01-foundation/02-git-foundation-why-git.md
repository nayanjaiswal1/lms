---
kind: lesson
stable_key: git/foundation/why-git
course: git
section: foundation
section_title: 'Big Picture: Why Git'
section_position: 1
title: 'Lab: Rescue a File, Find the First Commit, Branch Safely'
position: 2
estimated_minutes: 20
source:
  - Pro Git book, ch. 1 "Getting Started" and ch. 10.2 "Git Objects"
---

## Why this matters

You have read what Git protects you from. Now feel it: rescue an overwritten
file, find where a history began, and try a risky idea on a branch without
touching `main`. Each task is checked automatically in a real terminal.

## Before you start

The lab already contains a repository at `~/work/notes` with two commits. Someone
just pasted the wrong text over `report.txt`. Move into it first:

```bash
cd ~/work/notes
git status
```

Expected output:

```
On branch main
Changes not staged for commit:
  (use "git add <file>..." to update what will be committed)
  (use "git restore <file>..." to discard changes in working directory)
	modified:   report.txt
```

Read the hint lines. Git usually tells you the next command.

## Task 1: rescue the report

The committed snapshot still holds the real report. Copy it back over the
broken file (lesson 2 showed the command).

[[lab-task:1]]

What you should see after the fix:

```
$ git status
On branch main
nothing to commit, working tree clean
```

## Task 2: find the first commit

Every history starts at a root commit (a commit with no parent). Print full
hashes with `git log --format=%H`; the oldest commit is the last line. Save just
that hash into `~/work/first.txt`.

[[lab-task:2]]

Check yourself: `cat ~/work/first.txt` shows a single 40-character hash.

## Task 3: experiment on a branch

Create a branch named `experiment`, change `summary.txt` on it and commit with
the message `Try a bold rewrite`. `main` must stay exactly as it was.

```
 main        A---B
                  \
 experiment        C   "Try a bold rewrite"
```

[[lab-task:3]]

Check yourself:

```bash
git log --oneline --all --graph
git show main:summary.txt     # still prints: TODO: write summary
```

## Remember

- `git status` reads the situation and suggests the next command.
- `git restore <file>` brings back the committed version.
- A branch lets you experiment while `main` stays safe.
