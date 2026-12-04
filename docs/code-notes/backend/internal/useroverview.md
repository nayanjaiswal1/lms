# backend/internal/useroverview

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `func New`

New wires the Handler. coursesRepo is accepted rather than constructed here
to reuse the exact instance router.go already built for the self-service
routes; the rest are cheap stateless wrappers over pool, built fresh here
the same way privacy.New builds its own authz.AdminRepo.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the overview endpoint under the same
/api/admin/rbac/users/{userID} resource internal/authz already gates on
admin.manage_members/admin.view_members, so this package needs no
permission code of its own. The caller must have already applied
requireAuth + requireCSRF, same precondition every other RegisterRoutes in
this codebase documents.

This MUST be a flat .Get() call, not r.Route("/api/admin/rbac/users/{userID}",
...) — chi's Route() creates a new Mount at that pattern, and a second
Mount at a path internal/authz already owns (its own nested
r.Route("/api/admin/rbac", ...) registers /users/{userID},
/users/{userID}/roles, /permissions, etc.) shadows that entire subtree,
leaving only the routes this package itself defines reachable. Found by
hand: after adding this package, every authz user-detail endpoint 404'd
except this one.

### `func (Handler) HandleGetOverview`

HandleGetOverview returns the org-scoped progress/activity data backing the
admin user detail page's Overview/Courses tabs. Personal domains with no
org_id (journal, mistakes, habits, paths) must never be added here: the
adminRepo.GetUser membership check below scopes who may be read, not what
of theirs is org business.

GET /api/admin/rbac/users/{userID}/overview

### `func (Handler) gather`

The client reads .length on both lists, so an empty result must encode as [] not null.

## models.go

### `package`

Package useroverview aggregates one tenant member's org-scoped progress
data for the admin user detail page: courses and recent activity. Personal
domains with no org_id (journal, mistakes, habits, paths) are deliberately
NOT included: an org admin must not read a member's private content, which
predates and outlives the membership. It lives in its own package, not internal/authz (which
already gates /users/{userID} on admin.view_members and would be the
obvious home), because internal/courses and internal/journal both import
authz for its permission middleware — authz importing them back for their
repos would be an import cycle. Depending on authz's exported, stateless
AdminRepo without authz depending back mirrors internal/privacy's own
precedent (privacy previously did the same).

### `const recentActivityLimit`

recentActivityLimit caps the admin overview's activity feed — a recap, not
a full paginated history (the self-service activity feed owns cursor
pagination for that).

### `type Overview`

Overview is the full response for GET .../users/{userID}/overview.
