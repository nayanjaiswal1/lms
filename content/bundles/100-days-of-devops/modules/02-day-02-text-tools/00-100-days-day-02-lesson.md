---
kind: lesson
stable_key: 100-days/day-02/lesson
course: 100-days-of-devops
section: day-02-text-tools
section_title: 'Day 2: Text tools: grep, sed, awk, sort, cut'
section_position: 2
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 2: Slice and dice text from the command line'
estimated_minutes: 45
source:
  - original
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
