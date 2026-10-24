---
kind: lesson
id_key: 100-days/day-20/lesson
course: 100-days-of-devops
section: day-20-bisect-history
section_title: "Day 20: Bisect and history surgery"
section_position: 23
title: "Day 20: Find the bad commit, then rewrite history safely"
position: 0
estimated_minutes: 65
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 65
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-20
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/calc" "$D/vault" "$D/bisect.log"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-10T09:$(printf %02d $n):00+0000" GIT_COMMITTER_DATE="2024-03-10T09:$(printf %02d $n):00+0000"
        git add -A
        git commit -q -m "$1"
      }
      git init -q -b main "$D/calc"
      cd "$D/calc"
      printf 'add() { echo $(( $1 + $2 )); }\nsub() { echo $(( $1 - $2 )); }\nmul() { echo $(( $1 * $2 )); }\n' > calc.sh
      printf '#!/bin/bash\ncd "$(dirname "$0")" && source ./calc.sh\n[ "$(add 2 3)" = 5 ] && [ "$(sub 9 4)" = 5 ] && [ "$(mul 4 5)" = 20 ]\n' > test.sh
      chmod +x test.sh
      printf '# calc\n' > README.md
      commit "Initial calculator"
      printf 'Source calc.sh and call add, sub, mul.\n' >> README.md;        commit "Document usage"
      printf '# Changelog\n' > CHANGELOG.md;                                commit "Add changelog"
      printf '0.1.0\n' > VERSION;                                          commit "Add version file"
      printf 'add() { echo $(( $1 + $2 )); }\nsub() { echo $(( $1 - $2 )); }\nmul() { echo $(( $1 * $2 - 1 )); }\n' > calc.sh
      commit "Optimize multiply"
      printf 'mod() { echo $(( $1 %% $2 )); }\n' > extra.sh;                commit "Add modulo helper"
      printf 'Helpers live in extra.sh.\n' >> README.md;                    commit "Update docs"
      printf -- '- modulo helper\n' >> CHANGELOG.md;                        commit "Add changelog entry"
      printf 'pow() { echo $(( $1 ** $2 )); }\n' >> extra.sh;               commit "Add power helper"
      printf 'Run ./test.sh before committing.\n' >> README.md;             commit "Tidy README"
      git tag cleanup-base
      git switch -q -c cleanup
      printf 'pow() { echo $(( $1 ** $2 )) }\n' > ops.sh;                   commit "Add power function"
      printf '# wip\n' >> ops.sh;                                           commit "wip"
      printf 'pow() { echo $(( $1 ** $2 )); }\n# wip\n' > ops.sh;           commit "fix typo in power"
      printf 'mod() { echo $(( $1 %% $2 )); }\n' >> ops.sh;                 commit "Add modulo function"
      printf 'pow() { echo $(( $1 ** $2 )); }\nmod() { echo $(( $1 %% $2 )); }\n' > ops.sh
      commit "oops remove wip comment"
      git switch -q main

      git init -q -b main "$D/vault"
      cd "$D/vault"
      n=0
      printf 'port=8080\n' > app.conf;                                      commit "Init app"
      printf 'API_KEY=hunter2\n' > secrets.env
      printf '#!/bin/bash\necho deploying\n' > deploy.sh;                   commit "Add deploy config"
      printf 'API_KEY=correct-horse\n' > secrets.env;                       commit "Rotate key"
      git tag v1
      printf '# vault\n' > README.md;                                       commit "Add docs"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: bisect-run
    title: Find the culprit with git bisect run
    points: 30
    is_stateful: true
    description: |
      In `/home/labuser/work/day-20/calc`, `./test.sh` passes on the first commit but fails on `main`. Let git find the **first bad commit** by itself with `git bisect` and the test script. Save the output of `git bisect log` in `/home/labuser/work/day-20/bisect.log`, then end the bisect (`git bisect reset`) so the repository is back on `main`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-20
      R=$D/calc
      L=$D/bisect.log
      C=f85c5b271553887370965be92f78e6c7eb9f7fd3
      [ -s "$L" ] || exit 1
      grep -q "^# first bad commit: \[$C\]" "$L" || exit 1
      [ ! -e "$R/.git/BISECT_START" ] || exit 1
      [ "$(git -C "$R" symbolic-ref --short HEAD)" = main ] || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cp -a "$R" "$T/c"; cd "$T/c" || exit 1
      git bisect replay "$L" >/dev/null 2>&1
      [ "$(git rev-parse -q --verify refs/bisect/bad)" = "$C" ]
    hint_context: |
      Hint 1: bisect does a binary search: you name one bad commit and one good commit, and it checks out the middle each time. A script lets it decide good or bad itself (exit code 0 is good).
      Hint 2: `git bisect start; git bisect bad main; git bisect good FIRST; git bisect run ./test.sh`, then `git bisect log > ../bisect.log` and `git bisect reset`.
      Hint 3: `git bisect start; git bisect bad main; git bisect good $(git rev-list --max-parents=0 main); git bisect run ./test.sh; git bisect log > ../bisect.log; git bisect reset`.
    explanation_context: 'Bisect finds the first bad commit in about log2(N) steps: 1000 commits need 10 tests. `bisect run` automates it: exit code 0 marks good, 1 to 127 (except 125) marks bad, 125 skips an untestable commit. The check replays your saved log in a throwaway copy and requires git itself to conclude the same culprit, so a log you did not generate by really marking commits does not pass.'
    solution_script: |
      cd /home/labuser/work/day-20/calc
      git bisect reset >/dev/null 2>&1 || true
      git switch -q main
      git bisect start >/dev/null
      git bisect bad main >/dev/null
      git bisect good "$(git rev-list --max-parents=0 main)" >/dev/null
      git bisect run ./test.sh >/dev/null 2>&1 || true
      git bisect log > ../bisect.log
      git bisect reset >/dev/null 2>&1
  - id_key: revert-culprit
    title: Undo the culprit without rewriting history
    points: 25
    is_stateful: true
    description: |
      `main` is shared, so do not reset or rewrite it. Add a new commit on `main` that undoes the culprit (`Optimize multiply`) using the command made for this. Afterwards `./test.sh` passes, the culprit and every later commit are still in history, and the working tree is clean.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-20/calc
      g() { git -C "$R" "$@"; }
      C=f85c5b271553887370965be92f78e6c7eb9f7fd3
      TIP=729bf1bb3d9b71b465a1b228215b571690b640da
      [ "$(g symbolic-ref --short HEAD)" = main ] || exit 1
      g merge-base --is-ancestor "$TIP" refs/heads/main || exit 1
      g merge-base --is-ancestor "$C" refs/heads/main || exit 1
      [ -n "$(g log refs/heads/main --format=%H --grep="This reverts commit $C" -1)" ] || exit 1
      [ -z "$(g status --porcelain)" ] || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      g archive refs/heads/main | tar -x -C "$T" || exit 1
      bash "$T/test.sh"
    hint_context: |
      Hint 1: `git reset` would rewrite shared history. The safe tool creates a new commit containing the opposite change.
      Hint 2: `git revert COMMIT` opens an editor for the message; add `--no-edit` to accept the default.
      Hint 3: `git switch main; git revert --no-edit f85c5b2` (use the hash bisect gave you).
    explanation_context: '`git revert` applies the inverse of a commit as a new commit whose message says `This reverts commit <hash>`. History keeps both, so people who already pulled are not disturbed. It works cleanly here because the later commits did not touch `calc.sh`; when they do, you resolve a conflict as on day 14. The check requires the old tip to stay an ancestor and the revert message to name the culprit.'
    solution_script: |
      cd /home/labuser/work/day-20/calc
      git revert --abort >/dev/null 2>&1 || true
      git switch -q main
      git reset -q --hard 729bf1bb3d9b71b465a1b228215b571690b640da
      git revert --no-edit f85c5b271553887370965be92f78e6c7eb9f7fd3 >/dev/null
  - id_key: rebase-squash
    title: Tidy a private branch with rebase -i
    points: 35
    is_stateful: true
    description: |
      The local branch `cleanup` (based on the tag `cleanup-base`) has five messy commits: `Add power function`, `wip`, `fix typo in power`, `Add modulo function`, `oops remove wip comment`. Rewrite it with an **interactive rebase** onto `cleanup-base` so it has exactly **two** commits, `Add power function` then `Add modulo function`, with the same final content as before. Do it non-interactively by setting `GIT_SEQUENCE_EDITOR` to a command that edits the todo list.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-20/calc
      g() { git -C "$R" "$@"; }
      [ "$(g rev-list --count cleanup-base..refs/heads/cleanup)" = 2 ] || exit 1
      [ "$(g log --reverse --format=%s cleanup-base..refs/heads/cleanup | paste -sd'|')" = "Add power function|Add modulo function" ] || exit 1
      [ "$(g rev-parse refs/heads/cleanup^{tree})" = a141d971ac23a84d66c1e24ceddb7ef1f4c118a3 ] || exit 1
      g merge-base --is-ancestor cleanup-base refs/heads/cleanup || exit 1
      g reflog show refs/heads/cleanup | grep -q 'rebase' || exit 1
      [ ! -d "$R/.git/rebase-merge" ]
    hint_context: |
      Hint 1: in the todo list each line starts with `pick`. Changing it to `fixup` melts that commit into the one above it and drops its message. `GIT_SEQUENCE_EDITOR` is the program git runs on the todo file.
      Hint 2: the todo lists commits oldest first: 1 power, 2 wip, 3 fix typo, 4 modulo, 5 oops. Make lines 2, 3 and 5 `fixup` with `sed -i`.
      Hint 3: `git switch cleanup; GIT_SEQUENCE_EDITOR="sed -i -e '2s/^pick/fixup/' -e '3s/^pick/fixup/' -e '5s/^pick/fixup/'" git rebase -i cleanup-base`.
    explanation_context: 'Interactive rebase replays commits and lets you `pick`, `reword`, `squash`, `fixup`, `edit` or `drop` each. `fixup` is `squash` that discards the message. Setting `GIT_SEQUENCE_EDITOR` replaces the editor for the todo list, which makes rebases scriptable (CI, tooling, labs). Because rebase creates new commits, only do this to commits nobody else has. The check needs the right two subjects, the same final tree, and a `rebase` entry in the branch reflog, so a reset-and-recommit shortcut fails.'
    solution_script: |
      cd /home/labuser/work/day-20/calc
      git rebase --abort >/dev/null 2>&1 || true
      git switch -q cleanup
      git reset -q --hard 65ebce57c2792698760d5c4f1c86b6db4b4ad3cd
      GIT_SEQUENCE_EDITOR="sed -i -e '2s/^pick/fixup/' -e '3s/^pick/fixup/' -e '5s/^pick/fixup/'" git rebase -i cleanup-base >/dev/null 2>&1
  - id_key: purge-secret
    title: Purge a leaked secret from all history
    points: 40
    is_stateful: true
    description: |
      In `/home/labuser/work/day-20/vault` the file `secrets.env` was committed (and rotated) in history and is also in the tag `v1`. In real life you would rotate the credentials first; here, remove `secrets.env` from **every commit on every branch and tag** with `git filter-branch`, keep all other files, and make sure no trace is left: no `refs/original` backup, and the old file contents must be gone from the object database (expire the reflog and prune).
    verification_script: |
      #!/bin/bash
      V=/home/labuser/work/day-20/vault
      g() { git -C "$V" "$@"; }
      [ -z "$(g log --all --format=%H -- secrets.env)" ] || exit 1
      [ -z "$(g for-each-ref refs/original)" ] || exit 1
      for s in 'API_KEY=hunter2' 'API_KEY=correct-horse'; do
        h=$(printf '%s\n' "$s" | g hash-object --stdin)
        ! g cat-file -e "$h" 2>/dev/null || exit 1
      done
      [ "$(g show refs/heads/main:app.conf)" = port=8080 ] || exit 1
      g show refs/heads/main:deploy.sh >/dev/null || exit 1
      g show refs/heads/main:README.md >/dev/null || exit 1
      [ "$(g rev-list --count refs/heads/main)" -ge 3 ] || exit 1
      g rev-parse -q --verify refs/tags/v1 >/dev/null || exit 1
      g show refs/tags/v1:deploy.sh >/dev/null || exit 1
      [ -z "$(g ls-tree -r --name-only refs/tags/v1 | grep -x secrets.env)" ]
    hint_context: |
      Hint 1: an index filter edits the index of every commit without checking files out, which is fast. `git rm --cached --ignore-unmatch FILE` is the command to run in it, and `-- --all` rewrites all refs. Tags need their own flag.
      Hint 2: filter-branch keeps a backup under `refs/original`, and the blobs stay in the reflog. Delete the backup refs, run `git reflog expire --expire=now --all`, then `git gc --prune=now`.
      Hint 3: `export FILTER_BRANCH_SQUELCH_WARNING=1; git filter-branch -f --index-filter 'git rm -q --cached --ignore-unmatch secrets.env' --tag-name-filter cat -- --all; git for-each-ref --format='delete %(refname)' refs/original | git update-ref --stdin; git reflog expire --expire=now --all; git gc -q --prune=now`.
    explanation_context: 'Deleting a file in a new commit does not remove it from history: every older commit, tag, the reflog and the packed objects still hold it. filter-branch rewrites every commit (new hashes), `--tag-name-filter cat` moves tags along, and the backup refs plus the reflog keep the old commits reachable until you remove them and prune. Newer projects use the separate `git filter-repo`, which does all of this in one command, but it is not part of git itself. If the repository was ever pushed, the secret must be considered leaked: rotate it, then force-push the rewritten history and ask everyone to re-clone.'
    solution_script: |
      cd /home/labuser/work/day-20/vault
      export FILTER_BRANCH_SQUELCH_WARNING=1
      git filter-branch -f --index-filter 'git rm -q --cached --ignore-unmatch secrets.env' --tag-name-filter cat -- --all >/dev/null 2>&1 || true
      git for-each-ref --format='delete %(refname)' refs/original | git update-ref --stdin
      git reflog expire --expire=now --all
      git gc -q --prune=now
---

Two skills separate calm engineers from panicked ones: finding which commit broke things without reading a hundred diffs, and fixing history without making it worse. Today you find a bug by binary search, undo it safely, tidy a private branch, and scrub a leaked secret.

## Find the culprit: git bisect

You know the code worked at an old commit and is broken now. `git bisect` checks out the commit halfway between, you say good or bad, and it halves the range again until one commit is left.

```bash
git bisect start
git bisect bad main                 # a commit where the bug exists
git bisect good v1.0.0              # a commit where it did not
# git checks out the middle; test it, then answer:
git bisect good      # or: git bisect bad  /  git bisect skip
git bisect log > bisect.log         # the record of your answers
git bisect reset                    # leave bisect, back on your branch
```

Automate it with a script. The exit code decides: `0` good, `1` to `127` bad (except `125`, which means "cannot test this commit, skip it").

```bash
git bisect run ./test.sh            # runs at every step until done
git bisect run sh -c 'make && ./check'
```

Keep the test script outside the repository (or committed in all commits) so every checkout can run it. Bisect works best with small, buildable commits, which is one more reason for the habits from days 11 and 12.

[[lab-task:1]]

## Undo without rewriting: git revert

On a shared branch you never remove the bad commit; you add a commit that cancels it.

```bash
git revert f85c5b2            # new commit "Revert ..." with "This reverts commit <hash>"
git revert --no-edit f85c5b2  # keep the default message
git revert -m 1 MERGE_HASH    # revert a merge commit: keep the first parent's side
git revert --abort            # if it conflicts and you change your mind
```

Revert is safe because it only adds history. Reset (day 15) and everything below is for commits that exist only on your machine.

[[lab-task:2]]

## Rewrite your own branch: rebase -i

Before opening a pull request, turn work-in-progress commits into a clean story. `git rebase -i BASE` shows a todo list, oldest first:

```
pick   1a2b3c4 Add power function
pick   5d6e7f8 wip
pick   9a8b7c6 fix typo in power
```

| Word | Effect |
|---|---|
| `pick` | keep as is |
| `reword` | keep, edit the message |
| `squash` | meld into the previous commit, combine messages |
| `fixup` | meld into the previous commit, drop this message |
| `edit` | stop here to amend or split |
| `drop` | delete the commit |

You can reorder lines to reorder commits. Two shortcuts: `git commit --fixup=HASH` creates a `fixup!` commit that `git rebase -i --autosquash BASE` places and fixes up automatically; and `GIT_SEQUENCE_EDITOR` replaces the editor, so scripts can do the rebase:

```bash
GIT_SEQUENCE_EDITOR="sed -i '2s/^pick/fixup/'" git rebase -i main
git rebase --abort      # give up, nothing changed
git reflog              # your way back if it went wrong (day 15)
```

The golden rule: never rewrite commits other people have.

[[lab-task:3]]

## Rewrite everything: filter-branch

Sometimes a file must vanish from all history: a password, a huge binary, a license-incompatible dependency. `git filter-branch` rewrites every commit through a filter.

```bash
git filter-branch --index-filter 'git rm -q --cached --ignore-unmatch secrets.env' \
    --tag-name-filter cat -- --all
git for-each-ref --format='delete %(refname)' refs/original | git update-ref --stdin
git reflog expire --expire=now --all && git gc --prune=now
```

Every commit gets a new hash, so afterwards the repository is incompatible with all existing clones. The standard tool today is `git filter-repo` (a separate install, faster and safer); the idea is the same. If a secret was ever pushed, assume it is public: revoke and rotate it first, because rewriting history cannot unpublish it.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d20-q1", "type": "mcq",
    "prompt": "You pushed a commit containing a live API key to a public repository. What do you do first?",
    "options": [
      {"id": "a", "text": "Revoke and rotate the key, then clean the history"},
      {"id": "b", "text": "Force-push a commit that deletes the file"},
      {"id": "c", "text": "Wait to see whether anyone notices"},
      {"id": "d", "text": "Delete the local branch"}
    ],
    "correct": "a",
    "explanation": "Once pushed, assume the secret was copied. Only revoking it makes it harmless; history rewriting is tidying afterwards." },
  { "id": "d20-q2", "type": "mcq",
    "prompt": "Inside `git bisect run ./check.sh`, the script cannot build one particular commit. Which exit code tells bisect to skip it?",
    "options": [
      {"id": "a", "text": "125"},
      {"id": "b", "text": "0"},
      {"id": "c", "text": "1"},
      {"id": "d", "text": "255"}
    ],
    "correct": "a",
    "explanation": "0 means good, 1 to 127 means bad, with 125 reserved for skip. Codes above 127 abort the bisect." }
] }
```
