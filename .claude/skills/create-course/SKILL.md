---
name: create-course
description: "Reference for creating a MindForge course fixture — schema for courses/sections/modules, how each of the 5 module types (video/pdf/notes/assessment/lab) links to its content table, and the two creation paths (Canonical Markdown pipeline vs. direct API/SQL). Use whenever asked to create, seed, or author a course, a lab, a quiz, or course content."
---

# Creating a MindForge Course

A course is `courses -> course_sections -> course_modules`. Full schema: `docs/courses.md`
(courses/sections/modules/progress tables) and `docs/labs.md` (`lab_definitions`/`lab_tasks`).
Read those instead of re-grepping migrations.

## Pick the path

| Situation | Path |
|---|---|
| Only `video`/`pdf`/`notes`/`assessment` modules, through the app | **API** (end of this file) |
| Any `lab` module, or bulk-authoring from markdown/docs | **Canonical Markdown pipeline** (below). The only supported way to create `lab` modules |
| One-off manual seed/debug row | Direct SQL, following "FK insert order" below |

`POST /api/sections/{sectionID}/modules` rejects `type=lab` (`backend/internal/courses/handler.go`,
`moduleCreateReq`).

## Which reference to open

| Writing... | Read |
|---|---|
| A `kind: lesson` (knowledge checks, code-block tags, multi-language variants) | [references/lessons.md](references/lessons.md) |
| A `kind: lab`, a lesson with inline lab tasks, or a web-app (Django/FastAPI/React) lab | [references/labs.md](references/labs.md) |
| A lab on `lab-k8s` or `lab-docker` | [references/lab-images.md](references/lab-images.md) |

## Canonical Markdown pipeline

```bash
cd backend && go run ./cmd/coursegen generate --in ../content/courses/<slug> --out db/fixtures/<slug>.generated.sql
```

Working example: `content/courses/fast-kubernetes/**`.

- Any `.md` under `--in` is picked up recursively. Only the `kind:` frontmatter routes it;
  filenames (`01-lesson.md`) are convention (`generator/generator.go`, `parse.go`).
- Output SQL is idempotent (`ON CONFLICT ... DO UPDATE`); regenerate freely.
- IDs are UUIDv5 from each doc's `id_key` (`canonical/ids.go`). Never use random UUIDs or change an
  authored `id_key`, or regeneration duplicates rows.
- **Reseed re-homes and prunes.** Module upserts set `section_id=EXCLUDED.section_id` and the
  section upsert updates `position`, so changing `section:`/`section_position:` moves existing rows.
  `render.go` then deletes that course's `course_modules`/`course_sections` not in this run's
  generated set (migration 042), so removed/merged docs and emptied sections disappear. Existing
  rows are first parked at `position + 100000` so upserts never collide on `UNIQUE (section_id, position)`.
- `section_group` (optional) nests sections under one heading (e.g. `Backend` over `python`,
  `django`, `fastapi`). All docs in a `(course, section)` must agree on it; `Load` rejects a mismatch.
- To change rendering or hand-edit generated SQL, read the matching `generator/render_lesson.go` /
  `render_quiz.go` / `render_lab.go` first.

### `course.yaml` (one per course dir; no "course" doc kind)

`title`, `description`, `difficulty` (beginner|intermediate|advanced|expert), `tags`, `is_free`,
`enforce_sequential` (default false; modules unlock in order). Unknown keys fail the load
(`canonical/course_meta.go`). Missing file = legacy defaults (title-cased slug, intermediate), so
always write one. `status` is always `published`; `estimated_hours` = sum of `estimated_minutes` / 60.
Example: `content/courses/interview-prep-45/course.yaml`.

### Frontmatter

Common to every doc (`canonical/types.go`): `kind`, `id_key`, `course`, `section`, `section_title`,
`section_position`, `section_group` (optional), `title`, `position` (order in section),
`estimated_minutes`, `source` (required list of upstream files; feeds `coursegen audit`).

| kind | Becomes | Notes |
|---|---|---|
| `lesson` | `course_modules(type='notes')`, body verbatim as `content_body` | Rules: [lessons.md](references/lessons.md). Optional nested `lab:` |
| `quiz` | `assessments` + `questions` + `question_versions` + `assessment_questions` + `course_modules(type='assessment')` | Below |
| `lab` | `lab_definitions` + `lab_tasks` + `lab_task_versions` + publish UPDATE + `course_modules(type='lab')` | Fields: [labs.md](references/labs.md) |

**`kind: quiz`** extra fields: `pass_percentage`, `duration_minutes`, `questions[]`, each with
`id_key, type (mcq|coding|subjective), difficulty, points, prompt`. mcq adds `multiple,
options[{text,correct}], explanation` and needs >=2 options with exactly one `correct: true`
unless `multiple: true`. coding adds `languages, starter_code, test_cases[{stdin,expected,hidden,weight}]`
and needs >=1 test case.

> **Question `difficulty` is `beginner|intermediate|advanced|expert`, NOT easy/medium/hard.** The
> `questions` CHECK constraint enforces it, but the canonical validator doesn't, so
> `easy`/`medium`/`hard` only fail at `psql -f` time with `questions_difficulty_check`.

### FK insert order (when hand-writing SQL)

- **Lab:** `course_modules` (type='lab', no content columns) -> `lab_definitions` (`module_id` NOT NULL)
  -> `lab_tasks` -> `lab_task_versions` -> `UPDATE lab_definitions SET is_published=true, published_version_id=...`.
- **Quiz (reverse):** `questions`+`question_versions` -> `assessments` -> `assessment_questions` ->
  `course_modules` LAST (type='assessment'; `assessment_id` FK must exist).
- **Lesson:** one `course_modules` row (type='notes', inline `content_body`); with a nested `lab:`,
  the lab row-set follows in the same script, attached to that module id.

Sessions read task snapshots from `lab_task_version_items`, not the legacy `lab_task_versions.tasks`
JSONB. `Repo.GetPublishedVersion` returns ErrNotFound on zero item rows, which 404s every student lab
endpoint. `renderLab` emits them; if a generated lab 404s in the app, check that table first.

## API path (video/pdf/notes/assessment)

```
POST /api/courses                              draft course
POST /api/courses/{courseID}/sections          add a section
POST /api/sections/{sectionID}/modules         add a module (video/pdf/notes/assessment only)
POST /api/courses/{courseID}/publish           draft -> published
```

Handler/repo: `backend/internal/courses/handler.go` (`courseCreateReq`, `moduleCreateReq`),
`repo.go` (`CreateCourse`, `CreateSection`, `CreateModule`). UI equivalent:
`frontend/components/courses/course-wizard.tsx` (no lab/assessment authoring either). For an
`assessment` module, create the assessment first via `backend/internal/assessment` and pass its ID
as `assessment_id`.
