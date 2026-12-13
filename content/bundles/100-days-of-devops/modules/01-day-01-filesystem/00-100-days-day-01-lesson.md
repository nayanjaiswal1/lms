---
kind: lesson
stable_key: 100-days/day-01/lesson
course: 100-days-of-devops
section: day-01-filesystem
section_title: 'Day 1: Filesystem hierarchy and navigation'
section_position: 1
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 1: Find your way around a Linux filesystem'
estimated_minutes: 40
source:
  - original
---

Welcome to day 1. Before you can automate anything on a server you need to be able to move around it without a map. This lesson gives you the map, then the tools to navigate it quickly.

## One tree, everything is a file

Linux has a single directory tree that starts at `/` (called root, not to be confused with the root user). There are no drive letters. Extra disks and network shares are *mounted* onto a directory somewhere in the tree. Most of what you touch, such as configuration, devices and even running-process information, appears as a file you can read.

The Filesystem Hierarchy Standard gives each top-level directory a job:

| Path | What lives there |
|---|---|
| `/etc` | System-wide configuration, mostly plain text |
| `/home` | One folder per normal user (`/root` is the admin's) |
| `/var` | Data that changes while the system runs: logs, caches, spools |
| `/usr` | Installed programs and libraries (`/usr/bin`, `/usr/lib`) |
| `/bin`, `/sbin` | On modern systems these are links into `/usr` |
| `/tmp` | Scratch space, cleared on reboot |
| `/proc`, `/sys` | Windows into the kernel, generated on the fly |
| `/dev` | Device files such as disks and terminals |

When something breaks, this table tells you where to look first: config in `/etc`, logs in `/var/log`, the program itself under `/usr`.

```bash
cat /etc/os-release       # which distribution am I on?
ls /var/log               # what logs exist?
getent passwd labuser     # one line from the user database
```

[[lab-task:1]]

## Paths: absolute, relative and the shortcuts

Every file has an **absolute path** that starts with `/` and works from anywhere, such as `/var/log/syslog`. A **relative path** does not start with `/` and is resolved from your current directory, which `pwd` prints.

A few shortcuts save a lot of typing:

- `.` is the current directory and `..` is its parent
- `~` is your home directory
- `cd -` jumps back to the previous directory
- `ls -la` shows hidden entries (names starting with a dot) and permissions
- `tree -L 2` draws a folder as an outline, two levels deep

```bash
pwd                      # /home/labuser/work
cd day-01/maze           # relative: down from where I am
cd /etc                  # absolute: works from anywhere
cd ~/work                # ~ expands to /home/labuser
```

Typing long directory names is slow, so press Tab to complete them. When you have no idea where something is, stop clicking through folders and search instead.

[[lab-task:2]]

## Searching with find

`find START TESTS...` walks everything below START and prints entries that pass every test. The tests you will use most:

| Test | Meaning |
|---|---|
| `-name 'pattern'` | name matches a glob (quote it so the shell does not expand it) |
| `-type f` / `-type d` | regular file / directory |
| `-size +1k` | larger than 1 KiB (`-size -1M` is smaller than 1 MiB) |
| `-mtime +30` | modified more than 30 days ago (`-mtime -1`: within the last day) |

```bash
find /var/log -name '*.log' -size +10M          # big logs
find ~ -type f -mtime -1                        # files I touched today
find . -type d -name node_modules               # where are dependency folders?
```

`find` can also run a command on each match (`-exec`) or delete (`-delete`). Always run it once without the action to see what it matches before you let it remove things.

[[lab-task:3]]

## Links: two ways to have one file in two places

A **hard link** is another name for the same data on disk. Both names are equal; the data disappears only when the last name is removed. Hard links cannot cross filesystems and cannot point at directories.

A **symbolic link** (symlink) is a small file that stores a path. It can point at directories or at things that do not exist yet. If the target moves, the link breaks.

```bash
ln data.txt alias.txt           # hard link: same inode
ln -s releases/v2 current       # symlink: current -> releases/v2
ls -li data.txt alias.txt       # same inode number, link count 2
readlink current                # prints releases/v2
```

Symlinks are everywhere in DevOps. Deployment tools keep releases in folders like `v1`, `v2` and flip a single `current` symlink so a release or a rollback is one instant command.

[[lab-task:4]]

## Check yourself

```knowledge-check
{
 "questions": [
  {
   "id": "d01-fhs-q1",
   "type": "mcq",
   "prompt": "A web server is filling the disk with files that grow over time. Which top-level directory is the most likely place to find them?",
   "options": [
    {
     "id": "a",
     "text": "/etc"
    },
    {
     "id": "b",
     "text": "/var"
    },
    {
     "id": "c",
     "text": "/usr/bin"
    },
    {
     "id": "d",
     "text": "/dev"
    }
   ],
   "correct": "b",
   "explanation": "/var is for variable data such as logs, caches and queues. /etc holds configuration, /usr/bin holds programs, and /dev holds device files."
  },
  {
   "id": "d01-paths-q1",
   "type": "mcq",
   "prompt": "You are in /home/labuser/work/day-01 and run `cd ../..`. Where do you end up?",
   "options": [
    {
     "id": "a",
     "text": "/home/labuser"
    },
    {
     "id": "b",
     "text": "/home"
    },
    {
     "id": "c",
     "text": "/"
    },
    {
     "id": "d",
     "text": "/home/labuser/work/day-01/.."
    }
   ],
   "correct": "a",
   "explanation": "Each `..` goes up one level: day-01 to work, then work to /home/labuser."
  },
  {
   "id": "d01-find-q1",
   "type": "mcq",
   "prompt": "What does `find /srv -type f -mtime +7` print?",
   "options": [
    {
     "id": "a",
     "text": "Directories under /srv changed in the last 7 days"
    },
    {
     "id": "b",
     "text": "Regular files under /srv last modified more than 7 days ago"
    },
    {
     "id": "c",
     "text": "Files under /srv smaller than 7 KiB"
    },
    {
     "id": "d",
     "text": "Only files directly in /srv that are 7 days old exactly"
    }
   ],
   "correct": "b",
   "explanation": "-type f restricts to files, +7 on -mtime means older than 7 days, and find searches subdirectories by default."
  }
 ]
}
```
