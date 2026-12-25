# Courses

Course structure, lifecycle, and student progress tracking. A course is a tree: **course → sections → modules**. A module is the atomic unit of content — one of five types, each with different content storage.

---

Instructor and org-level analytics over enrollment and progress (funnel, drop-off, hardest questions, at-risk students) live in [analytics.md](analytics.md).

---

## Module Types

| Type | Content storage | Notes |
|---|---|---|
| `video` | `storage_key` (object in the private video bucket) + `duration_seconds` | MP4/WebM, played with short-lived signed URLs. See "Video lessons" |
| `pdf` | `storage_key` (MinIO object) | Rendered client-side |
| `notes` | `content_body` (markdown, inline in the row) | Rendered via `frontend/lib/courses/markdown.ts` (`marked`, GFM, heading-derived TOC) |
| `assessment` | `assessment_id` → `assessments` table | Quiz/test content lives in the assessment domain, not on the module row |
| `lab` | none of the above — no `content_body`, no `storage_key` | Content comes from the linked `lab_definitions` row via `course_modules.lab_id`, fetched separately via `GET /api/modules/{moduleID}/lab` (see `docs/labs.md`) |

A `lab` module is **never created through `POST /api/sections/{sectionID}/modules`** — `CreateModule` only accepts `video`/`pdf`/`notes`/`assessment`. The only two ways a `lab` module is ever inserted are `library.Service.Attach` ("Add from library" — see below) and the coursegen fixture generator, both of which set `lab_id` in the same insert; `UpdateModule` still recognizes `lab` so an existing lab module's title/position stays editable through the generic course editor, and a dedicated `PATCH /api/modules/{moduleID}/lab-required` toggles its per-placement `lab_is_required`. See `backend/internal/courses/models.go`'s `ModuleTypeLab` constant for the exact wiring note.

---

## Course library ("Add from library")

An instructor places an existing lab, quiz, or notes lesson into a course section instead of authoring one from scratch — `backend/internal/library` (a separate package, since `labs` already imports `courses` and a shared module-insert helper can't live in either without a cycle). One shared insert path, `library.Service.Attach`, is used both by the picker UI and (from Phase 1 on) the debug-lab builder's publish step:

1. Lock the target section (`courses.Repo.LockSectionForOrg`, org-scoped — the same "actor can edit this course" boundary `CreateModule` already applies).
2. Check the item is eligible for its kind: a **lab** must be published and visible to the org (own org, or `lab_definitions.library_visibility = 'platform'`); a **quiz** must be `published` and owned by the org; **notes** just needs its source module to be a `notes` module the org can read.
3. Shift every module at/after the insert position down by one (`course_modules_section_id_position_key` is `DEFERRABLE INITIALLY DEFERRED`, so a bulk shift + insert in the same transaction never collides).
4. Insert through `courses.Repo.InsertModuleTx`, reusing `CreateModule`'s column list plus `lab_id`/`lab_is_required`/`copied_from_module_id`.
5. Write an `audit_logs` row and commit.

**Reference vs. copy** (`library.ModeReference` / `library.ModeCopy`): a lab or quiz placement is a **reference** — `course_modules.lab_id`/`assessment_id` point at the same source row, so republishing the source (a lab) reaches every placement, and a quiz's attempts are shared across every course it's placed in. A notes placement is a **copy** — `content_body` is duplicated into the new row with `copied_from_module_id` set, and never re-syncs from the source afterward.

Endpoints (`RequireOrgRole(owner, admin, instructor)`, same guard as the module routes):

| Method | Path | Purpose |
|---|---|---|
| `GET` | `/api/library?type=lab,quiz,notes&q=&cursor=&limit=` | Cursor-paginated search over the org's (+ platform-shared) labs, quizzes, and notes lessons — no new table, a `UNION ALL` over `lab_definitions`/`assessments`/`course_modules` |
| `GET` | `/api/library/{kind}/{id}/preview` | Student-safe projection: lab task list, quiz questions, or rendered notes body |
| `POST` | `/api/library/{kind}/{id}/try` | Try a lab as a student (`is_test` session — the same path an instructor's own "test my lab" button uses) |
| `POST` | `/api/sections/{sectionID}/library-items` | `Attach` — body `{kind, item_id, position?, title?, is_required?}`; `position` omitted appends at the end of the section |

`library_visibility` (`lab_definitions`, default `'org'`) is `'private'` (reserved), `'org'` (default — placeable within the owning org only), or `'platform'` (placeable by any org; sessions started from that placement count against the *placing* org's caps/usage, not the lab's owner). Cross-org quiz/notes visibility isn't implemented in Phase A — both stay strictly own-org.

---

## Database Schema

```sql
CREATE TABLE courses (
  id              UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id          UUID         NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  creator_id      UUID         NOT NULL REFERENCES users(id)         ON DELETE RESTRICT,
  title           TEXT         NOT NULL CHECK (length(title) BETWEEN 3 AND 200),
  slug            TEXT         NOT NULL,
  description     TEXT         CHECK (length(description) <= 2000),
  cover_url       TEXT,
  difficulty      TEXT         NOT NULL DEFAULT 'beginner'
                               CHECK (difficulty IN ('beginner', 'intermediate', 'advanced', 'expert')), -- 'expert' added in 009
  tags            TEXT[]       NOT NULL DEFAULT '{}',
  status          TEXT         NOT NULL DEFAULT 'draft'
                               CHECK (status IN ('draft', 'review', 'published', 'archived')),
  forked_from_id  UUID         REFERENCES courses(id) ON DELETE SET NULL,
  price_cents     INT          NOT NULL DEFAULT 0 CHECK (price_cents >= 0),
  is_free         BOOLEAN      NOT NULL DEFAULT true,
  estimated_hours NUMERIC(5,1) CHECK (estimated_hours > 0),
  disable_code_run BOOLEAN     NOT NULL DEFAULT false, -- locks Run on every lesson code block for this course; added in 028
  created_at      TIMESTAMPTZ  DEFAULT now(),
  updated_at      TIMESTAMPTZ  DEFAULT now(),
  UNIQUE (org_id, slug)
);

CREATE TABLE course_sections (
  id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id  UUID        NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  title      TEXT        NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
  position   INT         NOT NULL DEFAULT 0,
  group_title TEXT       CHECK (group_title IS NULL OR length(group_title) BETWEEN 1 AND 200), -- 042: optional; consecutive sections sharing a group_title render nested under one heading
  created_at TIMESTAMPTZ DEFAULT now(),
  UNIQUE (course_id, position) DEFERRABLE INITIALLY DEFERRED -- lets a full reorder batch-insert without a temporary collision
);

CREATE TABLE course_modules (
  id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id         UUID        NOT NULL REFERENCES courses(id)         ON DELETE CASCADE,
  section_id        UUID        NOT NULL REFERENCES course_sections(id) ON DELETE CASCADE,
  title             TEXT        NOT NULL CHECK (length(title) BETWEEN 1 AND 200),
  type              TEXT        NOT NULL
                                CHECK (type IN ('video', 'pdf', 'notes', 'assessment', 'lab')), -- 'lab' added in 009
  position          INT         NOT NULL DEFAULT 0,
  is_free_preview   BOOLEAN     NOT NULL DEFAULT false,
  storage_key       TEXT,
  duration_seconds  INT         CHECK (duration_seconds > 0),
  content_body      TEXT,
  assessment_id     UUID        REFERENCES assessments(id) ON DELETE SET NULL,
  estimated_minutes INT         CHECK (estimated_minutes > 0),
  lab_id                UUID    REFERENCES lab_definitions(id) ON DELETE RESTRICT
                                 DEFERRABLE INITIALLY DEFERRED, -- 044: the module<->lab link; resolution goes through THIS, never lab_definitions.module_id
  lab_is_required       BOOLEAN NOT NULL DEFAULT false, -- 044: per-placement — same lab can be required in one course, optional in another
  copied_from_module_id UUID    REFERENCES course_modules(id) ON DELETE SET NULL, -- 044: set on a notes module inserted as a library copy
  created_at        TIMESTAMPTZ DEFAULT now(),
  updated_at        TIMESTAMPTZ DEFAULT now(),
  deleted_at        TIMESTAMPTZ, -- soft delete
  UNIQUE (section_id, position) DEFERRABLE INITIALLY DEFERRED,
  CONSTRAINT lab_module_has_lab CHECK ((type = 'lab') = (lab_id IS NOT NULL)) -- 044
);

CREATE TABLE enrollments (
  id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID        NOT NULL REFERENCES users(id)    ON DELETE CASCADE,
  course_id    UUID        NOT NULL REFERENCES courses(id)  ON DELETE CASCADE,
  batch_id     UUID        REFERENCES batches(id)           ON DELETE SET NULL,
  enrolled_by  UUID        REFERENCES users(id)             ON DELETE SET NULL,
  enrolled_at  TIMESTAMPTZ DEFAULT now(),
  completed_at TIMESTAMPTZ,
  UNIQUE (user_id, course_id)
);

CREATE TABLE module_progress (
  id                    UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id               UUID        NOT NULL REFERENCES users(id)          ON DELETE CASCADE,
  module_id             UUID        NOT NULL REFERENCES course_modules(id) ON DELETE CASCADE,
  course_id             UUID        NOT NULL REFERENCES courses(id)        ON DELETE CASCADE,
  status                TEXT        NOT NULL DEFAULT 'not_started'
                                    CHECK (status IN ('not_started', 'in_progress', 'completed')),
  last_position_seconds INT         DEFAULT 0, -- video/PDF scroll resume position
  completed_at          TIMESTAMPTZ,
  updated_at            TIMESTAMPTZ DEFAULT now(),
  UNIQUE (user_id, module_id)
);

CREATE TABLE course_reviews (
  id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  course_id  UUID        NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  user_id    UUID        NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
  rating     INT         NOT NULL CHECK (rating BETWEEN 1 AND 5),
  created_at TIMESTAMPTZ DEFAULT now(),
  updated_at TIMESTAMPTZ DEFAULT now(),
  UNIQUE (course_id, user_id) -- one review per user per course; resubmitting updates it
);

-- Purchases & coupons — added in 004_payments_coupons.sql. A row starts
-- 'pending' at checkout-creation and only ever transitions to 'completed' or
-- 'failed' via a confirmed gateway webhook (see "Purchases & Coupons" below).
CREATE TABLE course_purchases (
  id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id         UUID        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  user_id        UUID        NOT NULL REFERENCES users(id)         ON DELETE CASCADE,
  course_id      UUID        NOT NULL REFERENCES courses(id)       ON DELETE CASCADE,
  amount_cents   INT         NOT NULL CHECK (amount_cents >= 0), -- final, post-discount, in the currency's SMALLEST unit (paise for INR)
  discount_cents INT         NOT NULL DEFAULT 0 CHECK (discount_cents >= 0),
  currency       TEXT        NOT NULL, -- always supplied from PAYMENTS_CURRENCY (default INR); no column default, so a missing value fails loudly instead of stamping the wrong currency (010_purchase_currency_no_default.sql)
  provider       TEXT        NOT NULL DEFAULT 'stub' CHECK (provider IN ('stub', 'stripe', 'razorpay')),
  provider_ref   TEXT        NOT NULL, -- the gateway's session/order id; "checkout_<uuid>" placeholder until CreateCheckout returns
  payment_ref    TEXT,                 -- the underlying charge/payment id (refund handle)
  coupon_id      UUID        REFERENCES coupons(id) ON DELETE SET NULL,
  status         TEXT        NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'completed', 'failed', 'refunded')),
  purchased_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (provider, provider_ref) -- webhook lookup key
  -- plus a partial UNIQUE (user_id, course_id) WHERE status = 'completed' —
  -- only one completed purchase per user+course may ever exist, but a
  -- pending/failed attempt must not block retrying a new checkout
);

CREATE TABLE coupons (
  id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id           UUID        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  code             TEXT        NOT NULL, -- matched case-insensitively; UNIQUE (org_id, upper(code))
  description      TEXT        NOT NULL DEFAULT '',
  discount_type    TEXT        NOT NULL CHECK (discount_type IN ('percent', 'fixed')),
  discount_value   INT         NOT NULL, -- percent 1-100, or fixed minor units
  max_discount_cents INT,               -- caps the absolute discount a percent-off coupon can give; NULL = uncapped; no-op for fixed-type (added in 005)
  max_redemptions  INT,                  -- NULL = unlimited
  redeemed_count   INT         NOT NULL DEFAULT 0 CHECK (redeemed_count <= max_redemptions OR max_redemptions IS NULL),
  starts_at        TIMESTAMPTZ,
  expires_at       TIMESTAMPTZ,
  is_active        BOOLEAN     NOT NULL DEFAULT true, -- deactivated, never hard-deleted once redeemed
  created_by       UUID        REFERENCES users(id) ON DELETE SET NULL,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Course scope — zero rows for a coupon_id = valid for any paid course in
-- the org (the default); one or more rows = restricted to exactly those
-- courses. Replaces a single nullable coupons.course_id (added in 005).
CREATE TABLE coupon_courses (
  coupon_id UUID NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  PRIMARY KEY (coupon_id, course_id)
);

CREATE TABLE coupon_redemptions (
  id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  coupon_id      UUID        NOT NULL REFERENCES coupons(id) ON DELETE CASCADE,
  user_id        UUID        NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
  purchase_id    UUID        NOT NULL REFERENCES course_purchases(id) ON DELETE CASCADE,
  discount_cents INT         NOT NULL CHECK (discount_cents >= 0),
  redeemed_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  -- per-learner uses capped by coupons.max_per_user, counted under the coupon row lock (090)
  UNIQUE (purchase_id)
);

-- Webhook delivery dedup + audit trail — a duplicate delivery of the same
-- gateway event id (Stripe retries up to 72h) is a no-op, not an error.
CREATE TABLE payment_events (
  id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  provider     TEXT        NOT NULL CHECK (provider IN ('stub', 'stripe', 'razorpay')),
  event_id     TEXT        NOT NULL,
  event_type   TEXT        NOT NULL,
  provider_ref TEXT,
  purchase_id  UUID        REFERENCES course_purchases(id) ON DELETE SET NULL,
  payload      JSONB       NOT NULL,
  received_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  processed_at TIMESTAMPTZ,
  error        TEXT,
  UNIQUE (provider, event_id)
);
```

---

## Purchases & Coupons

A paid course (`is_free=false`, `price_cents > 0`) is purchased through `backend/internal/mentoring` (checkout/webhook orchestration) + `backend/internal/payments` (the Stripe/Razorpay/stub provider seam) + `backend/internal/coupons` (discount codes) — `courses` itself only defines the `CoursePurchaser` interface these packages implement, to avoid an import cycle.

**Flow:**
1. `POST /api/courses/{courseID}/checkout` (optionally with `provider` and `coupon_code`) — validates the course and coupon, inserts a `pending` `course_purchases` row, and asks the gateway to start a real checkout. Returns a `redirect_url` (Stripe hosted Checkout) or `client_params` (Razorpay Checkout.js modal). **Grants no access** — a real gateway confirms asynchronously (3DS, bank debit clearing), so this call only starts that process.
2. The student completes payment on the gateway's own UI, then lands back on the frontend's checkout return page, which polls `GET /api/courses/{courseID}/purchase-status` — the redirect itself never grants access, only a webhook-confirmed `"completed"` status does, which may arrive slightly after the redirect.
3. The gateway calls `POST /api/payments/webhooks/{provider}` (public, authenticated by the gateway's own signature scheme). After de-duplicating the event (`payment_events.(provider, event_id)` UNIQUE) and cross-checking its amount/currency against what was stored at checkout-creation, one transaction: marks the purchase `completed`, atomically consumes the coupon redemption (if any), enrolls the student (`courses.Repo.CreateEnrollmentTx` — identical to the free-course enrollment path), and opens a mentor ticket unless the student already has one.

A coupon's redemption is only ever consumed at step 3 (payment confirmed), never at step 1 — an abandoned or failed checkout never burns a redemption slot. Redemption caps and per-user reuse are enforced by Postgres (`coupons.redeemed_count` guarded `UPDATE ... RETURNING`, `coupon_redemptions` `UNIQUE(coupon_id, user_id)`), not application-level check-then-write, since that has a race under concurrent redemption attempts.

Coupon management (`POST/GET/PATCH/DELETE /api/coupons`) is gated by the `payments.manage_coupons` permission (see [rbac.md](rbac.md)) — granted to `tenant_admin` by default.

---

## Country availability

A course can list allowed and blocked countries (`course_geo_rules`, one row per course and ISO 3166-1 alpha-2
code, kind `allow` or `block`). Course settings has a "Country availability" form, backed by
`GET`/`PUT /api/courses/{courseID}/geo-rules` (body `{allowed, blocked}`; PUT replaces both lists in one
transaction; needs `courses.edit`). Codes are uppercased and checked against the ISO list. An unknown code, or
the same code in both lists, gets 400.

Check (`geo.Decide`): a course with no rules is open to everyone. Otherwise:
1. unknown country → `GEO_UNKNOWN_COUNTRY_POLICY` (`closed` by default refuses with `geo_unknown_country`);
2. allow list not empty and the country not in it → 403 `geo_not_allowed` ("This course is not available in your
   country.");
3. country in the block list → 403 `geo_blocked` ("This course is blocked in your country.").

Where it applies: self-enrol (`POST /enroll`), checkout (`POST /checkout`), preview lessons
(`GET /api/modules/{id}` and the other module reads for a free-preview lesson), and bundle enrol. A bundle
skips refused courses and lists them in `geo_restricted_course_ids`. Who it skips: learners already enrolled in
the course keep access wherever they are, and users with `courses.edit` in the org (course staff) are never
checked. Enrolments made by staff (invites, group import) are not checked: staff choose who to add.

The country comes only from the edge header named by `TRUSTED_COUNTRY_HEADER` (`CF-IPCountry` on Cloudflare),
read only when the request's peer is in `TRUSTED_PROXY_CIDRS`. The frontend server forwards it on its own calls,
so a browser cannot pick its country (`internal/geo`, ENV_VARS.md).

---

## Related courses

`GET /api/courses/{courseID}/related` (any signed-in org member) returns up to 6 courses, shown under the course
page as "Related courses". Candidates are published courses of the caller's org only, never the source course
and never one the caller is enrolled in (archived enrolments included); the busiest 300 are scored.

Signals, each scaled to 0-1 across the candidates:
- **similar**: cosine of course embeddings (title + description), cached in `content_embeddings` with
  `source_type = 'course'` and refreshed when the text hash changes (`internal/embedcache`). No pgvector: the
  catalogue per org is small enough to compare in Go, the same call as the AI connector's related-content check.
- **taken together**: learners of the source course who also take the candidate.
- **same topics**: Jaccard overlap of tags.
- **popular**: log of active enrolments.

With embeddings the score is 0.5 similar + 0.3 together + 0.1 topics + 0.1 popular; when no embedding provider is
configured or it fails, it falls back to 0.45 topics + 0.35 together + 0.2 popular. `reason` names the signal that
contributed most. The nightly retention purge drops course embeddings whose course is gone.

## Bundles

A **bundle** clubs several existing courses together in an order (e.g. "Backend Engineer Path" = Python → Django → FastAPI). It only *references* courses — nothing is copied — so editing a course shows up in every bundle it belongs to. Enrollment, progress and certificates all stay per course; a bundle adds a curated path, an aggregate progress ring, and one **Enroll in all** action. Added in `043_course_bundles.sql`.

```sql
CREATE TABLE course_bundles (
  id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
  org_id      UUID        NOT NULL REFERENCES organizations(id) ON DELETE CASCADE,
  creator_id  UUID        NOT NULL REFERENCES users(id)         ON DELETE RESTRICT,
  title       TEXT        NOT NULL CHECK (char_length(title) BETWEEN 3 AND 200),
  slug        TEXT        NOT NULL,
  description TEXT        CHECK (description IS NULL OR char_length(description) <= 2000),
  cover_url   TEXT,
  status      TEXT        NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published')),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (org_id, slug)
);

CREATE TABLE course_bundle_items (
  bundle_id UUID NOT NULL REFERENCES course_bundles(id) ON DELETE CASCADE,
  course_id UUID NOT NULL REFERENCES courses(id)        ON DELETE CASCADE,
  position  INT  NOT NULL CHECK (position >= 0),
  PRIMARY KEY (bundle_id, course_id),
  UNIQUE (bundle_id, position) DEFERRABLE INITIALLY DEFERRED
);
```

Rules:
- **Visibility** — students only see `published` bundles, and only the `published` courses inside them. Instructors see drafts by passing `?include_drafts=true` (403 for anyone below instructor).
- **Enroll in all** (`POST /api/bundles/{bundleID}/enroll`) enrolls the student in every published **free** course in one statement (`ON CONFLICT DO NOTHING`, so existing enrollments are untouched). Paid courses are never granted here — they come back in `requires_purchase_course_ids` and the student buys each through its own checkout. There is no bundle price yet; a single bundle checkout would need its own purchase/coupon/refund path.
- **Course list** is replaced wholesale by `PUT /api/bundles/{bundleID}/courses` (`{course_ids: [...]}`, max 50, distinct, all in the caller's org) — one call covers add, remove and reorder.
- **Deleting** a bundle removes only the grouping; courses and student data are unaffected. Deleting a course drops it from every bundle (FK cascade).
- The course detail response (`GET /api/courses/by-slug/{slug}`) includes `bundles` — the published bundles the course is part of — for the "Part of" chip.

Frontend: bundles strip + "New bundle" button on `/courses`, student page `/bundles/[slug]`, editor `/bundles/new` and `/bundles/[slug]/edit` (`components/bundles/`, `lib/server/bundles.ts`, `lib/bundles/actions.ts`).

---

## Lifecycle

```
draft → review → published → archived
```

An instructor authors a course as `draft`, builds out sections/modules, then `POST /api/courses/{courseID}/publish` moves it to `published` (the exact `review` transition, if used, is org-workflow-specific — not enforced by a DB constraint beyond the allowed status set). Students can only enroll in `published` courses. `ForkCourse` clones a published course (`forked_from_id` traces lineage) so an instructor can adapt someone else's course without touching the original.

**Publish guard.** `POST /api/courses` always creates a `draft` (a `status` in the body is ignored), so publishing goes through the publish endpoint and its `courses.publish` permission. `Repo.PublishCourse` locks the course row (`FOR UPDATE`, org-scoped) and checks, in the same transaction that flips the status:

| Field key | Refused when |
|---|---|
| `description` | empty or only whitespace |
| `price_cents` | the course is paid (`is_free = false`) and `price_cents <= 0` |
| `modules` | no live (non-deleted) lesson in any section |

Every failing check is returned at once as a 422 field-error envelope (`{"error":"validation failed","fields":{...}}`), so the author fixes them in one pass. A course that is missing or not in `draft`/`review` stays a 404. Empty sections do not block publishing: every new course gets a default "Introduction" section, and a course with lessons elsewhere is still publishable.

The course wizard saves the course, its sections and lessons first and publishes last; when publishing is refused it keeps the saved draft, opens its editor and shows every reason in one toast. A paid course's price is set in the Info tab (major units of the platform currency, stored as `price_cents` minor units).

Bundle-backed courses (`contentrelease.Activate`) do not go through this guard: they are authored as content bundles and shipped through the `mf` build/verify/publish pipeline ([content-pipeline.md](content-pipeline.md)), activation only accepts a `verified` release (`content_releases_require_verified` trigger), and the first activation moves the course from `draft` to `published` in the same transaction. The guard covers the in-app editor, where a half-built course can be published by a click.

---

## Fork

`POST /api/courses/{courseID}/fork` deep-copies a course's sections and modules into a new course owned by the caller, with `forked_from_id` set to the source course's id. Lab modules fork as references to the same `lab_definitions` row (labs are not deep-copied) — forking a course with labs does not duplicate lab content, and (since migration 044) `lab_id`/`lab_is_required` are copied onto the new module row so the forked lab module actually resolves. Before 044, `copySectionsAndModules` copied every `course_modules` column except the lab link, so a forked lab module pointed at nothing (`lab_definitions` was keyed by `module_id`, which forking always changes) — 044's backfill relinks courses forked before the fix, matching each still-unlinked lab module back to its source by `(section position, module position)` and reporting any it can't match.

---

## API

### Instructor (requires `admin` or `instructor` org role)

| Method | Path | Description |
|---|---|---|
| `POST` | `/api/courses` | Create a course (`draft` status) |
| `PATCH` | `/api/courses/{courseID}` | Update course metadata |
| `POST` | `/api/courses/{courseID}/publish` | Publish |
| `DELETE` | `/api/courses/{courseID}` | Delete |
| `POST` | `/api/courses/{courseID}/fork` | Fork a course |
| `GET`/`PUT` | `/api/courses/{courseID}/geo-rules` | Read or replace the course's allowed and blocked countries |
| `POST` | `/api/courses/{courseID}/sections` | Add a section |
| `PUT` | `/api/courses/{courseID}/sections/order` | Reorder sections |
| `PATCH` | `/api/sections/{sectionID}` | Update a section |
| `DELETE` | `/api/sections/{sectionID}` | Delete a section |
| `POST` | `/api/sections/{sectionID}/modules` | Add a module — `video`/`pdf`/`notes`/`assessment` only, never `lab` |
| `PUT` | `/api/sections/{sectionID}/modules/order` | Reorder modules within a section |
| `PATCH` | `/api/modules/{moduleID}` | Update a module (works for `lab` modules too — title/position only, not content) |
| `PATCH` | `/api/modules/{moduleID}/lab-required` | Toggle a lab module's per-placement `lab_is_required` |
| `DELETE` | `/api/modules/{moduleID}` | Delete a module |
| `GET` | `/api/library?...` | Search the course library (labs/quizzes/notes) — see "Course library" above |
| `GET` | `/api/library/{kind}/{id}/preview` | Preview a library item |
| `POST` | `/api/library/{kind}/{id}/try` | Try a library lab as a student |
| `POST` | `/api/sections/{sectionID}/library-items` | Attach a library item into a section |
| `POST` | `/api/upload` | Upload a course asset (video/PDF) |
| `POST` | `/api/upload/course-asset` | Get a signed upload URL |
| `POST` | `/api/modules/{moduleID}/video/uploads` | Start a video upload: `{mime_type, size_bytes, duration_seconds}` → presigned POST |
| `POST` | `/api/modules/{moduleID}/video/uploads/{uploadID}/complete` | Check the stored object, then mark the upload `ready` or `failed` (idempotent) |
| `GET` | `/api/modules/{moduleID}/video/manage` | Current video with a preview URL and captions, last unfinished or failed upload, size limit |
| `PUT`/`DELETE` | `/api/modules/{moduleID}/video/captions/{language}` | Save (`{label, content}` WebVTT) or remove one caption language |
| `POST` | `/api/course-outlines` | AI-generated course outline draft (nothing persisted; honours `Idempotency-Key`) |
| `POST` | `/api/bundles` | Create a bundle (`draft` by default) |
| `GET` | `/api/bundles?include_drafts=true` | Every bundle in the org, drafts included (instructor+) |
| `GET` | `/api/bundles/by-slug/{slug}?include_drafts=true` | Bundle detail for the editor (drafts + unpublished courses included; instructor+) |
| `PATCH` | `/api/bundles/{bundleID}` | Update title/description/cover/status |
| `DELETE` | `/api/bundles/{bundleID}` | Delete a bundle (courses untouched) |
| `PUT` | `/api/bundles/{bundleID}/courses` | Replace the ordered course list |

### Staff + Mentor

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/courses/{courseID}/progress` | All-students progress overview |

### All authenticated users

| Method | Path | Description |
|---|---|---|
| `GET` | `/api/courses` | List/browse courses |
| `GET` | `/api/courses/next-topic?skip=id,id` | What to learn next, by rule: the most recently touched unfinished enrollment, else the best new free course by `topics_interest`, then next difficulty step, then rating. `skip` walks down the ranking |
| `GET` | `/api/courses/{courseID}` | Course detail (tree of sections + modules) |
| `POST` | `/api/courses/{courseID}/enroll` | Enroll in a free course (402 if the course is paid) |
| `POST` | `/api/courses/{courseID}/checkout` | Start a paid-course checkout — see "Purchases & Coupons" below |
| `GET` | `/api/courses/{courseID}/purchase-status` | Poll purchase status after a gateway redirect |
| `POST` | `/api/courses/{courseID}/coupon/preview` | Validate a coupon code and preview its discount |
| `GET` | `/api/enrollments/me` | My enrollments |
| `POST` | `/api/courses/{courseID}/reviews` | Submit/update my star rating |
| `GET` | `/api/courses/{courseID}/reviews/me` | My review for this course |
| `GET` | `/api/modules/{moduleID}` | Module content (for `lab` modules, use `GET /api/modules/{moduleID}/lab` instead — see `docs/labs.md`) |
| `GET` | `/api/modules/{moduleID}/video` | Signed playback URL, `expires_at`, duration, caption languages (after the lesson access check) |
| `GET` | `/api/modules/{moduleID}/video/captions/{language}` | One WebVTT track (same access check; course editors may read it too) |
| `POST` | `/api/modules/{moduleID}/watch` | Watch heartbeat: `{watched_seconds, position_seconds, furthest_seconds}` |
| `PATCH` | `/api/modules/{moduleID}/progress` | Update my progress on a module (video position, mark complete) |
| `GET` | `/api/courses/{courseID}/progress/me` | My aggregate + per-module progress |
| `GET` | `/api/courses/{courseID}/output-questions` | Output questions of the course (enrolled learners, or staff of the course's org; 403 otherwise). See "Output questions" |
| `GET` | `/api/bundles` | Published bundles |
| `GET` | `/api/bundles/by-slug/{slug}` | Published bundle with its courses + my enrollment/progress in each |
| `POST` | `/api/bundles/{bundleID}/enroll` | Enroll in all free courses; lists paid ones still to buy |

---

## Module Completion

`module_progress` tracks per-user, per-module status (`not_started`/`in_progress`/`completed`). `video` modules complete through the watch heartbeat (see "Video lessons"). For `pdf`/`notes` modules the student (or the frontend, on scroll/watch-complete) calls `PATCH /api/modules/{moduleID}/progress` directly. For `assessment` and `lab` modules, completion is driven by the owning domain instead — an assessment attempt passing, or a lab session reaching `status='completed'` (see `docs/labs.md`'s "Task Verification" section, `finalizeTaskPass` → `coursesSvc.CompleteModule`) calls into the courses domain to mark the module complete, rather than the student calling the progress endpoint themselves.

### Sequential unlock (`courses.enforce_sequential`)

Per-course flag (migration 017; set via course create/update or `enforce_sequential: true` in `course.yaml`). When true, module M is open only if every earlier module in section then module position is `completed`. Every module is required except a lab module whose placement has `lab_is_required = false`. Authors and org staff (`courses.edit`) are exempt; free-preview does not bypass an earlier lock.

One gate, `Service.checkEnrolled` → `checkUnlocked` (exported as `CheckModuleAccess`), shared by module content, lesson notes, reflections, `PATCH /api/modules/{moduleID}/progress`, and lab start/get (`labs.requireLabAccess`; a course lab started without `module_id` resolves its own placement via `Repo.PlacementModuleID`). A locked module returns 403 `{"code":"module_locked","data":{"unlocks_after_module_id":"..."}}`. `GetCourseDetailForViewer` redacts content, storage key, assessment/lab links and knowledge check of locked modules and sets `locked: true`. A notes module that carries a required lab (`lab_id` + `lab_is_required`) cannot be completed through the progress endpoint; the lab completes it (`finalizeTaskPass`).

`CourseProgressSummary` (`GET /api/courses/{courseID}/progress/me`) aggregates `completed`/`total`/`pct` across every module in the course plus the raw per-module rows, so the frontend can render completion badges and resume-at-the-right-module navigation without a second query.

---

## Video lessons

A video lesson plays one MP4 (H.264) or WebM file from the platform's own object storage (S3 API, `MINIO_*`).
There is no video provider, **no transcoding and no watermark**: the file plays exactly as uploaded, at one quality,
so authors should export around 720p-1080p with the MP4 "fast start" option. YouTube and other video links in notes
blocks are separate and unchanged.

**Storage.** Videos live in their own bucket, `<MINIO_BUCKET>-videos`. The main bucket is world-readable, which would
make a signed URL pointless, so the video bucket never gets a public policy. The backend creates it at startup; if it
cannot, it logs an error and uploads answer 503. `/<MINIO_BUCKET>-videos/*` must reach the object store on the
`MINIO_PUBLIC_ENDPOINT` host (Caddyfile, `httproute.yaml`).

**Upload.** The editor (course edit page → "Add video") reads the duration in the browser, asks for a presigned POST
and sends the file straight to storage; it never passes through the API. Then the backend reads the object's size, type
and first bytes: a match makes the upload `ready` and attaches it to the lesson, anything else makes it `failed` with a
message shown in the editor, releases the storage quota and deletes the object. If storage does not answer, the reply
is 503 and the upload stays `uploading`, so "Check again" works. The hourly job `courses.video_sweep` settles uploads
left for over an hour and removes failed ones after a day. A new video replaces the old one and its captions.
The size limit is `VIDEO_MAX_UPLOAD_MB` (95 on the ideapad, because Cloudflare refuses larger bodies).

**Playback.** `GET /api/modules/{id}/video` runs the same check as the lesson (enrolment or free preview, country,
drip, prerequisites) and returns a URL valid for 30 minutes. The player asks for a new one two minutes before it
expires, or after a playback error, and continues at the same place and speed. Someone holding a live URL can use it
until it expires. Speed, picture-in-picture and the caption menu come from the browser's own controls.

**Captions.** One WebVTT file per language, checked on upload (UTF-8, `WEBVTT` header, valid cue times), stored in
`lesson_captions` and served by the API as subtitle tracks.

**Watch time.** The player counts playing time and sends one heartbeat about every 20 seconds, and on pause, end, tab
hide and leaving. The server adds at most the time that really passed since the last heartbeat, so a repeated or forged
request cannot inflate it. `lesson_watch` keeps watched seconds and the furthest point per learner, lesson and video
file; the position goes to `module_progress`. The lesson completes once the learner has reached 90% of the video and
watched at least 45% of its length (2x speed takes 50%), unless a required lab or knowledge check is still open.
Course analytics shows, per video lesson, the share of viewers who reached each tenth of the video.

## Lesson translations (per-lesson language switcher)

A notes lesson can carry extra language versions of its **body only** (`module_translations`, migration 049). Titles, quizzes and everything else stay in the original language; a lesson with no rows shows no switcher. The language lives in the URL (`?lang=hi-Latn`), so it survives refresh and works for anonymous visitors on `is_public` courses. Language names are rendered with `Intl.DisplayNames` — no list to maintain.

Quiz gating always keys off the **original** body (the server's answer key belongs to it), so a translation should keep the same `knowledge-check` blocks.

```sql
module_translations (
  module_id    UUID REFERENCES course_modules(id) ON DELETE CASCADE,
  locale       TEXT,   -- BCP-47-ish: en, hi, pt-BR, hi-Latn (Hinglish)
  content_body TEXT NOT NULL,
  PRIMARY KEY (module_id, locale)
)
```

| Method | Path | Auth |
|---|---|---|
| `GET` | `/api/public/courses/{slug}/modules/{moduleID}/translations` | none — public + published courses only |
| `GET` | `/api/modules/{moduleID}/translations` | any signed-in user in the org |
| `PUT` | `/api/modules/{moduleID}/translations/{locale}` | owner/admin/instructor — body `{content_body}` |
| `DELETE` | `/api/modules/{moduleID}/translations/{locale}` | owner/admin/instructor |

There is no authoring UI yet; seed via the PUT endpoint or SQL (see `backend/db/fixtures/course-post-seed.sql`).

## Output questions (predict the output)

A course with output questions shows a **Predict the output** section in its **Revision** tab (`/courses/<slug>/revision`, enrolled learners only: the tab redirects anyone else to the course page). A compact card there (hidden when the course has none) opens the practice in a modal (`OutputPracticeDialog`; open state is the `?practice` URL param, so a refresh keeps it open). The modal lists snippets whose exact printed output the learner predicts.

- Source: `output-questions.yaml` at the root of the course bundle (format in the `create-course` skill). `canonical.ParseOutputQuestions` decodes it strictly and checks each question: a known `language`, a valid `difficulty`, 2 to 6 distinct options with exactly one equal to `output` (compared after trimming trailing spaces per line and blank lines at the ends).
- The bundle keeps the file's raw bytes (like `i18n/`), so the canonical round trip stays byte-exact. On release activation `contentrelease` replaces the course's rows in `course_output_questions` in the same transaction as the rest of the course: rows whose `stable_key` left the file are deleted, the rest upserted. A release without the file clears the course's questions. Row id is `canonical.ID(namespace + stable_key, "output_question")`.
- `mf drift --db` does not compare these rows (`ponytail:` they are not part of the generator SQL; add them to drift if hand edits ever become a risk).
- Learner UI (`components/output-questions/`): one react-hook-form holds every answer. A learner types the output or picks a revealed option (which fills the same answer), and **Check answers** grades every attempted question at once (`lib/output-questions/grade.ts`, same normalisation as the backend). Wrong answers show the expected output and the explanation; once checked, the run button sends the snippet as-is to `POST /api/labs/run` and prints its real output under the verdict (no second editor). The topic is not shown on the card, since it often gives the answer away. **Export for AI** (in the toolbar's overflow menu) downloads a Markdown file with each question, the learner's answer, the verdict, the expected output and the explanation.
- Answers and scores are not stored server-side (`ponytail:` practice only, nothing graded; add an attempts table if progress or SRS should use them).
- Authoring: run every snippet before publishing; the expected output must be what Node (`.js`/`.ts`) or CPython prints.

