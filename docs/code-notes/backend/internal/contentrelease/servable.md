# backend/internal/contentrelease/servable

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## servable.go

### `package`

Package servable answers one question for every path that starts new
learner activity on a course (enrolling, starting a lab session): is the
course's content currently servable? It depends only on pgx so the courses
and labs packages can import it without a cycle through the verify runtime.

### `var ErrNotServable`

ErrNotServable is returned for a bundle course that has no verified active
release (never activated, or its release was yanked with no replacement).
Running sessions and existing enrollments are not affected: only entry
points call Resolve.

### `type Querier`

Querier is satisfied by *pgxpool.Pool and pgx.Tx.

### `func Resolve`

Resolve returns the release a new enrollment or lab session must be pinned
to: the course's active release for a bundle course (ErrNotServable when it
is missing or not verified), nil for legacy courses and unknown ids.

### `func IsTenant`

IsTenant reports whether releaseID is a tenant (org-namespaced) release, as
opposed to a first-party one.

### `const WhereSQL, ReleaseIDSQL`

Set-based enrollment inserts (group assignment, bundles) cannot call Resolve
per course, so they embed Resolve's rule as SQL: JoinSQL(courseExpr) adds the
course and its active release as sc/sr, WhereSQL keeps only servable courses
(legacy, or bundle with a verified active release) and ReleaseIDSQL is the
release_id to store (NULL for legacy courses).

### `func JoinSQL`

JoinSQL is the FROM-clause fragment for WhereSQL / ReleaseIDSQL.
