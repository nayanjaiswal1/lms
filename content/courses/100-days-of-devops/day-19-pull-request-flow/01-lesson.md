---
kind: lesson
id_key: 100-days/day-19/lesson
course: 100-days-of-devops
section: day-19-pull-request-flow
section_title: "Day 19: Pull-request flow with patches"
section_position: 22
title: "Day 19: What a pull request really is"
position: 0
estimated_minutes: 60
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 60
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-19
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/seed" "$D/origin.git" "$D/bob.git" "$D/fork.git" "$D/incoming" "$D/outgoing" "$D/project"
      git init -q --bare -b main "$D/origin.git"
      git init -q --bare -b main "$D/bob.git"
      git init -q --bare -b main "$D/fork.git"
      git init -q -b main "$D/seed"
      cd "$D/seed"
      n=0
      commit() { # name email message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="$1" GIT_AUTHOR_EMAIL="$2"
        export GIT_COMMITTER_NAME="$1" GIT_COMMITTER_EMAIL="$2"
        export GIT_AUTHOR_DATE="2024-03-09T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-09T09:0$n:00+0000"
        git add -A
        git commit -q -m "$3"
      }
      printf 'Helo, world\n' > greeting.txt
      commit "Seed Bot" seed@example.com "Initial project"
      printf '# project\n' > README.md
      commit "Seed Bot" seed@example.com "Add README"
      git push -q "$D/origin.git" main
      git switch -q -c alice-license
      printf 'MIT License\n' > LICENSE
      commit "Alice Contrib" alice@example.com "Add license"
      mkdir -p "$D/incoming"
      git format-patch -1 -q -o "$D/incoming" >/dev/null
      git switch -q main
      git switch -q -c retry-logic
      printf '#!/bin/bash\nretry() { "$@" || "$@"; }\n' > retry.sh
      commit "Bob Dev" bob@example.com "Add retry helper"
      printf 'Use retry CMD to run a command twice.\n' > RETRY.md
      commit "Bob Dev" bob@example.com "Document retry helper"
      git push -q "$D/bob.git" main retry-logic
      cd "$D"
      rm -rf "$D/seed"
      git clone -q "$D/origin.git" "$D/project"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: format-patch
    title: Turn your branch into a patch series
    points: 30
    is_stateful: true
    description: |
      In `/home/labuser/work/day-19/project`, create a branch `topic/greeting-fix` from `origin/main` with **two commits**: one that fixes the typo in `greeting.txt` (it must read `Hello, world`) and one that adds anything else you like (for example a `CHANGELOG.md`). Then write one patch file per commit into the folder `/home/labuser/work/day-19/outgoing/` with the command designed for this. Leave `main` as it is.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-19
      P=$D/project
      b=refs/heads/topic/greeting-fix
      git -C "$P" rev-parse -q --verify $b >/dev/null || exit 1
      n=$(git -C "$P" rev-list --count refs/remotes/origin/main..$b)
      [ "$n" -ge 2 ] || exit 1
      [ "$(ls "$D"/outgoing/*.patch 2>/dev/null | wc -l)" = "$n" ] || exit 1
      git -C "$P" show $b:greeting.txt | grep -qx 'Hello, world' || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      git clone -q "$D/origin.git" "$T/c" >/dev/null 2>&1 || exit 1
      cd "$T/c" || exit 1
      git -c user.name=v -c user.email=v@example.com am -q "$D"/outgoing/*.patch >/dev/null 2>&1 || exit 1
      [ "$(git rev-parse 'HEAD^{tree}')" = "$(git -C "$P" rev-parse "$b^{tree}")" ]
    hint_context: |
      Hint 1: this is the same flow as `git commit`, but the output is e-mail style files. The command to export commits has `format` in its name.
      Hint 2: `git format-patch origin/main -o ../outgoing` writes one numbered file for every commit that `origin/main` does not have.
      Hint 3: `git switch -c topic/greeting-fix origin/main; sed -i 's/^Helo/Hello/' greeting.txt; git commit -am "Fix greeting typo"; echo x > CHANGELOG.md; git add CHANGELOG.md; git commit -m "Add changelog"; git format-patch origin/main -o ../outgoing`.
    explanation_context: 'A patch is a commit rendered as a mail: author, date, message and diff in one file, numbered `[PATCH 1/2]`, `[PATCH 2/2]` so the order is clear. Projects such as the Linux kernel still review this way, and hosted pull requests are the same idea with a web page. The check proves the series is real by applying it with `git am` to a fresh clone of the remote and comparing the resulting tree with your branch, so a hand-edited or partial series fails.'
    solution_script: |
      cd /home/labuser/work/day-19/project
      git fetch -q origin
      git switch -q main
      git switch -q -C topic/greeting-fix origin/main
      sed -i 's/^Helo/Hello/' greeting.txt
      git commit -q -am "Fix greeting typo"
      echo "- Fixed greeting typo" > CHANGELOG.md
      git add CHANGELOG.md
      git commit -q -m "Add changelog"
      rm -rf ../outgoing
      git format-patch -q origin/main -o ../outgoing >/dev/null
      git switch -q main
  - id_key: request-pull
    title: Ask a maintainer to pull
    points: 30
    is_stateful: true
    description: |
      Publish `topic/greeting-fix` to your public copy, the bare repository `/home/labuser/work/day-19/fork.git` (add it as the remote `fork`). Then generate the pull request message for the maintainer's `origin/main` with the git command for that, and save its output in `/home/labuser/work/day-19/outgoing/pull-request.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-19
      P=$D/project
      F=$D/fork.git
      b=topic/greeting-fix
      tip=$(git -C "$P" rev-parse refs/heads/$b) || exit 1
      [ "$(git -C "$F" rev-parse refs/heads/$b 2>/dev/null)" = "$tip" ] || exit 1
      f=$D/outgoing/pull-request.txt
      base=$(git -C "$P" rev-parse refs/remotes/origin/main)
      grep -q "The following changes since commit $base" "$f" || exit 1
      grep -q "are available in the Git repository at" "$f" || exit 1
      grep -q "$F" "$f" || exit 1
      grep -q "$b" "$f" || exit 1
      grep -q "$tip" "$f"
    hint_context: |
      Hint 1: a pull request names a place the maintainer can fetch from, so the branch must exist there first.
      Hint 2: `git remote add fork PATH; git push fork topic/greeting-fix`, then `git request-pull START URL BRANCH`.
      Hint 3: `git remote add fork /home/labuser/work/day-19/fork.git; git push fork topic/greeting-fix; git request-pull origin/main /home/labuser/work/day-19/fork.git topic/greeting-fix > ../outgoing/pull-request.txt`.
    explanation_context: '`git request-pull` prints the summary a maintainer needs: the base commit you built on, the repository URL, the branch, the commit list and a diffstat. It checks that the URL really has your commit, which is why you push first. That is exactly what a web "pull request" automates: a branch on a public copy plus a message asking for it to be merged. The check compares the file with your real branch tip and the real bare fork.'
    solution_script: |
      cd /home/labuser/work/day-19/project
      F=/home/labuser/work/day-19/fork.git
      git remote get-url fork >/dev/null 2>&1 || git remote add fork "$F"
      git push -q -f fork topic/greeting-fix
      mkdir -p ../outgoing
      git request-pull origin/main "$F" topic/greeting-fix > ../outgoing/pull-request.txt
  - id_key: apply-contribution
    title: Apply a contributor's patch
    points: 30
    is_stateful: true
    description: |
      Alice sent the patch file in `/home/labuser/work/day-19/incoming/`. On `main` of `project`, apply it so her **authorship is preserved** (author `alice@example.com`) and add your own `Signed-off-by` line as maintainer. Do not create the commit by hand.
    verification_script: |
      #!/bin/bash
      P=/home/labuser/work/day-19/project
      g() { git -C "$P" "$@"; }
      [ "$(g rev-parse --abbrev-ref HEAD)" = main ] || exit 1
      c=$(g log main --author=alice@example.com --format=%H -1)
      [ -n "$c" ] || exit 1
      [ "$(g log -1 --format=%s "$c")" = "Add license" ] || exit 1
      [ "$(g log -1 --format=%ce "$c")" = student@mindforge.dev ] || exit 1
      g log -1 --format=%B "$c" | grep -qx 'Signed-off-by: Dev Student <student@mindforge.dev>' || exit 1
      [ "$(g show "$c:LICENSE")" = "MIT License" ] || exit 1
      [ ! -d "$P/.git/rebase-apply" ]
    hint_context: |
      Hint 1: `git apply` only changes files. The mail-aware counterpart creates the commit for you.
      Hint 2: `git am` reads a patch file; one flag adds a `Signed-off-by` trailer for you.
      Hint 3: `git switch main; git am --signoff ../incoming/*.patch`.
    explanation_context: '`git am` creates a commit from a patch file, keeping the original author, date and message, while the committer becomes you. `--signoff` appends your `Signed-off-by` trailer, the convention for saying you handled the patch. If a patch does not apply, `git am` stops; fix it and `git am --continue`, or `git am --abort`. The check reads author and committer separately, so a hand-made commit with the same text fails.'
    solution_script: |
      cd /home/labuser/work/day-19/project
      git am --abort >/dev/null 2>&1 || true
      git switch -q main
      git reset -q --hard origin/main
      git am -q --signoff /home/labuser/work/day-19/incoming/*.patch
  - id_key: merge-pull
    title: Merge a contributor's branch from their repository
    points: 35
    is_stateful: true
    description: |
      Bob published his work as branch `retry-logic` in the bare repository `/home/labuser/work/day-19/bob.git`. Fetch it and merge it into `main` with a **merge commit** (no fast-forward), directly from that path, without adding a remote. His commits must keep his authorship. Your working tree must be clean afterwards.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-19
      P=$D/project
      g() { git -C "$P" "$@"; }
      bob=$(git -C "$D/bob.git" rev-parse refs/heads/retry-logic) || exit 1
      [ "$(g rev-list --parents -1 refs/heads/main | wc -w)" = 3 ] || exit 1
      [ "$(g rev-parse refs/heads/main^2)" = "$bob" ] || exit 1
      [ "$(g log -1 --format=%ae "$bob")" = bob@example.com ] || exit 1
      g show refs/heads/main:retry.sh >/dev/null || exit 1
      [ -z "$(g status --porcelain)" ] || exit 1
      [ -z "$(g remote | grep -x bob)" ]
    hint_context: |
      Hint 1: `git pull` accepts a repository path and a branch name instead of a configured remote.
      Hint 2: `git pull --no-ff PATH BRANCH` fetches and merges in one step, always creating a merge commit.
      Hint 3: `git switch main; git pull --no-rebase --no-ff /home/labuser/work/day-19/bob.git retry-logic`.
    explanation_context: 'This is the original pull-request workflow: the maintainer pulls straight from the contributor''s repository. `git pull URL BRANCH` is `fetch` plus `merge`; because the contributor''s commits are preserved, the history shows who wrote what, and the merge commit records that the maintainer accepted them. Cherry-picking Bob''s commits would copy the changes but not link his branch, which the check detects by looking at the merge commit''s second parent.'
    solution_script: |
      cd /home/labuser/work/day-19/project
      git merge --abort >/dev/null 2>&1 || true
      git switch -q main
      a=$(git log main --author=alice@example.com --format=%H -1)
      if [ -n "$a" ]; then git reset -q --hard "$a"; else git reset -q --hard origin/main; fi
      git pull -q --no-rebase --no-ff --no-edit /home/labuser/work/day-19/bob.git retry-logic
---

A "pull request" is not a GitHub invention. Git itself has the whole workflow built in: a contributor sends commits as patch files or points the maintainer at a branch, and the maintainer applies or pulls them. Hosted pull requests are a web page over exactly these commands. Today you play both roles without any hosting service.

## Roles and layout

```
origin.git   the project's official bare repository (maintainer)
project/     your clone of origin
fork.git     your public copy that others can fetch from
bob.git      another contributor's public copy
incoming/    patches e-mailed to you
outgoing/    patches you send
```

The flow: branch from the latest `main`, commit in small logical steps, publish or export, wait for review, address feedback, and let the maintainer merge. Keep each branch about one change; reviewers read commits, so make every commit tell one story.

## Contributor: export your commits

```bash
git switch -c topic/greeting-fix origin/main
# ... commit ...
git format-patch origin/main -o ../outgoing   # one file per commit not in origin/main
git format-patch -v2 origin/main              # a second round after review: v2-0001-...
git format-patch --cover-letter origin/main   # adds 0000 with a summary
```

Each file is a mail: `From`, `Date`, `Subject: [PATCH 1/2] ...`, the message, a `---` line, a diffstat and the diff. Anyone can try it with `git am` in a clean clone.

[[lab-task:1]]

## Contributor: ask for a pull

Instead of mailing patches you can publish your branch and mail a short request:

```bash
git remote add fork /srv/git/fork.git
git push fork topic/greeting-fix
git request-pull origin/main /srv/git/fork.git topic/greeting-fix > pull-request.txt
```

The output lists the base commit, URL, branch, commit titles and diffstat. It warns if the URL does not contain your tip, so push before you generate it.

[[lab-task:2]]

## Maintainer: apply a patch

```bash
git am --signoff incoming/0001-Add-license.patch   # new commit, author kept
git am --3way *.patch                              # try a three-way merge when context differs
git am --continue | --skip | --abort               # when one patch fails
git apply --check PATCH                            # test without changing anything
git log --format='%an | %cn | %s' -3               # author vs committer
```

`git apply` changes files only; `git am` also makes the commit with the original author, date and message. The committer is you, so both names stay in history.

[[lab-task:3]]

## Maintainer: pull from a contributor

```bash
git pull --no-ff /srv/git/bob.git retry-logic   # fetch + merge in one step
git fetch /srv/git/bob.git retry-logic          # or inspect first
git log --oneline main..FETCH_HEAD              # what Bob adds
git diff main...FETCH_HEAD                      # his changes since the merge base
git merge --no-ff FETCH_HEAD
```

Review before merging: read the log and the diff, run the tests, then merge. Prefer `--no-ff` for outside contributions so the merge commit marks the decision.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d19-q1", "type": "mcq",
    "prompt": "A reviewer asks you to change one of your two patches. What is the usual way to send the update?",
    "options": [
      {"id": "a", "text": "Amend or rebase your commits, then send the whole series again as v2"},
      {"id": "b", "text": "Send only a diff of the change on top of v1"},
      {"id": "c", "text": "Delete the repository and start over"},
      {"id": "d", "text": "Ask the reviewer to edit the files by hand"}
    ],
    "correct": "a",
    "explanation": "Review happens per commit, so you rewrite your unpublished commits and resend the full series marked v2 (git format-patch -v2). Rewriting is fine because the commits were never merged." },
  { "id": "d19-q2", "type": "mcq",
    "prompt": "`git request-pull` warns that it found no match for your tip commit at the URL. What went wrong?",
    "options": [
      {"id": "a", "text": "You have not pushed the branch to that URL yet"},
      {"id": "b", "text": "The maintainer rejected the request"},
      {"id": "c", "text": "Your commits have no author"},
      {"id": "d", "text": "The patch series is too long"}
    ],
    "correct": "a",
    "explanation": "request-pull asks the remote what it has. If your tip is not there, the maintainer could not fetch it, so push first and run the command again." }
] }
```
