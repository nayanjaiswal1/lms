---
kind: lesson
stable_key: 100-days/day-72/lesson
course: 100-days-of-devops
section: day-72-logs-grep-jq
section_title: 'Day 72: Logs with grep, awk and jq'
section_position: 86
section_group: 'Block 7: Observability (days 66 to 75)'
title: 'Day 72: Reading logs to find an incident'
estimated_minutes: 50
source:
  - original
---

Metrics tell you that something is wrong; logs tell you what. Most of the time they are plain text files, and the fastest way to understand an incident is a handful of small tools used well. Today you get one hour of logs from three sources and a service that broke part way through it.

## The three kinds of log you will meet

A web server writes an access log: one line per request, fixed columns (client, time, request, status, size, duration). An application writes events, ideally as JSON, one per line (JSONL). The host writes a system log (syslog, or the journal): time, host, a tag such as `sshd[812]` or `kernel`, and a message. `journalctl` queries the journal with `--since`, `--until` and `-u UNIT`; on a plain syslog file you do the same with a few lines of `awk`. The working tools are `grep` for a quick search, `awk` for columns and counting, `sort | uniq -c` for top-N, and `jq` for JSON.

## Counting what matters: errors over time

A log of thousands of lines is unreadable, but a count per minute is not. The status code is the number after the quoted request; any status from 500 to 599 is a server error. Grouping by minute shows when a problem started, which is the first thing you need to know.

```bash
awk -F'"' '{split($3, a, " "); print a[1]}' access.log | sort | uniq -c    # status histogram
```

[[lab-task:1]]

## Structured logs and `jq`

When each line is JSON, you filter on fields rather than guessing with text patterns: `jq -c 'select(.level == "ERROR")' app.jsonl`. Counting messages is the same top-N pipeline as before. The advantage over `grep` is exactness: `grep ERROR` also matches a message that merely contains the word.

[[lab-task:2]]

## Time windows and units

Once you know when it started, narrow to the minutes around it, and then to one component. `journalctl --since "12:15" --until "12:35" -u payments-db` is the shape of that question. A log file with zero padded timestamps lets you compare times as strings, and the tag field plays the role of the unit.

[[lab-task:3]]

## Putting it together

Work backwards from the symptom. What path is failing? What does the application say the cause is? What did the host log just before the first error? The answer is usually a single line in the log you were not looking at first.

[[lab-task:4]]

```knowledge-check
{ "questions": [
  { "id": "d72-q1", "type": "mcq",
    "prompt": "The first 5xx appears at 12:26. The kernel log shows a process killed for memory at 12:25. Which is the root cause and which is the symptom?",
    "options": [
      {"id": "a", "text": "The killed process is the cause; the 5xx responses are the symptom"},
      {"id": "b", "text": "The 5xx responses are the cause; the kill is the symptom"},
      {"id": "c", "text": "Both are causes of each other"},
      {"id": "d", "text": "Neither; log order says nothing about causes"}
    ],
    "correct": "a",
    "explanation": "The earlier host event explains the later user-visible errors. You still confirm the link by checking that the failing upstream is the process that was killed." },
  { "id": "d72-q2", "type": "mcq",
    "prompt": "Why is `jq 'select(.level == \"ERROR\")'` better than `grep ERROR` on a JSON log?",
    "options": [
      {"id": "a", "text": "It tests the level field, so INFO lines that mention the word are not matched"},
      {"id": "b", "text": "It is always faster"},
      {"id": "c", "text": "It sorts the output by time"},
      {"id": "d", "text": "It works on logs that are not JSON"}
    ],
    "correct": "a",
    "explanation": "Field tests are exact; a text search matches every line that contains the word anywhere." }
] }
```
