---
name: fold-in-notes
description: "Fold pasted interview-prep / study notes (from another chat, Notion, a transcript dump) into an existing MindForge course as new lesson content — without duplicating what the course already covers. Use whenever the user pastes a chunk of Q&A/notes/explanations, whether or not they say 'add this' explicitly — a pasted technical dump is itself the trigger, per the user's standing instruction not to have to ask every time. Non-technical/personal pastes go to the `notes` skill instead, not here."
---

# Folding pasted notes into an existing course

A pasted technical Q&A/notes dump is the trigger by itself. Fold it into an **existing** course under
`content/courses/<slug>/` as new lesson content: not a new course, not a standalone file. To create a
course from scratch, use `create-course`.

**Don't ask first.** Run steps 1-6 straight away. Pause only when:
- the content matches no existing course's stack and has no obvious home (see "Routing"), or
- it's unclear whether the paste is technical (this skill) or personal (the `notes` skill). Classify by
  content, not phrasing.

**Always ask before** applying the regenerated fixture to a database (`psql ... -f ...`); that mutates shared state.

## Steps

### 1. Pick the course and section

Read `content/courses/<slug>/course.yaml` and confirm the stack fits (`interview-prep-45` is
Python/Django/FastAPI/React, so Java-only content like POJO doesn't belong). Pick the section
(`backend`/`frontend`/`system-design`/`dsa`/...) matching the topic.

### 2. Check existing coverage (the point of this skill)

Dumps here are typically 70-90% already covered. Writing blind produces bloat and contradictory
explanations. Grep the **whole course**, not just the target section; related material hides
elsewhere (GROUP BY appears in `system-design` and `dsa`, not just `backend`):

```bash
grep -rliE "term-one|term-two|term-three" content/courses/<slug>/
```

Open each hit and judge depth. A passing mention is not coverage; a dedicated explanation with a code
example is. Sort terms into covered in depth (skip), covered shallow (supplement), not covered (add).
Only genuine gaps get new files.

### 3. Find a free position

`course_modules` has `UNIQUE (section_id, position)`. List positions in the section:

```bash
for f in content/courses/<slug>/<section>/*.md; do
  grep -m1 "^position:" "$f" | sed "s|^|$(basename "$f"): |"
done | sort -t: -k2 -n
```

Day-numbered sections usually run 1..28, then a 90s block of supplementary notes/labs/drills, with a
free gap between (e.g. 29-89). Never renumber existing lessons. Take the next free number in the gap
or after the highest. Quizzes live in that block too (week drills at 91-94), so check `kind:` on files
near your pick.

### 4. Write one file per topic cluster

Copy the pattern of a `9X-notes-*.md` in the target section:

```yaml
---
kind: lesson
id_key: <course-slug>/note-<short-topic-slug>
course: <course-slug>
section: <section>
section_title: "<Exact Section Title>"   # copy from a sibling file
section_position: <N>                     # copy from a sibling file
title: "Notes: <Human Title>"
position: <free number from step 3>
estimated_minutes: 15-20
source:
    - <name of the pasted notes file, e.g. interview-prep-notes.md>
---
```

Body: short intro (why it matters / what it builds on), one `##` per sub-topic with code where the
source had it, then `## Key takeaways` bullets. Each `##` concept also needs a `knowledge-check` block,
and code fences follow the Run-tag rules; both are in
`.claude/skills/create-course/references/lessons.md`. Don't restate what step 2 found; link the relationship
("builds on the prototype-chain lesson (Day 0); this adds ...").

Group by cluster, not per Q&A line. A dozen loose questions usually collapse to 2-4 files (CSS layout,
JS internals, React, backend). Fewer dense files beat many thin ones.

### 5. Regenerate the fixture

```bash
cd backend && go run ./cmd/coursegen generate --in ../content/courses/<slug> --out db/fixtures/<slug>.generated.sql
```

Expect `coursegen generate: wrote db/fixtures/<slug>.generated.sql` and no errors. It's idempotent and
does not touch the database.

### 6. Report

End with what was added and what was skipped as already covered (and where it lives). The skipped
list is the evidence that step 2 happened.

## Routing

Content unrelated to every course (medical, life stuff) is not course material: use the `notes` skill
or a plain markdown file outside `content/courses/`, and say so. Technical content with no matching
course (Perforce, a niche library) also doesn't get forced in: write it to
`~/Notes/technical/<topic-slug>.md` via the `notes` skill, automatically, without asking.
