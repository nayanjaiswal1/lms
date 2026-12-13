---
kind: lesson
stable_key: 100-days/day-16/lesson
course: 100-days-of-devops
section: day-16-tags-semver
section_title: 'Day 16: Tags, releases, semantic versioning'
section_position: 19
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 16: Name your releases'
estimated_minutes: 50
source:
  - original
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
