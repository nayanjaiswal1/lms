---
kind: lesson
id_key: 100-days/day-15/lesson
course: 100-days-of-devops
section: day-15-stash-reset-reflog
section_title: "Day 15: Stash, reset, reflog recovery"
section_position: 17
title: "Day 15: Undo almost anything in git"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-15
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/vault"
      git init -q -b main "$D/vault"
      cd "$D/vault"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-05T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-05T09:0$n:00+0000"
        git add -A
        git commit -q -m "$1"
      }
      printf 'print("vault")\n' > app.py
      printf '1.0.0\n' > VERSION
      commit "Initial vault"
      printf 'def retry(f):\n    return f()\n' >> app.py;                commit "retry skeleton"
      printf 'def retry(f, n=3):\n    return f()\n' > retry.py;         commit "fix retry loop"
      printf 'audit: enabled\n' > audit.log;                              commit "Add audit log"
      git reset -q --hard HEAD~1
      printf '# wip: caching\n' >> app.py
      printf 'scratch notes\n' > scratch.txt
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: stash-wip
    title: Shelve unfinished work
    points: 20
    is_stateful: true
    description: |
      In `/home/labuser/work/day-15/vault` you have an edit to `app.py` and an untracked `scratch.txt` that are not ready to commit. Put **both** away in a single stash with the message `wip: experiment`, leaving a clean working tree.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-15/vault
      g() { git -C "$R" "$@"; }
      [ "$(g stash list | wc -l)" = 1 ] || exit 1
      g stash list --format=%gs | grep -q 'wip: experiment' || exit 1
      g show 'stash@{0}:app.py' | grep -q '^# wip: caching' || exit 1
      [ "$(g show 'stash@{0}^3:scratch.txt' 2>/dev/null)" = 'scratch notes' ] || exit 1
      [ -z "$(g status --porcelain)" ]
    hint_context: |
      Hint 1: `git stash` saves changes and restores a clean tree, but by default it ignores untracked files and uses an automatic message.
      Hint 2: `git stash push` accepts `-m` for the message and `-u` to include untracked files.
      Hint 3: `cd vault; git stash push -u -m "wip: experiment"`.
    explanation_context: 'A stash is a pair of hidden commits holding your index and working-tree changes; the third parent holds untracked files, which is why `-u` matters. It lets you switch tasks without a half-done commit. `git stash list` shows them, and a descriptive message keeps a list of several stashes readable. The check inspects the stash commits themselves.'
    solution_script: |
      cd /home/labuser/work/day-15/vault
      git stash pop -q 2>/dev/null || true
      git stash push -q -u -m "wip: experiment" || true
  - id_key: reset-soft
    title: Squash two commits with reset --soft
    points: 25
    is_stateful: true
    description: |
      The last two commits (`retry skeleton`, `fix retry loop`) belong together. Replace them with **one** commit with the message `Add retry logic` that has exactly the same final content, directly on top of `Initial vault`. Do not lose the file contents.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-15/vault
      g() { git -C "$R" "$@"; }
      c=$(g log refs/heads/main --first-parent --format=%H --grep='^Add retry logic$' -1)
      [ -n "$c" ] || exit 1
      [ "$(g rev-parse "$c^")" = 860d7ebff6233a056bcb24d2264f3f17e92b05ec ] || exit 1
      [ "$(g rev-parse "$c^{tree}")" = 0039972b10bf723561ebbc4d15729adef9fe498e ]
    hint_context: |
      Hint 1: `git reset` moves the branch label. One mode leaves all changes staged so you can commit them again.
      Hint 2: `git reset --soft HEAD~2` then `git commit -m ...`.
      Hint 3: `git reset --soft HEAD~2; git commit -m "Add retry logic"`.
    explanation_context: 'Reset has three modes: `--soft` moves the branch only (changes stay staged), `--mixed` (default) also resets the index (changes stay in files), `--hard` resets the working tree too and discards changes. Soft reset plus commit is the quick way to squash recent local commits. It rewrites history, so do it only before pushing. The check requires the new commit''s tree to equal the old tip''s tree byte for byte.'
    solution_script: |
      cd /home/labuser/work/day-15/vault
      git reset -q --hard d6f61da7a0197b73f083d22f634d88a3b3fa1bbe
      git reset -q --soft 860d7ebff6233a056bcb24d2264f3f17e92b05ec
      git commit -q -m "Add retry logic"
  - id_key: hotfix-pop
    title: Hotfix, then restore your stash
    points: 25
    is_stateful: true
    description: |
      Production needs a fix now. On top of `Add retry logic`, change `VERSION` to `1.0.1` and commit **only that** with a message starting with `Hotfix`. Then bring your shelved work back with the stash command that also removes the stash. Afterwards `app.py` has your `# wip: caching` edit uncommitted again and `scratch.txt` is back.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-15/vault
      g() { git -C "$R" "$@"; }
      g log -1 --format=%s | grep -q '^Hotfix' || exit 1
      [ "$(g log -1 --format=%s HEAD~1)" = "Add retry logic" ] || exit 1
      [ "$(g show HEAD:VERSION)" = 1.0.1 ] || exit 1
      ! g show HEAD:app.py | grep -q 'wip: caching' || exit 1
      [ -z "$(g stash list)" ] || exit 1
      grep -q '^# wip: caching' "$R/app.py" || exit 1
      [ "$(cat "$R/scratch.txt")" = 'scratch notes' ] || exit 1
      g status --porcelain | grep -q '^ M app.py'
    hint_context: |
      Hint 1: a stash is applied with one command that keeps it and one that drops it after applying.
      Hint 2: commit only one path with `git commit -m MSG VERSION`, then `git stash pop`.
      Hint 3: `echo 1.0.1 > VERSION; git commit -m "Hotfix: bump version" VERSION; git stash pop`.
    explanation_context: '`git stash pop` applies the newest stash and drops it; `apply` keeps it. If the stash conflicts with new commits, git leaves it in the list so nothing is lost. Committing with an explicit path commits only that file even when other files are modified, a safe way to ship a hotfix without sweeping WIP into it.'
    solution_script: |
      cd /home/labuser/work/day-15/vault
      echo 1.0.1 > VERSION
      git commit -q -m "Hotfix: bump version" VERSION || true
      if [ -n "$(git stash list)" ]; then git stash pop -q; fi
  - id_key: reflog-rescue
    title: Recover a commit nobody points to
    points: 30
    is_stateful: true
    description: |
      Earlier someone ran `git reset --hard` and lost a commit named `Add audit log`. No branch contains it any more, but git remembers where `HEAD` has been. Find the commit and create a branch `rescued` that points exactly at it.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-15/vault
      g() { git -C "$R" "$@"; }
      [ "$(g rev-parse refs/heads/rescued 2>/dev/null)" = 4506f113e4b6e955f69d8c1db4ca10df2abdda1b ] || exit 1
      [ "$(g log -1 --format=%s rescued)" = "Add audit log" ] || exit 1
      [ "$(g show rescued:audit.log)" = 'audit: enabled' ]
    hint_context: |
      Hint 1: git keeps a log of every position `HEAD` held, even for commits no branch reaches. It expires after weeks, not minutes.
      Hint 2: `git reflog` lists them; once you have the hash, a branch can be created at it.
      Hint 3: `git reflog | grep audit`, then `git branch rescued <hash>`.
    explanation_context: 'The reflog is a local journal of where HEAD and each branch pointed, so commits dropped by `reset --hard`, a bad rebase or a deleted branch stay reachable for about 90 days until garbage collection. Reflogs are never pushed; they exist only in this clone. To keep a rescued commit, give it a branch or tag straight away. `git fsck --lost-found` finds unreachable commits even without a reflog entry.'
    solution_script: |
      cd /home/labuser/work/day-15/vault
      h=$(git reflog --format='%H %gs' | grep -m1 ' commit: Add audit log' | cut -d' ' -f1)
      git branch -f rescued "$h"
---

Git rarely destroys committed work, but it will happily hide it from you. Today is the toolkit for the moments you think you lost something: shelve work in progress, move branch labels with `reset`, and find "lost" commits in the reflog.

## Stash: shelve work in progress

You are halfway through a change and need a clean tree to fix something else. Commit-ing half-work is noisy; stash it.

```bash
git stash push -u -m "wip: experiment"   # -u also takes untracked files
git stash list                           # stash@{0}: On main: wip: experiment
git stash show -p stash@{0}              # see what is inside
git stash pop                            # re-apply the newest and drop it
git stash apply stash@{1}                # re-apply a specific one, keep it
git stash drop stash@{1}                 # delete one
```

Stashes are local and temporary. If you will not return within a day, make a branch instead (`git stash branch NAME`).

[[lab-task:1]]

## Reset: move the branch label

`git reset TARGET` moves the current branch to TARGET. The mode decides what happens to the index and the files:

| Mode | Branch | Index | Working files |
|---|---|---|---|
| `--soft` | moves | kept (staged) | kept |
| `--mixed` (default) | moves | reset | kept |
| `--hard` | moves | reset | **overwritten** |

```bash
git reset --soft HEAD~2     # undo two commits, keep everything staged
git reset HEAD~1            # undo a commit, keep changes as unstaged edits
git reset --hard origin/main  # make the branch identical to the remote (destroys local edits)
git restore --staged file   # unstage one file (reset for a single path)
```

Reset rewrites history, so never use it on commits you have already pushed to a shared branch; use `git revert` (a new commit that undoes an old one) there.

[[lab-task:2]]

## Interrupted work and hotfixes

The usual dance: stash, fix, return. Commit a single path to keep unrelated edits out of the fix, and use `pop` to resume.

```bash
git stash push -u -m "wip"
echo 1.0.1 > VERSION
git commit -m "Hotfix: bump version" VERSION
git stash pop                # if it conflicts, git keeps the stash; resolve as on day 14
```

[[lab-task:3]]

## The reflog: your safety net

Every time `HEAD` or a branch moves, git appends a line to the reflog. A commit that nothing points to is still in the object database and in the reflog.

```bash
git reflog                          # HEAD@{0}, HEAD@{1}, ... with the action that moved HEAD
git reflog show main                # the same for one branch
git reset --hard HEAD@{2}           # return the branch to where it was two moves ago
git branch rescued 4f2a9c1          # keep a found commit by naming it
git fsck --lost-found               # last resort: list unreachable commits
```

Rescue first, think later: create the branch the moment you spot the commit. Entries expire after about 90 days (30 for unreachable ones), and reflogs live only in your clone, so a fresh clone cannot recover your mistakes.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d15-q1", "type": "mcq",
    "prompt": "You pushed a bad commit to a shared main branch. What is the appropriate way to undo it?",
    "options": [
      {"id": "a", "text": "git revert the commit and push the new commit"},
      {"id": "b", "text": "git reset --hard HEAD~1 and force-push"},
      {"id": "c", "text": "Delete the repository and reclone"},
      {"id": "d", "text": "git stash the commit"}
    ],
    "correct": "a",
    "explanation": "Revert adds a new commit that undoes the change without rewriting history others already have. Reset plus force-push breaks everyone's clones." },
  { "id": "d15-q2", "type": "mcq",
    "prompt": "You ran `git stash` and your new, never-added file notes.txt is still in the folder. Why?",
    "options": [
      {"id": "a", "text": "Stash ignores untracked files unless you pass -u"},
      {"id": "b", "text": "Stash only saves committed files"},
      {"id": "c", "text": "The file is hidden by .gitignore"},
      {"id": "d", "text": "Stash failed silently"}
    ],
    "correct": "a",
    "explanation": "By default stash saves tracked changes only. -u (--include-untracked) adds untracked files." }
] }
```
