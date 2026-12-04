# backend/internal/messaging

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `const PermModerate`

PermModerate gates moderation (resolve/pin/promote, FAQ management) and
lets its holders read and delete every message in the org's groups.

### `func (Handler) authorizeGroup`

authorizeGroup lets the caller into a group's message board when they are a
member or mentor (incl. ancestor mentors) or hold messaging.moderate. A group
outside the caller's org is a 404 for everyone, moderators included.

### `func (Handler) canModerate`

canModerate reports whether the caller holds messaging.moderate, writing
the 500 itself when the lookup fails.

### `func (Handler) DeleteMessage`

Live permission set, not the JWT's org_role claim: a demoted moderator's
stale token must not keep "delete any message" until it expires.

## repo.go

### `func (Repo) ListMessages`

ListMessages lists a group's top-level messages. The caller's access to the
group is checked by the handler; the org scope is enforced here.

Load reactions for all returned messages

### `func (Repo) UpdateMessage`

Could be not found, wrong sender, or edit window closed — check which

## routes.go

### `func (Router) RegisterRoutes`

Group messages — members, mentors and moderators can list and post (checked in the handler)

Moderation — messaging.moderate

FAQs — any authenticated user can list

FAQ management — course authors (courses.edit)

## service.go

### `func (Service) React`

Org-scoped lookup: reacting to another tenant's message is a not-found.
