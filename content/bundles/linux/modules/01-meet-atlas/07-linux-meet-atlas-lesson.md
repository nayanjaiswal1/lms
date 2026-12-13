---
kind: lesson
stable_key: linux/meet-atlas/lesson
course: linux
section: meet-atlas
section_title: 'Chapter 1: Meet Atlas - the Shell and the Map'
section_position: 1
title: 'Lab: Find Tom''s Note and Make Atlas Yours'
position: 7
estimated_minutes: 25
source:
  - Filesystem Hierarchy Standard 3.0 (refspecs.linuxfoundation.org/fhs.shtml)
  - bash(1), man(1), hier(7) manual pages
---

## Why this matters

You have read how the shell, the filesystem map and PATH work. Now use them on a
real machine. Tom left a hidden note on atlas, and by the end of this lab atlas
will know your name and run a command you wrote. Each task is checked
automatically.

## Before you start

Your lab copy of atlas lives under `~/work/atlas`. Look around first:

```bash
cd ~/work/atlas
ls
```

Expected output:

```
etc  home  srv  var
```

The same map as a real server, in miniature.

## Task 1: ask atlas who it is

Create the directory `~/work/answers`, then save the running kernel release into
`answers/kernel.txt`. `uname -r` prints it; `>` sends a command's output into a
file instead of the screen (lesson 1 and chapter 3 cover this).

[[lab-task:1]]

Check yourself: `cat ~/work/answers/kernel.txt` shows one line like
`6.8.0-45-generic`.

## Task 2: find where the shell lives

Commands are files on disk. Save the full path of the `bash` program into
`answers/bash-path.txt`. Lesson 5 showed two commands that print it.

[[lab-task:2]]

## Task 3: find Tom's hidden note

Tom's note is somewhere under `~/work/atlas`. Plain `ls` will not show it: Tom
liked names that start with a dot. Save only the codeword (one word, capital
letters) into `answers/codeword.txt`.

[[lab-task:3]]

What you should see when you find the hidden folder:

```
$ ls -la var/log/old
drwxr-xr-x 3 labuser labuser 4096 ... .
drwxr-xr-x 3 labuser labuser 4096 ... ..
drwxr-xr-x 2 labuser labuser 4096 ... .archive
-rw-r--r-- 1 labuser labuser   25 ... notes.txt
```

## Task 4: make atlas remember you

In `~/.bashrc`, export `ATLAS_ROLE=apprentice` and define an alias `atlas` that
runs `cd /home/labuser/work/atlas`. Use `>>` so you append, then
`source ~/.bashrc` to try it.

[[lab-task:4]]

## Task 5: teach atlas a new command

Create the script `~/bin/hello-atlas` that prints exactly `Atlas online`, make
it executable, and add `~/bin` to your PATH in `~/.bashrc`.

[[lab-task:5]]

What you should see:

```
$ cd /tmp && hello-atlas
Atlas online
```

## Remember

- `uname -r` = kernel release; `command -v` = where a program lives.
- Hidden files start with a dot; `ls -a` and `find` reveal them.
- `~/.bashrc` makes exports, aliases and PATH changes permanent.
- An executable file in a PATH directory is a command.

> **End of day 1.** Below the codeword, Tom's note had one more line in small
> letters: "Tomorrow, unpack the boxes."
