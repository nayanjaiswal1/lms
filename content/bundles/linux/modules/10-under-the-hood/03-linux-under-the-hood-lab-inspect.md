---
kind: lesson
stable_key: linux/under-the-hood/lab-inspect
course: linux
section: under-the-hood
section_title: 'Chapter 10: Under the Hood - Kernel, Namespaces and cgroups'
section_position: 10
title: 'Lab: Look Under Atlas''s Hood'
position: 3
estimated_minutes: 20
source:
  - proc(5), namespaces(7), cgroups(7), sysctl(8), taskset(1) manual pages
---

## Why this matters

You have read about system calls, namespaces and cgroups. Now find them on a
real machine. Each task is checked automatically.

## Before you start

```bash
cat /proc/self/cgroup
ls -l /proc/self/ns
hostname
```

What this does: shows your cgroup, your namespaces, and a hostname that is
clearly not "atlas": the uts namespace at work.

## Task 1: which PID namespace am I in?

Save the inode number of your shell's PID namespace (only the digits) into
`~/work/answers/pidns.txt`.

[[lab-task:1]]

## Task 2: what is my memory fence?

Find your cgroup and save the contents of its `memory.max` into
`answers/memory-max.txt`.

[[lab-task:2]]

## Task 3: read a kernel tunable

Save the value of `kernel.pid_max` into `answers/pid-max.txt`.

[[lab-task:3]]

## Task 4: how many CPUs may I use?

Save the number of CPUs available to your shell into `answers/cpus.txt`.

[[lab-task:4]]

## Task 5: pin a worker to CPU 0

Start `sleep 4001` in the background, surviving logout, allowed to run only on
CPU 0.

[[lab-task:5]]

Check yourself:

```
$ taskset -cp $(pgrep -f '^sleep 4001$')
pid 87's current affinity list: 0
```

## Remember

- `/proc/self/ns/*` = your namespaces; `/proc/self/cgroup` = your group.
- `/sys/fs/cgroup/.../memory.max`, `cpu.max`, `pids.max` = your fences.
- `/proc/sys` and `sysctl` = kernel tunables.
- `taskset -c` pins CPUs; `nproc` respects it.
