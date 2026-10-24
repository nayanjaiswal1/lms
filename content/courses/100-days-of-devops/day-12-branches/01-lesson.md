---
kind: lesson
id_key: 100-days/day-12/lesson
course: 100-days-of-devops
section: day-12-branches
section_title: "Day 12: Branches"
section_position: 14
title: "Day 12: Branches are just movable labels"
position: 0
estimated_minutes: 50
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 50
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-12
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/app" "$D/origin.git"
      git init -q --bare -b main "$D/origin.git"
      git init -q -b main "$D/app"
      cd "$D/app"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-02T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-02T09:0$n:00+0000"
        git add -A
        git commit -q -m "$1"
      }
      echo "app v1" > app.txt;          commit "Add app"
      echo "GET /health" > health.txt;  commit "Add health endpoint"
      git branch hotfix/typo
      echo "# App" > README.md;          commit "Add readme"
      git switch -q -c wip-tmp
      echo "search draft" > search.txt;  commit "Start search"
      git switch -q main
      git switch -q -c experiment/old
      echo "new parser" > parser.txt;    commit "Try new parser"
      git switch -q main
      git remote add origin "$D/origin.git"
      git push -q -u origin main
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: create-branch
    title: Start a feature branch
    points: 20
    is_stateful: true
    description: |
      In `/home/labuser/work/day-12/app`, create a branch `feature/login` from `main` and make one commit on it that adds a non-empty file `login.txt`. `main` must not move.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-12/app
      g() { git -C "$R" "$@"; }
      main=$(g rev-parse refs/heads/main 2>/dev/null) || exit 1
      [ "$main" = 2f5ad82f3edc2b70f31bc7b7dd05206b66a0ee3d ] || exit 1
      f=$(g rev-parse refs/heads/feature/login 2>/dev/null) || exit 1
      [ "$(g merge-base main feature/login)" = "$main" ] || exit 1
      [ "$(g rev-list --count main..feature/login)" -ge 1 ] || exit 1
      [ -n "$(g show feature/login:login.txt 2>/dev/null)" ] || exit 1
      ! g cat-file -e main:login.txt 2>/dev/null
    hint_context: |
      Hint 1: one command creates a branch and switches to it. Commits land on whichever branch `HEAD` points to.
      Hint 2: `git switch -c NAME` (or `git checkout -b NAME`), then edit, `git add`, `git commit`.
      Hint 3: `cd app; git switch -c feature/login; echo "login form" > login.txt; git add login.txt; git commit -m "Add login form"`.
    explanation_context: 'A branch is a file under `.git/refs/heads/` holding one commit hash. Creating one is instant and copies nothing. `HEAD` says which branch is checked out, and a new commit moves only that branch label forward, so `main` stays exactly where it was. The check reads the real refs: the merge base of the two branches must be the untouched `main`.'
    solution_script: |
      cd /home/labuser/work/day-12/app
      git switch -q -C feature/login main
      echo "login form" > login.txt
      git add login.txt
      git commit -q -m "Add login form"
  - id_key: tidy-branches
    title: Rename and delete branches safely
    points: 25
    is_stateful: true
    description: |
      The repository has leftover branches. Rename `wip-tmp` to `feature/search`. Delete `hotfix/typo`, which is already merged, using the **safe** delete that refuses unmerged work. Keep `experiment/old`: it holds work that exists nowhere else.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-12/app
      g() { git -C "$R" "$@"; }
      g show-ref --verify -q refs/heads/hotfix/typo && exit 1
      g show-ref --verify -q refs/heads/wip-tmp && exit 1
      [ "$(g rev-parse refs/heads/feature/search 2>/dev/null)" = c31fc66a8c0c84a607953618040cdbe57d94a1ef ] || exit 1
      [ "$(g rev-parse refs/heads/experiment/old 2>/dev/null)" = 80d4b5e1d7bfc34b0af4f9de20a69df8425f52b7 ] || exit 1
      [ "$(g rev-parse refs/heads/main)" = 2f5ad82f3edc2b70f31bc7b7dd05206b66a0ee3d ]
    hint_context: |
      Hint 1: `git branch` lists branches; it also renames and deletes them. There are two delete flags, one of which refuses to throw away unmerged commits.
      Hint 2: `git branch -m OLD NEW` renames; `git branch -d NAME` is the safe delete (`-D` forces).
      Hint 3: `git branch -m wip-tmp feature/search` and `git branch -d hotfix/typo`; do not touch `experiment/old`.
    explanation_context: 'Because a branch is only a label, renaming and deleting it never edits commits. `-d` refuses when the branch has commits not reachable from your current branch, which protects work like `experiment/old`; `-D` overrides that. Deleted-but-unmerged commits can often be rescued from the reflog (day 15), but treat `-D` as a deliberate decision. The check confirms the surviving branches still point at their original commits.'
    solution_script: |
      cd /home/labuser/work/day-12/app
      git switch -q main
      git branch -d hotfix/typo 2>/dev/null || true
      git branch -m wip-tmp feature/search 2>/dev/null || true
  - id_key: branch-at-commit
    title: Point a branch at an older commit
    points: 25
    is_stateful: true
    description: |
      Create a branch `release/1.0` that points exactly at the commit whose subject is `Add health endpoint` (not at the tip of `main`). Finish with `main` checked out and a clean working tree.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-12/app
      g() { git -C "$R" "$@"; }
      want=$(g log refs/heads/main --format=%H --grep='^Add health endpoint$' -1)
      [ -n "$want" ] || exit 1
      [ "$(g rev-parse refs/heads/release/1.0 2>/dev/null)" = "$want" ] || exit 1
      [ "$(g symbolic-ref --short HEAD 2>/dev/null)" = main ] || exit 1
      [ -z "$(g status --porcelain)" ]
    hint_context: |
      Hint 1: `git log --oneline` shows the hashes. A branch can be created at any commit, not just where you are.
      Hint 2: `git branch NAME START-POINT` creates without switching; the start point is a hash or `HEAD~N`.
      Hint 3: `git switch main; git branch -f release/1.0 $(git log --format=%h --grep='^Add health endpoint$' -1)`.
    explanation_context: 'Every git command that takes a branch also takes any commit-ish: a hash, a tag, `HEAD~2`, `main^`. Creating a release branch at an older commit is how you cut a release from a known-good point while `main` keeps moving. `git switch --detach HASH` checks out a commit with no branch; commits made there belong to no branch and are easy to lose.'
    solution_script: |
      cd /home/labuser/work/day-12/app
      git switch -q main
      git branch -f release/1.0 "$(git log --format=%H --grep='^Add health endpoint$' -1 main)"
  - id_key: push-upstream
    title: Publish a branch and track it
    points: 20
    is_stateful: true
    description: |
      `app` has a remote named `origin` (a bare repository next to it, no network needed). Push `feature/login` to `origin` so that it exists there and so that `feature/login` **tracks** `origin/feature/login` (a later plain `git push` or `git pull` needs no arguments).
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-12
      g() { git -C "$D/app" "$@"; }
      loc=$(g rev-parse refs/heads/feature/login 2>/dev/null) || exit 1
      [ "$(git -C "$D/origin.git" rev-parse refs/heads/feature/login 2>/dev/null)" = "$loc" ] || exit 1
      [ "$(g config --get branch.feature/login.remote)" = origin ] || exit 1
      [ "$(g config --get branch.feature/login.merge)" = refs/heads/feature/login ]
    hint_context: |
      Hint 1: `git remote -v` shows where `origin` points. Pushing a new branch can also record it as the upstream in one step.
      Hint 2: the flag is `-u` (`--set-upstream`), followed by the remote and branch name.
      Hint 3: `git push -u origin feature/login`.
    explanation_context: 'A remote is just another repository URL; `origin` is its conventional name. A push copies commits and updates a branch there. The upstream (`branch.<name>.remote` and `.merge` in `.git/config`) tells git which remote branch a local branch pairs with, which powers `git status` ("ahead/behind") and argument-free push and pull. The check reads the bare repository directly, so a push that did not happen cannot pass.'
    solution_script: |
      cd /home/labuser/work/day-12/app
      git push -q -u origin feature/login
---

A branch lets you work on something without disturbing the line everyone depends on. In git it costs nothing, because a branch is only a 41-byte file naming one commit. Understand that and the rest of git (merge, rebase, reset) stops being magic.

## Branches and HEAD

`HEAD` normally points to a branch; the branch points to a commit; each commit points to its parent. Committing creates a new commit and moves the *current* branch label to it.

```bash
git branch                      # list local branches (* marks the current one)
git switch -c feature/login     # create and switch (older: git checkout -b)
git switch main                 # go back
git log --oneline --graph --all # see all labels on the graph
```

Switching branches rewrites your working tree to match the target, so commit or stash your edits first. Names with slashes (`feature/login`, `hotfix/typo`) are a convention that groups branches; they are not folders.

[[lab-task:1]]

## Listing, renaming and deleting

```bash
git branch -m old new           # rename
git branch -d name              # delete, but only if fully merged
git branch -D name              # delete even if unmerged (loses the only reference)
git branch --merged main        # branches already contained in main
git branch --no-merged main     # branches with work main does not have
```

Make `--merged` and `--no-merged` part of your clean-up routine: the first list is safe to delete, the second needs a decision.

[[lab-task:2]]

## Start points and detached HEAD

Any commit-ish works as a start point: a hash, `HEAD~3`, a tag, another branch.

```bash
git branch release/1.0 4f2a9c1  # label an old commit, stay where you are
git switch --detach 4f2a9c1     # look around; HEAD points at a commit, not a branch
git switch -                    # back to the previous branch
```

A **detached HEAD** is fine for looking and testing. If you commit there, give the work a branch (`git switch -c rescue`) before leaving, or the commit becomes unreachable.

[[lab-task:3]]

## Remotes and upstream tracking

A remote is a named URL to another repository, a bare one on a server or, here, a folder.

```bash
git remote -v                          # list remotes
git push -u origin feature/login       # publish and set upstream
git status                             # "Your branch is up to date with 'origin/feature/login'"
git branch -vv                         # each branch with its upstream and ahead/behind
git fetch                              # update origin/* without touching your branches
```

`origin/feature/login` is a **remote-tracking branch**: your last known copy of the remote's branch. `fetch` updates it, `pull` is fetch plus merge.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d12-q1", "type": "mcq",
    "prompt": "You are on feature/login and run `git commit`. What moves?",
    "options": [
      {"id": "a", "text": "Only the feature/login label, to the new commit"},
      {"id": "b", "text": "Both feature/login and main"},
      {"id": "c", "text": "Only HEAD, and no branch"},
      {"id": "d", "text": "Nothing until you push"}
    ],
    "correct": "a",
    "explanation": "HEAD names the current branch, and committing advances that one branch label to the new commit. Other branches stay where they were." },
  { "id": "d12-q2", "type": "mcq",
    "prompt": "`git branch -d experiment` refuses with 'not fully merged'. What is the right reaction?",
    "options": [
      {"id": "a", "text": "Check what the branch holds (git log main..experiment) and merge it or knowingly use -D"},
      {"id": "b", "text": "Always use -D"},
      {"id": "c", "text": "Delete the .git directory"},
      {"id": "d", "text": "Rename it to experiment-old and forget it"}
    ],
    "correct": "a",
    "explanation": "The refusal means the branch has commits no other branch contains. Look first, then merge or delete on purpose." }
] }
```
