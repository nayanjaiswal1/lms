---
kind: lesson
id_key: 100-days/day-14/lesson
course: 100-days-of-devops
section: day-14-conflicts
section_title: "Day 14: Conflict resolution"
section_position: 16
title: "Day 14: Resolve conflicts without fear"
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
    D=/home/labuser/work/day-14
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/config"
      git init -q -b main "$D/config"
      cd "$D/config"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-04T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-04T09:0$n:00+0000"
        git add -A
        git commit -q -m "$1"
      }
      printf 'timeout=30\nlog=info\ncache=on\nretries=1\n' > app.conf
      printf 'http=80\nadmin=9000\n' > ports.conf
      printf 'libfoo=1.0\nlibbar=2.0\n' > deps.lock
      printf '# Config\n' > README.md
      commit "Initial config"
      git branch feature/timeout
      git branch feature/ports
      git branch feature/lock
      printf 'timeout=60\nlog=info\ncache=on\nretries=5\n' > app.conf; commit "Tune app config"
      printf 'http=8080\nadmin=9000\n' > ports.conf;                   commit "Move http port"
      printf 'libfoo=1.1\nlibbar=2.0\n' > deps.lock;                   commit "Bump libfoo"
      printf '# Config\n\nDependencies are pinned in deps.lock.\n' > README.md; commit "Document deps"
      git switch -q feature/timeout
      printf 'timeout=45\nlog=info\ncache=on\nretries=1\n' > app.conf; commit "Set timeout 45"
      git switch -q feature/ports
      printf 'http=80\nhttps=8443\nadmin=9000\n' > ports.conf;         commit "Add https listener"
      printf 'http: plain, https: TLS, admin: internal\n' > ports.md; commit "Document ports"
      git switch -q feature/lock
      printf 'libfoo=1.2\nlibbar=2.1\n' > deps.lock;                   commit "Regenerate lock"
      git switch -q main
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: conflict-style
    title: Make conflict markers show the base
    points: 15
    is_stateful: true
    description: |
      In the repository `/home/labuser/work/day-14/config`, set the **repository-local** config option that makes conflict markers include the common ancestor's version (the `diff3` or `zdiff3` style). Do not change it globally.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-14/config
      v=$(git -C "$R" config --local --get merge.conflictstyle) || exit 1
      [ "$v" = diff3 ] || [ "$v" = zdiff3 ]
    hint_context: |
      Hint 1: this is a `merge.*` setting; `git config` writes to the repo's own `.git/config` when run inside it without `--global`.
      Hint 2: the option is `merge.conflictStyle`; valid values include `diff3` and `zdiff3`.
      Hint 3: `cd config; git config merge.conflictStyle zdiff3`.
    explanation_context: 'By default a conflict shows only "ours" and "theirs", so you must guess what each side changed. diff3/zdiff3 adds a `|||||||` section with the original text, which makes the intent of both edits obvious. Settings in `.git/config` apply to one repository only and override the global file. The check reads the local file, so a global setting does not count.'
    solution_script: |
      cd /home/labuser/work/day-14/config
      git config merge.conflictStyle zdiff3
  - id_key: merge-conflict
    title: Resolve a merge conflict
    points: 30
    is_stateful: true
    description: |
      `main` set `timeout=60` and `retries=5` in `app.conf`; `feature/timeout` set `timeout=45`. Merge `feature/timeout` into `main`. Git will stop with a conflict. Resolve it so `app.conf` ends up with `timeout=45` **and** keeps `main`'s `retries=5` (the other two lines unchanged), then complete the merge. The result must be a merge commit with no conflict markers left in any file.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-14/config
      g() { git -C "$R" "$@"; }
      [ ! -f "$R/.git/MERGE_HEAD" ] || exit 1
      for m in $(g rev-list --first-parent --merges refs/heads/main); do
        [ "$(g rev-parse "$m^2")" = 08ce7a277a8b8955775996e1a59deb270aefb863 ] || continue
        g merge-base --is-ancestor 0be520147df922bafef524405175c041385e8a01 "$m^1" || continue
        [ "$(g show "$m:app.conf" | tr '\n' ' ')" = "timeout=45 log=info cache=on retries=5 " ] || exit 1
        g grep -qE '^(<<<<<<<|=======|>>>>>>>|\|\|\|\|\|\|\|)' "$m" && exit 1
        exit 0
      done
      exit 1
    hint_context: |
      Hint 1: after `git merge`, `git status` lists "both modified" files. Open the file: the lines between `<<<<<<<` and `>>>>>>>` are the competing versions.
      Hint 2: edit the file to the final content you want, delete every marker line, then `git add` the file and `git commit` to finish.
      Hint 3: `git merge feature/timeout` (conflict), write `timeout=45 log=info cache=on retries=5` as four lines into `app.conf`, `git add app.conf`, `git commit -m "Merge feature/timeout"`.
    explanation_context: 'A conflict happens when both sides changed the same lines differently, so git cannot choose. The merge pauses (`.git/MERGE_HEAD` exists), and the file contains markers: your side above `=======`, theirs below. You decide the final text, remove the markers, stage the file and commit; `git merge --abort` returns to before the merge. Never commit markers: the check scans the whole merge tree for them.'
    solution_script: |
      cd /home/labuser/work/day-14/config
      git merge --abort 2>/dev/null || true
      git rebase --abort 2>/dev/null || true
      git switch -q main
      git reset -q --hard 0be520147df922bafef524405175c041385e8a01
      git merge feature/timeout >/dev/null 2>&1 || true
      printf 'timeout=45\nlog=info\ncache=on\nretries=5\n' > app.conf
      git add app.conf
      git commit -q -m "Merge feature/timeout"
  - id_key: rebase-conflict
    title: Resolve a conflict during a rebase
    points: 30
    is_stateful: true
    description: |
      `main` moved the HTTP port to `8080`; `feature/ports` adds an `https=8443` line next to the old `http=80`. Rebase `feature/ports` onto `main`, resolve the conflict so `ports.conf` is exactly the lines `http=8080`, `https=8443`, `admin=9000` (in that order), and finish the rebase. No rebase may be left in progress.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-14/config
      g() { git -C "$R" "$@"; }
      [ ! -d "$R/.git/rebase-merge" ] && [ ! -d "$R/.git/rebase-apply" ] || exit 1
      p=$(g rev-parse refs/heads/feature/ports 2>/dev/null) || exit 1
      [ "$p" != beaba5c106a1eb330b76c9552a64d81400dca7a3 ] || exit 1
      g merge-base --is-ancestor refs/heads/main "$p" || exit 1
      [ "$(g rev-list --count refs/heads/main..$p)" = 2 ] || exit 1
      [ -z "$(g rev-list --merges refs/heads/main..$p)" ] || exit 1
      [ "$(g log -2 --format=%s "$p" | tr '\n' '|')" = "Document ports|Add https listener|" ] || exit 1
      [ "$(g show "$p:ports.conf" | tr '\n' ' ')" = "http=8080 https=8443 admin=9000 " ] || exit 1
      g cat-file -e "$p:ports.md" || exit 1
      ! g grep -qE '^(<<<<<<<|=======|>>>>>>>|\|\|\|\|\|\|\|)' "$p"
    hint_context: |
      Hint 1: during a rebase git applies your commits one at a time and stops at the first that conflicts. Fix, stage, then tell git to continue instead of committing.
      Hint 2: `git rebase main` (conflict), edit `ports.conf`, `git add ports.conf`, `git rebase --continue`. `git rebase --abort` undoes everything.
      Hint 3: set `GIT_EDITOR=true` before `git rebase --continue` if an editor opens and you want to keep the commit message.
    explanation_context: 'Rebase replays each of your commits on the new base, so it can conflict once per commit and you resolve each stop separately. In the middle of a rebase "ours" is the branch you are rebasing onto and "theirs" is your own commit being replayed, which is the opposite of a merge and a classic source of confusion. `git rebase --continue` records the resolved commit and moves on; `--abort` returns the branch exactly as it was.'
    solution_script: |
      cd /home/labuser/work/day-14/config
      git rebase --abort 2>/dev/null || true
      git merge --abort 2>/dev/null || true
      git switch -q feature/ports
      git reset -q --hard beaba5c106a1eb330b76c9552a64d81400dca7a3
      git rebase main >/dev/null 2>&1 || true
      printf 'http=8080\nhttps=8443\nadmin=9000\n' > ports.conf
      git add ports.conf
      GIT_EDITOR=true git rebase --continue >/dev/null
      git switch -q main
  - id_key: take-theirs
    title: Resolve by taking one whole side
    points: 25
    is_stateful: true
    description: |
      `deps.lock` is a generated file, so the rule is: on a conflict take the **incoming** branch's complete file instead of merging by hand. Merge `feature/lock` into `main` this way. The merge commit must contain `feature/lock`'s exact `deps.lock` and keep `main`'s README change.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-14/config
      g() { git -C "$R" "$@"; }
      [ ! -f "$R/.git/MERGE_HEAD" ] || exit 1
      for m in $(g rev-list --first-parent --merges refs/heads/main); do
        [ "$(g rev-parse "$m^2")" = 655c18830ce988ad5edcf8b9ead00737844c31e7 ] || continue
        [ "$(g rev-parse "$m:deps.lock")" = "$(g rev-parse 655c18830ce988ad5edcf8b9ead00737844c31e7:deps.lock)" ] || exit 1
        [ "$(g show "$m:README.md" | tr '\n' ' ')" = "# Config  Dependencies are pinned in deps.lock. " ] || exit 1
        g grep -qE '^(<<<<<<<|=======|>>>>>>>)' "$m" && exit 1
        exit 0
      done
      exit 1
    hint_context: |
      Hint 1: during a merge conflict git can check out one side's whole version of a path. Stage the result afterwards.
      Hint 2: `git checkout --theirs PATH` takes the incoming branch's version (in a merge, "theirs" is the branch you are merging in).
      Hint 3: `git merge feature/lock` (conflict in deps.lock), `git checkout --theirs deps.lock`, `git add deps.lock`, `git commit -m "Merge feature/lock"`.
    explanation_context: 'For generated or vendored files (lock files, compiled assets, translations) merging line by line is meaningless: pick one side and regenerate if needed. `git checkout --ours/--theirs PATH` replaces the file with that side''s version, `git add` marks it resolved. Mind the reversal: in a merge "ours" is your current branch, in a rebase "ours" is the base you are replaying onto. `git merge -X theirs` applies the same preference to every conflicting hunk automatically; use it with care.'
    solution_script: |
      cd /home/labuser/work/day-14/config
      git merge --abort 2>/dev/null || true
      git rebase --abort 2>/dev/null || true
      git switch -q main
      git reset -q --hard "$(git log --first-parent --merges --format=%H --grep='feature/timeout' -1)"
      git merge feature/lock >/dev/null 2>&1 || true
      git checkout --theirs deps.lock
      git add deps.lock
      git commit -q -m "Merge feature/lock"
---

Conflicts have a bad reputation they do not deserve. A conflict is git telling you "two people changed the same lines and I will not guess which is right". Resolving one is editing a file and saying you are done. The skill is staying calm and knowing which commands show where you are.

## What a conflict looks like

When `git merge` cannot combine changes automatically it stops and marks the files:

```text
<<<<<<< HEAD
timeout=60
||||||| parent of the other branch   (shown with diff3/zdiff3)
timeout=30
=======
timeout=45
>>>>>>> feature/timeout
```

Above `=======` is your current branch (`HEAD`), below is the branch being merged, and with the `diff3` or `zdiff3` style the middle section shows the common ancestor. Seeing the original text makes it clear what each side meant to change. `git status` lists "both modified" paths, and `git diff` shows the conflicts still open.

```bash
git config merge.conflictStyle zdiff3    # this repository only; add --global for all
```

[[lab-task:1]]

## Resolve a merge

The workflow is always the same: edit, stage, finish.

```bash
git merge feature/timeout        # CONFLICT (content): Merge conflict in app.conf
$EDITOR app.conf                 # choose the final text, delete all markers
git add app.conf                 # marks it resolved
git commit                       # concludes the merge (message prefilled)
git merge --abort                # or: give up and return to before the merge
```

Run the tests or at least `grep -rn '<<<<<<<' .` before committing. A conflict resolved wrongly looks like a clean commit, so read the final file instead of trusting that the markers are gone.

[[lab-task:2]]

## Resolve during a rebase

A rebase replays your commits one at a time, so a branch of five commits may conflict up to five times. Each time, resolve, stage and continue:

```bash
git rebase main                  # stops at the first conflicting commit
$EDITOR ports.conf
git add ports.conf
git rebase --continue            # replay the next commit
git rebase --abort               # forget it all
git rebase --skip                # drop this commit (rarely right)
```

Do not run `git commit` in the middle of a rebase; `--continue` does it. The side labels flip in a rebase: `HEAD`/ours is the branch you rebase onto, and theirs is the commit being replayed.

[[lab-task:3]]

## Taking a whole side, and tools that help

Some files should never be merged line by line.

```bash
git checkout --theirs deps.lock   # incoming version (merge) / your commit (rebase)
git checkout --ours deps.lock     # current branch's version
git add deps.lock
git merge -X theirs feature/lock  # prefer the incoming side for every conflicting hunk
git config rerere.enabled true    # remember resolutions and replay them next time
git log --merge -p                # only the commits involved in the conflict
```

If a conflict feels too big, abort and merge a smaller piece first or ask the other author to rebase. Prevention beats cure: short-lived branches, small commits and frequent syncs with `main` keep conflicts small.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d14-q1", "type": "mcq",
    "prompt": "You are halfway through `git rebase main` with a conflict and decide you cannot finish today. What returns your branch to exactly how it was?",
    "options": [
      {"id": "a", "text": "git rebase --abort"},
      {"id": "b", "text": "git commit -a and move on"},
      {"id": "c", "text": "git rebase --continue without resolving"},
      {"id": "d", "text": "Delete the file with conflict markers"}
    ],
    "correct": "a",
    "explanation": "--abort cancels the rebase and restores the branch as it was before you started. Committing or continuing with markers in files would record broken content." },
  { "id": "d14-q2", "type": "mcq",
    "prompt": "During `git rebase main`, what does `git checkout --theirs file` give you?",
    "options": [
      {"id": "a", "text": "Your own commit's version, the one being replayed"},
      {"id": "b", "text": "The version from main"},
      {"id": "c", "text": "The common ancestor"},
      {"id": "d", "text": "An empty file"}
    ],
    "correct": "a",
    "explanation": "In a rebase the roles reverse: ours is the branch you replay onto (main) and theirs is your commit being replayed. In a merge it is the other way around." }
] }
```
