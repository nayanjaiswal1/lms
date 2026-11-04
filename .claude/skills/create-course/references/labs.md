# Authoring labs

Never write `solution_script` to generated SQL or any DB row. It exists only for the generator's
optional self-test mode (`docs/labs.md`).

## `kind: lab` fields

`lab_type` (`terminal|code|playground|guided|sandbox`), `environment` (container image),
`max_duration`, `max_resets`, `hint_penalty_pct`, `is_required`, `setup_script`, `run_script`,
`preview_port`, `files: [{path, content}]` (written to the workdir before `setup_script`),
`tasks: [{id_key, title, points, is_optional, is_stateful, description, verification_script,
hint_context, explanation_context, solution_script}]`.

- `run_script` (sandbox only): the sample-test command behind the workspace Run button. Empty = no
  Run button. Stored but never sent to the client.
- Every lab except `playground`/`sandbox` needs >=1 task; an `is_required` lab needs >=1 non-optional task.
- `sandbox` renders the CodeSandbox-style IDE (multi-terminal, auto-detected ports, Run/Submit batch
  grading) instead of the task checklist. See `docs/labs.md` "Lab Types".
- Run `python scripts/test-k8s-labs.py <file.md> ...` before seeding: it proves each
  `verification_script` fails before and passes after its `solution_script` against the real image.
  An unrun lab is unverified.

## Inline lab tasks on a lesson (`kind: lesson` + `lab:`)

For hands-on lessons, attach the lab to the notes module instead of adding a `kind: lab` module.
Put the full lab field set under a `lab:` key in the lesson frontmatter, then add a `[[lab-task:N]]`
marker (own paragraph, 1-based, matching `tasks:` order) after each `## concept` it exercises.
`renderLesson` emits the notes module, then the same row-set `renderLab` would
(`lab_definitions` / `lab_tasks` / `lab_task_versions` / `lab_task_version_items`) with
`lab_definitions.module_id` = the notes module's id. There is no separate lab module.
Example: `content/courses/docker/container-commands/01-lesson.md`.

- One task per concept, marker right after that concept. Don't stack markers in a closing "practice" section.
- Validator rules: each `N` must satisfy `1 <= N <= len(tasks)` (out of range renders an invisible gap,
  no app error), and tasks with zero markers is rejected (the Launch-Lab hero renders at the first
  marker, so a markerless lab is unreachable).
- Lab tasks do **not** gate "Mark as Complete"; only `knowledge-check` does. Hands-on lessons usually
  carry both.

## Web-app labs (Django / FastAPI / React)

Images (`lab-images/`): `mindforge/lab-python-web:3.12` (Django, FastAPI, uvicorn preinstalled) and
`mindforge/lab-node-web:22` (Vite+React scaffold with node_modules baked at `/opt/scaffold/react-app`).
The lab network has no internet. A new exercise is one lab markdown file, never a new image.
Examples: `content/courses/interview-prep-45/week-1-fundamentals/9{5,6,7}-lab-*.md`.

- Ship app source in `files:` plus `.lab/start.sh`. Each image's entrypoint runs an `app-runner`
  (as labuser) that waits for that script and supervises the app. Never start servers from
  `setup_script`; it must finish inside `ProvisionTimeoutSeconds`.
- `setup_script` runs as the image's default user (labuser), not root, on both runtimes (Docker
  `ExecSetup` passes no `--user`; Kubernetes can't override the Pod's `RunAsUser`; see
  `backend/internal/labs/runtime.go`). No `sudo`/`chown`/`useradd`, and no writes outside
  `/home/labuser` and `/tmp`. Test with `LAB_SETUP_USER=labuser python scripts/test-k8s-labs.py ...`.
- Make `setup_script` one fast readiness probe (`curl -sf --max-time 2 localhost:PORT/`); the platform retries it.
- `preview_port:` (8000 Django/FastAPI, 5173 Vite) enables the live preview pane (iframe through
  labproxy's authenticated `/preview/{token}/` proxy plus a cookie catch-all for absolute asset
  paths). 0/omitted = no pane.
- `verification_script` runs as labuser under `timeout 10`: curl/grep-level checks only. For React,
  bundle the student's component with `node_modules/.bin/esbuild --bundle --format=cjs` (the bin is a
  native ELF, never `node .../bin/esbuild`; `--format=esm` breaks on react-dom/server's CJS requires)
  and assert on `renderToStaticMarkup`.
- `buildSetupScript` prepends heredocs that write starter files and chmods them 666 (dirs 777) so
  they stay editable whichever user runs a script.
- React workdir gets `node_modules` as a symlink to the scaffold (a real copy floods the file
  explorer's `find`); Vite's `cacheDir` must point at a writable path (`/tmp`).
