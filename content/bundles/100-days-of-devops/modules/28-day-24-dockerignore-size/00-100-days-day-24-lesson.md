---
kind: lesson
stable_key: 100-days/day-24/lesson
course: 100-days-of-devops
section: day-24-dockerignore-size
section_title: 'Day 24: .dockerignore and image size'
section_position: 28
section_group: 'Block 3: Docker (days 21 to 30)'
title: 'Day 24: Control the build context and keep layers lean'
estimated_minutes: 45
source:
  - original
---

## The build context and .dockerignore

`docker build .` first packs the directory `.` (the **context**) and sends it to the builder. `COPY` and `ADD` can only use files from it. Everything in the context costs time on every build, and a careless `COPY . .` copies `.git`, `node_modules` and `.env` into an image layer where they stay forever.

A file named `.dockerignore` in the context root lists what to leave out. One pattern per line, relative to the root: `*` matches within one directory level, `**` matches across levels, `!` re-includes, `#` starts a comment, and the last matching line wins. `Dockerfile` and `.dockerignore` are always sent.

```
.git
node_modules
.env
**/__pycache__
**/*.md
!README.md
```

Note that `*.md` alone would only match Markdown files in the root, not `docs/guide.md`.

[[lab-task:1]]

## Smaller images: one RUN, one job

Each `RUN` writes a layer. Anything you download or install and delete in a later instruction is still in the earlier layer, so the image does not shrink. Do the whole sequence in one `RUN` so the temporary files never reach a layer: update and install and clean the package lists together, download and extract and remove the archive together. Skip optional packages with `--no-install-recommends`. When a build needs a compiler, a multi-stage build (day 23) is the better tool.

```dockerfile
RUN apt-get update \
    && apt-get install -y --no-install-recommends curl \
    && rm -rf /var/lib/apt/lists/*
```

The lab applies the same rule to files that need no network. Measure it with `docker images` and `docker history`: the size column of each layer shows where the bytes went.

[[lab-task:2]]

## Allow-lists

A deny-list names what to drop and must be extended forever. An allow-list drops everything and names what the build needs. In `.dockerignore` that is `*` first, then `!` lines. Because order matters and the last match wins, the exceptions have to come after the wildcard. Allow-lists are the safer default for projects where secrets might appear next to the code.

```
*
!requirements.txt
!src
```

[[lab-task:3]]

```knowledge-check
{
  "questions": [
    {
      "id": "d24-q1",
      "type": "mcq",
      "prompt": "Your .dockerignore contains `*.log`, yet logs/app.log is still sent to the builder. Why?",
      "options": [
        {
          "id": "a",
          "text": "Patterns are relative to the context root, so *.log matches only top-level files; use **/*.log or logs"
        },
        {
          "id": "b",
          "text": ".dockerignore only works for directories"
        },
        {
          "id": "c",
          "text": "Log files cannot be ignored"
        },
        {
          "id": "d",
          "text": "The builder ignores .dockerignore unless --ignore is passed"
        }
      ],
      "correct": "a",
      "explanation": "A single * never crosses a slash. ** does."
    },
    {
      "id": "d24-q2",
      "type": "mcq",
      "prompt": "A Dockerfile downloads a 300 MB archive in one RUN and deletes it in the next RUN. What is the image size effect?",
      "options": [
        {
          "id": "a",
          "text": "None: the archive is still stored in the first layer; do both steps in one RUN"
        },
        {
          "id": "b",
          "text": "300 MB smaller"
        },
        {
          "id": "c",
          "text": "150 MB smaller"
        },
        {
          "id": "d",
          "text": "The registry removes it"
        }
      ],
      "correct": "a",
      "explanation": "Layers are immutable. A later delete only hides the file."
    }
  ]
}
```
