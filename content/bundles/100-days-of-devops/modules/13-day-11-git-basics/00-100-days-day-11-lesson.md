---
kind: lesson
stable_key: 100-days/day-11/lesson
course: 100-days-of-devops
section: day-11-git-basics
section_title: 'Day 11: Init, stage, commit, log'
section_position: 13
section_group: 'Block 2: Git (days 11 to 20)'
title: 'Day 11: Build history one commit at a time'
estimated_minutes: 50
source:
  - original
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
