---
kind: lesson
stable_key: linux/performance/lab-triage
course: linux
section: performance
section_title: 'Chapter 11: Performance Triage'
section_position: 11
title: 'Lab: Why Is Atlas Slow?'
position: 4
estimated_minutes: 25
source:
  - top(1), ps(1), vmstat(8), free(1), renice(1), kill(1) manual pages
---

## Why this matters

The pager says atlas is slow. Instead of restarting things at random, you will
measure, find the CPU hog and the memory hog, and deal with each the right way.
Each task is checked automatically.

## Before you start

Take a baseline first, so you can compare:

```bash
uptime
free -h
```

## Task 1: the pager goes off

Run `bash ~/work/start-load.sh` once.

[[lab-task:1]]

Now run the first-60-seconds commands again:

```bash
uptime
vmstat 1 3
free -h
```

The 1-minute load starts rising; `vmstat` shows a runnable process (`r`) and
high `us`.

## Task 2: who is eating the CPU?

Find the program using the most CPU and save its name into
`~/work/answers/cpu-hog.txt`.

[[lab-task:2]]

What you should see (abridged): the busiest process sits right under the
header, with `%CPU` close to 100. Its program name is the file name at the end
of the `COMMAND` column.

```
$ ps aux --sort=-%cpu | head -2
USER   PID %CPU %MEM ... COMMAND
labuser 41 99.6  0.0 ... bash /home/labuser/work/perf/bin/...
```

## Task 3: make it step aside

Give the CPU hog you found in Task 2 niceness 19 without killing it.

[[lab-task:3]]

## Task 4: who is holding the memory?

Find the process with the largest RSS and save its PID into
`answers/mem-hog-pid.txt`.

[[lab-task:4]]

## Task 5: stop the memory hog politely

Stop the memory hog from Task 4 with SIGTERM and confirm it is gone. Run `free -h` again:
`available` should be about 120 MiB higher.

[[lab-task:5]]

## Remember

- Baseline first: `uptime`, `free -h`, `vmstat 1`.
- CPU: `top` + `P` or `ps --sort=-%cpu`; tame with `renice -n 19`.
- Memory: `top` + `M` or `ps --sort=-rss`; RSS, not VSZ.
- 15 before 9, and measure again after every change.

> **End of week 2.** You found the CPU hog and the memory hog, calmed one
> and stopped the other, and atlas is fast again. Rhea: "Last thing before Black
> Friday: lock atlas down." Tom's note: "Every open door is a risk."
