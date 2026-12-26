# backend/internal/groups

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## capacity.go

A group may cap its student seats with `max_members` (NULL = no limit; mentors never take a
seat) (#313). Every change to seats runs in one transaction that first locks the group row
(`lockCapacity`, `SELECT ... FOR UPDATE`), so concurrent adds at the boundary are serialized and
never overfill it. Students past the cap go to `group_waitlist`, ordered by `added_at` (then
user id); `fillFromWaitlist` moves the oldest entries into free seats and enrolls them in the
group's courses and paths. It runs after a student leaves, after a student becomes a mentor, after
a capacity change, and before an add (so new people queue behind those already waiting).
Lowering the cap below the current count evicts nobody; it only stops new seats.
AddStudents reports `added`, `waitlisted` and `skipped` (already a member, or not in the org)
instead of a 409, because the same call serves bulk adds and the CSV import, where one duplicate
must not fail the rest; the import marks waitlisted rows `waitlisted`.
DELETE .../members/{userID} also takes someone off the waitlist. Making a mentor a student
when every seat is taken is refused with ErrGroupFull (409).
Groups are never deleted, only archived with their members, so no delete guard is needed; the
mentor/lead uniqueness is the (group_id, user_id) key and uq_group_members_lead.

## groups_db_test.go

### `type fixture`

root > child > leaf, plus an unrelated sibling root.

### `func newFixture`

Unreachable Redis: the permission cache misses and falls through to the DB.

### `func TestConcurrentOppositeMovesExactlyOneSucceeds`

Two opposite moves race: A under B and B under A. Under the advisory lock the
second one sees the first's tree and fails, so exactly one succeeds and the
tree never gets a cycle.

### `func TestEnrollSubtreeInCoursePinsActiveRelease`

Group-driven enrollment must pin a bundle course to its active release (like
CreateEnrollment) and skip a bundle course that has no verified release.

## handler.go

### `type Handler`

Handler serves the core group API: tree, members, mentors, cover image.

### `func NewHandler`

NewHandler builds the core group handler. store backs cover-image uploads, quota counts them against the org's plan.

### `func (groupRequest) validate`

validate checks the editable fields and returns the cleaned input.

### `func (Handler) Create`

Create handles POST /api/groups.

### `func (Handler) List`

List handles GET /api/groups: every group the caller can see.

### `func (Handler) ListMine`

ListMine handles GET /api/my/groups.

### `func (Handler) Get`

Get handles GET /api/groups/{groupID}: the group, its students and its mentors.

### `func (Handler) Update`

Update handles PATCH /api/groups/{groupID}.

### `func (Handler) Move`

Move handles PUT /api/groups/{groupID}/parent.

### `func (Handler) Archive`

Archive handles POST /api/groups/{groupID}/archive.

### `func (Handler) ListMembers`

ListMembers handles GET /api/groups/{groupID}/members?role=student|mentor.

### `func (Handler) AddMembers`

AddMembers handles POST /api/groups/{groupID}/members.

### `func (Handler) RemoveMember`

RemoveMember handles DELETE /api/groups/{groupID}/members/{userID}.

### `func (Handler) SetMemberRole`

SetMemberRole handles PUT /api/groups/{groupID}/members/{userID}/role.

### `func (Handler) ListMentors`

ListMentors handles GET /api/groups/{groupID}/mentors.

### `func (Handler) AddMentor`

AddMentor handles POST /api/groups/{groupID}/mentors.

### `func (Handler) RemoveMentor`

RemoveMentor handles DELETE /api/groups/{groupID}/mentors/{userID}.

## image.go

### `imports`

register PNG decoder

### `const maxImageBytes, imageOutputSize, imageKeyPrefix`

5 MB

### `func (Handler) UploadImage`

UploadImage handles POST /api/groups/{groupID}/image — a square-cropped,
resized cover image replacing the generated initials avatar on the frontend.
The image is reserved against the org's storage limit (`orgstorage`) before it is stored.

### `func (Handler) DeleteImage`

DeleteImage handles DELETE /api/groups/{groupID}/image — reverts the
group to its generated initials avatar.

### `func (Handler) deleteImage`

Gives the bytes back only after the object is gone. Images uploaded before they were counted have no ledger row,
and releasing those is a no-op.

### `func extractMinioKey`

extractMinioKey derives the object key from a public MinIO URL.

### `func cropToSquare`

cropToSquare returns the largest centered square crop of src.

### `func resizeNearest`

resizeNearest scales src to dstW×dstH using nearest-neighbor interpolation.

## members.go

### `type Execer`

Execer is satisfied by *pgxpool.Pool and pgx.Tx so enrollment can run
standalone or inside a caller's transaction.

### `func (Service) ListMembers`

ListMembers returns every participant of a group (students and mentors),
mentors first, then by name. role filters to one role when non-empty.

### `func (Service) AddStudents`

AddStudents adds org members to a group as students and enrolls them in the
courses assigned to the group or any ancestor, in one transaction. Users who
are not org members are skipped; existing rows (including mentors) are kept.

### `func (Service) RemoveMember`

RemoveMember removes a participant (any role) from a group.

### `func (Service) RemoveMentor`

RemoveMentor removes a mentor row only; a student with the same id is untouched.

### `func (Service) AddMentor`

AddMentor makes an org member a mentor of the group. lead promotes them to
the group's single lead mentor (demoting the previous lead to plain mentor).

### `func (Service) SetRole`

SetRole switches a participant between student and mentor in one transaction.
Demoting a mentor clears lead and enrolls them in the group's courses.

### `func setLead`

setLead makes userID the group's lead mentor inside tx.

### `func EnrollInGroupCourses`

EnrollInGroupCourses enrolls userIDs in every course assigned to groupID or
one of its ancestors (a course on a parent covers its subtree), skipping
courses they already have.

### `func EnrollSubtreeInCourse`

EnrollSubtreeInCourse enrolls every student of groupID's subtree in courseID,
recording groupID as the enrolling group. Used when a course is assigned.

### `func SubscribeSubtreeToPath`

SubscribeSubtreeToPath subscribes every student of groupID's subtree to
pathID. Used when a path is assigned to a group.

### `func enrollSubtreeInAncestorCourses`

enrollSubtreeInAncestorCourses enrolls the students of the moved subtree in
the courses assigned to the new parent and its ancestors.

## repo.go

### `const groupSelect`

groupSelect lists the columns scanned by scanGroup. $1 is the org id; the
counts are per-row subqueries (hundreds of groups per org, see subtree.go).

### `type GroupInput`

GroupInput is the editable part of a group.

### `func slugify`

slugify makes a URL-safe slug with a short random suffix so similar names do
not collide on UNIQUE(org_id, slug).

### `func (Service) Create`

Create inserts a group under parentID (nil for a root), optionally with a
lead mentor, in one transaction. parentID must belong to orgID.

### `func (Service) Get`

Get returns one group of the org with its counts. Access is left empty; the
caller fills it from Access.

### `func (Service) List`

List returns the active groups the caller can see. Managers get the whole
org. Everyone else gets the groups they belong to, every descendant of the
ones they mentor, and the ancestors of all of those (access "none") so the
tree keeps its breadcrumb.

### `func (Service) ListMine`

ListMine returns the active groups the user is a direct member of, newest first.

### `func (Service) Update`

Update replaces a group's editable fields. Scoped to orgID.

### `func (Service) Move`

Move re-parents a group (parentID nil makes it a root). It runs in a
transaction under a per-org advisory lock, so two concurrent opposite moves
serialize and the second sees the first's tree and fails the cycle check.
Members of the moved subtree are enrolled in the courses the new ancestors
carry.

### `func (Service) Archive`

Archive soft-deletes a group and everything below it.

### `func (Service) ImageURL`

ImageURL returns a group's cover image URL (nil when it has none).

### `func (Service) SetImageURL`

SetImageURL stores (or clears, when url is nil) a group's cover image URL.

### `func Slug`

Slug returns a URL-safe, collision-resistant slug for a new group named name.

## routes.go

### `const groupPath`

groupPath is the URL prefix of every group-scoped route. Routes are
registered with their full flat path (never r.Route/Mount on this prefix) so
modules in other packages can add their own /api/groups/{groupID}/… routes
to the same router without chi's duplicate-mount panic.

### `func (Handler) Mount`

Mount registers the core group API. The group tree is core structure, so the
caller must not put it behind a feature flag. Modules (courses, chat,
sessions, projects) mount their own routes under /api/groups/{groupID}/… and
guard them with Service.RequireAccess.

  - groups.manage: create, edit, move, archive, image, mentors, roles
  - mentor or above on the group: roster add/remove
  - member or above: read the group and its roster

## service.go

### `const URLParamGroup`

URLParamGroup is the chi URL parameter every group-scoped route uses.

### `type Service`

Service answers "who may touch this group" and owns the group queries.

### `func NewService`

NewService builds the group service from the shared pool and the authz service.

### `func (Service) IsManager`

IsManager reports whether the caller holds groups.manage in their org.

### `func (Service) Access`

Access returns the caller's level on a group: manager (holds groups.manage),
mentor (mentors the group or any ancestor), member (direct member) or none.
A group outside the caller's org is ErrNotFound, never a level.

### `func (Service) MentoredIDs`

MentoredIDs scopes a results/roster query to the caller. scoped is false for
managers (see everything); otherwise ids lists every group they mentor plus
all descendants.

### `func LevelFromContext`

LevelFromContext returns the level RequireAccess resolved for this request.

### `func (Service) RequireAccess`

RequireAccess guards a route carrying the {groupID} URL parameter: the
caller needs at least min on that group. Unknown or foreign-org groups are 404.

### `func isBadUUID`

isBadUUID reports a malformed {groupID}: Postgres rejects the cast (22P02),
which is a client error, not a server fault.

### `func (Service) tx`

tx runs fn in a transaction.

## subtree.go

### `func SubtreeCTE`

Subtree SQL lives here so every module scopes by the same definition of
"this group and everything below it". Adjacency list + recursive CTE.
ponytail: fine for hundreds of nodes per org (depth <= 4, single-row moves);
past ~10k nodes per org authz p95 grows, then switch to a trigger-maintained
path uuid[] column with a GIN index.

SubtreeCTE is the body of a recursive CTE named name that lists the ids of
the group rootParam (a placeholder such as "$1") and all its descendants.
Use as: "WITH RECURSIVE " + SubtreeCTE("sub", "$1") + " SELECT ...".

### `func AncestorsCTE`

AncestorsCTE is the body of a recursive CTE named name that lists the ids of
the group leafParam and all its ancestors.

### `const MentoredSubtreeSQL`

MentoredSubtreeSQL selects the ids (as text) of every group a user mentors
plus all their descendants. $1 = org id, $2 = user id. Single source for
every mentor predicate.

### `var SubtreeStudentsSQL`

SubtreeStudentsSQL selects the user ids (as text) of the students in the
subtree rooted at $1; a student of any descendant counts.

## types.go

### `package`

Package groups owns the group tree: identity, hierarchy and membership.
Every other capability (courses, chat, sessions, calendar, projects) is a
module that points at group_id and asks this package who may touch it.

### `const PermManage`

PermManage is the permission that makes a caller a group manager: it lifts
mentor scoping across the whole org.

### `const RoleStudent, RoleMentor`

Member roles stored in group_members.role.

### `const StatusActive, StatusArchived`

Group statuses.

### `const AssigneeGroup`

AssigneeGroup is content_assignments.assignee_type (and assessments.parent_type)
for content assigned to a group; it covers the group's whole subtree.

### `type Level`

Level is how much a caller may do on one group. Higher levels include the
lower ones.

### `func (Level) String`

String is the wire form used in the API ("access" on a group).

### `type Group`

Group is one node of the tree, with the counts the list and hub pages show.

Access is the caller's level on this group; "none" marks an ancestor
shown only so a mentor's groups keep their breadcrumb.

### `type Member`

Member is one participant of a group.

## Group head (head_db_test.go, routes.go)

`LevelHead` sits between mentor and manager, so every `RequireAccess(LevelManager)` route elsewhere (assessments)
still excludes heads. Lead protection is a `protectLead` flag (true below manager) checked inside each write's
own transaction: the DELETE or the `SELECT ... FOR UPDATE` carries the condition, so a lead appointed between
check and write cannot slip through. When the DELETE matches nothing, `isLead` decides between
`ErrLeadProtected` and `ErrNotFound`. `TestGroupHeadScopeAndLeadProtection` covers the subtree reach and each
protected path.
