---
kind: lesson
stable_key: 100-days/revision-3/lesson
course: 100-days-of-devops
section: revision-3
section_title: 'Revision & Test 3: days 11 to 15'
section_position: 18
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Revision 3: Git basics, branches, merging, conflicts, recovery (days 11 to 15)'
estimated_minutes: 15
source:
  - original
---

Five days of git in one page. Skim the recap, redo any lab you found slow, then take the test.

## Day 11: Commits

- Three places: working tree, index (staging area), repository. `git add` copies to the index, `git commit` snapshots the index.
- `git add -p` and `git diff --staged` keep commits focused. `.gitignore` affects only untracked files.
- `git log --author --grep --diff-filter=A -- path`, `git show`, `git blame` answer "who and when".

## Day 12: Branches

- A branch is a file holding one commit hash; `HEAD` names the current branch and a commit moves only that label.
- `switch -c`, `branch -m`, `branch -d` (safe) vs `-D` (force), `branch NAME START-POINT`.
- `push -u` records the upstream so plain `push` and `pull` work; `fetch` only updates `origin/*`.

## Day 13: Merge vs rebase

- Fast-forward moves a label; `--no-ff` always records a merge commit with two parents.
- Rebase replays commits as new ones on a new base: linear history, but never on commits others have.
- `merge --squash` gives one commit and records no link to the branch.

## Day 14: Conflicts

- Resolve = edit the file, delete markers, `git add`, then `commit` (merge) or `rebase --continue`. `--abort` undoes it.
- `diff3`/`zdiff3` shows the common ancestor. In a rebase "ours" and "theirs" swap.
- `checkout --theirs/--ours` takes a whole file; `rerere` replays past resolutions.

## Day 15: Undoing

- `stash push -u -m` shelves work including untracked files; `pop` re-applies and drops, `apply` keeps.
- `reset --soft` keeps changes staged, `--mixed` keeps them as edits, `--hard` discards. `revert` is the safe undo for shared history.
- The reflog records where HEAD has been, so "lost" commits can be found and named with a branch.
