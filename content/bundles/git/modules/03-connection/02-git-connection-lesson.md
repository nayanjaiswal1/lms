---
kind: lesson
stable_key: git/connection/lesson
course: git
section: connection
section_title: Connecting to the Team
section_position: 3
title: 'Lab: Fix a Remote and Push to the Team'
position: 2
estimated_minutes: 20
source:
  - Pro Git book, ch. 2.5 "Working with Remotes" and ch. 4 "Git on the Server"
  - git-remote(1), ssh-keygen(1), git-credential(1) manual pages
---

## Why this matters

Maya cloned an onboarding repository for you, but `git fetch` fails. Fix the
remote, push your first commit to the team, and add a backup remote. In this
sandbox the "server" repositories are bare repos on disk under `/home/labuser/srv/git`, so no
keys or tokens are needed; the commands are the same as with GitHub.

## Task 1: fix the broken remote

```bash
cd ~/work/onboarding
git remote -v
git fetch          # fails - read the message
```

Expected error:

```
fatal: '/home/labuser/srv/git/tean.git' does not appear to be a git repository
fatal: Could not read from remote repository.
```

Point `origin` at the real repository, `/home/labuser/srv/git/team.git`.

[[lab-task:1]]

What you should see once the URL is right:

```
$ git remote -v
origin  /home/labuser/srv/git/team.git (fetch)
origin  /home/labuser/srv/git/team.git (push)
```

## Task 2: say hello to the team

Create `welcome.txt` containing `Hello from the new developer`, commit it as
`Add welcome note`, and push to `origin main`.

```
 before push                     after git push origin main
 you   : A---B                   you   : A---B
 origin: A                       origin: A---B
```

[[lab-task:2]]

Check: `git ls-remote origin main` prints the same hash as `git rev-parse HEAD`.

## Task 3: add a second remote

Add a remote named `backup` pointing at `/home/labuser/srv/git/backup.git`, then push `main`
to it.

[[lab-task:3]]

Expected `git remote -v`:

```
backup  /home/labuser/srv/git/backup.git (fetch)
backup  /home/labuser/srv/git/backup.git (push)
origin  /home/labuser/srv/git/team.git (fetch)
origin  /home/labuser/srv/git/team.git (push)
```

## Remember

- When fetch or push fails, check `git remote -v` before anything else.
- `git push <remote> <branch>` names exactly where your commits go.
- One repository can have many remotes.
