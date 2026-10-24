---
kind: lesson
id_key: 100-days/day-17/lesson
course: 100-days-of-devops
section: day-17-hooks
section_title: "Day 17: Git hooks (pre-commit, commit-msg)"
section_position: 20
title: "Day 17: Automate the checks you keep forgetting"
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
    D=/home/labuser/work/day-17
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/svc"
      git init -q -b main "$D/svc"
      cd "$D/svc"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-07T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-07T09:0$n:00+0000"
        git add -A
        git commit -q -m "$1"
      }
      printf '# svc\n' > README.md
      printf '#!/bin/bash\necho "svc running"\n' > app.sh
      commit "Initial service"
      printf '#!/bin/bash\necho start # DEBUG_TRACE\n' > legacy.sh
      commit "Add legacy script"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: pre-commit-guard
    title: Block debug leftovers before commit
    points: 30
    is_stateful: true
    description: |
      In `/home/labuser/work/day-17/svc` install a `pre-commit` hook in the repository's own hooks directory that **rejects a commit when any line being added contains `DEBUG_TRACE`**. Only newly added lines count: `legacy.sh` already contains the word in old history, and an unrelated edit to that file must still be committable. The hook must be executable.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-17/svc
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cp -a "$R" "$T/c"; cd "$T/c" || exit 1
      [ -x .git/hooks/pre-commit ] || exit 1
      G="git -c user.name=v -c user.email=v@example.com -c core.hooksPath=$T/c/.git/hooks"
      echo 'x=1 # DEBUG_TRACE' > new.sh; git add new.sh
      if $G commit -q -m "feat: bad" >/dev/null 2>&1; then exit 1; fi
      [ -z "$(git log --format=%s --grep='^feat: bad$')" ] || exit 1
      git reset -q; rm -f new.sh
      echo 'echo done' >> legacy.sh; git add legacy.sh
      $G commit -q -m "fix: legacy" >/dev/null 2>&1 || exit 1
      echo more >> README.md; git add README.md
      $G commit -q -m "docs: readme" >/dev/null 2>&1
    hint_context: |
      Hint 1: hooks are executable files named after the event inside `.git/hooks/`. A non-zero exit code aborts the commit. Only `git diff --cached` shows what is about to be committed.
      Hint 2: `git diff --cached -U0` prints added lines starting with `+`; pipe it to `grep`. Remember `chmod +x`.
      Hint 3: `printf '#!/bin/bash\nif git diff --cached -U0 | grep "^+" | grep -v "^+++" | grep -q DEBUG_TRACE; then echo "remove the debug marker" >&2; exit 1; fi\n' > .git/hooks/pre-commit; chmod +x .git/hooks/pre-commit`.
    explanation_context: 'A hook is any executable git runs at a lifecycle point; `pre-commit` runs before the message is even asked for, and a non-zero exit stops the commit. Grepping the staged diff (not the working tree) checks exactly what would be committed, and looking only at `+` lines avoids blocking edits near old text. The check clones your repository and tries real commits, so a file that is not executable, or a hook that always fails or always passes, is caught.'
    solution_script: |
      cd /home/labuser/work/day-17/svc
      git config --local --unset core.hooksPath 2>/dev/null || true
      cat > .git/hooks/pre-commit <<'HOOK'
      #!/bin/bash
      if git diff --cached -U0 | grep '^+' | grep -v '^+++' | grep -q 'DEBUG_TRAC[E]'; then
        echo "pre-commit: remove the debug marker before committing" >&2
        exit 1
      fi
      exit 0
      HOOK
      chmod +x .git/hooks/pre-commit
  - id_key: commit-msg-format
    title: Enforce conventional commit messages
    points: 30
    is_stateful: true
    description: |
      Install a `commit-msg` hook in `.git/hooks` that rejects any commit whose **first line** is not in the form `type: summary` or `type(scope): summary`, where `type` is one of `feat`, `fix`, `docs`, `chore`. The summary must be non-empty and follow `: ` (colon and a space). Keep the `pre-commit` hook working. The hook must be executable.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-17/svc
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      cp -a "$R" "$T/c"; cd "$T/c" || exit 1
      [ -x .git/hooks/commit-msg ] || exit 1
      G="git -c user.name=v -c user.email=v@example.com -c core.hooksPath=$T/c/.git/hooks"
      for m in "feat: add login" "fix(api): handle nil" "docs: update readme" "chore: bump deps"; do
        $G commit -q --allow-empty -m "$m" >/dev/null 2>&1 || exit 1
      done
      for m in "update stuff" "feat add login" "feat:nospace" "wip: later" "feat: " "Fix: caps"; do
        if $G commit -q --allow-empty -m "$m" >/dev/null 2>&1; then exit 1; fi
      done
    hint_context: |
      Hint 1: git passes the path of the file holding the message as `$1`. Read the first line with `head -n1 "$1"`.
      Hint 2: use `grep -Eq` with an anchored regular expression and exit 1 when it does not match.
      Hint 3: `printf '#!/bin/bash\nhead -n1 "$1" | grep -Eq "^(feat|fix|docs|chore)(\\([a-z0-9-]+\\))?: .+" || { echo "bad commit message" >&2; exit 1; }\n' > .git/hooks/commit-msg; chmod +x .git/hooks/commit-msg`.
    explanation_context: 'commit-msg runs after you wrote the message and receives the message file as its first argument, so it can validate or even rewrite it. Consistent prefixes like `feat:` and `fix:` let tools generate changelogs and choose semantic version bumps (day 16). The check tries good and bad messages in a throwaway clone, so a hook that always accepts or always rejects fails.'
    solution_script: |
      cd /home/labuser/work/day-17/svc
      git config --local --unset core.hooksPath 2>/dev/null || true
      cat > .git/hooks/commit-msg <<'HOOK'
      #!/bin/bash
      if ! head -n1 "$1" | grep -Eq '^(feat|fix|docs|chore)(\([a-z0-9-]+\))?: .+'; then
        echo "commit-msg: use 'type: summary' with type feat|fix|docs|chore" >&2
        exit 1
      fi
      exit 0
      HOOK
      chmod +x .git/hooks/commit-msg
  - id_key: share-hooks
    title: Version the hooks for the whole team
    points: 40
    is_stateful: true
    description: |
      Files in `.git/hooks` are never cloned, so teammates do not get them. Move both hooks into a tracked folder `.githooks/` at the repository root, **commit** them with their executable bit (the commit itself must pass your hooks), and point this clone at the folder with the **repository-local** setting `core.hooksPath` set to `.githooks`. A fresh clone with that setting must enforce both rules. Careful: the hook source (pattern and message) must not contain the forbidden word literally, or the hook blocks its own commit.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-17/svc
      g() { git -C "$R" "$@"; }
      [ "$(g config --local --get core.hooksPath)" = .githooks ] || exit 1
      for h in pre-commit commit-msg; do
        [ "$(g ls-tree HEAD ".githooks/$h" | cut -d' ' -f1)" = 100755 ] || exit 1
      done
      [ -z "$(g status --porcelain)" ] || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      git clone -q "$R" "$T/c" >/dev/null 2>&1 || exit 1
      cd "$T/c" || exit 1
      G="git -c user.name=v -c user.email=v@example.com -c core.hooksPath=.githooks"
      echo 'x=1 # DEBUG_TRACE' > new.sh; git add new.sh
      if $G commit -q -m "feat: bad" >/dev/null 2>&1; then exit 1; fi
      git reset -q; rm -f new.sh
      if $G commit -q --allow-empty -m "update stuff" >/dev/null 2>&1; then exit 1; fi
      $G commit -q --allow-empty -m "fix(ci): ok" >/dev/null 2>&1
    hint_context: |
      Hint 1: `git config core.hooksPath DIR` makes git look in DIR instead of `.git/hooks`. A path inside the repository can be committed like any file.
      Hint 2: `mkdir .githooks; cp .git/hooks/pre-commit .git/hooks/commit-msg .githooks/` keeps the executable bit; `git add` records it. For the self-trip problem write the pattern as `DEBUG_TRAC[E]` in grep: the regex matches the word, the source text does not.
      Hint 3: `mkdir -p .githooks; cp .git/hooks/{pre-commit,commit-msg} .githooks/; git config core.hooksPath .githooks; git add .githooks; git commit -m "chore: share git hooks"`.
    explanation_context: '`core.hooksPath` is the standard way to share hooks: the folder is versioned, reviewed and updated like code, and each developer runs one `git config` after cloning (or a setup script does). git tracks only the executable bit, so mode 100755 is what makes the hooks work on other machines. The `[E]` trick makes a pattern that matches a word without containing it. Remember hooks are a convenience: anyone can skip them with `--no-verify`, so teams repeat the checks in CI or a server-side hook.'
    solution_script: |
      cd /home/labuser/work/day-17/svc
      mkdir -p .githooks
      cp .git/hooks/pre-commit .git/hooks/commit-msg .githooks/
      chmod +x .githooks/pre-commit .githooks/commit-msg
      git config --local core.hooksPath .githooks
      git add .githooks
      git diff --cached --quiet || git commit -q -m "chore: share git hooks"
---

You will forget to remove the debug print, and so will everyone else. A hook turns "please remember" into "git will not let you". Today you write two hooks, test them, and learn why a hook that lives in `.git/hooks` is not a team policy until you share it.

## What a hook is

A hook is an executable file in `.git/hooks/` named after an event. Git runs it at that point and, for most hooks, aborts the operation if it exits non-zero.

| Hook | Runs | Typical use |
|---|---|---|
| `pre-commit` | before the commit message is asked for | lint, format, block secrets or debug code |
| `commit-msg` | after the message is written; `$1` is the message file | enforce message format |
| `pre-push` | before a push | run tests |
| `pre-receive` / `update` | on the server | reject pushes (the enforceable ones) |

`git init` fills `.git/hooks` with `*.sample` files; remove `.sample` and make the file executable to activate one. Any language works, the first line `#!/bin/bash` decides. `git commit --no-verify` skips pre-commit and commit-msg.

## pre-commit: look at what is staged

Inspect the **index**, not the working tree: that is what would be committed.

```bash
git diff --cached --name-only           # staged file names
git diff --cached -U0                   # staged changes, no context lines
git diff --cached -U0 | grep '^+' | grep -v '^+++'   # only added lines
```

```bash
#!/bin/bash
# .git/hooks/pre-commit
if git diff --cached -U0 | grep '^+' | grep -v '^+++' | grep -q 'password='; then
  echo "pre-commit: possible secret" >&2
  exit 1
fi
```

Test a hook the way users meet it: stage something bad, run `git commit`, and read the message. `echo $?` after running the hook script by hand shows its status.

[[lab-task:1]]

## commit-msg: validate the message

Git writes the message to a file and passes its path as `$1`. Check the first line against a pattern.

```bash
#!/bin/bash
# .git/hooks/commit-msg
head -n1 "$1" | grep -Eq '^(feat|fix)(\(.+\))?: .+' || {
  echo "use 'feat: ...' or 'fix(scope): ...'" >&2
  exit 1
}
```

The `type(scope): summary` shape is the Conventional Commits style. It makes history searchable and lets release tools derive the next semantic version (day 16): `fix` gives a patch bump, `feat` a minor one, and `feat!` a major one.

[[lab-task:2]]

## Sharing hooks with the team

`.git/hooks` is part of your clone's private metadata, so `git clone` never copies it. Two ways to share:

```bash
mkdir .githooks && cp .git/hooks/pre-commit .githooks/   # tracked folder, committed like code
git config core.hooksPath .githooks                      # tell git to use it (per clone)
```

`core.hooksPath` is local config, so each person runs that line once (put it in `make setup` or a README). Tools such as pre-commit or husky automate the same idea.

Hooks are a speed bump for honest mistakes, not a security boundary: `--no-verify` or a missing setup skips them. Anything that must hold repeats in CI or a server-side `pre-receive` hook.

One gotcha you will meet right now: a grep for the word `DEBUG_TRACE` also matches the hook file that contains that word. Writing the pattern as `DEBUG_TRAC[E]` (and keeping the word out of the error message) fixes it, because the regex still matches the word but the source text no longer does.

[[lab-task:3]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d17-q1", "type": "mcq",
    "prompt": "You copied a script into .git/hooks/pre-commit, yet bad commits still go through and git prints a hint about the hook being ignored. What is the most likely cause?",
    "options": [
      {"id": "a", "text": "The file is not executable"},
      {"id": "b", "text": "Hooks only run on the server"},
      {"id": "c", "text": "The hook must be named pre-commit.sh"},
      {"id": "d", "text": "Hooks run only after git gc"}
    ],
    "correct": "a",
    "explanation": "Git runs only executable hook files; without the execute bit it ignores the file (newer versions warn). Fix with chmod +x. The name must be exactly pre-commit, with no extension." },
  { "id": "d17-q2", "type": "mcq",
    "prompt": "Your team wants a rule that no one can ever push a commit without a ticket ID in the message. Where should it be enforced?",
    "options": [
      {"id": "a", "text": "In a server-side hook or CI, because client hooks can be skipped or never installed"},
      {"id": "b", "text": "In a client commit-msg hook only"},
      {"id": "c", "text": "In the README"},
      {"id": "d", "text": "In .gitignore"}
    ],
    "correct": "a",
    "explanation": "Client hooks help the developer but are optional (--no-verify, no setup). Server-side pre-receive hooks or CI checks run for everyone and can reject the push." }
] }
```
