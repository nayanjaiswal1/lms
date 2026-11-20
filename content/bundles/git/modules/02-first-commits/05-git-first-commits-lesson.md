---
kind: lesson
stable_key: git/first-commits/lesson
course: git
section: first-commits
section_title: Setup and First Commits
section_position: 2
title: 'Lab: Your First Clean History'
position: 5
estimated_minutes: 35
source:
  - Pro Git book, ch. 2 "Git Basics" (git-scm.com/book)
  - git-commit(1), git-config(1), gitignore(5) manual pages
---

## Why this matters

Maya wants a tidy three-commit history in a new `hello` project. This lab uses
everything from the last five lessons: the three areas, identity, commits,
`.gitignore`, status and diff, and amend. Each task is checked automatically.

## Task 1: create the repository

Make `~/work/hello` and turn it into a repository. The first branch is already
configured to be `main` in this lab.

[[lab-task:1]]

Expected output of `git init` and `git status`:

```
Initialized empty Git repository in /home/labuser/work/hello/.git/
On branch main

No commits yet

nothing to commit (create/copy files and use "git add" to track)
```

## Task 2: tell Git who you are

Set the global name `Ada Student` and email `ada@example.com`.

[[lab-task:2]]

Check: `git config --list --show-origin | grep user`.

## Task 3: first commit

Create `README.md` with the single line `# Hello`, stage it and commit it as
`Add README`.

[[lab-task:3]]

Expected `git log --oneline` (hash differs):

```
3f1c9ab (HEAD -> main) Add README
```

## Task 4: ignore generated files

Create `main.sh`, a `.gitignore` that ignores `*.log` and `build/`, and the
noise files `app.log` and `build/out.txt`. Commit only `main.sh` and
`.gitignore` as `Add main script and gitignore`.

[[lab-task:4]]

Expected `git status` afterwards (the ignored files stay on disk, unlisted):

```
On branch main
nothing to commit, working tree clean
```

Confirm a rule with `git check-ignore -v app.log`.

## Task 5: one staged, one not

Append `Learning git` to `README.md` and stage it. Append `echo done` to
`main.sh` and do **not** stage it. Compare `git diff` and `git diff --staged`.

[[lab-task:5]]

Expected `git status -s`:

```
M  README.md
 M main.sh
```

## Task 6: commit, then amend

Commit the staged change as `Update readme`. Then stage `main.sh` and amend so
one commit named `Update README and script` holds both files.

[[lab-task:6]]

Expected `git log --oneline`:

```
b94e2d1 (HEAD -> main) Update README and script
7a03c55 Add main script and gitignore
3f1c9ab Add README
```

## Remember

- Look at `git status` before and after every command while you learn.
- Commit only what is staged; review it with `git diff --staged`.
- Amend replaces the last commit; do it before you push.
