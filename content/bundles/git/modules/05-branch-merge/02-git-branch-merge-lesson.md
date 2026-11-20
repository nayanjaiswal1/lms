---
kind: lesson
stable_key: git/branch-merge/lesson
course: git
section: branch-merge
section_title: Branching and Merging
section_position: 5
title: 'Lab: Branch, Fast-Forward and Merge'
position: 2
estimated_minutes: 30
source:
  - Pro Git book, ch. 3 "Git Branching"
  - git-branch(1), git-switch(1), git-merge(1) manual pages
---

## Why this matters

The `~/work/shop` repository has `main` (three commits) and `feature/cart`
(two commits started from `main`). You will create a branch, fast-forward,
make a true merge, force a merge commit with `--no-ff`, and clean up.

Start by looking:

```bash
cd ~/work/shop
git log --oneline --graph --all
```

## Task 1: branch and commit

Create `feature/greeting` from `main`, add `greeting.txt`, commit it as
`Add greeting`. `main` must not move.

[[lab-task:1]]

Expected graph:

```
* 2ab9c40 (HEAD -> feature/greeting) Add greeting
| * 77d1e0a (feature/cart) Add cart totals
| * 0c4f8e2 Add cart file
|/
* 5e13a9b (main) Add checkout
```

## Task 2: fast-forward

Switch to `main` and merge `feature/greeting`. `main` has not moved, so this is
a fast-forward.

[[lab-task:2]]

Expected output contains `Fast-forward`.

## Task 3: a real merge

`feature/cart` started before the greeting commit, so history has diverged.
Merge it into `main` with the message `Merge feature/cart`.

[[lab-task:3]]

Expected graph:

```
*   e5a1d77 (HEAD -> main) Merge feature/cart
|\
| * 77d1e0a (feature/cart) Add cart totals
| * 0c4f8e2 Add cart file
* | 2ab9c40 (feature/greeting) Add greeting
|/
* 5e13a9b Add checkout
```

## Task 4: --no-ff

Create `feature/footer` from `main` with one commit `Add footer`
(`footer.txt`). Merge it into `main` with `--no-ff` and the message
`Merge feature/footer`, even though a fast-forward was possible.

[[lab-task:4]]

Expected `git log --oneline --graph -4`:

```
*   a41c0be (HEAD -> main) Merge feature/footer
|\
| * 3f9d812 (feature/footer) Add footer
|/
*   e5a1d77 Merge feature/cart
```

## Task 5: clean up

Delete the three merged feature branches. Only `main` remains; every commit
stays in history.

[[lab-task:5]]

Expected `git branch`:

```
* main
```

## Remember

- Look at the graph before and after each merge.
- `-d` deletes only merged branches; that is your safety net.
