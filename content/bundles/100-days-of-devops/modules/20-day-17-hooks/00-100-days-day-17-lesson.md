---
kind: lesson
stable_key: 100-days/day-17/lesson
course: 100-days-of-devops
section: day-17-hooks
section_title: 'Day 17: Git hooks (pre-commit, commit-msg)'
section_position: 20
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 17: Automate the checks you keep forgetting'
estimated_minutes: 55
source:
  - original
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
