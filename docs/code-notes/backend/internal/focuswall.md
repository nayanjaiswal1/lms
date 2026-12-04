# backend/internal/focuswall

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func (Handler) Create`

Create handles POST /api/focus-wall/notes

### `func (Handler) Update`

Update handles PATCH /api/focus-wall/notes/{noteID}

### `func (Handler) Delete`

Delete handles DELETE /api/focus-wall/notes/{noteID}

### `func (Handler) ListMine`

ListMine handles GET /api/focus-wall/notes

### `func (Handler) ListCategories`

ListCategories handles GET /api/focus-wall/categories

### `func (Handler) CreateCategory`

CreateCategory handles POST /api/focus-wall/categories

### `func (Handler) DeleteCategory`

DeleteCategory handles DELETE /api/focus-wall/categories/{categoryID}

## models.go

### `type Color`

Color and Category are constrained sets matching the DB CHECK constraints —
validated in the service layer so a bad value 422s before it reaches Postgres.

### `type FocusCategory`

FocusCategory is a user-defined category beyond the three built-ins.

### `type Note`

Note is one sticky note on a user's personal Focus Wall.

### `type CreateRequest`

─── Request / Response ───────────────────────────────────────────────────────

### `type UpdateRequest`

UpdateRequest patches a note. Every field is a pointer so "omitted" (no
change) is distinguishable from a zero value — dragging a note only sends
PositionX/PositionY, editing text only sends Text.

## repo.go

### `func (Repo) Update`

Update patches a user-owned note. COALESCE only falls back to the existing
column value on a true SQL NULL, so each field is independently optional.
Returns ErrNotFound when the note does not exist or belongs to another user.

### `func (Repo) Delete`

Delete removes a user-owned note. Returns ErrNotFound when the note does
not exist or belongs to another user.

### `const maxNotesPerUser`

ListByUser returns all of a user's notes, oldest first — stable ordering
so notes don't visually reshuffle on every reload.
maxNotesPerUser caps the canvas query — the wall renders every note at
once (no pagination UI fits a spatial board), so this is a safety net
against a runaway scan, not a page size.

### `func (Repo) ListCategories`

ListCategories returns the user's custom categories, oldest first.

### `func (Repo) CreateCategory`

CreateCategory inserts a custom category; the per-user case-insensitive
unique index maps to ErrCategoryDuplicate.

### `func (Repo) DeleteCategory`

DeleteCategory removes a category owned by userID.

## routes.go

### `type Router`

Router wires the focuswall domain into the main chi router.

### `func New`

New builds the focuswall Router with its full dependency graph.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts focus-wall endpoints under the caller's authenticated
group. The caller must have already applied requireAuth + requireCSRF middleware.

## service.go

### `func (Service) validCategoryForUser`

validCategoryForUser accepts the three built-ins unconditionally. In the
new schema, custom categories are derived from notes directly (no separate
category management), so any non-built-in string is allowed.

All categories are valid — built-ins are always allowed, and custom
categories are inferred from the notes themselves.

### `func (Service) ListCategories`

ListCategories returns the user's custom categories.

### `func (Service) CreateCategory`

CreateCategory validates and stores a custom category name.
