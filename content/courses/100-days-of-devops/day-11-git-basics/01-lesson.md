---
kind: lesson
id_key: 100-days/day-11/lesson
course: 100-days-of-devops
section: day-11-git-basics
section_title: "Day 11: Init, stage, commit, log"
section_position: 13
title: "Day 11: Build history one commit at a time"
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
    D=/home/labuser/work/day-11
    mkdir -p "$D"
    # Identity assumption for the whole git block: every commit you make is by Dev Student.
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/legacy" "$D/answers.txt"
      git init -q -b main "$D/legacy"
      cd "$D/legacy"
      n=0
      commit() { # author, message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="$1" GIT_AUTHOR_EMAIL="$(echo "$1" | tr A-Z a-z)@example.com"
        export GIT_COMMITTER_NAME="$GIT_AUTHOR_NAME" GIT_COMMITTER_EMAIL="$GIT_AUTHOR_EMAIL"
        export GIT_AUTHOR_DATE="2024-03-01T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-01T09:0$n:00+0000"
        git add -A
        git commit -q -m "$2"
      }
      printf '#!/bin/bash\necho "app v1"\n' > app.sh;               commit Alice "Add app skeleton"
      printf 'retries=3\n' > retry.conf;                             commit Bob "Add retry config"
      printf '#!/bin/bash\necho "[app] v1"\n' > app.sh;             commit Alice "Tune log format"
      printf 'retries=5\n' > retry.conf;                             commit Bob "Raise retry limit"
      printf '# Legacy tool\n' > README.md;                          commit Alice "Add README"
      printf '# Legacy tool\n\nRuns the app.\n' > README.md;         commit Bob "Describe the tool"
      touch "$D/.seeded"
    fi
  files:
  - path: day-11/starter/README.md
    content: |
      # Shop

      A tiny deploy toolbox.
  - path: day-11/starter/hello.sh
    content: |
      #!/bin/bash
      echo "hello from shop"
  - path: day-11/starter/deploy.sh
    content: |
      #!/bin/bash
      set -euo pipefail
      echo "deploying to ${1:-staging}"
  - path: day-11/starter/debug.log
    content: |
      2024-03-01 debug: noisy output nobody wants in history
  - path: day-11/starter/secrets.env
    content: |
      API_TOKEN=do-not-commit-me
  tasks:
  - id_key: init-commit
    title: Create a repository with a first commit
    points: 20
    is_stateful: true
    description: |
      Create a new repository in `/home/labuser/work/day-11/shop` whose branch is `main`. Copy `README.md` and `hello.sh` from `/home/labuser/work/day-11/starter/` into it and record them in **one** commit with the message `Initial commit`. The repository must have a clean working tree afterwards.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-11/shop
      g() { git -C "$R" "$@"; }
      [ "$(g rev-parse --show-toplevel 2>/dev/null)" = "$R" ] || exit 1
      [ "$(g symbolic-ref --short HEAD 2>/dev/null)" = main ] || exit 1
      [ "$(g rev-list --max-parents=0 HEAD | wc -l)" = 1 ] || exit 1
      root=$(g rev-list --max-parents=0 HEAD)
      [ "$(g log -1 --format=%s "$root")" = "Initial commit" ] || exit 1
      [ "$(g ls-tree -r --name-only "$root" | sort | tr '\n' ' ')" = "README.md hello.sh " ] || exit 1
      g show "$root:hello.sh" | grep -q 'hello from shop' || exit 1
      g show "$root:README.md" | grep -q '^# Shop' || exit 1
      [ -z "$(g status --porcelain)" ]
    hint_context: |
      Hint 1: a repository is created with one command run inside (or pointed at) the directory; then files must be staged before they can be committed.
      Hint 2: `git init -b main`, copy the two files in, `git add`, `git commit -m`.
      Hint 3: `mkdir shop && cd shop && git init -b main && cp ../starter/README.md ../starter/hello.sh . && git add README.md hello.sh && git commit -m "Initial commit"`.
    explanation_context: '`git init` creates the hidden `.git` directory that holds the whole history; the folder around it is just the working tree. A commit is a snapshot of whatever is in the index (the staging area), not of the working tree, so `git add` must come first. The check reads the real commit graph: the root commit, its message and the files in its tree.'
    solution_script: |
      cd /home/labuser/work/day-11
      rm -rf shop
      mkdir shop
      cd shop
      git init -q -b main
      cp ../starter/README.md ../starter/hello.sh .
      git add README.md hello.sh
      git commit -q -m "Initial commit"
  - id_key: stage-ignore
    title: Commit only what belongs in history
    points: 25
    is_stateful: true
    description: |
      Copy `deploy.sh`, `debug.log` and `secrets.env` from `starter/` into `shop`. Make a second commit with the message `Add deploy script` that contains `deploy.sh` and a `.gitignore`, where `.gitignore` makes git ignore `*.log` and `secrets.env`. `debug.log` and `secrets.env` must still exist in the folder, must not be in any commit, and `git status` must be clean.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-11/shop
      g() { git -C "$R" "$@"; }
      [ "$(g rev-list --count HEAD 2>/dev/null)" = 2 ] || exit 1
      [ "$(g log -1 --format=%s)" = "Add deploy script" ] || exit 1
      [ "$(g ls-tree -r --name-only HEAD | sort | tr '\n' ' ')" = ".gitignore README.md deploy.sh hello.sh " ] || exit 1
      g show HEAD:deploy.sh | grep -q 'deploying to' || exit 1
      [ -f "$R/debug.log" ] && [ -f "$R/secrets.env" ] || exit 1
      g check-ignore -q debug.log && g check-ignore -q secrets.env || exit 1
      [ -z "$(g status --porcelain)" ] || exit 1
      [ "$(g log --format=%s HEAD~1)" = "Initial commit" ]
    hint_context: |
      Hint 1: `git status` shows what is untracked; a `.gitignore` file lists patterns git should stop reporting. The ignore file itself is normally committed.
      Hint 2: write the patterns one per line, then `git add` the two files by name (not `git add -A` or `.`) before committing.
      Hint 3: `printf '*.log\nsecrets.env\n' > .gitignore; git add .gitignore deploy.sh; git commit -m "Add deploy script"`.
    explanation_context: 'The index is a draft of the next commit. Adding files by name (or `git add -p` for parts of files) keeps noise and secrets out; `git add .` stages everything that is not ignored. A `.gitignore` only affects untracked files: once a file is committed, ignoring it later does not remove it from history, which is why secrets must be kept out before the first commit.'
    solution_script: |
      cd /home/labuser/work/day-11/shop
      git reset -q --hard "$(git rev-list --max-parents=0 HEAD)"
      cp ../starter/deploy.sh ../starter/debug.log ../starter/secrets.env .
      printf '*.log\nsecrets.env\n' > .gitignore
      git add .gitignore deploy.sh
      git commit -q -m "Add deploy script"
  - id_key: read-history
    title: Answer questions from the log
    points: 25
    is_stateful: true
    description: |
      `/home/labuser/work/day-11/legacy` is an existing repository (do not change it). Write `/home/labuser/work/day-11/answers.txt` with exactly these three lines, answers taken from its history:
      `added-retry=` the full 40-character hash of the commit that **added** the file `retry.conf`;
      `bob-commits=` how many commits are authored by Bob;
      `last-app-change=` the subject line of the newest commit that touched `app.sh`.
    verification_script: |
      #!/bin/bash
      L=/home/labuser/work/day-11/legacy
      A=/home/labuser/work/day-11/answers.txt
      [ "$(git -C "$L" rev-parse HEAD)" = 280907a6b87be84c9b78343b9bd9756903179adb ] || exit 1
      [ -f "$A" ] || exit 1
      w1=$(git -C "$L" log --diff-filter=A --format=%H -- retry.conf)
      w2=$(git -C "$L" rev-list --count --author=Bob HEAD)
      w3=$(git -C "$L" log -1 --format=%s -- app.sh)
      [ -n "$w1" ] && [ -n "$w3" ] || exit 1
      [ "$(wc -l < "$A")" = 3 ] || exit 1
      grep -qxF "added-retry=$w1" "$A" && grep -qxF "bob-commits=$w2" "$A" && grep -qxF "last-app-change=$w3" "$A"
    hint_context: |
      Hint 1: `git log` can filter by author, by file path and by the kind of change a commit made to a path.
      Hint 2: `--diff-filter=A` keeps commits that Added a path; `--author=NAME`, `--format=%H` / `%s` choose the output; `-1` limits to one commit; `--` separates paths.
      Hint 3: `git log --diff-filter=A --format=%H -- retry.conf`, `git rev-list --count --author=Bob HEAD`, `git log -1 --format=%s -- app.sh`, each run with `-C legacy` or inside it.
    explanation_context: 'History is data you can query: `git log` filters by author, date, message (`--grep`), path and change type, and `--format` lets you extract exactly the field you need. Knowing who added a file or last changed a line is the first step of every "when did this break" investigation. The check re-computes the answers from the repository itself, and verifies you did not rewrite it.'
    solution_script: |
      L=/home/labuser/work/day-11/legacy
      {
        echo "added-retry=$(git -C "$L" log --diff-filter=A --format=%H -- retry.conf)"
        echo "bob-commits=$(git -C "$L" rev-list --count --author=Bob HEAD)"
        echo "last-app-change=$(git -C "$L" log -1 --format=%s -- app.sh)"
      } > /home/labuser/work/day-11/answers.txt
  - id_key: log-alias
    title: A graph view as a git alias
    points: 15
    is_stateful: true
    description: |
      Create a **global** git alias named `lg` so that `git lg` shows the history as a one-line-per-commit graph of all branches with ref names (`--oneline --graph --decorate --all`).
    verification_script: |
      #!/bin/bash
      a=$(git config --global --get alias.lg) || exit 1
      for f in --oneline --graph --decorate --all; do grep -q -- "$f" <<<"$a" || exit 1; done
      out=$(git -C /home/labuser/work/day-11/legacy lg 2>/dev/null) || exit 1
      [ "$(wc -l <<<"$out")" = 6 ] && head -1 <<<"$out" | grep -q '^\* ' && grep -q 'Add app skeleton' <<<"$out"
    hint_context: |
      Hint 1: aliases live in the `[alias]` section of your git config; `git config` can write them.
      Hint 2: the value is the git command without the word `git`.
      Hint 3: `git config --global alias.lg "log --oneline --graph --decorate --all"`.
    explanation_context: 'Aliases are stored in `~/.gitconfig` (global) or `.git/config` (one repo). The alias expands to a git subcommand with options, so `git lg` becomes `git log --oneline --graph --decorate --all`. The check runs your alias against the legacy repository and counts its six commits.'
    solution_script: |
      git config --global alias.lg "log --oneline --graph --decorate --all"
---

Version control is the shared memory of every DevOps team: code, pipelines, Kubernetes manifests and runbooks all live in git. Today you build a repository from nothing and learn to read one. Git works entirely offline, so everything here happens in your sandbox.

All your commits in this block are made as `Dev Student <student@mindforge.dev>`; the lab setup writes that to your global git config, which is where git looks for the author of each commit.

## Init and the first commit

Git tracks three places. The **working tree** is your files. The **index** (staging area) is a draft of the next commit. The **repository** (`.git/`) stores committed snapshots. You move changes working tree to index with `git add`, index to repository with `git commit`.

```bash
mkdir demo && cd demo
git init -b main                  # creates .git/ with an initial branch called main
echo "hello" > hello.txt
git status                        # hello.txt is untracked
git add hello.txt                 # stage it
git commit -m "Initial commit"    # snapshot the index
```

A commit has a hash that identifies it, an author, a message, and a pointer to its parent. The first commit has no parent and is called the **root commit**.

[[lab-task:1]]

## Staging with care and ignoring files

Stage by name, not blindly. `git add -p` lets you stage parts of a file. `git diff` shows unstaged changes, `git diff --staged` shows what the next commit will contain, and `git restore --staged FILE` unstages a file without touching your edits.

```bash
git status -s                     # short form: ?? untracked, M modified, A added
printf '*.log\n.env\n' > .gitignore
git add .gitignore app.conf
git commit -m "Add config"
```

`.gitignore` lists patterns (`*.log`, `build/`, `.env`) for files git should not offer to track. It only affects files that are not tracked yet; a file you already committed stays tracked until you `git rm --cached` it, and its old content stays in history. So decide what is secret before the first commit.

[[lab-task:2]]

## Reading history

`git log` walks the commit graph backwards from `HEAD`. A few options carry most of the value:

```bash
git log --oneline                          # one line per commit
git log --author=Bob --since=2.weeks       # filter by who and when
git log --grep='retry'                     # filter by message
git log -- path/to/file                    # only commits that touched the path
git log --diff-filter=A -- file            # only the commit that added it
git log --format='%h %an %s'               # custom output: hash, author, subject
git show <hash>                            # one commit with its diff
git blame file                             # who last changed each line
```

A hash can be abbreviated while it stays unique, and `HEAD~1` means the parent of `HEAD`.

[[lab-task:3]]

## Config and aliases

Git reads three config layers, later ones winning: system, global (`~/.gitconfig`) and repository (`.git/config`). `git config --list --show-origin` shows each value with its source. Aliases save typing, and the graph view below is the one you will reach for in the next lessons.

```bash
git config --global alias.st "status -s"
git config --global alias.lg "log --oneline --graph --decorate --all"
git lg
```

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d11-q1", "type": "mcq",
    "prompt": "You edit app.conf, run `git add app.conf`, then edit it again and run `git commit -m Update`. What does the commit contain?",
    "options": [
      {"id": "a", "text": "The first edit only, because a commit snapshots the index"},
      {"id": "b", "text": "Both edits, because git commits the file as it is on disk"},
      {"id": "c", "text": "Nothing, because the file changed after staging"},
      {"id": "d", "text": "Only the second edit"}
    ],
    "correct": "a",
    "explanation": "A commit records the staged content. The second edit is still an unstaged change until you run git add again." },
  { "id": "d11-q2", "type": "mcq",
    "prompt": "You committed secrets.env by mistake and then added it to .gitignore. What is true now?",
    "options": [
      {"id": "a", "text": "The file is still tracked and still in history; ignoring only affects untracked files"},
      {"id": "b", "text": "Git removed it from history automatically"},
      {"id": "c", "text": "The file is deleted from your disk"},
      {"id": "d", "text": "Nothing was committed because it is ignored"}
    ],
    "correct": "a",
    "explanation": "Ignore rules do not apply to tracked files. You must git rm --cached the file and, because the secret is in old commits, rotate it." }
] }
```
