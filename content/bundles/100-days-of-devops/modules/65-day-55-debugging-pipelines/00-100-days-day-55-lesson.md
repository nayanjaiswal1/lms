---
kind: lesson
stable_key: 100-days/day-55/lesson
course: 100-days-of-devops
section: day-55-debugging-pipelines
section_title: 'Day 55: Pipeline as code review and debugging failed runs'
section_position: 65
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 55: Read a broken pipeline, find the real defect, fix it'
estimated_minutes: 60
source:
  - original
---

Writing a pipeline is half of the work; the other half is reading one that does not work. Most defects are small: a misspelled name, a missing flag, a value that never arrives. They stay in place because the pipeline is red, or worse, green. Today you review three broken workflows in `broken-pipe` and fix them. Your tools are `ci-status broken-pipe`, `ci-logs broken-pipe <job>`, `actionlint`, `shellcheck` and `yamllint`.

## A method for a failed or stuck run

1. **State** the symptom exactly: no run, a run stuck in waiting, a red job, a green job with wrong output.
2. **Locate** it: which workflow, which job, which step (`ci-status`).
3. **Read** the log from the first error, not the last line (`ci-logs`).
4. **Reproduce** locally: the commands in `run:` are plain shell. If the logic lives in scripts, run them in a clean clone.
5. **Change one thing**, push, observe. Keep the fix in the repository, not in the settings of the server.

Four families explain most cases: **syntax** (YAML errors, unknown keys, unknown job names), **environment** (wrong runner label, missing tool, missing checkout, different working directory), **data flow** (a value that is not passed on, a secret that is empty in a fork), and **timing** (a dependency on another job or a service that is not ready yet).

## Static checks before you push

`actionlint` knows the workflow schema, the contexts that exist at each place and it runs `shellcheck` on your `run:` scripts. It finds in seconds what costs a push, a wait and a log read per typo: misspelled `needs` targets, unknown runner labels, undefined `matrix` and `steps` properties, wrong expression syntax, unquoted shell variables.

```bash
actionlint .gitea/workflows/build.yml
yamllint .gitea/workflows/
```

Run it as the first job of the pipeline itself and as a git hook, so a broken workflow never reaches the server.

[[lab-task:1]]

## The green pipeline that lies

The worst failure is the one nobody sees. In a shell `a | b` returns the status of `b`, so `./tests | tee log` succeeds even when the tests fail. Set `pipefail` for CI shells, avoid pipes that you do not need, and when you review a pipeline ask of every step: if this command failed, would the job notice? Other quiet defects: `|| true` appended to a command, `continue-on-error: true` left in from a debugging session, tests that run zero cases and "pass", and steps that print a message instead of exiting non-zero.

```yaml
defaults:
  run:
    shell: bash -eo pipefail {0}
```

[[lab-task:2]]

## Values between jobs

A job is a separate machine, so nothing flows between jobs by itself. A step writes `name=value` to the file `$GITHUB_OUTPUT`, the job exposes it under `outputs:`, and the consumer reads `needs.<job>.outputs.<name>`. If you only `echo name=value`, the value exists only as text in the log, and the consumer silently gets an empty string. Guard important values: fail early when they are empty, for example `: "${VERSION:?no version}"` in the consuming step.

```yaml
  version:
    outputs:
      version: ${{ steps.v.outputs.version }}
    steps:
      - id: v
        run: echo "version=$(cat VERSION)" >> "$GITHUB_OUTPUT"
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d55-q1", "type": "mcq",
    "prompt": "A job step runs 'pytest | tee report.txt' with the default shell (bash -e). Two tests fail. What does the job report and why?",
    "options": [
      {"id": "a", "text": "Success: the pipeline's exit status is the one of tee, which succeeded; pipefail is needed to see the failure"},
      {"id": "b", "text": "Failure: bash -e stops at the first failing command anywhere in a pipeline"},
      {"id": "c", "text": "Failure: tee copies the exit status of the command it reads from"},
      {"id": "d", "text": "Skipped, because the output was redirected"}
    ],
    "correct": "a",
    "explanation": "Without pipefail only the last command of a pipeline counts. This is why hidden failures happen in otherwise careful pipelines." },
  { "id": "d55-q2", "type": "mcq",
    "prompt": "Job B uses needs.A.outputs.version and prints an empty value. Job A has a step with 'echo version=1.2.3'. What is missing?",
    "options": [
      {"id": "a", "text": "The step must append the line to $GITHUB_OUTPUT and job A must map it under outputs:"},
      {"id": "b", "text": "Job B must run first"},
      {"id": "c", "text": "The version must be stored in a secret"},
      {"id": "d", "text": "Nothing: outputs are read from the log automatically"}
    ],
    "correct": "a",
    "explanation": "Only values written to the output file and exposed in outputs: travel to other jobs. Printing is just logging." }
] }
```
