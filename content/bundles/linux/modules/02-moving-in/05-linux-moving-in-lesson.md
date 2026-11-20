---
kind: lesson
stable_key: linux/moving-in/lesson
course: linux
section: moving-in
section_title: 'Chapter 2: Moving In - Working with Files'
section_position: 2
title: 'Lab: Unpack the Boxes'
position: 5
estimated_minutes: 25
source:
  - cp(1), mv(1), rm(1), ln(1), find(1), stat(1) manual pages
  - GNU Coreutils manual (gnu.org/software/coreutils/manual)
---

## Why this matters

Time to unpack Tom's boxes for real: build the shop's folders, copy and move
files, throw out the junk without losing anything, link the menu, and find what
is eating the space. Each task is checked automatically.

## Before you start

```bash
cd ~/work/moving
find . -type f
```

What this does: lists every file in the boxes so you know what you are working
with (about ten files, in `box/` and `garage/`).

## Task 1: build the shop skeleton

Create `~/work/shop` with three subdirectories inside it, `config`, `logs` and
`backups`, using a single `mkdir` command (lesson 1: `-p` and braces).

[[lab-task:1]]

## Task 2: unpack the box

Copy the whole `moving/box/recipes` directory to `shop/config/recipes`, and move
`moving/box/menu.txt` to `shop/menu.txt`. The recipes stay in the box too; the
menu must leave it.

[[lab-task:2]]

## Task 3: throw out the junk

Delete every file ending in `.bak` anywhere under `moving/`, with one `find`
command. Every other file must survive. Run it without `-delete` first.

[[lab-task:3]]

## Task 4: two kinds of links

Create a symbolic link `shop/current-menu` pointing to
`/home/labuser/work/shop/menu.txt`, and a hard link `shop/backups/menu.hard` to
the same `menu.txt`.

[[lab-task:4]]

What you should see from `ls -li shop shop/backups`:

```
4211 -rw-r--r-- 2 labuser labuser 41 ... menu.txt
4300 lrwxrwxrwx 1 labuser labuser 32 ... current-menu -> /home/labuser/work/shop/menu.txt
4211 -rw-r--r-- 2 labuser labuser 41 ... menu.hard
```

Same inode and a link count of 2: one file, two names.

## Task 5: what is eating the space?

Find the largest file anywhere under `moving/` and save just its file name (not
the path) into `~/work/answers/biggest.txt`. Create `answers` if needed.

[[lab-task:5]]

## Remember

- `mkdir -p dir/{a,b,c}` builds a layout in one go.
- `cp -r` copies trees, `mv` moves; `find ... -delete` only after a preview.
- `ln -s` = sticky note, `ln` = second door.
- `du -ah | sort -h | tail` finds the heavy stuff.

> **End of day 2.** The shop has a home, the junk is gone, and you noticed
> `beans-inventory.csv` was hogging space. Inside the box you find Tom's next
> note: "The logs never lie. Read them."
