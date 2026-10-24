---
kind: lesson
id_key: 100-days/day-10/lesson
course: 100-days-of-devops
section: day-10-bash-scripting
section_title: "Day 10: Bash scripting"
section_position: 11
title: "Day 10: Write scripts you can trust"
position: 0
estimated_minutes: 55
source:
  - original
lab:
  lab_type: terminal
  environment: mindforge/lab-linux:24.04
  max_duration: 55
  max_resets: 3
  hint_penalty_pct: 10
  is_required: true
  setup_script: |
    #!/bin/bash
    set -euo pipefail
    D=/home/labuser/work/day-10
    mkdir -p "$D"
    chmod +x "$D/build.sh"
  files:
  - path: day-10/build.sh
    content: |
      #!/bin/bash
      # A "build" that hides its own failures. Make it stop at the first problem.
      D=/home/labuser/work/day-10
      mkdir -p "$D/build"
      cd "$D/build"
      missing_cmd_xyz | sort > sorted.txt
      echo "release $RELEASE_NAME" > note.txt
      echo "BUILD DONE"
  tasks:
  - id_key: greet-script
    title: A script with an argument and a default
    points: 15
    is_stateful: true
    description: |
      Write an executable `/home/labuser/work/day-10/greet.sh` that prints `Hello, NAME!` where NAME is its first argument, or `world` when no argument is given. If it is given more than one argument it must print a usage message to **stderr** and exit with status 2.
    verification_script: |
      #!/bin/bash
      S=/home/labuser/work/day-10/greet.sh
      [ -x "$S" ] || exit 1
      [ "$("$S" 2>/dev/null)" = 'Hello, world!' ] || exit 1
      [ "$("$S" Ada 2>/dev/null)" = 'Hello, Ada!' ] || exit 1
      [ "$("$S" 'Mary Ann' 2>/dev/null)" = 'Hello, Mary Ann!' ] || exit 1
      E=$(mktemp); trap 'rm -f "$E"' EXIT
      out=$("$S" a b 2>"$E"); rc=$?
      [ "$rc" = 2 ] && [ -z "$out" ] && [ -s "$E" ]
    hint_context: |
      Hint 1: the first argument is `$1`, the count is `$#`. `${var:-default}` substitutes a default when empty or unset.
      Hint 2: `echo "message" >&2` writes to stderr. Quote `"$1"` so names with spaces survive.
      Hint 3: check `[ "$#" -gt 1 ]` first, then `echo "Hello, ${1:-world}!"`; remember `chmod +x` and the `#!/bin/bash` line.
    explanation_context: 'Positional parameters are $1, $2 and so on; $# counts them and "$@" expands to all of them, each preserved as a separate word. Always quote variable expansions, because an unquoted $1 splits on spaces. Errors belong on stderr so they do not pollute output that another program may be reading, and a non-zero exit status tells callers it failed.'
    solution_script: |
      cat > /home/labuser/work/day-10/greet.sh <<'S'
      #!/bin/bash
      if [ "$#" -gt 1 ]; then
        echo "usage: greet.sh [name]" >&2
        exit 2
      fi
      echo "Hello, ${1:-world}!"
      S
      chmod +x /home/labuser/work/day-10/greet.sh
  - id_key: loop-script
    title: Loop over files
    points: 20
    is_stateful: true
    description: |
      Write an executable `/home/labuser/work/day-10/count-lines.sh DIR` that prints, for every `*.log` file directly inside DIR, one line `NAME: N` (the file name and its number of lines), in the order the shell expands the glob. Other files are ignored and file names may contain spaces.
    verification_script: |
      #!/bin/bash
      S=/home/labuser/work/day-10/count-lines.sh
      [ -x "$S" ] || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      n=$((RANDOM % 7 + 2))
      seq 1 3 > "$T/a.log"
      seq 1 "$n" > "$T/b.log"
      printf 'x\ny\n' > "$T/c d.log"
      echo ignored > "$T/e.txt"
      want=$(printf 'a.log: 3\nb.log: %s\nc d.log: 2\n' "$n")
      [ "$("$S" "$T" 2>/dev/null)" = "$want" ]
    hint_context: |
      Hint 1: `for f in "$1"/*.log; do ... done` loops over a glob. Quote `"$f"` everywhere.
      Hint 2: `wc -l < "$f"` prints only the number; `basename "$f"` gives the name.
      Hint 3: `echo "$(basename "$f"): $(wc -l < "$f")"` inside the loop.
    explanation_context: 'A for loop over a glob is safe with spaces as long as the expansion is quoted; looping over the output of ls is the classic bug. The check runs your script on a folder with random line counts and a name containing a space, so quoting mistakes show up.'
    solution_script: |
      cat > /home/labuser/work/day-10/count-lines.sh <<'S'
      #!/bin/bash
      for f in "$1"/*.log; do
        [ -e "$f" ] || continue
        echo "$(basename "$f"): $(wc -l < "$f")"
      done
      S
      chmod +x /home/labuser/work/day-10/count-lines.sh
  - id_key: exit-codes
    title: Report results with exit codes
    points: 20
    is_stateful: true
    description: |
      Write an executable `/home/labuser/work/day-10/health.sh FILE` that exits **0** if FILE contains a line that is exactly `status=ok`, exits **1** if the file exists but has no such line, and exits **2** if FILE does not exist. It should print nothing on success.
    verification_script: |
      #!/bin/bash
      S=/home/labuser/work/day-10/health.sh
      [ -x "$S" ] || exit 1
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      printf 'a=1\nstatus=ok\nb=2\n' > "$T/good"
      printf 'status=okay\nstatus=fail\n' > "$T/bad"
      "$S" "$T/good" >"$T/out" 2>&1; [ $? = 0 ] || exit 1
      [ ! -s "$T/out" ] || exit 1
      "$S" "$T/bad" >/dev/null 2>&1; [ $? = 1 ] || exit 1
      "$S" "$T/nothere" >/dev/null 2>&1; [ $? = 2 ]
    hint_context: |
      Hint 1: `[ -f "$1" ]` tests that a file exists; `grep -qx` matches a whole line quietly.
      Hint 2: `exit N` ends the script with status N, and `$?` holds the status of the last command.
      Hint 3: `[ -f "$1" ] || exit 2` then `grep -qx 'status=ok' "$1" && exit 0` then `exit 1`.
    explanation_context: 'Every command returns a status: 0 means success and anything else is a kind of failure. `if`, `&&`, `||` and `set -e` all act on that status, so a script that returns the right code composes with cron, CI, systemd and Kubernetes probes, which look at nothing else. Using different non-zero codes lets callers tell "unhealthy" from "could not check".'
    solution_script: |
      cat > /home/labuser/work/day-10/health.sh <<'S'
      #!/bin/bash
      [ -f "$1" ] || exit 2
      grep -qx 'status=ok' "$1" && exit 0
      exit 1
      S
      chmod +x /home/labuser/work/day-10/health.sh
  - id_key: strict-mode
    title: Make a script fail loudly
    points: 25
    is_stateful: true
    description: |
      `build.sh` hides two problems: a pipeline whose first command does not exist, and a variable that is never set. Right now it still prints `BUILD DONE`. Change it so it **stops with a non-zero exit status** on either problem and never prints `BUILD DONE` when something went wrong. Keep the existing lines; add the safety settings instead of removing the broken ones.
    verification_script: |
      #!/bin/bash
      D=/home/labuser/work/day-10
      f=$D/build.sh
      [ -x "$f" ] || exit 1
      grep -q 'missing_cmd_xyz' "$f" && grep -q 'BUILD DONE' "$f" && grep -q 'RELEASE_NAME' "$f" || exit 1
      # Case 1: variable is set, but the pipeline's first command is missing.
      out=$(env -i PATH=/usr/bin:/bin RELEASE_NAME=v1 "$f" 2>/dev/null); rc=$?
      [ "$rc" != 0 ] && ! grep -q 'BUILD DONE' <<<"$out" || exit 1
      # Case 2: the pipeline works, but the variable is unset.
      T=$(mktemp -d); trap 'rm -rf "$T"' EXIT
      sed 's/^missing_cmd_xyz |/echo b |/; s#^D=.*#D='"$T"'#' "$f" > "$T/b.sh"; chmod +x "$T/b.sh"
      out=$(env -i PATH=/usr/bin:/bin "$T/b.sh" 2>/dev/null); rc=$?
      [ "$rc" != 0 ] && ! grep -q 'BUILD DONE' <<<"$out" || exit 1
      # Sanity: with both problems absent it still works.
      out=$(env -i PATH=/usr/bin:/bin RELEASE_NAME=v1 "$T/b.sh" 2>/dev/null)
      [ "$out" = 'BUILD DONE' ]
    hint_context: |
      Hint 1: bash has options that change how it reacts to errors: stop on error, treat unset variables as errors, and fail a pipeline if any part fails.
      Hint 2: they are `-e`, `-u` and `-o pipefail`, set with the `set` builtin near the top.
      Hint 3: add `set -euo pipefail` on the line after the shebang.
    explanation_context: '`set -e` aborts when a command fails, `-u` turns an unset variable into an error instead of an empty string, and `pipefail` makes a pipeline fail if any stage fails (otherwise only the last stage counts, which is why `missing_cmd | sort` looked fine). Together they are the standard safety net for deploy and build scripts. They are not magic: commands in an `if` or before `||` are exempt, so still check results you care about.'
    solution_script: |
      f=/home/labuser/work/day-10/build.sh
      grep -q '^set -euo pipefail' "$f" || sed -i '1a set -euo pipefail' "$f"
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
