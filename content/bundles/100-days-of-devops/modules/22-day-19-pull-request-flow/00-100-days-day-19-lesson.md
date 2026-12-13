---
kind: lesson
stable_key: 100-days/day-19/lesson
course: 100-days-of-devops
section: day-19-pull-request-flow
section_title: 'Day 19: Pull-request flow with patches'
section_position: 22
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 19: What a pull request really is'
estimated_minutes: 60
source:
  - original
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
