---
kind: quiz
id_key: 100-days/revision-1/quiz
course: 100-days-of-devops
section: revision-1
section_title: Revision & Test 1
section_position: 6
title: "Test 1: Linux foundations"
position: 1
estimated_minutes: 15
source:
  - original
pass_percentage: 70
duration_minutes: 20
questions:
  - id_key: q1
    type: mcq
    difficulty: beginner
    points: 1
    prompt: "A script writes to /tmp and the data is gone after a reboot, but the author wanted it kept. Which location is the conventional place for state that must survive?"
    options:
      - text: "A directory under /var (for example /var/lib/myapp)"
        correct: true
      - text: "/proc"
      - text: "/dev"
      - text: "Another folder inside /tmp"
    explanation: "/tmp is cleared on reboot. /var holds data that changes at run time and persists. /proc and /dev are kernel-generated, not storage."
  - id_key: q2
    type: mcq
    difficulty: beginner
    points: 1
    prompt: "Which pipeline prints how many times each distinct value appears in the first column of data.txt, most frequent first?"
    options:
      - text: "cut -d' ' -f1 data.txt | sort | uniq -c | sort -rn"
        correct: true
      - text: "cut -d' ' -f1 data.txt | uniq -c | sort -rn"
      - text: "sort data.txt | cut -f1 | wc -l"
      - text: "grep -c . data.txt | sort"
    explanation: "uniq only merges adjacent duplicates, so values must be sorted before counting. Without that first sort, repeated values in different places are counted separately."
  - id_key: q3
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "You run `sed 's/ssl=off/ssl=on/' server.conf` and the config on disk is unchanged. What do you add to apply it?"
    options:
      - text: "-i"
        correct: true
      - text: "-n"
      - text: "-e"
      - text: "The g flag"
    explanation: "-i edits in place. -n suppresses output, -e only names a script, and g replaces repeated matches on one line."
  - id_key: q4
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A user is in the group `docker` only as a supplementary group, and you want to give them `ops` too without losing it. Which command?"
    options:
      - text: "usermod -aG ops alice"
        correct: true
      - text: "usermod -G ops alice"
      - text: "useradd -G ops alice"
      - text: "groupadd ops alice"
    explanation: "-a with -G appends. Without -a, the supplementary list is replaced, which would drop docker. useradd creates a new account and groupadd creates a group."
  - id_key: q5
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A shared project directory should give every new file the project group, and stop members from deleting each other's files. Which mode fits?"
    options:
      - text: "3770 (setgid and sticky, group rwx)"
        correct: true
      - text: "4770"
      - text: "0777"
      - text: "1700"
    explanation: "Setgid (2) passes the directory group to new files and sticky (1) restricts deletion to owners, so 2+1 = 3. Setuid on a directory has no useful effect, 0777 allows everything, and 1700 excludes the group."
  - id_key: q6
    type: mcq
    difficulty: intermediate
    points: 1
    prompt: "A stopped container hangs on shutdown and `kill PID` has no effect on the process inside. What is the right escalation?"
    options:
      - text: "Wait a few seconds, then send SIGKILL (kill -9) as a last resort"
        correct: true
      - text: "Send SIGKILL immediately every time"
      - text: "Send SIGSTOP so it can finish cleaning up"
      - text: "Send SIGCONT repeatedly"
    explanation: "SIGTERM first so the program can clean up, SIGKILL only if it ignores that. SIGSTOP freezes the process and SIGCONT only resumes one."
  - id_key: q7
    type: subjective
    difficulty: intermediate
    points: 4
    prompt: >-
      Scenario: a new on-call engineer needs to restart the `payments` service on a production Linux server, but should not get a general root shell.
      The service writes logs to a folder that the `payments` user owns, and the engineer must be able to read those logs. Using what you learned in days 1 to 5,
      describe how you would give them exactly what they need: which group and sudo rule you would create, what file permissions or ACL you would set on the log folder,
      and how you would stop a misbehaving payments process if a restart hangs.
    multiple: false
    options: []
    explanation: "A strong answer adds the engineer to a dedicated group, grants that group one NOPASSWD sudoers drop-in for the single restart command (validated with visudo -cf, mode 0440), gives read access to the logs through group permissions or an ACL on the folder (with a default ACL for new files), and describes SIGTERM then wait then SIGKILL for a hung process."
---
