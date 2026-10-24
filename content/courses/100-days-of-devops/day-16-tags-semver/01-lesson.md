---
kind: lesson
id_key: 100-days/day-16/lesson
course: 100-days-of-devops
section: day-16-tags-semver
section_title: "Day 16: Tags, releases, semantic versioning"
section_position: 19
title: "Day 16: Name your releases"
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
    D=/home/labuser/work/day-16
    mkdir -p "$D"
    git config --global user.name "Dev Student"
    git config --global user.email "student@mindforge.dev"
    git config --global init.defaultBranch main
    if [ ! -e "$D/.seeded" ]; then
      rm -rf "$D/greeter"
      git init -q -b main "$D/greeter"
      cd "$D/greeter"
      n=0
      commit() { # message: fixed identity and dates so hashes are reproducible
        n=$((n+1))
        export GIT_AUTHOR_NAME="Seed Bot" GIT_AUTHOR_EMAIL="seed@example.com"
        export GIT_COMMITTER_NAME="Seed Bot" GIT_COMMITTER_EMAIL="seed@example.com"
        export GIT_AUTHOR_DATE="2024-03-06T09:0$n:00+0000" GIT_COMMITTER_DATE="2024-03-06T09:0$n:00+0000"
        git add -A
        git commit -q -m "$1"
      }
      printf '0.1.0\n' > VERSION
      printf '#!/bin/bash\necho "usage: greeter [--shout] COMMAND"\n' > greeter.sh
      commit "Initial greeter"
      printf 'greet() { echo "Hello, $1"; }\n' >> greeter.sh;            commit "Add greet command"
      printf 'greet() { echo "Hello, $1!"; }\n' > greeter.sh;            commit "Fix greet typo"
      printf 'farewell() { echo "Bye, $1"; }\n' >> greeter.sh;           commit "Add farewell command"
      printf '#!/bin/bash\necho "usage: greeter COMMAND"\ngreet() { echo "Hello, $1!"; }\nfarewell() { echo "Bye, $1"; }\n' > greeter.sh
      commit "Remove deprecated --shout flag"
      git tag v1.0.1 "$(git log --format=%H --grep='^Fix greet typo$' -1)"
      git tag v1.2.0 "$(git log --format=%H --grep='^Add farewell command$' -1)"
      touch "$D/.seeded"
    fi
  tasks:
  - id_key: annotated-tag
    title: Tag the first release
    points: 20
    is_stateful: true
    description: |
      In `/home/labuser/work/day-16/greeter`, the commit named `Add greet command` is the first release. Mark it with an **annotated** tag `v1.0.0` that has a message (for example `First stable release`).
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-16/greeter
      g() { git -C "$R" "$@"; }
      c=$(g log main --format=%H --grep='^Add greet command$' -1)
      [ -n "$c" ] || exit 1
      [ "$(g cat-file -t refs/tags/v1.0.0 2>/dev/null)" = tag ] || exit 1
      [ "$(g rev-parse 'refs/tags/v1.0.0^{commit}')" = "$c" ] || exit 1
      [ -n "$(g for-each-ref --format='%(contents:subject)' refs/tags/v1.0.0)" ]
    hint_context: |
      Hint 1: `git log --oneline` shows the hash of the commit you want. A tag can be created at any commit, not only at HEAD.
      Hint 2: `git tag -a NAME -m MESSAGE COMMIT` creates an annotated tag.
      Hint 3: `git tag -a v1.0.0 -m "First stable release" <hash of Add greet command>`.
    explanation_context: 'A lightweight tag is just a name for a commit. An annotated tag is its own object with a tagger, date and message, so `git show v1.0.0` tells you who released it and why, and `git describe` and release tooling use annotated tags by default. The check requires the tag object type to be `tag`, which a lightweight tag (type `commit`) can never satisfy.'
    solution_script: |
      cd /home/labuser/work/day-16/greeter
      c=$(git log main --format=%H --grep='^Add greet command$' -1)
      git tag -f -a v1.0.0 -m "First stable release" "$c"
  - id_key: upgrade-lightweight
    title: Upgrade a lightweight tag
    points: 20
    is_stateful: true
    description: |
      A colleague created `v1.0.1` as a lightweight tag on the commit `Fix greet typo`. Replace it with an **annotated** tag of the same name on the same commit, with a message.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-16/greeter
      g() { git -C "$R" "$@"; }
      c=$(g log main --format=%H --grep='^Fix greet typo$' -1)
      [ -n "$c" ] || exit 1
      [ "$(g cat-file -t refs/tags/v1.0.1 2>/dev/null)" = tag ] || exit 1
      [ "$(g rev-parse 'refs/tags/v1.0.1^{commit}')" = "$c" ] || exit 1
      [ -n "$(g for-each-ref --format='%(contents:subject)' refs/tags/v1.0.1)" ]
    hint_context: |
      Hint 1: `git tag` refuses to overwrite an existing name unless you tell it to.
      Hint 2: `git tag -f -a NAME -m MESSAGE COMMIT` moves or replaces a tag. `git rev-parse v1.0.1` gives the commit it points at now.
      Hint 3: `git tag -f -a v1.0.1 -m "Fix greeting typo" v1.0.1^{commit}`.
    explanation_context: 'Tags are meant to be permanent, so git will not silently re-point one; `-f` is the explicit override. Re-pointing a tag that others already fetched is dangerous because their copies are not updated, which is why here we keep the same commit and only change the tag type. `v1.0.1^{commit}` means "the commit this tag ultimately points to", which works for both tag types.'
    solution_script: |
      cd /home/labuser/work/day-16/greeter
      c=$(git log main --format=%H --grep='^Fix greet typo$' -1)
      git tag -f -a v1.0.1 -m "Fix greeting typo" "$c"
  - id_key: fix-minor
    title: Fix a wrong version number
    points: 25
    is_stateful: true
    description: |
      `Add farewell command` adds a new feature without breaking anything, but someone tagged it `v1.2.0`. By semantic versioning it is `v1.1.0`. Remove the wrong tag and create `v1.1.0` as an **annotated** tag on that same commit. `v1.2.0` must not exist afterwards.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-16/greeter
      g() { git -C "$R" "$@"; }
      c=$(g log main --format=%H --grep='^Add farewell command$' -1)
      [ -n "$c" ] || exit 1
      ! g rev-parse -q --verify refs/tags/v1.2.0 >/dev/null || exit 1
      [ "$(g cat-file -t refs/tags/v1.1.0 2>/dev/null)" = tag ] || exit 1
      [ "$(g rev-parse 'refs/tags/v1.1.0^{commit}')" = "$c" ]
    hint_context: |
      Hint 1: `git tag -l` lists tags. A tag is deleted with its own flag.
      Hint 2: `git tag -d v1.2.0` deletes locally. Then create the new annotated tag on the commit the old one pointed to.
      Hint 3: `git tag -d v1.2.0; git tag -a v1.1.0 -m "Add farewell" <hash of Add farewell command>`.
    explanation_context: 'Semantic versioning is MAJOR.MINOR.PATCH: breaking change bumps MAJOR, backward-compatible feature bumps MINOR, bug fix bumps PATCH. A new feature after 1.0.1 is 1.1.0, so 1.2.0 skips a number and misleads anyone reading the history. Deleting and recreating is safe here because the tag was never published; once pushed, prefer a new version over rewriting a tag.'
    solution_script: |
      cd /home/labuser/work/day-16/greeter
      c=$(git log main --format=%H --grep='^Add farewell command$' -1)
      git tag -d v1.2.0 2>/dev/null || true
      git tag -f -a v1.1.0 -m "Add farewell command" "$c"
  - id_key: release-major
    title: Cut a breaking release
    points: 35
    is_stateful: true
    description: |
      The latest commit `Remove deprecated --shout flag` breaks existing users, so the next version is `2.0.0`. On `main`, write `2.0.0` into the file `VERSION`, commit it, and tag **that** commit with the annotated tag `v2.0.0`. The tag must point at the tip of `main`, and the working tree must be clean.
    verification_script: |
      #!/bin/bash
      R=/home/labuser/work/day-16/greeter
      g() { git -C "$R" "$@"; }
      tip=$(g rev-parse refs/heads/main)
      brk=$(g log main --format=%H --grep='^Remove deprecated --shout flag$' -1)
      [ -n "$brk" ] || exit 1
      [ "$(g cat-file -t refs/tags/v2.0.0 2>/dev/null)" = tag ] || exit 1
      [ "$(g rev-parse 'refs/tags/v2.0.0^{commit}')" = "$tip" ] || exit 1
      [ "$(g show "$tip:VERSION")" = 2.0.0 ] || exit 1
      g merge-base --is-ancestor "$brk" "$tip" || exit 1
      [ -z "$(g status --porcelain)" ]
    hint_context: |
      Hint 1: the tag has to contain the version bump, so make the commit first and tag afterwards.
      Hint 2: `echo 2.0.0 > VERSION; git commit -am "..."` then `git tag -a`.
      Hint 3: `echo 2.0.0 > VERSION; git commit -am "Release 2.0.0"; git tag -a v2.0.0 -m "Release 2.0.0"`.
    explanation_context: 'A release tag should point at a commit whose own files already say that version; otherwise a build from the tag reports the wrong number. The usual order is: bump the version file, commit, tag that commit. The check compares the file content at the tagged commit, so tagging first and bumping later fails.'
    solution_script: |
      cd /home/labuser/work/day-16/greeter
      git switch -q main
      if [ "$(git show HEAD:VERSION)" != 2.0.0 ]; then
        echo 2.0.0 > VERSION
        git commit -q -am "Release 2.0.0"
      fi
      git tag -f -a v2.0.0 -m "Release 2.0.0" HEAD
---

A commit hash is a terrible release name. Tags give a commit a human name, and semantic versioning gives that name a meaning. Today you tag, fix and cut releases in a small repository called `greeter`.

## Two kinds of tag

```bash
git tag v0.9                       # lightweight: only a name
git tag -a v1.0.0 -m "First release"   # annotated: a real object with tagger, date, message
git tag -a v1.0.0 -m "msg" 3f2a9c1     # tag an older commit, not just HEAD
git show v1.0.0                    # tag details, then the commit
git tag -l 'v1.*' --sort=-v:refname    # list, newest version first
```

Use annotated tags for releases. They carry who and why, can be GPG-signed (`-s`), and `git describe` prefers them.

[[lab-task:1]]

## Fixing and moving tags

Git will not overwrite a tag by accident. `-f` forces it, and `-d` deletes it.

```bash
git tag -f -a v1.0.1 -m "msg" v1.0.1^{commit}   # replace; ^{commit} peels any tag to its commit
git tag -d v1.0.1                               # delete locally
git push origin :refs/tags/v1.0.1               # delete on the remote (or: git push --delete origin v1.0.1)
```

Tags are not moved by `git pull`, so a re-pointed tag leaves other clones with the old one. Treat published tags as immutable and ship a new version instead.

[[lab-task:2]]

## Semantic versioning

`MAJOR.MINOR.PATCH`, for example `2.4.1`:

| Change | Bump | Example |
|---|---|---|
| Breaking change to the public interface | MAJOR, reset others | `1.4.2` to `2.0.0` |
| New feature, backward compatible | MINOR, reset patch | `1.4.2` to `1.5.0` |
| Bug fix, backward compatible | PATCH | `1.4.2` to `1.4.3` |

Pre-releases add a suffix (`2.0.0-rc.1`) and sort before the final release. Versions compare number by number, so `1.10.0` is newer than `1.9.0`. Conventional commit prefixes (`feat:`, `fix:`, `feat!:`) let tools pick the bump for you.

[[lab-task:3]]

## Cutting a release

The routine is always the same: make sure `main` has what you want to ship, bump the version in the files, commit, tag that commit, and push both.

```bash
echo 2.0.0 > VERSION
git commit -am "Release 2.0.0"
git tag -a v2.0.0 -m "Release 2.0.0"
git push origin main v2.0.0        # tags are pushed explicitly (or --follow-tags for annotated ones)
git describe --tags                # v2.0.0 on the tag, v2.0.0-3-g9fceb02 three commits later
```

`git describe` is how build scripts stamp binaries with a version that always maps back to an exact commit.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d16-q1", "type": "mcq",
    "prompt": "Which of these versions is the newest?",
    "options": [
      {"id": "a", "text": "1.10.0"},
      {"id": "b", "text": "1.9.0"},
      {"id": "c", "text": "1.2.0"},
      {"id": "d", "text": "1.10.0-rc.1"}
    ],
    "correct": "a",
    "explanation": "Version parts compare as numbers, so 10 is greater than 9. A pre-release such as 1.10.0-rc.1 sorts before 1.10.0 itself." },
  { "id": "d16-q2", "type": "mcq",
    "prompt": "You ran `git push origin main` after tagging a release, but teammates cannot see the tag. Why?",
    "options": [
      {"id": "a", "text": "Tags are not pushed with branches unless you name them or use --follow-tags"},
      {"id": "b", "text": "Annotated tags are local only"},
      {"id": "c", "text": "The tag was created on the wrong branch"},
      {"id": "d", "text": "Teammates must run git tag --fetch"}
    ],
    "correct": "a",
    "explanation": "A plain push sends branch commits only. Push a tag with git push origin TAG, all tags with --tags, or annotated tags reachable from the pushed branch with --follow-tags." }
] }
```
