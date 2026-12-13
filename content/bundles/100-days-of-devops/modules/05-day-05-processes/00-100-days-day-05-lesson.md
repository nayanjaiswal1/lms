---
kind: lesson
stable_key: 100-days/day-05/lesson
course: 100-days-of-devops
section: day-05-processes
section_title: 'Day 5: Processes, signals, job control'
section_position: 5
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 5: See, pause and stop running programs'
estimated_minutes: 45
source:
  - original
---

A process is a running program: it has a PID, an owner, a parent, and a state. Servers are mostly processes, and half of operating them is knowing how to see what is running and how to stop it safely.

## What a process is, and how to see it

When you start a command, the shell creates a new process for it, a child of the shell. Every process has a **PID** (process ID) and a **PPID** (its parent's). If a parent exits, its children are adopted by PID 1, the first process on the machine.

```bash
ps aux                  # every process, with owner, CPU and memory
ps -ef --forest         # the parent/child tree
ps -o pid,ppid,stat,cmd -p 1234
pgrep -a sleep          # find by name
ps -o pid,stat,cmd -p $$     # state of my own shell
```

The `STAT` column shows state: `R` running, `S` sleeping (waiting for something, the normal state), `T` stopped, `Z` zombie (finished, but the parent has not collected its exit status yet). `top` or `htop` give a live view.

You can start a long-running command and get your prompt back by adding `&`. The shell remembers the PID of that most recent background command in `$!`.

[[lab-task:1]]

## Job control: foreground, background, stopped

The shell keeps a list of **jobs**, the processes it started from this terminal.

- Ctrl-C sends an interrupt (SIGINT) to the foreground job.
- Ctrl-Z suspends the foreground job (SIGTSTP). It is frozen, not killed.
- `jobs -l` lists jobs with their PIDs; `bg %1` resumes job 1 in the background; `fg %1` brings it to the foreground.
- `nohup cmd &` (or `setsid`) keeps a command running after you close the terminal.

```bash
sleep 500            # runs in the foreground; the prompt is busy
^Z                   # [1]+ Stopped   sleep 500
bg %1                # continues in the background
jobs -l              # [1]+ 4321 Running   sleep 500 &
fg %1                # back to the front; Ctrl-C ends it
```

Job numbers (`%1`) belong to one shell. PIDs are system-wide. Use whichever the command asks for.

[[lab-task:2]]

## Signals: talking to a process

A **signal** is a small message the kernel delivers to a process. `kill` is just the tool that sends one (the name is historical).

| Signal | Number | Meaning |
|---|---|---|
| SIGTERM | 15 | please terminate (default for `kill`); can be caught |
| SIGINT | 2 | interrupt (Ctrl-C); can be caught |
| SIGHUP | 1 | terminal closed; many daemons reload config on it |
| SIGSTOP | 19 | freeze; cannot be caught |
| SIGCONT | 18 | resume a stopped process |
| SIGKILL | 9 | terminate immediately; cannot be caught |

A program may install a **handler** for catchable signals. In bash that is `trap 'commands' TERM`. A well-written service catches SIGTERM, finishes its current work, removes its temp files and exits. Container platforms and service managers send SIGTERM first for exactly this reason.

```bash
kill 4321            # SIGTERM
kill -HUP 4321       # ask for a reload
kill -STOP 4321      # freeze;  kill -CONT 4321 to resume
pkill -f myapp       # signal by name pattern
kill -l              # list all signals
```

[[lab-task:3]]

## Escalating: from SIGTERM to SIGKILL

Sometimes a process hangs or deliberately ignores SIGTERM. The standard routine is:

1. Send SIGTERM (`kill PID`).
2. Wait a few seconds and check whether it exited (`ps -p PID`).
3. Only then send SIGKILL (`kill -9 PID`).

SIGKILL is a last resort. The kernel removes the process instantly, so it cannot flush buffers, release locks or tell its children. It also cannot rescue a process stuck in state `D` (waiting on disk or network I/O); only fixing the I/O will free it. If you find a `Z` zombie, killing it does nothing: the fix is for its parent to collect it or for the parent to be restarted.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d05-q1", "type": "mcq",
    "prompt": "Which statement about signals is true?",
    "options": [
      {"id": "a", "text": "SIGTERM and SIGKILL can both be caught by a handler"},
      {"id": "b", "text": "SIGKILL and SIGSTOP cannot be caught or ignored"},
      {"id": "c", "text": "SIGHUP always shuts a process down for good"},
      {"id": "d", "text": "Only root can send SIGTERM"}
    ],
    "correct": "b",
    "explanation": "The kernel acts on SIGKILL and SIGSTOP itself. SIGTERM and SIGHUP can be handled by the program, and an ordinary user can signal their own processes." },
  { "id": "d05-q2", "type": "mcq",
    "prompt": "ps shows a process in state Z. What does that mean?",
    "options": [
      {"id": "a", "text": "It has finished but its parent has not yet collected its exit status"},
      {"id": "b", "text": "It is sleeping while waiting for input"},
      {"id": "c", "text": "It has been stopped with Ctrl-Z"},
      {"id": "d", "text": "It is using too much memory"}
    ],
    "correct": "a",
    "explanation": "A zombie has already exited and only its table entry remains until the parent reads its status." },
  { "id": "d05-q3", "type": "mcq",
    "prompt": "Why do operators send SIGTERM before SIGKILL when stopping a service?",
    "options": [
      {"id": "a", "text": "SIGTERM is faster"},
      {"id": "b", "text": "It lets the service flush data and release locks before exiting; SIGKILL gives it no chance"},
      {"id": "c", "text": "SIGKILL only works on zombie processes"},
      {"id": "d", "text": "SIGKILL requires a reboot afterwards"}
    ],
    "correct": "b",
    "explanation": "A catchable signal gives the program time to shut down cleanly, which avoids corrupt files and stale lock files." }
] }
```
