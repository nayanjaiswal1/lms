---
name: fold-in-notes
description: "Fold pasted interview-prep / study notes (from another chat, Notion, a transcript dump) into an existing MindForge course as new lesson content — without duplicating what the course already covers. Use whenever the user pastes a chunk of Q&A/notes/explanations, whether or not they say 'add this' explicitly — a pasted technical dump is itself the trigger, per the user's standing instruction not to have to ask every time. Non-technical/personal pastes go to the `notes` skill instead, not here."
---

# Folding pasted notes into an existing course

A pasted technical Q&A/notes dump is the trigger by itself. Fold it into an **existing** course bundle
under `content/bundles/<slug>/` as new lesson files: not a new course, not a standalone file. To create a
course from scratch, use `create-course`.

**Don't ask first.** Run steps 1-6 straight away. Pause only when:
- the content matches no existing course's stack and has no obvious home (see "Routing"), or
- it's unclear whether the paste is technical (this skill) or personal (the `notes` skill). Classify by content.

**Always ask before** publishing to a database (`make seed-courses`, `mf publish`); that mutates shared state.

## Steps

### 1. Pick the course and section

Read `content/bundles/<slug>/course.yaml` and confirm the stack fits (`interview-prep-45` is
Python/Django/FastAPI/React, so Java-only content doesn't belong). Pick the section folder
(`modules/NN-<section>/`) matching the topic.

### 2. Check existing coverage (the point of this skill)

Dumps are typically 70-90% already covered. Grep the **whole bundle**, not just the target section:

```bash
grep -rliE "term-one|term-two|term-three" content/bundles/<slug>/modules content/bundles/<slug>/labs
```

Open each hit and judge depth. A passing mention is not coverage; a dedicated explanation with a code
example is. Sort terms into covered in depth (skip), shallow (supplement), not covered (add).

### 3. Find a free position

A section has `UNIQUE (section, position)`. Positions live in the lesson frontmatter (the `PP-` file
prefix is only derived from it):

```bash
grep -m1 -H "^position:" content/bundles/<slug>/modules/<NN-section>/*.md | sort -t: -k3 -n
```

Never renumber existing lessons or change a `stable_key`. Take the next free number after the highest (or
in an existing gap), checking `.quiz.yaml` files too.

### 4. Write one file per topic cluster

Create `content/bundles/<slug>/modules/<NN-section>/<PP>-<key>.md`, copying frontmatter from a sibling in the
same section (`section`, `section_title`, `section_position` must match it):

```yaml
---
kind: lesson
stable_key: <course-slug>/note-<short-topic-slug>
course: <course-slug>
section: <section>
section_title: "<Exact Section Title>"
section_position: <N>
title: "Notes: <Human Title>"
position: <free number from step 3>
estimated_minutes: 15
source:
  - <name of the pasted notes>
---
```

Body: short intro, one `##` per sub-topic with code where the source had it, then `## Key takeaways`.
Each `##` concept also needs a `knowledge-check` block and code fences follow the Run-tag rules in
`.claude/skills/create-course/references/lessons.md`. Group by cluster, not per Q&A line; a dozen loose
questions usually collapse to 2-4 files. Link relationships instead of restating what step 2 found.

### 5. Build

```bash
cd backend && go run ./cmd/mf build --in ../content/bundles/<slug> --out /tmp/mf-out
```

Must succeed (strict validation). It does not touch a database. Publishing is `create-course` workflow
step 4-5 and needs the user's go-ahead.

### 6. Report

End with what was added and what was skipped as already covered (and where it lives).

## Routing

Content unrelated to every course (medical, life stuff) is not course material: use the `notes` skill.
Technical content with no matching course (Perforce, a niche library) isn't forced in: write it to
`~/Notes/technical/<topic-slug>.md` via the `notes` skill, automatically, without asking.
