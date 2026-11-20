# Course recipe

The one checklist for authoring and releasing a course, for a person or an agent. Background: [content-pipeline.md](content-pipeline.md); file formats: `.claude/skills/create-course/SKILL.md`.

Run `mf` from `backend/` (`go run ./cmd/mf ...`). Every step must pass before the next.

1. **Layout.** `content/bundles/<slug>/` with `course.yaml`, `modules/NN-<section>/PP-<key>.md|.quiz.yaml`, `labs/<key>/{lab.yaml,setup.sh,tasks/,grader/,solution/,files/}`, optional `i18n/`. Every entity has a stable `stable_key`; never change a published one (rename via `aliases`).
2. **Build.** `go run ./cmd/mf build --in ../content/bundles/<slug> --out /tmp/mf-out` validates, runs lint (first-party profile), writes `<slug>.bundle.tgz` + manifest and prints the digest.
3. **Verify.** `go run ./cmd/mf verify --in ../content/bundles/<slug> --out /tmp/<slug>.json` (needs Docker and the lab images): solution passes, untouched starter and empty sandbox fail, 3 seeds.
4. **Lint.** `go run ./cmd/mf lint --in ../content/bundles/<slug>` (add `--tenant` for a tenant upload, or pass the `.tgz`). Prints `path: rule: message`; non-zero exit on any finding.
5. **First party:** CI runs `mf verify` then `mf publish --all --bootstrap` (see content-pipeline.md). **Tenant:** continue below.
6. **Upload.** `POST /api/orgs/{id}/content/imports` with the `.tgz` (`content.import`). Ingest re-runs lint with the tenant profile and rejects with `invalid_bundle` listing the first findings. Then `POST /releases/{releaseID}/verify` and poll until `verified`.
7. **Submit for review.** `POST /releases/{releaseID}/submit` (verified releases only).
8. **Approve.** An org admin holding `content.approve` calls `POST /releases/{releaseID}/approve` (or `/reject` with a comment). Rules: org setting `content_approval` is `required` (default) or `off`; the submitter cannot approve their own release unless they are the only `content.approve` holder; approval is bound to the exact digest, so re-uploading changed content is a new release and needs a new approval. Code: `backend/internal/contentrelease/approval.go`, migration `044_content_release_approvals`.
9. **Publish.** `PUT /courses/{courseID}/pin` with the release id (pinned) or null (track latest, which serves the newest verified and approved release). An unapproved release is never served while approval is `required`.

**Rollback.** Pin the previous release, or `POST /releases/{releaseID}/yank` with a reason: a yanked release is never served or activated again, and yanking the active one re-activates the latest other verified (and approved) release. First party: publish the previous bundle or yank the release. Running sessions and enrollments keep their rows.

## Lint rules

Implemented in `backend/internal/contentpipeline/lint`. Fenced and inline code are not scanned for markup rules; lab starter files (`labs/<key>/files/`) and lesson text are not scanned for secrets.

| Rule | Applies to | Rejects |
|---|---|---|
| `html-tag` | lessons, quiz prompt/options/explanation, task text, lab.yaml hints, i18n | raw `script iframe object embed style form link meta base`, `svg` with script or foreignObject |
| `html-event-handler` | same | `on*=` attributes inside a tag (tenant bundles only; first-party prose may quote JSX) |
| `dangerous-url` | same | `javascript:`, `vbscript:`, `data:text/html` in links, images, `href`/`src` |
| `external-image` | same | `http(s)://` images on a host outside the allowlist (`raw.githubusercontent.com`, `user-images.githubusercontent.com`, `upload.wikimedia.org`, `img.shields.io`); relative paths are fine |
| `tracking-image` | same | allowlisted-host images with 1x1 size or tracker query hints (`utm_`, `track`, `pixel`, `beacon`, `uid`) |
| `secret-private-key`, `secret-aws-key`, `secret-token`, `secret-jwt` | `setup.sh`, `grader/`, `solution/`, `lab.yaml`, `recipe.yaml` | PEM private key blocks, `AKIA`/`ASIA` ids, GitHub/GitLab/Slack tokens, `eyJ...` JWTs; obvious dummies (`example`, `changeme`, ...) pass |
| `secret-assigned` | scripts and `recipe.yaml` | `password`/`api_key`/`secret`/`token` assigned a non-placeholder literal |
| `lab-image-unpinned` | `lab.yaml` | environment image without a tag or with `:latest` |
| `lab-dangerous-key` | `lab.yaml` | `privileged`, `hostNetwork`, `volumes`, `mounts`, `cap_add`, `devices`, ... |
| `lab-limit` | `lab.yaml` | `max_duration` over 240 min, `max_resets` over 20, `hint_penalty_pct` over 100, bad port, `verify_timeout_seconds` over 120 |
| `lab-image-not-allowed` | tenant only | image outside `labimages.AllowedForTenant` |
| `lab-recipe`, `lab-ungradable` | tenant only | recipe labs; non-code labs with no grader script (static mirror of the tenant verify rules) |
