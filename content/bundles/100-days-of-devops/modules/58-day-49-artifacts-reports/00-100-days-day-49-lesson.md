---
kind: lesson
stable_key: 100-days/day-49/lesson
course: 100-days-of-devops
section: day-49-artifacts-reports
section_title: 'Day 49: Artifacts and test reports'
section_position: 58
section_group: 'Block 5: CI/CD (days 46 to 55)'
title: 'Day 49: Keep what a run produces and pass it between jobs'
estimated_minutes: 50
source:
  - original
---

A job leaves behind more than a log line. Test reports, packages, coverage files and screenshots are **artifacts**: files that a run stores so that people and later jobs can use them. The repository for today is `report-lab`. In your lab, `actions/upload-artifact` and `actions/download-artifact` are local stand-ins with the same inputs as the real actions, and stored artifacts live under `~/.ci/artifacts/<run id>/<name>/`.

## Uploading, also after a failure

```yaml
- run: ./tests/run.sh unit
- if: always()
  uses: actions/upload-artifact@v4
  with:
    name: test-report
    path: report/
```

`path` takes a file, a directory or glob patterns (one per line); `if-no-files-found: error` makes an empty upload fail instead of warn; `retention-days` limits how long the server keeps it. Remember how steps behave: after a failed step the remaining steps are skipped unless they have a status function in their `if:` (`always()`, `failure()`, `success()`, `cancelled()`). Reports and diagnostics belong behind `always()`.

[[lab-task:1]]

## Passing a build between jobs

Each job starts on its own clean workspace, so jobs share nothing except what you upload and download. Build once, test and deploy that same package.

```yaml
  verify-package:
    needs: build
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: dist
          path: got
      - run: (cd got && sha256sum -c app.sha256)
```

A **checksum** ships with the package so the next stage can prove it received exactly what was built. This is the beginning of a supply chain: the thing that is deployed is the thing that was tested.

[[lab-task:2]]

## Unique names for matrix legs

Artifact names are unique within a run. A matrix whose legs all upload `report` fails on the second one ("already exists"), so the name must carry the matrix value. To gather everything, a last job downloads without a name, which creates one directory per artifact. Give it `needs: <matrix job>` and `if: always()` so it also runs when a leg is red, and set `fail-fast: false` so the other legs are not cancelled before they produce their report.

```yaml
name: report-${{ matrix.suite }}
```

[[lab-task:3]]

```knowledge-check
{ "questions": [
  { "id": "d49-q1", "type": "mcq",
    "prompt": "A job runs tests, then builds a screenshot of the failing page and uploads it. The screenshot is never in the run's artifacts. Why?",
    "options": [
      {"id": "a", "text": "The tests failed, so the later upload step was skipped; it needs if: always() (or failure())"},
      {"id": "b", "text": "Artifacts can only hold text files"},
      {"id": "c", "text": "The artifact must be uploaded before the tests run"},
      {"id": "d", "text": "Failed jobs cannot upload anything, ever"}
    ],
    "correct": "a",
    "explanation": "Steps after a failure are skipped by default. A status function in the condition makes the upload run anyway, which is when you need it most." },
  { "id": "d49-q2", "type": "mcq",
    "prompt": "Why does the deploy job download the package built earlier instead of building it again from the same commit?",
    "options": [
      {"id": "a", "text": "So that exactly the tested bytes are deployed; a second build could differ (timestamps, dependency drift)"},
      {"id": "b", "text": "Because building twice is forbidden"},
      {"id": "c", "text": "To make the pipeline slower on purpose"},
      {"id": "d", "text": "Jobs cannot read the source code"}
    ],
    "correct": "a",
    "explanation": "Build once, promote the same artifact. A rebuild can produce something nobody tested." }
] }
```
