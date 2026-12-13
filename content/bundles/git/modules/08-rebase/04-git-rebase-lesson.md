---
kind: lesson
stable_key: git/rebase/lesson
course: git
section: rebase
section_title: Rebase and Rewriting History
section_position: 8
title: 'Lab: Rebase, Squash, Reword and Push Safely'
position: 4
estimated_minutes: 55
source:
  - Pro Git book, ch. 3.6 "Rebasing" and ch. 7.6 "Rewriting History"
  - git-rebase(1), git-push(1) manual pages
---

## Why this matters

`~/work/blog` has a `main` that moved on, and three feature branches: one that
rebases cleanly, one that conflicts, and one with four messy commits that is
already pushed to `origin`. You will rebase, abort, resolve, squash, reword and
then publish the rewritten branch safely.

```bash
cd ~/work/blog
git log --oneline --graph --all
```

## Task 1: a clean rebase

Rebase `feature/comments` onto `main`.

[[lab-task:1]]

Expected graph afterwards:

```
* 7c3a2e9 (HEAD -> feature/comments) Add comment form
* 0f6b18d Add comments page
* b1e47a0 (main) Rename title to Dev Blog
```

## Task 2: hit a conflict

`feature/title` and `main` both renamed the heading in `index.md`. Rebase
`feature/title` onto `main` and stop at the conflict.

[[lab-task:2]]

Expected:

```
CONFLICT (content): Merge conflict in index.md
error: could not apply 3e5f1aa... Rename blog title
```

`git status` shows `interactive rebase in progress`.

## Task 3: abort

Back out completely.

[[lab-task:3]]

## Task 4: resolve and continue

Rebase again. Resolve `index.md` so the first line is `# The Dev Blog` and the
second is `Welcome`, then `git add` and continue (prefix with `GIT_EDITOR=true`
to skip the message editor).

[[lab-task:4]]

Expected: `Successfully rebased and updated refs/heads/feature/title.`

## Task 5: squash with interactive rebase

On `feature/profile`, run `git rebase -i main`. Move `fix typo in profile` and
`wip: bio` directly under `wip: profile skeleton` and mark both `fixup`. Keep
`wip: add avatar` last.

```
pick   1111 wip: profile skeleton
fixup  3333 fix typo in profile
fixup  4444 wip: bio
pick   2222 wip: add avatar
```

The lab's default editor is `vi`. Prefer nano? Run
`git config --global core.editor nano` first (save with Ctrl+O, Enter; exit with
Ctrl+X).

[[lab-task:5]]

## Task 6: reword

Run interactive rebase again and `reword` both commits to `Add profile page`
(oldest) and `Add profile avatar`.

[[lab-task:6]]

Expected:

```
* 91c0d4e (HEAD -> feature/profile) Add profile avatar
* 6a2fb85 Add profile page
* b1e47a0 (main) Rename title to Dev Blog
```

## Task 7: publish safely

`origin` still has the old four commits. Try `git push` (rejected), then use
`--force-with-lease`. `origin/main` must not change.

[[lab-task:7]]

Expected:

```
 + 0b7e5ad...91c0d4e feature/profile -> feature/profile (forced update)
```

## Remember

- Rebase, resolve, `--continue`; or `--abort` to start over.
- Clean up with `rebase -i` before review.
- Rewritten pushed branch: `--force-with-lease`, never plain `--force`.
