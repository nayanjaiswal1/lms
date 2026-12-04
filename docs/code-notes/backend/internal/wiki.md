# backend/internal/wiki

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## handler.go

### `const maxOKFBodyBytes`

maxOKFBodyBytes caps an OKF markdown PUT body — a wiki page is prose, not
a bulk upload; this is generous headroom over any realistic page size.

### `type Handler`

5 MiB

### `func (Handler) requireMember`

requireMember is auth.RequireClaims plus a live check that the caller is
still an active member of their JWT org, and their wiki Access resolved
from live permissions — never from the JWT's org_role claim, which
outlives a demotion or removal.

### `var domainErrors`

─── shared helpers ───────────────────────────────────────────────────────────

### `func (Handler) ListSpaces`

─── Spaces ───────────────────────────────────────────────────────────────────

### `func (Handler) GetPageTree`

─── Page tree ────────────────────────────────────────────────────────────────

### `func (Handler) CreatePage`

─── Pages ────────────────────────────────────────────────────────────────────

### `func (Handler) ListVersions`

─── Version history ─────────────────────────────────────────────────────────

### `func (Handler) ListComments`

─── Comments ─────────────────────────────────────────────────────────────────

### `func (Handler) ListTemplates`

─── Templates ────────────────────────────────────────────────────────────────

### `func (Handler) GetPageOKF`

─── OKF export/import ────────────────────────────────────────────────────────

### `func (Handler) Search`

─── Search ───────────────────────────────────────────────────────────────────

## isolation_db_test.go

### `func TestWiki_TenantIsolation`

Tenant B must not read, modify, move or delete tenant A's space or page by id.

Org A's rows are untouched by every attempt above.

### `func TestWiki_TemplateTenantIsolation`

Tenant B must not list, fetch or delete tenant A's templates.

### `func TestWiki_SearchRespectsSpaceList`

Search only sees the spaces the caller is allowed to read.

## models.go

### `type Space`

Space is a topic container for a tree of pages — org-wide (CourseID and
ProjectID nil), scoped to one course ("Course Docs"), or scoped to one
Project Workspace (docs/project-workspace-plan/02-auth-security.md §7.0).

"members" | "public"

### `type SpaceWithTree`

SpaceWithTree is what GET /api/wiki/spaces/:slug returns — space metadata
plus the full nested page tree in one round trip.

### `type PageTreeNode`

PageTreeNode is metadata-only (no content) — enough to render the sidebar
tree and to resolve a `[...path]` URL segment chain to a page ID.

### `type Page`

Page is the full content payload. Content is kept opaque (raw TipTap JSON)
— this backend never inspects its shape beyond extracting plain text for
search_text, the same treatment systemdesign gives its Excalidraw scene.

OKFMetadata holds OKF v0.2 frontmatter fields with no native column
(resource, tags, sources, verified, stale_after, type override, any
producer extension key) — see okf.go.

### `type BreadcrumbItem`

BreadcrumbItem is one ancestor in a page's path from the space root.

### `type PageDetail`

PageDetail is what GET /api/wiki/pages/:id returns. Comments are embedded
here (rather than left to a separate GET .../comments call) so a page view
costs one HTTP round trip from the Next.js server to the Go API instead of
two — the comments list itself is still a second, cheap same-network SQL
query inside GetPage.

### `type PageVersionSummary`

PageVersionSummary is one row in the version history list — no content.

### `type PageVersionDetail`

PageVersionDetail is a single version's full content, for preview/restore.

### `type Comment`

Comment is one node in a page's (at most one-level-deep) comment thread.

### `type CommentThread`

CommentThread groups a top-level comment with its replies.

### `type Template`

Template is a reusable starter document — platform built-ins have OrgID nil.

### `type SearchResult`

SearchResult is one full-text search hit.

### `type CreateSpaceRequest`

─── Request bodies ─────────────────────────────────────────────────────────

### `type UpdatePageRequest`

ClearParent moves the page to the space root (parent_id: null cannot be
told apart from an omitted field). Mutually exclusive with ParentID.

## okf.go

### `package`

Package wiki: okf.go converts between OKF v0.2 concept documents
(github.com/GoogleCloudPlatform/knowledge-catalog/tree/main/okf/SPEC.md)
and this package's Page/Space types, and builds the bundle-level index.md
and log.md files SPEC.md §8/§9 describe. Kept inside internal/wiki rather
than a standalone okf package — the markdown<->TipTap conversion at its
core (MarkdownToTipTap/TipTapToMarkdown) now has a second caller
(paths problem notes, over MCP) but stays here rather than moving to its
own package until a third caller makes the split worth it.

### `func ActorForUser`

─── Actor convention (SPEC.md §7) ─────────────────────────────────────────

ActorForUser returns the OKF actor string for a human wiki edit.

### `type okfActor`

─── Frontmatter (SPEC.md §4.1, §5, §10) ───────────────────────────────────

### `type okfFrontmatter`

okfFrontmatter is the full OKF v0.2 concept frontmatter (SPEC.md §4.1).
Fields the wiki has no native column for (Resource, Tags, Sources,
Verified, StaleAfter, and a Type override) round-trip through
Page.OKFMetadata instead of a schema change per field.

### `func statusToOKF`

statusToOKF maps the wiki's native status column (draft|published) to the
OKF lifecycle vocabulary (draft|stable|deprecated, SPEC.md §5.4).
"deprecated" has no native wiki status — a page is marked deprecated by
setting status: deprecated in okf_metadata (via the OKF write path)
without touching the native column, so it stays visible/editable in the
wiki UI exactly as SPEC.md §5.4 intends ("kept for links and history").

### `func StampGenerated`

StampGenerated overwrites okfMeta's `generated` field to actor/now,
discarding whatever the submitted document's own frontmatter declared.
Both write paths (the raw OKF PUT endpoint, the MCP connector) call this
unconditionally, so `generated` always reflects who/what actually
produced the *current* content (SPEC.md §5.2) — a human who copies a
previous get_wiki_page/GetPageOKF output, edits the body, and pastes it
back without touching the frontmatter must not have that edit misreport
itself under whatever `generated` happened to still be in the copy (an
earlier agent's attribution, or a stale timestamp).

### `func ToOKFMarkdown`

ToOKFMarkdown renders a page as a conformant OKF v0.2 concept document:
frontmatter block + markdown body. actor is the OKF actor (§7) recorded as
generated.by; resolveLink, if non-nil, rewrites an in-app wiki link href
into a bundle-relative path for cross-linking (§6.1) — pass nil to leave
hrefs as absolute app URLs (still spec-conformant, just not bundle-local).

A page last written through UpdatePageOKF/the MCP connector carries its
own producer-declared `generated` (e.g. stampAgentAttribution's
mindforge-mcp/v1) — that must win over the actor default derived from
updated_by, or every agent-authored edit would misreport itself as a
plain human edit on the very next read.

### `func FromOKFMarkdown`

FromOKFMarkdown parses an OKF concept document back into the fields
UpdatePage understands: title and status map to their native wiki
columns; every other frontmatter key (description, resource, tags,
sources, verified, stale_after, a type override, and any producer
extension key) is preserved verbatim in okfMetadata for a lossless
round-trip (SPEC.md §4.1: "Consumers SHOULD preserve unknown keys").

Only "draft" maps to the native draft column (hidden from
non-managers, per filterPublished). Everything else — "stable",
"deprecated", or an unrecognized value — stays native "published":
SPEC.md §5.4 says a deprecated concept is "kept for links and
history," not hidden, and an unknown status must be tolerated
(§11), never used to silently un-publish a page.

deprecated (or anything else): preserved for the next read's statusToOKF override

### `func tiptapToMarkdown`

─── TipTap/ProseMirror <-> Markdown (SPEC.md §4.2) ────────────────────────

Covers every node and mark the wiki editor (wiki-editor-inner.tsx) can
produce: headings, paragraphs, bold/italic/code/strike marks, links,
bullet/ordered/task lists, code blocks, blockquotes, dividers, images and
tables, as GitHub-flavoured markdown. Underline has no markdown form and
round-trips as plain text.

### `func MarkdownToTipTap`

MarkdownToTipTap converts a markdown body into the same TipTap/ProseMirror
JSON document shape the wiki editor (and anything else storing rich text
in this shape, e.g. path problem notes) produces. Exported so callers
can accept plain markdown over a token-metered channel like MCP instead
of hand-authoring TipTap JSON node-by-node.

### `func TipTapToMarkdown`

TipTapToMarkdown converts a TipTap/ProseMirror JSON document into
markdown — the reverse of MarkdownToTipTap, exported for the same reason.
Internal wiki links are left unresolved (no resolveLink); a caller
outside the wiki package has no page-relative link context to resolve
against.

### `func writeNode`

An unknown node keeps its text rather than vanishing.

### `func writeTable`

writeTable renders a TipTap table as a GFM pipe table; its first row is the
header (markdown tables always have one). A cell's paragraphs join with a
space, and a literal | is escaped.

### `func writeInline`

A non-text inline node (e.g. an unmodeled embed) — recurse
into any nested content rather than dropping it silently.

### `var gfmParser`

gfmParser reads GitHub-flavoured markdown: tables, task lists and
strikethrough on top of CommonMark, matching what tiptapToMarkdown writes.

### `func markdownToTiptap`

markdownToTiptap parses an OKF concept's markdown body with goldmark and
walks the AST into the same ProseMirror JSON shape the wiki editor
produces, covering the node/mark vocabulary tiptapToMarkdown emits.

### `func astToTiptap`

TextBlock is goldmark's node for a tight list item's text (no
blank line around it) — treated the same as a loose Paragraph.
A paragraph holding only an image is the editor's block image.

goldmark leaves a cell's \| escape in its text; writeTable adds it back.

A list whose first item starts with a [ ]/[x] checkbox is a task list.

### `func taskCheckBox`

taskCheckBox is the [ ]/[x] box opening list item item, or nil.

### `func inlineNodeToTiptap`

carried by the taskItem's checked attr

### `func okfFilename`

─── Bundle files (SPEC.md §8, §9) ─────────────────────────────────────────

okfFilename maps a page slug to its bundle filename, avoiding a collision
with the two reserved names SPEC.md §3.1 forbids for concept documents
(index.md, log.md) — a page literally slugged "index" or "log" would
otherwise silently overwrite the bundle's own directory listing/log.

### `func BuildOKFIndex`

BuildOKFIndex renders a space's page tree as an index.md directory
listing for progressive disclosure (§8). No frontmatter — only a
bundle-root index.md may carry okf_version, and a space here is never the
bundle root (the org's whole set of spaces would be).

### `func BuildOKFLog`

BuildOKFLog renders one dated entry per page's most recent update as a
space's log.md (§9). ponytail: one entry per page's current state, not
full multi-version history — extend to walk content_versions per page if
a fuller change log is needed.

## okf_test.go

### `func TestOKFRoundTrip`

TestOKFRoundTrip exercises every block/mark tiptapToMarkdown and
markdownToTiptap both claim to handle: heading, bold/italic/code marks, a
bulleted list, a code block, and a link. Markdown -> TipTap -> Markdown
should be stable (semantically, not necessarily byte-identical).

### `func TestOKFFrontmatterRoundTrip`

extension fields (none set in this fixture) preserved separately

### `func TestOKFAgentAttributionSurvivesReRead`

TestOKFAgentAttributionSurvivesReRead guards against ToOKFMarkdown
silently discarding a stored `generated` override in favor of the
caller's default actor — the whole point of stampAgentAttribution
(mcpconnect/tools.go) is that an agent-authored edit reads back as such,
not as a plain human edit by whoever's account made the MCP call.

The default actor here deliberately differs from what's stored, so a
pass-through bug (ignoring OKFMetadata) is unambiguous.

### `func TestOKFDeprecatedStatusStaysPublished`

TestOKFDeprecatedStatusStaysPublished guards against status: deprecated
mapping to the native "draft" column, which would hide the page from
non-managers — SPEC.md §5.4 says deprecated content is "kept for links
and history," not un-published.

### `func TestLinkedPageID`

TestLinkedPageID: an in-app link resolves by its slug path within the space,
absolute or relative, edit variant included; other spaces and ids-as-text don't.

### `func TestOKFRoundTripTablesTasksImagesStrike`

TestOKFRoundTripTablesTasksImagesStrike: the editor's table, task list,
block image and strike mark survive Markdown -> TipTap -> Markdown, and
parse into the node types the editor uses.

## parent_db_test.go

### `func TestCheckNewParent`

TestCheckNewParent: a page may only be nested under another page of its own
space that is neither itself nor one of its descendants.

## repo.go

### `const spaceCols`

─── Spaces ───────────────────────────────────────────────────────────────────

### `func CreateProjectSpaceTx`

CreateProjectSpaceTx creates a project-scoped wiki space inside the
caller's transaction — workspace.Service.CreateProject calls this to
provision a project's space in the same tx as the project row itself
(docs/project-workspace-plan/00-decisions.md D10). A package-level
function rather than a Service method: workspace can't hold a wiki.Service
(it would need the courses.Repo dependency org-wide space creation carries,
which a project-scoped space never touches), and this keeps workspace's
only dependency on this package to one function, not the whole Service.

### `func CreatePageTx`

CreatePageTx is CreatePage run inside the caller's own transaction —
workspace.Service.CreateWorkItem (feature spec pages) and CreateBriefPage
(docs/project-workspace-plan/contract-phase3.md) both need the page insert
to commit or roll back atomically with their own row writes, which
CreatePage's own r.tx() wrapper can't join. A package-level function for
the same reason CreateProjectSpaceTx above is one (see its doc comment).

### `var pageUpdateHook`

pageUpdateHook is late-bound by SetPageUpdateHook — see that function's doc
comment.

### `func SetPageUpdateHook`

SetPageUpdateHook registers a callback run inside UpdatePage's own
transaction, after the version bump, whenever content or title actually
changed. workspace can't be imported here (this package is imported BY
workspace, for CreateProjectSpaceTx/CreatePageTx above), so
internal/api/router.go wires this once at startup to
workspaceSvc.RequestDocChange (contract-phase3.md "Change request"): a
feature spec page edited after its doc was approved reopens the doc gate.
Not test-injected — reset between tests isn't needed since no wiki test
exercises UpdatePage against a workspace feature page today.

### `func (Repo) getProjectMemberRole`

getProjectMemberRole returns the caller's active project_members role for
a project-scoped wiki space's project ("" if not an active member). Raw
SQL against the workspace package's own table rather than an import of
that package — wiki can't import workspace (workspace imports wiki for
CreateProjectSpaceTx above), and this is the only workspace state the
wiki ACL needs.

### `func (Repo) GetPageTree`

─── Page tree ────────────────────────────────────────────────────────────────

GetPageTree returns every non-deleted page in a space (metadata only) as a
nested tree. The space is small enough (a wiki, not a filesystem) that
fetching flat and nesting in memory is simpler than a recursive CTE.

Second pass: children were appended as value-copies before their own
children were attached, so rebuild depth-first from byID instead of the
shallow copies above.

### `const pageCols`

─── Pages ────────────────────────────────────────────────────────────────────

### `func (Repo) CreatePage`

CreatePage inserts the page and its v1 content_versions row in one
transaction (00-decisions D10), so "diff against the approved v1" always
has a baseline the first time a page is edited.

### `func (Repo) GetPage`

GetPage is scoped through wiki_spaces.org_id so a page ID from another org
(IDOR) surfaces as ErrNotFound, matching every other domain's convention.

### `func (Repo) GetBreadcrumb`

GetBreadcrumb walks the parent_id chain from the page to the space root.

### `func (Repo) UpdatePage`

UpdatePage applies a partial edit. When title or content actually change it
bumps `version` and appends the new state to wiki_page_versions in the same
transaction, matching docs/wiki.md ("every PATCH that changes title or
content appends a version row").
UpdatePage applies a partial update. parentSet with a nil parentID moves
the page to the space root. Only a title/content change bumps the version.

### `func (Repo) IsSelfOrAncestor`

IsSelfOrAncestor reports whether pageID is candidateID itself or one of
its ancestors, i.e. whether nesting pageID under candidateID would cycle.

### `func (Repo) DeletePage`

DeletePage soft-deletes the page and re-parents its children to the
grandparent in the same transaction, so no page is ever left orphaned.

### `func (Repo) ListVersions`

─── Version history ─────────────────────────────────────────────────────────

AfterID carries the last version number: versions rise with created_at, so (created_at, version) is a stable keyset.

### `func (Repo) ListComments`

─── Comments ─────────────────────────────────────────────────────────────────

### `func (Repo) ListTemplates`

─── Templates ────────────────────────────────────────────────────────────────

### `func (Repo) Search`

─── Search ───────────────────────────────────────────────────────────────────

## routes.go

### `func New`

New builds the wiki Router with its full dependency graph. coursesRepo is
shared with the courses package (read-only here) to validate course_id on
space create and to check enrollment on course-linked spaces.

### `const PermAccess`

PermAccess is the wiki's front-gate permission code (REST and MCP tools).

### `func IsProjectMember`

IsProjectMember reports whether userID is an active or invited member of
at least one Project Workspace in orgID — the second way past the wiki's
front gate (see requireWikiOrProjectAccess), shared with the MCP tool gate.

### `func requireWikiOrProjectAccess`

requireWikiOrProjectAccess admits a caller who either holds content.wiki
(the normal RBAC gate the frontend's nav entry and <AccessGate> already
check) or is an active member of at least one Project Workspace in the
org — a project-scoped wiki space (02 §7.0) is reached by project role,
not by content.wiki, and many project members (e.g. an org "learner") are
never granted that permission. This only gets the request past the front
gate; the service's own per-space ACL (canReadSpace/canEditOrDeletePage)
still decides what the caller may actually see or change on any given
space, project-scoped or not.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts wiki endpoints under the caller's authenticated
group, gated on content.wiki or active project-workspace membership (see
requireWikiOrProjectAccess) — enforced again here since UI gates are UX,
not security. Space deletion is additionally restricted to content.moderate
holders at the route layer (defense in depth on top of the service check).

OKF (github.com/GoogleCloudPlatform/knowledge-catalog/tree/main/okf)
export/import — same pages, same RBAC, a markdown+frontmatter
representation instead of raw TipTap JSON.

## service.go

### `var emptyDoc`

emptyDoc is a minimal valid TipTap/ProseMirror document — used as a new
page's starting content when no template is supplied. An actually-empty
`{}` is not a document TipTap can load.

### `const PermManageSpaces, PermCreateSpaces, PermModerate, ...`

Permission codes behind Access.

### `type Access`

Access is the caller's wiki-relevant permission set in the org, resolved
once per request (ResolveAccess) and passed to every Service method.

Manage (wiki.manage_spaces): read every course-linked space, see
drafts, create pages in org/course spaces and templates, edit own pages.

CreateSpaces (wiki.create_spaces): create org/course spaces.

Moderate (content.moderate): edit/delete any space, page, comment or
template in the org.

OverseeProjects (projects.oversee): full access to every project-scoped
space regardless of project membership (02 §7.0).

### `func ResolveAccess`

ResolveAccess reads the caller's effective permissions in orgID once and
maps them onto Access.

### `var projectRoleRank`

projectRoleRank mirrors workspace.RoleAtLeast's own ranking without
importing that package (workspace imports wiki for CreateProjectSpaceTx,
so the reverse import would cycle). Keep in sync with workspace/models.go.

### `func (Service) canAccessProjectSpace`

canAccessProjectSpace reports whether the caller may act on a project-
scoped wiki space's project at least at project role min ("viewer" for
read, "member" for edit, "manager" for delete) — a projects.oversee holder
always may (02 §7.0).

### `func canEditPage`

canEditPage mirrors docs/wiki.md's permission table for an org-wide/
course-linked page: content.moderate edits any page, wiki.manage_spaces
only pages the caller created, everyone else never. Project-scoped pages go through
canAccessProjectSpace instead (role >= member to edit, >= manager to
delete) — see UpdatePage/MovePage/DeletePage below.

### `func (Service) ListSpaces`

─── Spaces ───────────────────────────────────────────────────────────────────

ListSpaces hides course-linked spaces from students not enrolled in that
course, and project-scoped spaces from anyone not an active member of that
project (02 §7.0) — org-wide spaces (CourseID and ProjectID nil) are
visible to every org member. Every space goes through canReadSpace rather
than a manager-wide shortcut, since a project space's visibility depends on
project membership, not the org-level manager roles that shortcut checked.

### `func filterPublished`

filterPublished drops draft pages from a tree shown to students — instructors
and above see drafts so they can finish writing them.

### `func (Service) GetPageTree`

GetPageTree returns just the tree for a space already resolved to an ID
(the sidebar re-fetches this after a page create/move without re-fetching
the whole space+tree payload GetSpace returns).

### `func (Service) DeleteSpace`

DeleteSpace is additionally gated at the route layer on content.moderate —
this check is defense in depth.

### `func (Service) CreatePage`

─── Pages ────────────────────────────────────────────────────────────────────

### `func (Service) canEditOrDeletePage`

canEditOrDeletePage resolves the page's space and checks the right ACL for
it: project-scoped spaces use canAccessProjectSpace at min ("member" to
edit, "manager" to delete); everything else keeps canEditPage's existing
admin/creator rule.

### `func (Service) parentInSpace`

parentInSpace loads parentID, rejecting one outside spaceID (another space
or another org) as a validation error.

### `func (Service) checkNewParent`

checkNewParent rejects a parent outside the page's own space and one that
would create a cycle: the page itself or any of its descendants.

### `func (Service) ListVersions`

─── Version history ─────────────────────────────────────────────────────────

### `func (Service) RestoreVersion`

RestoreVersion copies an old version's content back onto the live page —
itself a content change, so it goes through UpdatePage and appends yet
another version row rather than rewriting history.

### `func (Service) ListComments`

─── Comments ─────────────────────────────────────────────────────────────────

### `func (Service) ListTemplates`

─── Templates ────────────────────────────────────────────────────────────────

### `func (Service) DeleteTemplate`

platform template, or another org's — not deletable here

### `func (Service) readableSpaceIDs`

readableSpaceIDs lists the spaces the caller passes canReadSpace for, so
search queries cannot surface excerpts from project-private
or non-enrolled course spaces.

### `func (Service) Search`

─── Search ───────────────────────────────────────────────────────────────────

### `func (Service) GetPageOKF`

─── OKF export/import (SPEC.md) ───────────────────────────────────────────

GetPageOKF renders one page as an OKF v0.2 concept document. generated.by
defaults to the human who last touched the native wiki row; a page last
written through UpdatePageOKF (e.g. by the MCP connector) carries its own
producer-declared `generated` in okf_metadata, which ToOKFMarkdown
honors instead of this default.

### `func (Service) UpdatePageOKF`

UpdatePageOKF parses an OKF concept document and applies it through the
same UpdatePage path (and so the same RBAC/versioning) a native TipTap
PATCH would use. The submitted frontmatter's `generated`/`sources`/
`verified`/etc. are preserved verbatim in okf_metadata (see
FromOKFMarkdown) — callers that want the edit attributed to an agent
rather than the calling user set `generated.by` in the markdown they PUT.

### `func (Service) GetSpaceOKFBundle`

GetSpaceOKFBundle renders every page a caller can read in a space as an
OKF bundle: one .md file per page (path = slug.md, flat — page nesting is
carried by index.md's structure per SPEC.md §8, not by subdirectories),
plus a bundle index.md and log.md. Returned as a filename->content map so
the caller can zip it however it likes.

### `func FlattenTree`

FlattenTree lists every node of a page tree, each parent before its children.

### `func PagePathIndex`

PagePathIndex maps each page's in-app path within its space — the slug chain
the frontend's ROUTES.wikiPage puts after /wiki/{space}/ — to the page id.

### `func LinkedPageID`

LinkedPageID resolves an in-app wiki link (/wiki/{space}/{slug}/... or its
/edit/ variant; relative or absolute, any query or fragment) to the id of the
page it opens in spaceSlug, or "" when it points anywhere else.

### `func extractText`

─── helpers ─────────────────────────────────────────────────────────────────

extractText walks a TipTap/ProseMirror JSON document collecting every
"text" leaf, for the search_text column. The schema is deliberately not
modeled field-by-field (same treatment systemdesign gives Excalidraw's
scene) — this only needs the text, not the formatting marks around it.
