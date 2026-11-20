# Authoring `kind: lesson`

A lesson file is `modules/NN-<section>/PP-<key>.md`: yaml frontmatter (fields in SKILL.md) + markdown body. The body becomes `course_modules.content_body` verbatim (`type='notes'`).

## Every `## concept` needs a knowledge check (not optional)

Put a ` ```knowledge-check ` JSON block right after each concept's content, before the next `##`:
one small check per concept, never one batch at the end. Read a concept, prove it, move on.

~~~
```knowledge-check
{ "questions": [
    { "id": "<course>-<section>-<concept>-q1", "type": "mcq", "prompt": "...",
      "options": [{"id":"a","text":"..."}, ...], "correct": "a", "explanation": "..." }
] }
```
~~~

Parsers: `contentpipeline/generator/render_lesson.go` `parseKnowledgeCheck`, `frontend/lib/courses/markdown.ts` `parseKnowledgeCheck`.

- 1-2 questions per concept, 4 options, `correct` names the right option id. Exception: `type: "sql"`
  is client-graded and has no `correct` key.
- Ids are unique across the whole lesson. Multiple blocks merge into one
  `course_modules.knowledge_check` array, but a repeated id is a hard error
  (`duplicate knowledge-check question id`); otherwise one question would be graded against another's key.
- `correct` is stripped before reaching the browser (`markdown.ts`); answer keys live only in
  `course_modules.knowledge_check` for server grading (`backend/internal/courses/handler_student.go`).
- Every question hard-gates "Mark as Complete" (`ModuleGateProvider`), so keep counts low.
- java-mastery and sql-mastery batch one block at the end (legacy shape). Don't copy it; retrofit
  opportunistically.

## Code fences: the language tag alone decides Run

Each fence becomes a segment (`markdownToSegments`) rendered by `LessonCodeBlock`
(`frontend/components/courses/lesson-code-block.tsx`). There is no separate "runnable" flag.

- Tag `javascript`/`python`/`typescript`/`go`/`java` (Piston set, `frontend/lib/courses/runnable-languages.ts`,
  kept in sync with `pistonLabLanguages` in `backend/internal/labs/piston.go`) **only if the snippet
  runs standalone**: no missing imports, no `...`, no half a class.
- Any other tag (`bash`, `sql`, `yaml`, `dockerfile`, `tsx`, or none for terminal output) is static
  with a copy button only. A real-language fragment (JUnit excerpt, partial function) must not be
  tagged runnable just because the syntax is Python/JS/Go/Java. Ask "can a reader paste this alone
  and run it?".
- To lock Run on a whole course (e.g. exploit snippets), use `courses.disable_code_run` in the course
  Settings tab. `course.yaml` doesn't expose it; toggle it in the UI.

## Same snippet in several languages: the `+` marker

Tag extra fences `<language> +` and place them immediately after the first, with nothing between
(not even a blank paragraph). Example in practice: lessons under `content/bundles/interview-prep-45/modules/02-dsa/`
(Python + JavaScript + Java).

~~~
```python
def two_sum(nums, target): ...
```
```javascript +
function twoSum(nums, target) { ... }
```
```java +
public int[] twoSum(int[] nums, int target) { ... }
```
~~~

- Only `+` fences directly under another fence merge. Plain adjacent fences stay separate, so two
  unrelated back-to-back blocks never get hidden in one switcher. Never add `+` unless it genuinely
  re-implements the block above.
- `LessonCodeBlock` shows a real switcher; each variant must be independently authored (relabelling
  the first variant's text was removed). Each variant is gated per `RUNNABLE_LANGUAGES` and must
  independently satisfy the "runs standalone" rule.
- Write each variant idiomatically, not as a transliteration: a Go variant of a Java setter returns an
  error rather than throwing; a Java variant of a Python dict solution uses `HashMap` and throws
  `IllegalArgumentException`.
