---
kind: lesson
stable_key: git/clone-remotes/lesson
course: git
section: clone-remotes
section_title: Clone, Fetch, Pull and Push
section_position: 4
title: 'Lab: Clone, Track, Fetch, Pull and Push'
position: 3
estimated_minutes: 45
source:
  - Pro Git book, ch. 2.5 "Working with Remotes" and ch. 3.5 "Remote Branches"
  - git-clone(1), git-fetch(1), git-pull(1), git-push(1) manual pages
---

## Why this matters

This is the loop you will run every working day: clone, track a branch, commit,
get rejected because a teammate pushed first, fetch, integrate, push, and
publish a new branch. The "server" is the bare repository `/home/labuser/srv/git/origin.git`.
A helper command, `~/bin/teammate-push`, plays Maya pushing to `main`.

## Task 1: clone

Clone `/home/labuser/srv/git/origin.git` into `~/work/app`.

[[lab-task:1]]

Expected `git remote -v` inside `app`:

```
origin  /home/labuser/srv/git/origin.git (fetch)
origin  /home/labuser/srv/git/origin.git (push)
```

## Task 2: track a remote branch

`origin/feature/login` exists, but you have no local `feature/login`. Create one
that tracks it.

[[lab-task:2]]

Expected `git branch -vv`:

```
* feature/login 5d2e9a1 [origin/feature/login] Add login form
  main          8c1f7b3 [origin/main] Add license
```

## Task 3: commit locally

Back on `main`, commit a new file `notes.txt` as `Add notes.txt`. Do not push.
`git status` should now say `ahead of 'origin/main' by 1 commit`.

[[lab-task:3]]

## Task 4: get rejected, then fetch

Run `~/bin/teammate-push`, then try `git push` and read the rejection. Then `git fetch`
(not pull) so only `origin/main` moves.

```
 after teammate-push and git fetch:

 * 9d4b0c2 (origin/main) Teammate: add changelog
 | * 41ae6f8 (HEAD -> main) Add notes.txt
 |/
 * 8c1f7b3 Add license
```

[[lab-task:4]]

Expected rejection:

```
 ! [rejected]        main -> main (fetch first)
error: failed to push some refs to '/home/labuser/srv/git/origin.git'
```

## Task 5: integrate and push

Merge the teammate's commit with `git pull` (merge strategy is the default in
this lab), then push.

[[lab-task:5]]

Expected `git log --oneline --graph`:

```
*   c7e21d0 (HEAD -> main, origin/main) Merge branch 'main' of /home/labuser/srv/git/origin
|\
| * 9d4b0c2 Teammate: add changelog
* | 41ae6f8 Add notes.txt
|/
* 8c1f7b3 Add license
```

## Task 6: publish a new branch

Create `feature/search` with one commit `Add search stub` (file `search.txt`)
and push it with upstream tracking.

[[lab-task:6]]

Check: `git ls-remote origin` lists `refs/heads/feature/search`, and
`git status` on the branch says `up to date with 'origin/feature/search'`.

## Remember

- Rejected push = someone pushed first. Fetch, integrate, push.
- `fetch` is safe to run any time.
- `push -u` once per new branch.
