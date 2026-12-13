---
kind: lesson
stable_key: 100-days/day-54/lesson
course: 100-days-of-devops
section: day-54-release-automation
section_title: 'Day 54: Release automation'
section_position: 64
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 54: Semantic versions, tags and a generated changelog'
estimated_minutes: 60
source:
  - original
---

A release should be boring: one decision (this commit is the release), everything else mechanical. Semantic versioning and a regular commit message format make that possible, because the version number and the release notes can be computed from the history. The repository is `release-lab`; its history uses the **Conventional Commits** format: `type(scope)!: description`.

## Semantic versions from commits

A version `MAJOR.MINOR.PATCH` is a promise: **major** means something you relied on changed incompatibly, **minor** adds capability compatibly, **patch** only fixes. With conventional commits the rules are mechanical:

| in the commits since the last tag | next version |
|---|---|
| `!` before the colon, or a `BREAKING CHANGE:` line | major |
| a `feat` | minor |
| a `fix` | patch |
| only docs, chore, refactor... | no release |

```bash
git tag --sort=-v:refname --list 'v[0-9]*' | head -n 1    # the highest version tag, in version order
git log v1.2.0..HEAD --format=%B%x00                       # full messages since that tag, NUL separated
```

Sort tags by version (`-v:refname`), not as text: `v1.10.0` is newer than `v1.9.0`. Treat "nothing to release" as a real answer (exit status 3 here) so a pipeline can stop cleanly.

[[lab-task:1]]

## A changelog from the same history

The notes for a release are the same commits, grouped for readers: breaking changes first (they need attention), then features, then fixes; everything else is noise for users. Include the short hash so every line can be traced, and the scope in bold when there is one. Because a script generates the text, it is the same every release and can be tested with fixtures like any other code.

```
## 2.0.0

### Breaking changes
- **api:** rename /v1/items to /v1/things (3f2a1bc)

### Features
- **search:** add fuzzy matching (9d4e7a0)
```

[[lab-task:2]]

## Tag in, release out

Pushing a tag is the trigger: the workflow runs for `v*` tags, checks out the **full history** (the previous tag and its commits must be present), asks the changelog script for the notes between the previous tag and this one, and creates the release through the API. The job needs `contents: write` and nothing more (day 52). Build the request body with `jq --arg`, never by pasting text into JSON.

```bash
git tag v2.0.0
git push origin main v2.0.0
```

A tag is cheap to create and expensive to take back once people have fetched it: protect release tags in the repository settings, and never move one. If a release is wrong, publish the next version.

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d54-q1", "type": "mcq",
    "prompt": "Since tag v1.4.2 the history contains: 'fix: x', 'docs: y', 'feat(api): z'. What is the next version under semantic versioning with conventional commits?",
    "options": [
      {"id": "a", "text": "1.5.0: a feature is a minor change and outweighs the fix"},
      {"id": "b", "text": "1.4.3: the first change in the list is a fix"},
      {"id": "c", "text": "2.0.0: any new feature is a major change"},
      {"id": "d", "text": "1.4.2: docs commits block releases"}
    ],
    "correct": "a",
    "explanation": "The highest-impact change decides: breaking beats feature beats fix. Docs and chores never trigger a release by themselves." },
  { "id": "d54-q2", "type": "mcq",
    "prompt": "The release job finds no previous tag and creates empty release notes. The workflow uses the default checkout. What is the most likely cause?",
    "options": [
      {"id": "a", "text": "The default checkout is shallow (one commit, no tags), so there is no history to compare; fetch the full history with fetch-depth: 0"},
      {"id": "b", "text": "Tags cannot be read in a pipeline"},
      {"id": "c", "text": "Release notes can only be written by hand"},
      {"id": "d", "text": "The tag is too new"}
    ],
    "correct": "a",
    "explanation": "A shallow clone contains just the tip commit. Anything that compares with older commits or tags needs the full history." }
] }
```
