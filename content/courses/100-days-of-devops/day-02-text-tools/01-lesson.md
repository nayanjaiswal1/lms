---
kind: lesson
id_key: 100-days/day-02/lesson
course: 100-days-of-devops
section: day-02-text-tools
section_title: "Day 2: Text tools: grep, sed, awk, sort, cut"
section_position: 2
title: "Day 2: Slice and dice text from the command line"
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
    D=/home/labuser/work/day-02
    mkdir -p "$D/.orig"
    if [ ! -s "$D/access.log" ]; then
      # random web access log: 133 lines, five client IPs with distinct request counts
      awk -v seed=$RANDOM 'BEGIN {
        srand(seed)
        n = split("203.0.113.7 198.51.100.23 192.0.2.44 203.0.113.99 198.51.100.8 192.0.2.150 203.0.113.61 198.51.100.200", pool, " ")
        for (i = n; i > 1; i--) { j = int(rand() * i) + 1; t = pool[i]; pool[i] = pool[j]; pool[j] = t }
        split("60 35 20 12 6", cnt, " ")
        ns = split("200 200 200 200 301 404 500 502 503", st, " ")
        np = split("/index.html /api/items /api/login /static/app.js /health /api/orders", pa, " ")
        for (k = 1; k <= 5; k++) for (c = 0; c < cnt[k]; c++) {
          s = st[int(rand() * ns) + 1]; b = int(rand() * 9000) + 100
          printf "%s - - [12/Oct/2026:10:%02d:%02d +0000] \"GET %s HTTP/1.1\" %d %d\n", pool[k], int(rand() * 60), int(rand() * 60), pa[int(rand() * np) + 1], s, b
        }
      }' | shuf > "$D/access.log"
    fi
    [ -f "$D/.orig/app.conf" ] || cp "$D/app.conf" "$D/.orig/app.conf"
  files:
  - path: day-02/app.conf
    content: |
      # service settings
      debug=true
      port=8080
      log_level=debug
      db_host=localhost
      db_port=5432
  tasks:
  - id_key: grep-server-errors
    title: Pull the server errors out of a log
    points: 10
    is_stateful: true
    description: |
      `/home/labuser/work/day-02/access.log` is a web server access log. The status code is the field right after the quoted request. Write every line whose status code is a **5xx** (500 to 599) into `/home/labuser/work/day-02/errors.txt`, unchanged.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-02
      [ -s "$D/access.log" ] && [ -f "$D/errors.txt" ] || exit 1
      want=$(awk '$9 ~ /^5[0-9][0-9]$/' "$D/access.log" | sort)
      [ -n "$want" ] && [ "$want" = "$(sort "$D/errors.txt")" ]
    hint_context: |
      Hint 1: `grep` prints matching lines; `-E` lets you use a pattern like "one of several digits".
      Hint 2: a status code sits between spaces, so match ` 5` followed by two digits and a space.
      Hint 3: `grep -E '" 5[0-9]{2} ' access.log > errors.txt`
    explanation_context: 'A pattern like `" 5[0-9]{2} "` anchors on the closing quote of the request so it cannot match a 5xx-looking number elsewhere, such as a byte count. Matching just `500` would have missed 502 and 503.'
    solution_script: |
      cd /home/labuser/work/day-02
      grep -E '" 5[0-9]{2} ' access.log > errors.txt
  - id_key: top-talkers
    title: Rank the busiest client IPs
    points: 15
    is_stateful: true
    description: |
      Find the **three client IPs that made the most requests** in `access.log` (the IP is the first field). Write just the three IPs, one per line, most active first, into `/home/labuser/work/day-02/top-ips.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-02
      [ -s "$D/access.log" ] && [ -f "$D/top-ips.txt" ] || exit 1
      want=$(cut -d' ' -f1 "$D/access.log" | sort | uniq -c | sort -rn | head -3 | awk '{print $2}')
      got=$(awk 'NF{print $NF}' "$D/top-ips.txt")
      [ "$want" = "$got" ]
    hint_context: |
      Hint 1: counting needs identical lines next to each other, which `sort` gives you; `uniq -c` counts them.
      Hint 2: pipeline: cut the first field, sort, count, sort by the count descending, keep three.
      Hint 3: `cut -d' ' -f1 access.log | sort | uniq -c | sort -rn | head -3 > top-ips.txt`
    explanation_context: '`uniq` only collapses neighbouring duplicates, so the first `sort` is not optional. The second `sort -rn` orders by the count numerically, highest first. This sort-count-sort chain is the classic way to build a frequency table.'
    solution_script: |
      cd /home/labuser/work/day-02
      cut -d' ' -f1 access.log | sort | uniq -c | sort -rn | head -3 | awk '{print $2}' > top-ips.txt
  - id_key: sed-edit-config
    title: Edit a config file in place with sed
    points: 15
    is_stateful: true
    description: |
      In `/home/labuser/work/day-02/app.conf` change `debug=true` to `debug=false` and `port=8080` to `port=9090`, editing the file **in place**. Every other line, comments included, must stay exactly as it was.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-02
      [ -f "$D/.orig/app.conf" ] && [ -f "$D/app.conf" ] || exit 1
      sed 's/^debug=true$/debug=false/; s/^port=8080$/port=9090/' "$D/.orig/app.conf" | diff -q - "$D/app.conf" >/dev/null
    hint_context: |
      Hint 1: `sed` has a substitute command `s/old/new/` and a flag that writes back to the file.
      Hint 2: use `-e` once per edit, or separate two `s` commands with a semicolon.
      Hint 3: `sed -i -e 's/debug=true/debug=false/' -e 's/port=8080/port=9090/' app.conf`
    explanation_context: '`sed -i` rewrites the file after applying the script to each line, so lines that no command touches pass through unchanged. Always preview first without `-i` (the output goes to the terminal) before you change a real config.'
    solution_script: |
      cd /home/labuser/work/day-02
      sed -i -e 's/debug=true/debug=false/' -e 's/port=8080/port=9090/' app.conf
  - id_key: awk-bytes-sum
    title: Sum a column with awk
    points: 15
    is_stateful: true
    description: |
      Work out the **total number of bytes sent** (last field of each line) across all requests that returned status **200**. Write only that number into `/home/labuser/work/day-02/bytes.txt`.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-02
      [ -s "$D/access.log" ] && [ -f "$D/bytes.txt" ] || exit 1
      want=$(awk '$9 == 200 { s += $10 } END { print s + 0 }' "$D/access.log")
      [ "$(tr -d '[:space:]' < "$D/bytes.txt")" = "$want" ]
    hint_context: |
      Hint 1: awk splits each line into fields `$1`, `$2`, ... and can run an action only on lines that match a condition.
      Hint 2: keep a running total in a variable and print it in an `END` block.
      Hint 3: `awk '$9 == 200 { sum += $10 } END { print sum }' access.log > bytes.txt`
    explanation_context: 'awk programs are `condition { action }` pairs run for every line, plus `BEGIN` and `END` blocks around the whole input. Variables start at zero, so a running sum needs no setup, and `END` is where you print the result.'
    solution_script: |
      cd /home/labuser/work/day-02
      awk '$9 == 200 { s += $10 } END { print s + 0 }' access.log > bytes.txt
---

Most of DevOps is reading text: logs, config files, command output. The tools in this lesson each do one small job, and you connect them with pipes (`|`) so the output of one becomes the input of the next. Learn these five and most "what happened on this server?" questions take one line.

## grep: find the lines you care about

`grep PATTERN FILE` prints the lines that match. Useful flags:

| Flag | Effect |
|---|---|
| `-i` | ignore case |
| `-v` | invert: lines that do **not** match |
| `-n` | show line numbers |
| `-c` | only count matches |
| `-E` | extended regular expressions (`+`, `?`, `{n}`, `a\|b`) |
| `-r` | search every file under a directory |

```bash
grep -i error app.log                 # any "error", "Error", "ERROR"
grep -v '^#' app.conf                 # drop comment lines
grep -c ' 404 ' access.log            # how many 404s?
grep -E 'timeout|refused' app.log     # either word
```

The pattern is a regular expression, so be precise. Searching for `500` also matches a byte count of `15003`. Surround the number with spaces or quotes so it can only match where you mean it to.

[[lab-task:1]]

## cut, sort and uniq: columns and counting

`cut` extracts columns. Give it a delimiter with `-d` and the field numbers with `-f`: `cut -d: -f1 /etc/passwd` lists user names, `cut -d' ' -f1,9 file` keeps fields 1 and 9.

`sort` orders lines (`-n` numeric, `-r` reverse, `-k2` by the second field, `-u` drop duplicates). `uniq` collapses *adjacent* identical lines, and `uniq -c` prefixes each with a count. Because uniq only sees neighbours, you nearly always sort first.

```bash
cut -d' ' -f1 access.log | sort | uniq -c | sort -rn | head -5
#  60 198.51.100.8
#  35 203.0.113.7
#  ...
```

Read that pipeline left to right: take the first column, group equal values, count each group, put the biggest counts on top, keep five. You will write this shape again and again.

[[lab-task:2]]

## sed: edit streams

`sed` reads text line by line and applies commands. The one you use daily is substitute: `s/old/new/`. Add `g` to replace every match on a line, not just the first. `-i` writes the result back into the file instead of printing it.

```bash
sed 's/localhost/db.internal/' app.conf        # preview on screen
sed -i 's/localhost/db.internal/' app.conf     # apply to the file
sed -n '5,10p' big.log                         # print only lines 5 to 10
sed '/^#/d' app.conf                           # delete comment lines
```

Use another delimiter when the text contains slashes: `sed 's|/var/log|/data/log|' file`. Preview first, then add `-i`; or give `-i.bak` to keep a backup copy.

[[lab-task:3]]

## awk: work with fields and totals

`awk` treats each line as fields split on whitespace (`$1`, `$2`, ..., `$NF` is the last, `$0` is the whole line). A program is a list of `condition { action }` pairs. `BEGIN` runs before the first line and `END` after the last.

```bash
awk '{ print $1, $9 }' access.log                 # IP and status
awk '$9 == 404' access.log                        # only 404 lines
awk '{ n[$9]++ } END { for (s in n) print s, n[s] }' access.log   # count per status
awk -F: '$3 >= 1000 { print $1 }' /etc/passwd     # -F sets the separator
```

Rule of thumb: `grep` to filter lines, `cut` for simple columns, `sed` to rewrite text, `awk` the moment you need a condition on a field, arithmetic or a total.

[[lab-task:4]]

## Check yourself

```knowledge-check
{
 "questions": [
  {
   "id": "d02-grep-q1",
   "type": "mcq",
   "prompt": "You want every line of app.conf that is NOT a comment (comments start with #). Which command?",
   "options": [
    {
     "id": "a",
     "text": "grep '#' app.conf"
    },
    {
     "id": "b",
     "text": "grep -v '^#' app.conf"
    },
    {
     "id": "c",
     "text": "grep -c '#' app.conf"
    },
    {
     "id": "d",
     "text": "grep -i '^#' app.conf"
    }
   ],
   "correct": "b",
   "explanation": "-v inverts the match and ^# means a # at the start of the line, so you get everything else."
  },
  {
   "id": "d02-sort-q1",
   "type": "mcq",
   "prompt": "Why does `sort | uniq -c` come before `sort -rn` in a frequency pipeline?",
   "options": [
    {
     "id": "a",
     "text": "uniq only merges identical lines that are next to each other, so equal values must be grouped first"
    },
    {
     "id": "b",
     "text": "sort -rn cannot read from a pipe"
    },
    {
     "id": "c",
     "text": "uniq -c needs a file name"
    },
    {
     "id": "d",
     "text": "It makes the output smaller"
    }
   ],
   "correct": "a",
   "explanation": "uniq compares each line to the previous one. Without a sort, the same value in two places would be counted twice."
  },
  {
   "id": "d02-sed-q1",
   "type": "mcq",
   "prompt": "A line is `a-b-c`. What does `sed 's/-/+/'` print for it?",
   "options": [
    {
     "id": "a",
     "text": "a+b+c"
    },
    {
     "id": "b",
     "text": "a+b-c"
    },
    {
     "id": "c",
     "text": "a-b-c"
    },
    {
     "id": "d",
     "text": "+a-b-c"
    }
   ],
   "correct": "b",
   "explanation": "Without the g flag, substitute changes only the first match on each line."
  }
 ]
}
```
