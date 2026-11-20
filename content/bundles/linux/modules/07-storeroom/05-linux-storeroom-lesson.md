---
kind: lesson
stable_key: linux/storeroom/lesson
course: linux
section: storeroom
section_title: 'Chapter 7: The Storeroom - Packages, Disks and Backups'
section_position: 7
title: 'Lab: Take Stock of the Storeroom'
position: 5
estimated_minutes: 20
source:
  - apt(8), dpkg(1), dpkg-query(1), dnf(8) manual pages
  - df(1), du(1), lsblk(8), mount(8), fstab(5), mkfs(8), tar(1), rsync(1) manual pages
---

## Why this matters

Before you install anything new, Rhea wants an inventory: which versions are
installed, where files came from, what fills the shelves, and a backup of the
storeroom. Partitioning and LVM need root and spare disks, so this lab focuses on
the parts you can do as a normal user. Each task is checked automatically.

## Before you start

```bash
cd ~/work
ls storeroom
ls -l delivery.tar.gz
```

What this does: shows the three shelves (`beans`, `cups`, `syrups`) and the
delivery archive.

## Task 1: which bash do we have?

Using the Debian package tools, save the installed version of the `bash`
package (the version string only) into `answers/bash-version.txt`.

[[lab-task:1]]

## Task 2: who installed this file?

Find which package installed `/usr/bin/jq` and save just the package name into
`answers/jq-owner.txt`.

[[lab-task:2]]

## Task 3: which shelf is heaviest?

Save the name of the largest subdirectory of `~/work/storeroom` (just the name,
like `cups`) into `answers/biggest-dir.txt`.

[[lab-task:3]]

## Task 4: back up the storeroom

Create `~/work/backups/storeroom.tar.gz` containing the `storeroom` directory.
Paths inside must start with `storeroom/`, not `/home/...`.

[[lab-task:4]]

## Task 5: unpack the delivery

Extract `~/work/delivery.tar.gz` into `~/work/unpacked`, so that
`unpacked/delivery/manifest.txt` exists. List it first.

[[lab-task:5]]

What you should see:

```
$ tar -tzf delivery.tar.gz
delivery/
delivery/manifest.txt
delivery/invoice.txt
```

## Remember

- `dpkg-query -W`, `dpkg -S` answer "which version" and "which package".
- `du -sh DIR/* | sort -h` ranks directories.
- `tar -czf` from the parent directory keeps paths short; `tar -tzf` before
  `-x`.

> **End of day 7.** The new disk is mounted by UUID on an LVM volume you can
> grow, the storeroom is backed up, and the delivery is unpacked. Rhea:
> "Tomorrow the payment provider needs to reach brewbot. Learn how atlas talks
> to the world." Tom's note: "Every door has a number."
