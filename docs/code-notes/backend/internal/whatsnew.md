# backend/internal/whatsnew

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## audit_db_test.go

### `func TestEntryWritesAreAudited`

already gone: not audited again

## handler.go

### `func (Handler) List`

List returns the published entries for the sidebar panel — any
authenticated user.

### `func (Handler) AdminList`

AdminList returns every entry, published and draft, for the platform
admin editor.

## models.go

### `package`

Package whatsnew is the platform's release-notes feed shown in the
sidebar's sparkle-icon panel (frontend/components/shared/whats-new-dialog.tsx).
A platform admin publishes entries from /platform/whats-new, so no
rebuild+redeploy is needed, same rationale as internal/pricing.

### `var AllowedIcons`

AllowedIcons mirrors whats_new_entries_icon_check (migration 032) — the
fixed icon set frontend/lib/whats-new.ts's ICON_MAP can render. Kept as a
curated set rather than an arbitrary lucide-icon string so a bad admin
input can't ask the frontend to render an icon it doesn't ship.

## repo.go

### `func (Repo) ListPublished`

ListPublished returns the published entries any authenticated user sees in
the sidebar panel, newest first.

### `func (Repo) ListAll`

ListAll returns every entry (published and draft), for the platform admin
editor at /platform/whats-new.

### `func (Repo) Create`

Create inserts a new entry. Callers (service.go) have already validated
Title/Description/Icon/CTALabel/CTAHref. e.CreatedBy is the acting staff member.

### `func (Repo) Update`

Update overwrites every editable field of an existing entry. published_at
is bumped to now() whenever a draft transitions to published, so it starts
sorting as the newest entry the moment it goes live — never mutated
otherwise, so re-editing a live entry doesn't reorder the list.

### `func (Repo) Delete`

Delete permanently removes an entry — changelog rows carry no downstream
references (unlike a coupon's redemptions), so unlike coupons.Deactivate
this is a hard delete, not a soft one. The removed row is kept in the audit entry.

## routes.go

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the read-only feed behind the sidebar's sparkle-icon
panel — any authenticated user. Caller must already be inside an
authenticated group (RequireAuth + RequireCSRF).

### `func (Router) RegisterPlatformRoutes`

RegisterPlatformRoutes mounts the platform admin's (super_admin) changelog
editor. Caller must already be inside an authenticated group, matching
every other RegisterPlatformRoutes in this repo.

## service_test.go

### `func TestCreateRejectsInvalidInput`

service.Create/Update return before touching s.repo when validation fails,
so a nil repo is safe here — this only exercises the validate() branches.
