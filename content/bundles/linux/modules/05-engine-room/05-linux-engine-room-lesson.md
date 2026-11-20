---
kind: lesson
stable_key: linux/engine-room/lesson
course: linux
section: engine-room
section_title: 'Chapter 5: The Engine Room - Processes'
section_position: 5
title: 'Lab: Run the Engine Room'
position: 5
estimated_minutes: 20
source:
  - ps(1), top(1), kill(1), signal(7), nice(1), renice(1), proc(5), free(1) manual pages
  - GNU Bash Reference Manual, "Job Control"
---

## Why this matters

A forgotten backup job is hogging atlas and an old worker refuses to leave.
In this lab you find PID 1, start jobs that survive logout, change priorities and
stop a process politely. Each task is checked automatically.

## Before you start

```bash
ps aux
echo $$
```

What this does: lists every process and prints your shell's PID, so you know
which line is you.

## Task 1: who is process number one?

Using `/proc`, save the name of the process with PID 1 into
`~/work/answers/pid1.txt`.

[[lab-task:1]]

## Task 2: a worker that survives logout

Start `sleep 3001` in the background so it keeps running even if your terminal
is closed.

[[lab-task:2]]

## Task 3: run a low-priority job

Start `sleep 3002` in the background with a niceness of 15.

[[lab-task:3]]

## Task 4: change priority on the fly

Without restarting it, change the niceness of the running `sleep 3001` to 5.

[[lab-task:4]]

What you should see:

```
$ ps -o pid,ni,cmd -C sleep
  PID  NI CMD
  412   5 sleep 3001
  418  15 sleep 3002
```

## Task 5: stop a process politely

Stop `sleep 3002` with the polite termination signal (not the forceful one),
then save the number of the signal you sent into `answers/signal.txt`.

[[lab-task:5]]

## Remember

- `/proc/PID/comm` names a process; `pgrep -a` finds one.
- `nohup CMD &` survives logout; `nice -n` / `renice -n` set politeness.
- 15 asks, 9 insists.

> **End of day 5.** You found a forgotten backup job hogging the CPU, reniced
> it, and stopped an old worker politely. Rhea nods: "Good. Tonight you see who
> keeps atlas running while we sleep." Tom's note on the engine room door:
> "Services, logs, and the clock."
