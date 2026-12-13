---
kind: lesson
stable_key: 100-days/day-10/lesson
course: 100-days-of-devops
section: day-10-bash-scripting
section_title: 'Day 10: Bash scripting'
section_position: 11
section_group: 'Block 1: Linux (days 1 to 10)'
title: 'Day 10: Write scripts you can trust'
estimated_minutes: 55
source:
  - original
---

A shell script is a program you can write in a text editor and run anywhere. Almost all DevOps glue is one: deploy steps, health checks, CI jobs, container entrypoints. Today is about the habits that separate a script you can trust at 3am from one that quietly does the wrong thing.

## Scripts, variables and arguments

A script is a text file with a **shebang** first line that names the interpreter, plus the executable bit.

```bash
#!/bin/bash
name="${1:-world}"            # first argument, or "world" if missing or empty
echo "Hello, $name!"
```

```bash
chmod +x greet.sh
./greet.sh Ada                # Hello, Ada!
```

Variables are set with no spaces around `=` and read with `$`. Environment variables are the ones you `export`, so child processes see them. Special parameters: `$1 $2 ...` the arguments, `$#` how many, `"$@"` all of them, `$0` the script name, `$?` the last exit status, `$$` the shell's PID.

**Quote every expansion** (`"$var"`, `"$@"`). Unquoted, a value is split on spaces and expanded as a glob, so a cleanup command that deletes `$dir/*` becomes a disaster if `dir` is empty or contains a space. Useful forms: `${var:-default}`, `${var:?error message}` (abort if unset), `$(command)` (capture output), `$((1 + 2))` (arithmetic). Send diagnostics to stderr with `>&2`.

[[lab-task:1]]

## Conditions and loops

```bash
if [ -f "$file" ] && [ -s "$file" ]; then echo "non-empty file"; fi
if [[ $name == a* ]]; then echo "starts with a"; fi
case "$1" in start) run ;; stop) halt ;; *) echo "usage" >&2; exit 2 ;; esac

for f in /var/log/*.log; do echo "$f"; done          # glob, safe with spaces when quoted
for i in $(seq 1 5); do echo "$i"; done
while IFS= read -r line; do echo "got: $line"; done < file.txt
```

`[ ... ]` is the classic test command; `[[ ... ]]` is a bash extension with pattern matching and no word splitting. Common file tests: `-e` exists, `-f` regular file, `-d` directory, `-s` non-empty, `-x` executable. Do not loop over `$(ls)`; use a glob, or `find ... -print0` with `read -d ''`. If a glob matches nothing it stays as the literal pattern, hence the `[ -e "$f" ] || continue` guard.

[[lab-task:2]]

## Exit codes

Every command ends with a status from 0 to 255. **0 is success, anything else is failure.** `if cmd; then` runs the branch when the command returns 0. The shell stores the last status in `$?`, `&&` runs the next command only on success, and `||` only on failure.

```bash
grep -q needle haystack.txt && echo found || echo missing
make build || { echo "build failed" >&2; exit 1; }
exit 3                          # end the script with status 3
```

Conventions: 0 success, 1 general failure, 2 misuse of the command, 126 not executable, 127 command not found, 130 interrupted by Ctrl-C, 128+N killed by signal N. Callers such as cron, CI, systemd, Docker health checks and Kubernetes probes see only this number, so pick it on purpose.

[[lab-task:3]]

## Strict mode and traps

By default bash keeps going after errors. Three options change that:

```bash
set -e            # exit when a command fails
set -u            # unset variable is an error
set -o pipefail   # a pipeline fails if any stage fails
```

Most scripts start with `set -euo pipefail`. Know the limits: `set -e` ignores failures inside `if` conditions and in the left side of `&&`/`||`. Add a `trap` to clean up whatever happens:

```bash
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT       # runs on normal exit, errors and Ctrl-C
```

Run `bash -n script.sh` to syntax check without executing and `bash -x script.sh` to print every command as it runs. `shellcheck` finds quoting and logic bugs automatically if it is installed on your machine; use it in CI.

[[lab-task:4]]

## Check yourself

```knowledge-check
{ "questions": [
  { "id": "d10-q1", "type": "mcq",
    "prompt": "A cleanup script deletes the contents of $dir with a wildcard. Why is that dangerous, and what is the safer form?",
    "options": [
      {"id": "a", "text": "If dir is empty the path becomes /*; use set -u or ${dir:?} and quote the expansion"},
      {"id": "b", "text": "Wildcards are not allowed in scripts; use find only"},
      {"id": "c", "text": "It is safe in every case"},
      {"id": "d", "text": "The -f flag makes rm ask first"}
    ],
    "correct": "a",
    "explanation": "An unset or empty variable silently expands to nothing, so the path becomes /*. ${dir:?} aborts if it is empty and quoting prevents splitting on spaces." },
  { "id": "d10-q2", "type": "mcq",
    "prompt": "In a script without pipefail, `curl -f https://bad.example/x | tar xz` fails at curl. What is the exit status of the pipeline?",
    "options": [
      {"id": "a", "text": "The status of curl, the first stage"},
      {"id": "b", "text": "The status of tar, the last stage, which may hide the earlier failure"},
      {"id": "c", "text": "Always 0"},
      {"id": "d", "text": "Always 1"}
    ],
    "correct": "b",
    "explanation": "Without pipefail only the last command decides the pipeline status, so an early failure can be hidden. set -o pipefail makes any failing stage fail the pipeline." }
] }
```
