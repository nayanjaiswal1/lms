# Authoring labs (bundle format)

A lab is a folder `labs/<key>/` in the course bundle. `solution/*.sh` is never shipped to any DB row or API.

## Files

| File | Becomes |
|---|---|
| `lab.yaml` | Small metadata (below) + the task list (no scripts or long text inline) |
| `setup.sh` | `setup_script` |
| `files/<path>` | Starter files written to the workdir before `setup.sh`; order and paths listed under `files:` in `lab.yaml` (`- path: x`, content comes from the file) |
| `tasks/<task>.md` | task `description` |
| `grader/<task>.sh` | task `verification_script` |
| `solution/<task>.sh` | task `solution_script` (used by `mf verify` only) |
| `recipe.yaml` | platform recipe lab (below) |

`<task>` is the task `stable_key` with characters outside `[A-Za-z0-9._-]` replaced by `-`.

## `lab.yaml` fields

Strict (unknown keys fail). Lab: `lesson` (stable_key of the lesson the lab hangs off; omit for a standalone
lab, which then also carries the common fields `kind: lab`, `stable_key`, `course`, `section`,
`section_title`, `section_position`, `title`, `position`, `estimated_minutes`, `source`), `lab_type`
(`terminal|code|playground|guided|sandbox`), `environment` (image), `preview_port`, `workspace_layout`
(`split|console`), `run_script`, `max_duration`, `max_resets`, `hint_penalty_pct`, `is_required`, `files`,
`tasks`. Task: `stable_key`, `title`, `points`, `is_optional`, `is_stateful`, `hint_context`,
`explanation_context`, `verify_timeout_seconds` (default 10, max 120).

- `run_script` (sandbox only): command behind the Run button; stored but never sent to the client.
- Every lab except `playground`/`sandbox` needs >=1 task; an `is_required` lab needs >=1 non-optional task.
- `sandbox` renders the IDE-style workspace instead of the task checklist (`docs/labs.md` "Lab Types").
- Proof: `mf verify` runs the solution (must pass), the untouched starter and an empty sandbox (must fail)
  over 3 seeds, network off. An unverified lab is unshipped. Single-lab check against a specific image: `python scripts/test-k8s-labs.py content/bundles/<course>/labs/<key>` (env `LAB_IMAGE`, `LAB_SETUP_USER=labuser`).

## Lab attached to a lesson

Put the lab in `labs/<lesson key>/` and set `lesson: <lesson stable_key>` in `lab.yaml`. Add a
`[[lab-task:N]]` marker (own paragraph, 1-based, in `tasks:` order) after each `## concept` it exercises in
the lesson body. The lab's module is the lesson's notes module; there is no separate lab module.
Example: any `*-lesson` folder in `content/bundles/git/labs/`.

- One task per concept, marker right after that concept. Don't stack markers in a closing section.
- Each `N` must satisfy `1 <= N <= len(tasks)`, and a lab with zero markers is rejected (the Launch-Lab hero
  renders at the first marker).
- Lab tasks do not gate "Mark as Complete"; only `knowledge-check` does.

## Web-app labs (Django / FastAPI / React)

Images (`lab-images/`): `mindforge/lab-python-web:3.12` (Django, FastAPI, uvicorn) and
`mindforge/lab-node-web:22` (Vite+React scaffold with node_modules at `/opt/scaffold/react-app`). The lab
network has no internet. A new exercise is a new lab folder, never a new image.
Examples: `content/bundles/interview-prep-45/labs/interview-prep-45-lab-{django-middleware,fastapi-async,react-counter}/`.

- Ship app source under `files/` plus `files/.lab/start.sh`. The image's `app-runner` (as labuser) waits for
  that script and supervises the app. Never start servers from `setup.sh`; it must finish within `ProvisionTimeoutSeconds`.
- `setup.sh` runs as the image's default user (labuser), not root, on both runtimes
  (`backend/internal/labs/runtime.go`). No `sudo`/`chown`/`useradd`, no writes outside `/home/labuser` and `/tmp`.
- Make `setup.sh` one fast readiness probe (`curl -sf --max-time 2 localhost:PORT/`); the platform retries it.
- `preview_port` (8000 Django/FastAPI, 5173 Vite) enables the live preview pane. 0/omitted = none.
- `grader/*.sh` runs as labuser under `timeout 10`: curl/grep-level checks. For React bundle the student's
  component with `node_modules/.bin/esbuild --bundle --format=cjs` (native ELF, never `node .../bin/esbuild`)
  and assert on `renderToStaticMarkup`.
- Starter files are made 666/dirs 777 so they stay editable whichever user runs a script. React gets
  `node_modules` as a symlink to the scaffold; Vite's `cacheDir` must point at a writable path (`/tmp`).

## Platform recipe labs (debug labs)

A lab folder with `recipe.yaml` (`lab_kind`, `app_range`, `seed`, `blocks: [{block: key@version, pool, params}]`)
is composed from platform lab blocks (`content/lab-blocks/`, see `docs/debug-labs.md`). Omit `lab_type`,
`environment`, `tasks`, `files`, `setup.sh`; `lab.yaml` must not set `recipe`. `mf verify` skips them; CI proves
them with `coursegen blocks verify`, and `mf publish` needs `--blocks-verified` for bundles that contain them.
Tenant bundles may not contain recipe labs.
