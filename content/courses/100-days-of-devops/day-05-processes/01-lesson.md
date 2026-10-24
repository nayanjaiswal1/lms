---
kind: lesson
id_key: 100-days/day-05/lesson
course: 100-days-of-devops
section: day-05-processes
section_title: "Day 5: Processes, signals, job control"
section_position: 5
title: "Day 5: See, pause and stop running programs"
position: 0
estimated_minutes: 45
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 45
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-05
    mkdir -p "$D"
    chmod +x "$D/worker.sh" "$D/stubborn.sh"
  files:
  - path: day-05/worker.sh
    content: |
      #!/bin/bash
      # A well-behaved daemon: cleans up when asked to terminate.
      D=/home/labuser/work/day-05
      token="$RANDOM$RANDOM"
      echo "$token" > "$D/.worker.token"
      echo $$ > "$D/worker.pid"
      echo "started" > "$D/worker.log"
      trap 'echo "TERM:$token" >> "$D/worker.log"; exit 0' TERM
      while true; do sleep 1 & wait $!; done
  - path: day-05/stubborn.sh
    content: |
      #!/bin/bash
      # A badly-behaved program: notes SIGTERM but carries on.
      D=/home/labuser/work/day-05
      echo $$ > "$D/stubborn.pid"
      echo "started" > "$D/stubborn.log"
      trap 'echo "ignored TERM" >> "$D/stubborn.log"' TERM
      while true; do sleep 1 & wait $!; done
  tasks:
  - id_key: background-sleeper
    title: Start a background process and record its PID
    points: 10
    is_stateful: true
    description: |
      Start the command `sleep 3000` **in the background** so your prompt comes straight back. Write its process ID into `/home/labuser/work/day-05/sleeper.pid` (just the number).
    verification_script: |
      #!/bin/bash
      f=/home/labuser/work/day-05/sleeper.pid
      [ -s "$f" ] || exit 1
      p=$(tr -d '[:space:]' < "$f")
      [[ "$p" =~ ^[0-9]+$ ]] || exit 1
      st=$(ps -o stat= -p "$p" 2>/dev/null | cut -c1) || exit 1
      [ -n "$st" ] && [ "$st" != Z ] && [ "$(ps -o args= -p "$p" | sed 's/^ *//')" = "sleep 3000" ]
    hint_context: |
      Hint 1: put one symbol at the end of a command to run it in the background.
      Hint 2: the shell stores the PID of the last background job in a special variable `$!`.
      Hint 3: `sleep 3000 &` and then `echo $! > /home/labuser/work/day-05/sleeper.pid`
    explanation_context: 'Every process has a PID. Ending a command with `&` starts it in the background and `$!` holds its PID, so you can find, signal or wait for it later. The check looks at the live process table, so the process has to actually be running.'
    solution_script: |
      sleep 3000 &
      echo $! > /home/labuser/work/day-05/sleeper.pid
  - id_key: stop-and-keep
    title: Suspend a running job
    points: 15
    is_stateful: true
    description: |
      Run `sleep 4000`, then **suspend** it (not kill it): in an interactive terminal start it in the foreground and press Ctrl-Z, or start it in the background and send it the stop signal. Leave it suspended and write its PID into `/home/labuser/work/day-05/stopped.pid`.
    verification_script: |
      #!/bin/bash
      f=/home/labuser/work/day-05/stopped.pid
      [ -s "$f" ] || exit 1
      p=$(tr -d '[:space:]' < "$f")
      [[ "$p" =~ ^[0-9]+$ ]] || exit 1
      [ "$(ps -o args= -p "$p" 2>/dev/null | sed 's/^ *//')" = "sleep 4000" ] || exit 1
      [ "$(ps -o stat= -p "$p" | cut -c1)" = T ]
    hint_context: |
      Hint 1: Ctrl-Z asks the shell to stop the foreground job; `jobs -l` shows jobs and their PIDs.
      Hint 2: a stopped process shows state `T` in `ps`. You can also stop one by signal name.
      Hint 3: `sleep 4000` then Ctrl-Z, then `jobs -l` to read the PID; or `sleep 4000 & kill -STOP $!`.
    explanation_context: 'Ctrl-Z sends SIGTSTP to the foreground job, which freezes it without losing any state. `bg` resumes it in the background and `fg` brings it back to the front. The process table shows a frozen process as state T.'
    solution_script: |
      setsid sleep 4000 &
      p=$!
      sleep 0.3
      kill -STOP $p
      echo $p > /home/labuser/work/day-05/stopped.pid
      sleep 0.3
  - id_key: graceful-term
    title: Ask a daemon to shut down cleanly
    points: 15
    is_stateful: true
    description: |
      `worker.sh` in your work folder simulates a service that cleans up when told to terminate. Make it executable if needed and start it in the background (it records its own PID in `worker.pid`). Then end it with the **default termination signal** so its clean-up code runs. When you are done the worker must no longer be running and `worker.log` must show its clean-up line.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-05
      [ -s "$D/worker.pid" ] && [ -s "$D/.worker.token" ] || exit 1
      p=$(tr -d '[:space:]' < "$D/worker.pid"); tok=$(cat "$D/.worker.token")
      for _ in 1 2 3 4 5 6; do
        st=$(ps -o stat= -p "$p" 2>/dev/null | cut -c1)
        { [ -z "$st" ] || [ "$st" = Z ]; } && break
        sleep 1
      done
      [ -z "$st" ] || [ "$st" = Z ] || exit 1
      grep -qx "TERM:$tok" "$D/worker.log"
    hint_context: |
      Hint 1: `kill` does not only kill: it sends a signal, and the default one asks the program to terminate.
      Hint 2: start with `./worker.sh &`, wait a second, then `kill $(cat worker.pid)`.
      Hint 3: if you get "permission denied", run `chmod +x worker.sh` first.
    explanation_context: 'The default signal of `kill` is SIGTERM (15), a polite request that a program can catch to flush data and exit cleanly. The worker`s trap handler is what wrote the clean-up line. A hard kill would have ended it without that line.'
    solution_script: |
      cd /home/labuser/work/day-05
      ./worker.sh &
      sleep 1
      kill "$(cat worker.pid)"
      sleep 1
  - id_key: escalate-kill
    title: Escalate when SIGTERM is ignored
    points: 20
    is_stateful: true
    description: |
      `stubborn.sh` is a program that logs SIGTERM instead of obeying it. Start it in the background, first try the polite way (the default `kill`) and confirm it is still alive, then use the signal that cannot be caught to remove it. At the end it must be gone, and `stubborn.log` must show that it received and ignored the polite request.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-05
      [ -s "$D/stubborn.pid" ] || exit 1
      p=$(tr -d '[:space:]' < "$D/stubborn.pid")
      st=$(ps -o stat= -p "$p" 2>/dev/null | cut -c1)
      { [ -z "$st" ] || [ "$st" = Z ]; } || exit 1
      grep -qx "ignored TERM" "$D/stubborn.log"
    hint_context: |
      Hint 1: signals have numbers; the one that cannot be blocked or caught is 9.
      Hint 2: run `kill PID` first and check with `ps -p PID` that it is still there.
      Hint 3: `./stubborn.sh &`, `kill $(cat stubborn.pid)`, `ps -p $(cat stubborn.pid)`, then `kill -9 $(cat stubborn.pid)`.
    explanation_context: 'SIGKILL (9) and SIGSTOP are handled by the kernel and cannot be caught or ignored. Use them last: a killed process gets no chance to close files, remove lock files or release resources, so always try SIGTERM first and give it a few seconds.'
    solution_script: |
      cd /home/labuser/work/day-05
      ./stubborn.sh &
      sleep 1
      kill "$(cat stubborn.pid)"
      sleep 1
      kill -9 "$(cat stubborn.pid)"
      sleep 1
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
