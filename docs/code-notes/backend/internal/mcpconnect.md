# backend/internal/mcpconnect

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## action_log.go

### `type ActionLogEntry`

ActionLogEntry is one row of mcp_action_log — a single MCP tool call and,
for mutating tools, enough before/after state to revert it. The same type
serves both directions: logAction populates Args/BeforeState/AfterState
with the raw Go values a tool call produced (about to be marshaled to
jsonb), while ListActionLog/GetActionLogEntry populate them by scanning
jsonb columns back into `any` (Postgres's generic decode, not the original
typed struct) — see decodeBeforeState for why a Revert closure re-encodes
before typed-unmarshaling.

### `func extractTargetID`

extractTargetID identifies the row a tool call acted on. For tools whose
arguments name the target directly (module_id/event_id/topic_tag), that's
authoritative; a tool only ever has one of these keys. topic_tag is the
path-progress tools' key — user_topics has no surrogate id of
its own, so the topic_tag argument (shared across every path containing
it) is the only stable identifier a revert could act on. Every other
mutating tool creates something new with no id to pass in — its target
only exists in the call's own result, so we fall back to that result's own
"id" field (every Course/CourseModule/Event/CourseContentProposal/PathItem
JSON-tags one). Deliberately does NOT check course_id/target_course_id/
path_id: those args name a *parent* or *destination* row, never the thing
a revert would actually act on.

Tools that create a row (create_/combine_/add_ prefix) take the target from
their own result first: their args are caller-controlled and not
schema-validated, so an extra "event_id" arg must not redirect a later
revert at someone else's row.

target_id is a uuid column; topic_tag is a slug, so skip non-uuids.

### `type matchedExistingResult`

matchedExistingResult is implemented by tool results that resolved to an
already-existing row instead of creating a new one. logAction checks it to
force Revertible=false for these — the row's ID lands in TargetID same as
a real create, but nothing was created, so a later Revert must never
delete/soft-delete a row that existed before this call.

### `func isRevertible`

isRevertible decides whether a completed tool call should be recorded as
undoable. A tool with no Revert closure never is; one that resolved to an
already-existing row (see matchedExistingResult) never is either, however
its Revert closure is not nil — Revert exists for the ordinary "created
something new" case, and there is nothing for it to safely undo here.

### `func (Router) logAction`

logAction records a completed tool call. Fire-and-forget, mirroring
internal/orgs.writeAuditLog: a logging failure must never fail the tool
call itself, since the student's AI already got its real result.
Only writes are logged: callOp skips read-only operations (readOnlyOp), so
every get / get_learning_context call no longer floods the org audit log
with rows nobody can revert (QA #794).

### `func decodeBeforeState`

decodeBeforeState re-encodes a jsonb-decoded before_state (scanned into a
generic `any` — a map/slice, not the original struct) back into dst. The
log row is always read in a separate request from the one that captured
it, so there's no way around this round-trip.

### `func (Router) ListMyActionLog`

─── HTTP handlers ──────────────────────────────────────────────────────────

ListMyActionLog handles GET /api/mcp-action-log — the activity-log page's
paginated feed of the caller's own connected AI's tool calls. Never
org-wide: every query is scoped to claims.UserID, so one user can never
see another's AI activity.

### `func (Router) RevertActionLogEntry`

RevertActionLogEntry handles POST /api/mcp-action-log/{entryID}/revert.
Scoped to claims.UserID at the fetch step, so an entryID belonging to
another user 404s rather than confirming it exists. Reconstructs an
mcpIdentity from the caller's own session claims rather than an actual MCP
bearer token — this endpoint is only ever called by our own frontend, on
the connected student's behalf, never by an external MCP client.

## action_log_test.go

### `type fakeMatchedResult`

DB test infra now exists via internal/testdb (see repo_db_test.go
in this package) — this file predates it and stays pure-Go on purpose,
covering the one non-DB branch worth a check: isRevertible must never let
a matched-existing result (a tool call resolving to a pre-existing row
instead of a new one) come back as revertible, since Revert would
otherwise delete/soft-delete a row the call didn't create.

### `func TestExtractTargetID_CreateToolsUseResultID`

A caller-supplied event_id/module_id arg must not redirect the revert target
of a create tool; update tools still take the target from their args.

### `func TestExtractTargetID_SkipsNonUUIDArgs`

target_id is a uuid column: a topic_tag slug must not become the target, or
the whole audit-log insert fails.

## apply_tool.go

### `const maxApplyOps`

maxApplyOps bounds one apply call so a model cannot fan a single request out into unbounded writes.
50 holds a whole study session, so the client saves it in one call at the end.

### `var describeTool`

describeTool is get's help action. tools/list carries only one line per action (its argument names),
which keeps the connector's context small; the full schema of one action is fetched only when needed.

### `func parseApplyOps`

parseApplyOps validates every op before anything runs, so a malformed tail never leaves a half-applied head.

### `func (Router) apply`

apply runs the validated ops in order, each through callOp, so each keeps its own scope, permission,
feature flag, confirm gate and action log. An op identical to an earlier one in the same call (same
operation, same arguments) is skipped and reported as a duplicate, so a model repeating itself in a
batch never writes twice. Across calls, duplicates are handled by each operation (question
fingerprints, point snapping, idem_key).

The linked page is a 404 without knowledge_memory. The writes are already saved, so a failed
lookup only drops the link: failing the call would make the client send them again.

## apply_tool_test.go

### `func TestApplyNeverReachesDestructiveOps`

apply carries no confirm argument, so none of its ops may be destructive.

### `func TestParseApplyOpsRejectsBadPayloads`

A malformed op anywhere must reject the whole call before any op runs.

## auth_code_hash_db_test.go

### `func TestAuthCodeStoredHashed`

TestAuthCodeStoredHashed: the code is only ever at rest as a hash, yet
round-trips through ConsumeAuthCode by its raw value, once.

## call_log.go

### `const repeatWindow, argsHashLen, callCodeOK, ...`

repeatWindow is how long an identical user+tool+args call counts as a repeat.

argsHashLen is the hex length kept of the sha256: enough to compare calls, too short to brute-force content.

### `func argsHash`

argsHash is a short sha256 of the arguments in canonical form. json.Marshal
writes map keys sorted at every depth, so equal arguments hash equally
regardless of the client's key order. Only the hash is ever logged.

### `func callCode`

callCode maps a tool error to a stable, content-free code for log queries.

### `func (Router) isRepeat`

isRepeat reports whether this user already made the identical call within
repeatWindow. Uses the shared Redis-backed limiter (one slot per window), so
it holds across replicas; a nil limiter reports false.
ponytail: a repeat is not recorded, so the window anchors on the first call, not the latest.

### `func (Router) logCall`

logCall emits the one structured line per tools/call: no arguments, no results, no tokens.

## call_log_test.go

### `func TestIsRepeat`

Unreachable Redis makes the limiter use its in-process fallback.

## connections.go

### `func (Router) ListMyConnections`

ListMyConnections handles GET /api/mcp-connections — the settings page's
list of currently-approved external clients.

### `const maxRevokeBatch`

maxRevokeBatch caps one bulk revoke; the settings page lists far fewer connections than this.

### `func (Router) RevokeConnections`

RevokeConnections handles POST /api/mcp-connections/revoke {"ids": [...]} — immediately invalidates each
connection's refresh token and current access token: GetConnectionByAccessHash joins on mc.status = 'active',
so a revoked connection's in-flight access token stops authorizing /mcp requests right away rather than
lingering for the rest of its 1h TTL.

## destructive_test.go

### `func TestDeletingToolsAreDestructive`

Every tool that deletes or clears data must demand explicit confirmation.

## handler.go

### `type Router`

Router wires the mcpconnect domain — OAuth 2.1+PKCE for external MCP
clients, plus the MCP tool server itself — into the main chi router.
Every tool delegates to an existing domain (courses, calendar, mistakes,
srs, interviewprep); this package owns no content, progress,
or event data of its own beyond connection/token bookkeeping.

nil disables the record_knowledge rate limit

embedder is nil when embeddings are not configured; related.go then matches by trigram only.

### `func New`

New builds the mcpconnect Router with its full dependency graph.
coursesRepo/coursesSvc/calendarSvc/mistakesRepo/mistakesSvc/srsRepo/
interviewPrepSvc are the exact same instances the rest of
the API router shares, so MCP tool calls are authorized by the identical
rules — and enforce the identical daily rate limit, in interviewPrepSvc's
case — as the student-facing API. pathsRepo is a fresh *paths.Repo over
the same pool rather than the shared paths.Handler's instance — paths.Repo
is a stateless pool wrapper (no service-layer state to diverge from), the
same choice cmd/server/main.go already makes for its own standalone
assessment.Handler and secrets vault instances. perms resolves the wiki
tools' Access from the caller's live permission set.

## knowledge_tools.go

### `const featureKnowledge, recordKnowledgePerMinute, defaultMistakeLimit`

recordKnowledgePerMinute is the per-user call cap of record_knowledge.

defaultMistakeLimit keeps get_mistake_history small for a model's context;
maxMistakeLimit is the largest page it serves.

### `const serverInstructions`

serverInstructions is the protocol an AI client reads at initialize; the
tool descriptions repeat it so clients that ignore instructions still follow it.

### `func (Router) sessionContext`

sessionContext serves get_learning_context: the knowledge session plan for a
caller entitled to knowledge_memory, else (or when the learner has no points
and sent no arguments) the course-level context.

### `func vetQuestions`

vetQuestions extracts the question text of each vet_questions entry; its
position is the index the reply's vet rows refer back to.

### `func (Router) recordKnowledge`

recordKnowledge serves record_knowledge: one rate-limited, idempotent batch, or its undo.

Items go first: RecordBatch reverts its own partial writes on failure, so an error
from either half leaves nothing saved.

### `func knowledgeSections`

knowledgeSections reads the optional sections array of record_knowledge.

### `type compactMistake`

compactMistake is the short get_mistake_history row.

## link_tool.go

### `var linkConceptTool`

linkConceptTool ties a lesson, question, note or path item to a knowledge concept, so progress and
revision recorded on the concept show wherever that content appears.

## mcp_auth.go

### `type mcpIdentity`

mcpIdentity is the resolved caller of an /mcp request — the student who
approved the connection, plus the scopes they granted it.

### `func (Router) setChallenge`

setChallenge sets the 401 WWW-Authenticate header with the RFC 9728 resource_metadata pointer, so a client whose
token was lost (e.g. across a deploy) can rediscover the authorization server and re-auth by itself.

### `func (Router) requireMCPAuth`

requireMCPAuth validates the Authorization: Bearer <access_token> header
against mcp_access_tokens — this is deliberately separate from the
cookie-based apimiddleware.RequireAuth used everywhere else, since the
caller here is an external server (Claude/ChatGPT's backend), never a
browser, and never carries our session cookie.

A transient DB error (e.g. a stale pooled connection after
Render's free-tier process wakes from idle) must never be
reported as invalid_token: MCP clients treat that as "discard
this token and re-run the OAuth flow," forcing an unnecessary
reauth for what a retry would have fixed.

Checked on every call (not just at connect time) so an admin
turning the org's AI Connector off immediately blocks tool
calls from already-connected clients too — without revoking
the underlying connection/tokens, so re-enabling needs no
reconnect.

Limited per connection: every user of one AI vendor arrives from the
same few addresses, so the per-IP limit alone cannot be tight.

AI calls made by tools spend the caller's quota, as on the web API.

## mcp_auth_test.go

### `func TestRequireMCPAuthChallengeHasResourceMetadata`

A 401 must point the client at the protected-resource metadata so it can re-auth without a manual reconnect.

### `func TestGetMCPWithoutTokenIsChallenged`

An unauthenticated GET /mcp must be challenged (401), not answered 405, so a probing client learns how to sign in.

## mcp_server.go

### `func clientErrorText`

clientErrorText is the error text safe to hand an MCP client: tool argument,
scope and permission errors stay readable so the model can self-correct, while
database, network and timeout errors collapse to a generic message (they are
already logged server-side).

### `const jsonRPCVersion`

This file implements just enough of MCP's Streamable HTTP transport
(2025-03-26 spec) for a small, fixed tool set: initialize, tools/list, and
tools/call over a single stateless POST /mcp endpoint. Every tool call
carries its own bearer token (see mcp_auth.go), so the server needs no
session state between requests — deliberately skipping the spec's optional
Mcp-Session-Id / SSE-stream machinery, which exists for servers that do
need cross-request state or server-initiated pushes. Hand-rolled rather
than pulled from an SDK: no MCP Go SDK was reachable/verifiable in this
environment (see the accompanying PR description), and the wire surface
this server actually needs — three JSON-RPC methods, no streaming — is
small enough that hand-rolling it is less risk than an unverified new
dependency.

### `func (Router) HandleMCP`

HandleMCP handles POST /mcp — every tool call an approved external client
makes. Wrapped by requireMCPAuth, so mcpIdentityFrom(r.Context()) is always
populated by the time this runs.

A notification (no id) gets no response body at all, per JSON-RPC 2.0 —
"notifications/initialized" is the only one this server expects.

### `func (Router) rpcToolsList`

rpcToolsList lists only the tools this caller can actually call — the
connection holds the tool's scope and the caller passes toolPermitted —
so a client never offers its model a tool that would always fail.

A group is offered with only the actions this caller can run.

apply dispatches to other tools, so it is narrowed once the whole set is known.

### `func (Router) rpcToolsCall`

Hash before callTool: resolvePathSlugs rewrites args in place.

Log the operation, not its group, so usage stays countable per action.

Tool errors (bad args, missing scope, not enrolled) surface as a
successful JSON-RPC response with isError=true, per the MCP spec —
distinct from a transport-level JSON-RPC error, which would mean the
request itself was malformed rather than the tool failing.

### `func advertisedSchema`

advertisedSchema returns the schema shown in tools/list: path_id may be
replaced by path_slug (see resolvePathSlugs), and a Destructive tool gets the
optional confirm flag. It copies, since schemas are shared package state.

### `func withPathSlug`

withPathSlug deep-copies an object schema, and wherever it declares path_id
adds a path_slug alternative and drops path_id from "required" (the server
accepts either, and resolves the slug before the tool runs).

### `func withoutRequired`

withoutRequired drops name from a schema's "required" list, returning nil
(key omitted) when nothing remains.

## models.go

### `package`

Package mcpconnect lets a student connect their own Claude/ChatGPT client
to their MindForge account as a remote MCP (Model Context Protocol) server.
The external client authenticates via OAuth 2.1 + PKCE (no client secret —
MCP clients are public/native apps), then calls a handful of tools that
each delegate to the existing courses domain: read enrolled courses and
lesson content, read/write the student's personal lesson notes, and log
what the student understood or struggled with. MindForge never calls an
LLM itself here — the "AI" in the loop is the student's own client, so
there is no ai.LLMProvider dependency anywhere in this package.

### `const ScopeCoursesRead, ScopeNotesWrite, ScopeSignals, ...`

Scopes a connection can hold. A client requests a subset at /oauth/authorize;
every tool call checks the connection's granted scopes before acting.

### `var AllScopes`

AllScopes is the full set offered on the consent screen — this MVP grants
all-or-nothing per connection rather than letting a client cherry-pick,
since every scope maps to the student's own data only. ScopeInterviewPrep
covers both reading and creating prep plans/rounds — like ScopeCalendarManage,
one combined scope rather than a read/write split, since every interview-prep
tool call is scoped to the connection's own plans only. ScopePaths is the
same one-combined-scope shape again: every paths tool only ever reads/writes
paths the connection's own user owns or subscribes to, or that user's own
cross-path problem progress.

### `var DefaultScopes`

DefaultScopes is what a client gets when it omits the scope parameter: the
least-privilege, read-only scope. Anything wider must be requested explicitly.

### `var ScopeDescriptions`

ScopeDescriptions is shown on the consent screen, keyed by scope.

### `var retiredScopes`

retiredScopes were offered before their tools were removed. An authorization request may still name
one, so it is dropped rather than rejected.

### `type Client`

Client is an external application registered via Dynamic Client Registration
(RFC 7591) — e.g. "Claude". Public client: no secret, PKCE substitutes for
client authentication at the token endpoint.

### `type Connection`

Connection is one user's approval of one client — holds the long-lived
refresh token (hashed, compare-only, mirroring how the login refresh_tokens
table stores its hash) that mints new short-lived access tokens.

### `type AuthCode`

AuthCode is a single-use authorization code minted after user consent,
exchanged once at /oauth/token then deleted. Mirrors the existing
oauth_exchanges table's shape/TTL pattern used by social login.

### `const authCodeTTL`

authCodeTTL is deliberately short — the code only has to survive one
redirect hop from our consent page back to the external client's backend.

### `const accessTokenTTL`

accessTokenTTL bounds how long a stolen bearer token stays useful; the
client is expected to silently refresh well before this using its refresh
token, the same way the browser session refreshes access_token cookies.

### `const refreshTokenTTL`

refreshTokenTTL matches the login refresh token's default lifetime —
no reason for an MCP connection to outlive a browser session by policy.

## oauth_authorize.go

### `func (Router) resolveAuthRequest`

resolveAuthRequest validates client_id + redirect_uri together (never
redirect to a URI we haven't confirmed the client registered — that would
be an open redirect) and parses+validates the requested scope string.
Shared by the details, approve, and deny handlers so all three agree on
what "valid request" means.

### `func (Router) HandleAuthorize`

HandleAuthorize handles GET /oauth/authorize — the browser lands here via a
top-level redirect from the external client. This handler only validates
that the request is well-formed and the redirect_uri is one the client
actually registered, then hands off to our own frontend's consent page,
which enforces login (via existing middleware on /settings/*) and renders
the approve/deny UI. We deliberately never render HTML from the Go backend —
the design system lives entirely in the Next.js frontend.

client_id/redirect_uri are unverified at this point — respond directly
rather than redirecting anywhere, since we cannot yet trust redirect_uri.

### `func (Router) HandleAuthorizeDetails`

HandleAuthorizeDetails handles GET /oauth/authorize/details — called by our
own consent page (authenticated, same-origin fetch) to render the client
name and a human-readable scope list before the user approves.

Scopes the user has not already granted this client; the consent page
must make the user explicitly re-confirm these.

### `type authorizeDecisionRequest`

GrantedScopes is the subset of Scope the user left enabled on the
consent page (per-scope opt-out). Omitted means every requested scope.

ConfirmNewScopes must be true when a re-approval adds scopes the
existing connection does not hold.

### `func addedScopes`

addedScopes returns the entries of requested absent from existing.

### `func grantedSubset`

grantedSubset narrows requested to the user's selection. A nil selection
keeps everything; a selection naming a scope outside requested, or empty,
is rejected.

### `func (Router) HandleAuthorizeApprove`

HandleAuthorizeApprove handles POST /oauth/authorize/approve — the user
clicked Approve on our consent page. Mints a single-use authorization code
and returns the URL the frontend should navigate the browser to next
(the external client's own redirect_uri, carrying the code).

### `func appendRedirectParams`

appendRedirectParams merges params into rawURL's query string. redirectURI
values only ever reach here after resolveAuthRequest has confirmed they
exactly match one of the client's registered (and registration-time
URL-parsed) redirect_uris, so a parse failure here would indicate a bug
rather than user input — still handled explicitly rather than assumed away.

### `func (Router) HandleAuthorizeDeny`

HandleAuthorizeDeny handles POST /oauth/authorize/deny — the user clicked
Deny; returns the redirect_url carrying the standard access_denied error
instead of a code, so the external client's own UI shows the rejection.

## oauth_discovery.go

### `func (Router) HandleAuthServerMetadata`

HandleAuthServerMetadata handles GET /.well-known/oauth-authorization-server
(RFC 8414). This is what lets a client (Claude, ChatGPT) auto-configure
itself from just the server URL instead of the user hand-entering endpoints.

### `func (Router) HandleProtectedResourceMetadata`

HandleProtectedResourceMetadata handles GET /.well-known/oauth-protected-resource
(RFC 9728) — tells the client which authorization server protects /mcp.


### `func (Router) validResource`

RFC 8707 resource indicator: this server protects exactly one resource, `MCPPublicURL + "/mcp"`
(`canonicalResource`). A `resource` sent to /oauth/authorize or /oauth/token must equal it (empty is
allowed: older clients omit it), else `invalid_target`, so a token minted here can't be aimed at a
server the client confused us with. Metadata also advertises `revocation_endpoint`.

## oauth_register.go

### `func (Router) HandleRegister`

HandleRegister handles POST /oauth/register — Dynamic Client Registration
(RFC 7591). Claude/ChatGPT call this once, automatically, the first time a
user adds the connector URL; no admin approval step, matching how every
public MCP server handles first contact. Registered clients are public
(token_endpoint_auth_method "none") — PKCE at the token endpoint is what
authenticates the client, not a secret, since a distributed app like Claude
Desktop cannot keep one safely.

### `func validRedirectURI`

validRedirectURI accepts https URLs and http only for loopback hosts (native
clients such as mcp-remote listen on localhost). Other schemes (javascript:,
data:, file:) and fragments are rejected: the consent flow redirects the
browser to this URI carrying an authorization code.

### `func cleanClientName`

cleanClientName bounds and sanitizes the attacker-chosen display name shown
on the consent screen: control characters are dropped and length is capped.

### `func redirectHost`

redirectHost is the host the authorization code will be sent to, shown on
the consent screen so a look-alike client name cannot hide a hostile redirect.

## oauth_token.go

### `func (Router) HandleToken`

HandleToken handles POST /oauth/token (RFC 6749 §3.2). Real OAuth/MCP
clients POST this as application/x-www-form-urlencoded, not JSON — this is
the one endpoint in the package that must speak form encoding to be
interoperable.

### `func (Router) exchangeAuthorizationCode`

A code is single-use the moment ConsumeAuthCode deletes it — every check
below runs after deletion, so a failure here cannot be retried with the
same code (matches RFC 6749 §4.1.2's replay-prevention requirement).

### `func (Router) issueTokens`

issueTokens mints a fresh access token (always) and refresh token (always —
rotation-on-use for an existing connection, initial issuance for a new
one), persists the connection/token rows, and writes the token response.
existingConnectionID is "" on first-time authorization (UpsertConnection
creates the row); non-empty on a refresh (RotateRefreshToken updates it,
compare-and-set against oldRefreshHash).


### `func (Router) HandleRevoke`

HandleRevoke handles POST /oauth/revoke (RFC 7009, public client, form `token`). A refresh token
(current or previous hash) revokes its whole connection; an access token deletes only itself
(`Repo.RevokeByTokenHash`, one transaction). Unknown tokens still get 200, as the RFC requires, so
the endpoint can't be used to probe which tokens exist. Token responses carry `Cache-Control: no-store`.

## path_item_tools.go

### `func pathItemFields`

Path items are edited in bulk only: one call carries every item of a plan, and the whole batch lands or none of it does.

pathItemFields are the item properties add_path_items and update_path_items share.

### `func batchSchema`

batchSchema builds a tool schema whose key argument is an array of 1..MaxBatchItems entries.

### `func argBatch`

argBatch decodes args[key] into 1..MaxBatchItems entries; an unknown field is an error, so a misspelt
property is reported instead of silently dropped.

### `func batchErrors`

batchErrors turns per-entry field errors into one message naming the entry (1-based) and field.

### `type pathItemsResult`

pathItemsResult is what add_path_items and update_path_items return.

### `func itemsByID`

itemsByID returns the path's items (with the caller's progress) keyed by id.

### `func pickItems`

pickItems returns the items with the given ids, in that order; an id the path lacks is an error.

### `func beforeItems`

beforeItems snapshots the items a batch will change, for the Revert closure; it also rejects a non-owner and an unknown id up front.

### `func decodeAfterState`

decodeAfterState re-encodes a logged result back into dst, like decodeBeforeState.

### `func revertPathID`

revertPathID reads the logged path_id and checks the caller still owns that path.

### `const allowDuplicateArg`

allowDuplicateArg lets add_path_items write items that duplicate existing content.

### `var addPathItemsTool`

Checked before the insert, so a refused batch writes nothing.

### `func undatedWarning`

undatedWarning says so when the path plans by day but some just-added items have no day_offset.

### `var updatePathItemsTool`

Re-read with the caller's progress: the UPDATE returns the row without it, and a status of "" would read as a reset.

ponytail: item_type has no clear operation, so an item that had none keeps the one the update gave it.

### `var deletePathItemsTool`

Re-adds the items under their original topic_tag, so solve progress and notes (keyed by topic_tag, not item id)
attach to them again. They land at the end of the path with new ids. Progress keyed by an item's own id
(items authored in the app) is deleted with the item and is not restored.

## permissions_db_test.go

### `type permFixture`

system role -> user id

### `func newPermFixture`

Unreachable Redis: the permission cache misses and falls through to the DB.

wiki is off by default per org; the permission tests exercise the tools, so switch it on.

### `func TestToolPermissionsAreLiveCodes`

Every tool declares a Permission that is either the active-member
sentinel or a live permission code, so a typo can never silently deny (or
a missing value silently allow) a tool.

### `func TestToolGate_MatchesRESTGate`

TestToolGate_MatchesRESTGate: one representative tool per REST gate, each
system role's expected allow/deny copied from the REST route's
RequirePermission (or its absence) and the golden role matrix.

content.wiki is invite-only for the member role (migration 005).

Grouped tools are called by tool and action: each action keeps its own operation's gate.

/api/enrollments/me: any member

PUT /api/modules/{id}/notes: any member

POST /api/modules/{id}/reflection: any member

/api/calendar/events: any member

/api/timeline: any member

/api/habits: any member

/api/habits: any member

/api/habits: any member

/api/mistakes: practice.use

/api/interview-prep: practice.use

practice.use

/api/srs/due: content.srs

content.srs, behind the knowledge_memory flag

/api/user/paths: content.paths

content.paths

content.paths

content.paths

/api/progress/{tag}: content.paths

/api/entries: content.entries (tenant_admin lost it in 010)

content.entries

content.entries

content.entries

content.wiki

### `func TestGroupedTool_PerActionScopeAndConfirm`

A grouped tool checks each action's own scope: a connection without notes:write is offered get
without its lesson_note action and refused it on call, and a delete still needs confirm.

A pre-grouping name is still served, behind the same gate.

### `func TestToolGate_WikiProjectMember`

A project-workspace member without content.wiki passes the wiki gate, the
same as requireWikiOrProjectAccess admits them over REST.

### `func TestToolGate_FeatureFlagOffHidesTool`

A tool whose feature flag is off for the org is neither listed nor callable.

### `func TestToolGate_InactiveMemberDenied`

A suspended member's still-valid token reaches no tool at all.

### `func TestToolsList_FiltersByPermissionAndScope`

tools/list hides tools the caller's role cannot call and tools whose scope
the connection lacks.

### `func listTools`

listTools runs tools/list for id and returns each offered tool's input schema by name.

## pkce.go

### `func verifyPKCE`

verifyPKCE implements the S256 code-challenge method (RFC 7636): the token
endpoint recomputes the challenge from the verifier the client presents and
compares it to the one recorded at /oauth/authorize. This is what stops an
attacker who intercepts the authorization code (e.g. via a logged redirect)
from exchanging it themselves — they'd need the verifier, which never
leaves the client. Plain (unhashed) challenges are not accepted.


### `func validCodeChallenge`

RFC 7636: an S256 challenge is base64url without padding, 43-128 chars; the verifier is 43-128
unreserved chars. Both are checked before hashing (authorize, approve and exchange), and the
computed challenge is compared in constant time.

## preview_tools_db_test.go

### `func TestToolsList_FeaturePreview`

A tool behind a feature in preview is neither listed nor callable outside the
group, and apply only offers the ops the caller can run.

## public.go

### `const publicBodyLimit, publicCacheTTL, maxCompleted, ...`

This file is the read-only MCP endpoint that needs no sign-in: POST /mcp/public. It has no OAuth, no
identity and no write tools, only public subjects (internal/presence kinds), so any assistant can read a
public path for a guest. The authenticated /mcp is untouched. It reuses the JSON-RPC helpers of
mcp_server.go.

### `type argErr`

argErr is a caller mistake (bad arguments), safe to show the model; any other error is logged and hidden.

### `type PublicRouter`

PublicRouter serves /mcp/public.

### `func (PublicRouter) RegisterPublicRoutes`

RegisterPublicRoutes mounts POST /mcp/public.

public: read-only tools over public subjects, deliberately without OAuth so a guest's assistant can use
them; per-IP budget is the /mcp/public rate-limit rule.

### `func PublicToolNames`

PublicToolNames lists the tools of /mcp/public, for the exported skill template's consistency check.

### `func intSet`

intSet reads a JSON array of whole numbers, capped at maxCompleted.

### `func (PublicRouter) cached`

cached runs a tool, serving a 5-minute Redis copy of an identical call. A Redis failure just means no cache.

map keys marshal sorted, so equal args hash equal

## public_db_test.go

### `func TestPublicMCPExposesOnlyPublicSubjects`

tools/list offers only the public tools; a private roadmap and an unknown kind are "not found"; a public
roadmap is readable with positions.

## related.go

### `const relatedPathItem, relatedCourseModule, relatedJournalEntry, ...`

Content the AI writes (path items, journal entries) is often already in the student's enrolled courses, their
other path items or their journal under a different surface. relatedContent finds those look-alikes across all
three so the writer tools can report them instead of silently duplicating.

relatedThreshold is the pg_trgm score the journal, captures and the path matcher already trust.

relatedPerTitle caps the hits returned for one title.

duplicateTrigram is the title similarity that, together with a related-level cosine, means the same thing.

Embedding path bounds, see semanticRelated.

### `type relatedHit`

relatedHit is one existing item that resembles a title the AI is about to write.

path name, course title, or journal "category / subcategory"

Score is the strongest similarity signal, 0..1: the trigram score, or the embedding cosine when higher.

Match is matchDuplicate (the same content under other words) or matchRelated (a look-alike).

### `func relatedSources`

relatedSources returns one SELECT (kind, id, title, "in", body, ts) per source the connection may read,
each scoped to the caller ($1 = user id). A source is included only when the connection holds its scope,
so a paths-only token never learns course or journal titles; skipKind drops one source.

### `func relatedContent`

relatedContent returns, for each title, the caller's closest existing path items, enrolled-course lessons and
journal entries (duplicates first, then best first). bodies, when given, is parallel to titles and sharpens the
embedding match. excludeIDs omits rows the caller just created; skipKind and scopes gate sources as in
relatedSources. Trigram matching always runs; with an embedder configured the hits are refined by meaning, and
any embedding failure falls back to the trigram hits, so the embedder can never fail a tool.

### `type relatedCandidate`

relatedCandidate is one of the caller's existing rows with its cached embedding.

what gets embedded: title plus the start of the body

contentHash of text now

hash the cached vec was made from; "" when none is cached

nil until embedded

### `func embedText`

embedText is the text embedded for a title and its optional body.

### `func contentHash`

contentHash changes whenever the embedded text, the model or the requested vector size does.

### `func staleCandidates`

staleCandidates drops cached vectors made from other content and returns the indexes (at most limit) of
candidates that need embedding.

### `func semanticRelated`

semanticRelated re-ranks the trigram hits by embedding similarity against the caller's rows (sources is the
scope-gated, user-scoped UNION from relatedSources).

ponytail: looks at the caller's newest relatedCandidateCap rows, embeds at most relatedEmbedBatch uncached ones
per call (a large library becomes fully semantic over a few calls; rows still uncached match by trigram only)
and scans cosine in Go, titles x candidates. Add a backfill job and pgvector (ANN index) when one user's
content outgrows that.

The vectors are already in hand, so a failed cache write only costs a re-embed next call.

### `func classifyRelated`

classifyRelated names how an existing item relates to a new title given its trigram and cosine scores:
matchDuplicate, matchRelated, or "" for unrelated.

### `func rankRelated`

rankRelated classifies every candidate against one new title (query vector q, trigram hits trig) and returns
the top relatedPerTitle, duplicates first.

trigram hits older than the candidate cap

### `func cosine`

cosine is 0 for a missing vector or one of another size (never a match).

### `type journalCreateResult`

journalCreateResult is save_journal_entry's create reply: the entry, its journal look-alikes, and look-alikes elsewhere.

### `func describeHits`

describeHits lists hits for a message to the AI.

### `func relatedWarnings`

relatedWarnings words each title's hits as one warning for the AI to relay to the student.

### `func duplicateError`

duplicateError is non-nil when any entry of a batch (argument key) has a matchDuplicate hit; it names each.

## related_db_test.go

### `func seedRelated`

seedRelated gives "member" an enrolled-course lesson, a path item and a journal entry all titled
"Binary Search Trees"; a non-enrolled course and "mentor"'s journal hold the same title. Returns member's path id.

### `type fakeEmbedder`

fakeEmbedder puts every text about binary search trees ("Binary Search Trees", "BST") on one axis and
everything else on the other, and records the texts of each call.

### `func TestRelatedContent_ScopedToCallerAndScopes`

A title that resembles the caller's enrolled-course lesson, path item and journal entry is reported for each;
another user's data, a non-enrolled course and a source outside the connection's scopes are not.

### `func TestRelatedContent_Semantic`

With an embedder, a title sharing no words with the existing content is still found as a duplicate, under the
same caller and scope gating; vectors are cached until the content changes; an embedder failure degrades to
the trigram result instead of failing.

trigram-unrelated to "Binary Search Trees"

First call embeds the title and the caller's three rows; the second finds them cached.

### `func TestAddPathItems_DuplicateBlocked`

add_path_items refuses a batch holding a duplicate and writes nothing; allow_duplicate adds it with a warning.

## related_test.go

### `func TestStaleCandidates`

A cached vector is reused only while its hash still matches the content; changed or missing ones are
queued for embedding, up to the limit, and a stale vector is never compared.

fresh

content changed

never embedded

over the limit

### `func TestRankRelated`

Duplicates outrank a higher-scoring look-alike, and a candidate whose vector has another size cannot match.

## repo.go

### `func (Repo) OrgAIConnectorEnabled`

OrgAIConnectorEnabled reports whether orgID has the AI Connector feature
turned on by reading org_settings.ai_connector jsonb. Missing row or empty
jsonb defaults to enabled=true for backward compatibility.

Default to enabled=true when jsonb is empty or key is missing

Skip empty {}

### `func (Repo) RegisterClient`

RegisterClient inserts a new Dynamic-Client-Registration record.

### `func (Repo) GetClient`

GetClient looks up a previously registered client by its public client_id.

### `func (Repo) InsertAuthCode`

InsertAuthCode stores a single-use authorization code in auth_tokens with
purpose='mcp_auth_code' and the auth code details in the payload jsonb.

### `func (Repo) ConsumeAuthCode`

ConsumeAuthCode deletes and returns a code from auth_tokens in one statement,
so a code can never be exchanged twice even under concurrent requests.

Unmarshal the payload to extract code details

### `func (Repo) UpsertConnection`

UpsertConnection creates or refreshes a (user, client) connection — a user
re-approving the same client rotates its refresh token and scopes rather
than accumulating duplicate rows.

### `func (Repo) ActiveConnectionScopes`

ActiveConnectionScopes returns the scopes a user currently grants a client,
or nil when there is no active connection.

### `type connectionRow`

connectionRow is the shape shared by refresh-token and access-token lookups.

### `func liveConnectionPredicate`

liveConnectionPredicate is appended to every connection lookup so a token
stops working the moment its user is suspended/deactivated or removed from
the connection's org, without waiting for expiry. conn is the
mcp_connections table alias.

### `const refreshTokenMatch`

refreshTokenMatch is true for the current refresh token, and for the previous one until the client proves it
received the rotated pair by using the new access token (last_used_at moves past the rotation). A response
lost in transit (deploy, tunnel blip) or two concurrent refreshes therefore retry cleanly instead of revoking the
connection; once the new pair has been used, replaying the old token is real reuse and still revokes.

### `func (Repo) GetConnectionByRefreshHash`

GetConnectionByRefreshHash resolves a presented refresh token (already
hashed by the caller) to its connection, only when active and unexpired.

### `func (Repo) RotateRefreshToken`

RotateRefreshToken swaps oldHash (the current token, or the previous one still inside its grace, see
refreshTokenMatch) for newHash. The token being replaced stays as previous_refresh_token_hash for reuse detection,
so two concurrent refreshes both succeed and neither client is left holding a dead token.

### `func (Repo) RevokeOnRefreshReuse`

RevokeOnRefreshReuse revokes the connection whose previous refresh token is
hash — a rotated-out token being replayed — and reports whether one was found.

### `func (Repo) InsertAccessToken`

InsertAccessToken mints a short-lived bearer token for a connection in auth_tokens
with purpose='mcp_access_token' and connection_id in the payload jsonb.

### `func (Repo) GetConnectionByAccessHash`

GetConnectionByAccessHash resolves a presented access token to its connection
by looking up the auth_tokens row and extracting the connection_id from its payload.
Touches last_used_at on the connection — called on every /mcp request.

Extract connection_id from payload

Now fetch the connection details

### `func (Repo) ListMyConnections`

ListMyConnections returns a user's approved connections, newest first, for
the settings page.

### `func (Repo) RevokeConnections`

RevokeConnections revokes the caller's active connections among ids in one statement (atomic), scoped to the
owning user so one user can never revoke another's by guessing ids. It returns how many were revoked; ids that
are unknown, foreign or already revoked are skipped.

### `func (Repo) InsertActionLog`

─── action log ─────────────────────────────────────────────────────────────

InsertActionLog records one completed tool call in audit_logs table with source='mcp'.
BeforeState/AfterState arrive as raw Go values and are marshaled to JSON here,
the same approach internal/orgs.writeAuditLog uses for audit_logs.

### `type rowScanner`

rowScanner is satisfied by both pgx.Row (QueryRow) and pgx.Rows (Query's
per-row iterator), so scanActionLogEntry works for both a single-row fetch
and a multi-row list without duplicating the Scan call.

### `func (Repo) ListActionLog`

ListActionLog returns a page of the given user's own tool-call history,
newest first, cursor-paginated on (created_at, id) — the same composite
cursor shape internal/orgs uses for audit_logs, duplicated rather than
exported across the package boundary (see action_log.go).

### `func (Repo) GetActionLogEntry`

GetActionLogEntry fetches one entry scoped to the owning user, so a
guessed id can never surface or revert another user's AI activity.

### `func (Repo) MarkReverted`

MarkReverted stamps an entry as reverted, scoped to the owning user and
to entries not already reverted — a concurrent double-revert loses the
race here rather than double-applying whatever the tool's Revert did.

## repo_db_test.go

### `func TestRegisterAndGetClient`

TestRegisterAndGetClient exercises RegisterClient/GetClient (repo.go)
against a real database — the Dynamic-Client-Registration round trip
through mcp_clients, including the not-found path, isn't reachable from
action_log_test.go's pure-Go isRevertible check.

### `func TestRefreshRotationCASAndReuse`

TestRefreshRotationCASAndReuse covers M-25: a rotation is compare-and-set on
the presented hash, and replaying a rotated-out hash revokes the connection.

Before the client uses the new pair, the old hash is still honoured (lost response / concurrent refresh):
both rotations succeed and the first client's token stays valid as the previous one.

Once the new pair is used, the rotated-out hash is real reuse.

Replaying the rotated-out hash revokes the connection.

### `func TestConnectionLookupRequiresActiveUserAndMember`

TestConnectionLookupRequiresActiveUserAndMember covers H-01: a token stops
resolving once its user or its org membership is no longer active.

### `func TestRevokeConnectionsOwnerScoped`

RevokeConnections is scoped to the owner: another user's id in the batch is skipped, not revoked.

## respond.go

### `func writeSpecJSON`

writeSpecJSON writes a bare JSON body with no envelope. Every OAuth
(RFC 6749/7591/8414/9728) and MCP JSON-RPC response is spec-shaped at the
top level — wrapping it in this app's usual {"data": ...} envelope
(httputil.WriteJSON) would be silently unparseable by a real OAuth/MCP
client, so none of the protocol-facing handlers in this package use
httputil. httputil.WriteJSON/WriteError are still used for the handful of
endpoints our own frontend calls (settings page, consent screen).

### `func writeOAuthError`

writeOAuthError writes the RFC 6749 §5.2 error shape:
{"error": "<code>", "error_description": "..."}. code must be one of the
spec's registered values (invalid_request, invalid_client, invalid_grant,
unauthorized_client, unsupported_grant_type, invalid_scope).

## routes.go

### `func (Router) RegisterPublicRoutes`

RegisterPublicRoutes mounts every endpoint an external MCP client talks to
directly — discovery, registration, the authorization redirect entry
point, the token endpoint, and the MCP tool endpoint itself. None of these
carry our session cookie (the caller is a server, or a browser making a
top-level navigation, never same-origin JS), so none sit behind
requireAuth/RequireCSRF; /mcp instead uses requireMCPAuth (bearer token).

RFC 9728 path-suffixed form: clients probe it first for the resource at /mcp.

Streamable HTTP clients may open GET /mcp for a server-push stream, and unauthenticated probes use it to
learn how to sign in: 401 + resource_metadata without a token, 405 (no stream offered) with one.

### `func (Router) RegisterRoutes`

RegisterRoutes mounts the endpoints our own frontend calls — the consent
screen (details/approve/deny) and the settings-page connection list.
Caller has already applied requireAuth + requireCSRF middleware.

## skill_template_test.go

### `func TestSkillTemplateToolsExist`

Every tool the exported skill tells an agent to call must be published: in /mcp (toolSpecs) or /mcp/public (publicTools).

tool mentions are written name(...) in the template; see its header comment

## tools.go

### `const confirmArg`

confirmArg is the boolean argument a caller sets to run a Destructive tool.

### `var errMissingScope, errMissingPermission, errNotOrgMember, ...`

errConfirmationRequired text is read by the model: it must say what to do next.

### `const permActiveMember`

permActiveMember is the Permission of a tool whose REST equivalent is open
to every active org member (learner course routes, calendar, habits).

### `type mcpTool`

mcpTool is one operation: its definition, gates and handler in one place, so
tools/list and tools/call always agree. toolSpecs (toolset.go) publishes it
as a tool of its own or as one action of a grouped tool.

Name identifies the operation in the action log and on revert; never rename one.

Description is the tool's description, or the action's line in its group's.

Permission is the permission code the caller must hold in the
connection's org — the same code that gates this tool's REST
equivalent, so a tool is never reachable over MCP when its REST route
would 403. permActiveMember marks tools whose REST equivalent has no
permission gate (any active member). An empty value is a registration
bug and is denied (see toolPermitted).

Feature, when set, is the feature flag gating this tool; otherwise the
scope's flag (scopeFeature) applies.

Destructive tools delete or clear user data: callTool refuses them until
the caller re-sends the call with confirm=true, so a model can't wipe
data without surfacing it to the user first.

TargetType labels the kind of thing this tool acts on, for the action
log's display — "" for tools with no single target (list/get-context).

BeforeState captures the pre-call snapshot a Revert will restore. nil
for read-only tools (nothing to revert) and create-type tools (nothing
existed before).

Revert undoes a previously-applied call of this tool using its logged
before/after snapshots. nil means the tool is not revertible (every
read-only tool, plus any mutation whose undo would touch state outside
the caller's control — see propose_module_to_org_course once approved).

### `func optString`

optString returns args[key] as a *string, nil if absent/empty — for
optional patch-style fields (notes, event_type overrides).

### `func applyTimelineFields`

applyTimelineFields copies the optional kind/status/company/round args onto
e; enum validation happens in calendar.Service at the boundary.

### `func argTime`

argTime parses a required RFC3339 timestamp argument (e.g. "2026-08-01T15:00:00Z").

### `func optTime`

optTime parses an optional RFC3339 timestamp argument, nil if absent/empty.

### `func argStringSlice`

argStringSlice reads args[key] as a []string, skipping non-string/empty
entries — JSON-RPC array arguments decode as []any, so this is the array
counterpart to argString (e.g. combine_paths' path_ids/exclude_topic_tags).

### `func argInt32Slice`

argInt32Slice reads args[key] as a []int32 — the weekdays counterpart to
argStringSlice (e.g. save_habit's weekdays, Sunday=0..Saturday=6).

### `func argIntSlice`

argIntSlice reads args[key] as a []int (e.g. update_path_settings' revision_intervals),
erroring if absent or if any element is not a number.

### `func requirePathOwner`

requirePathOwner errors unless userID owns pathID — the same ownership
check every mutating paths HTTP handler (UpdatePath, DeletePath, AddItem,
UpdateItem, DeleteItem) makes before writing.

### `func requirePathAccess`

requirePathAccess errors unless userID may read pathID's items — either
it's system-seeded or userID owns/subscribes to it. Mirrors GetPathItems.

### `func entryArgString`

entryArgString reads a string field back out of a logged ActionLogEntry's
Args — which decodes from jsonb as map[string]any, not the original
map[string]any the tool call received, so this is a plain type assertion
rather than a second argString-style validator.

### `const maxProgressItems`

maxProgressItems caps update_problem_progress's items array, like log_mistake's.

### `type progressSnapshot`

progressSnapshot is one item's pre-call progress, kept for the revert.

nil when the caller never touched the item

### `func progressItems`

progressItems returns update_problem_progress's items array, else the call's
own top-level fields as the single item.

### `func progressBefore`

progressBefore snapshots the caller's progress on every item's topic_tag for
restoreProgressAndNotes.

### `func decodeProgressBefore`

decodeProgressBefore reads the snapshots back; rows logged before batching
hold the bare item (or nothing) and take their topic_tag from TargetID.

### `func progressPatch`

progressPatch parses one update_problem_progress item.

### `func mistakeRequests`

mistakeRequests builds log_mistake's batch: the mistakes array when given,
else the single top-level mistake. Shared fields apply to every item.

an item's own topic_tag overrides the shared one

### `func restoreProgressAndNotes`

restoreProgressAndNotes reverts update_problem_progress to its snapshots,
including the notes and star of items that wrote them. ponytail: one
transaction per item, so a failed revert can leave a batch half restored.

### `func completionBefore`

completionBefore snapshots the call's habit period for restoreCompletion; nil when unmarked.

### `func restoreCompletion`

restoreCompletion reverts set/clear_habit_completion to its completionBefore snapshot.

### `var tools`

A create has no before-state (a revert deletes the new event); an update
snapshots the current row (a revert restores it).

UpdateEvent overwrites every column Repo.Update touches (including
group_id/course_id/entity_type/entity_id/meeting_url/all_day), so
the patch must start from the current row — the same merge the
HTTP handler's eventRequest.applyTo does — rather than a bare
struct literal, which would silently wipe fields this tool never
meant to touch.

topic_tag in args makes entry.TargetID the tag, not a mistake id,
so the created ids come from the logged result.

rows logged before batching hold one Entry

No Revert: creation is capped at interviewprep.MaxPlansPerDay
per day via CountRecentPlans; deleting the row on revert would let a
connected client bypass that cap by looping create+revert, and the AI
cost of generating the plan has already been spent either way.

No Revert: like submit_interview_prep_coding_item, the AI
grading has already run by the time this returns; there's no
meaningful undo for an answer that's already been scored.

No Revert: the code has already run against the test cases
by the time this returns; there's no meaningful undo for an executed
submission, only for the stored answer text, which isn't worth
reverting on its own.

Re-read: UpdatePath's row carries no item counts, so its result would show item_count 0.

UpdatePath leaves nil fields alone, so a description that was
unset before goes back to empty rather than staying as written.

Both directions are idempotent, so BeforeState records whether the
student already subscribed and a revert restores exactly that state.

A create has no before-state (a revert deletes the new entry); an edit
snapshots the current entry (a revert restores it).

similar_entries above already carries the journal's trigram look-alikes; only the embedder adds
journal matches worth repeating in related (same meaning, different title).

Revert recreates the entry via CreateEntry, which mints a fresh id —
safe here since nothing else in the schema references a journal
entry by id (unlike paths' topic_tag orphan risk on delete_path_item).

A create has no before-state (a revert deletes the new habit); an update
snapshots the current habit (a revert restores its color, icon and tags).

Revert recreates the habit via Create, which mints a fresh id and
drops its check-off history — same tradeoff delete_journal_entry's
revert makes, and nothing else in the schema references a habit by
id, so the new id is safe.

a page that became unreadable mid-walk shouldn't fail the whole graph

### `func resolveWikiAccess`

resolveWikiAccess resolves the connected user's wiki Access from their live
permission set — mcpIdentity carries only OrgID/UserID (see mcp_auth.go),
so nothing cached in a token is trusted. A caller who is no longer an
active member is refused.

### `type mcpPathItem`

mcpPathItem is the slim item row MCP tools return: the web UI's paths.PathItem minus what an AI can't
use or already knows (path_id — the call named the path; created_at; external_url, order_index and the per-day metadata, which the AI never needs to act on a row; the per-review timestamp list —
review_count says how many; the opaque TipTap notes — has_notes says whether any exist), with false /
empty flags omitted. A path can run to hundreds of rows, so every dropped key is multiplied.

"topic_tag|category|difficulty", see itemRef

### `type mcpPathSummary`

mcpPathSummary is list_paths' row: just enough to pick a path and see its progress. The full Path
(description, group_meta, topics, schedule fields) is the web UI's shape and cost ~1KB per path.

### `func itemRef`

itemRef folds topic_tag, category and difficulty into one "tag|category|difficulty" string (empty
segments kept so positions stay fixed) — three JSON keys per row saved across hundreds of rows.

### `func qualityFromBool`

qualityFromBool maps the boolean grading a caller of mark_revision_result
has (right/wrong) onto an SM-2 quality grade: 2 ("Good") on a correct
answer, 0 ("Again") on a wrong one. Reviewed: this is a deliberate
simplification, not a gap — a caller with finer-grained recall (hesitated
but got it right, etc.) already has an escape hatch: call
POST /api/srs/review directly with a real 0-3 quality instead of this tool.

### `func optStringOr`

optStringOr returns args[key] as a string, or def if absent/empty — for
optional non-pointer string fields where the callee expects a plain ""
sentinel rather than a *string.

### `func optIntPtr`

optIntPtr returns args[key] as an int, or nil if absent or not a number (JSON numbers decode as float64).

### `func optInt`

optInt returns args[key] as an int, or def if absent — JSON-RPC numeric
arguments decode as float64, so this is the numeric counterpart to
optStringOr.

### `func (Router) callerPermissions`

callerPermissions returns the caller's effective permission codes in the
connection's org (authz.Service, Redis-cached), refusing a caller who is no
longer an active member — so a removed member's still-valid token cannot
reach even the permActiveMember tools.

### `func (Router) toolPermitted`

toolPermitted is the single permission gate for every tool: tools/call
and tools/list both route through it. Wiki tools mirror the REST front
gate exactly — content.wiki, or membership of any project workspace in the
org (wiki.IsProjectMember); the wiki service's per-space ACL still applies
inside the tool.

### `var scopeFeature`

scopeFeature maps a scope to the feature flag that also gates its REST routes,
so a feature switched off for the caller's org or account disappears from MCP too.
Scopes absent here are not flag-gated.

### `func (Router) callerEntitlements`

callerEntitlements returns the feature keys the caller is entitled to in the connection's org.

### `func toolFeatureOn`

toolFeatureOn reports whether t's feature flag (if any) is in the entitled set.

### `func (Router) callTool`

callTool enforces the connection's granted scope and the caller's
permission code (toolPermitted) before invoking a tool —
the single choke point every /mcp tools/call request passes through. This
is also where every call gets logged to mcp_action_log (before-state
captured first, so a later revert can restore it) — one instrumentation
point covers every tool instead of repeating it in each Call closure.

### `func (Router) resolvePathSlugs`

resolvePathSlugs rewrites every path_slug in args (top level and inside
nested items/mistakes objects) into the path_id the tools consume, so clients
can name a path by its slug and skip a list_paths round trip. A slug only
maps to an id: each tool still runs its own access check on that id.

### `type learningContext`

learningContext is get_learning_context's reply: the course context plus today's plan.

### `type dueRevisions`

dueRevisions is get_due_revisions' reply: mistake cards and path items in two
lists, each with its own shape, so no row carries a source tag or the caller's
user_id. One limit/offset window runs over mistake cards first, then path
items; total counts both.

### `type dueMistakeCard`

dueMistakeCard is the part of an srs card a model needs to quiz and answer it
with mark_revision_result.

### `func (Router) studyDate`

studyDate is the date argument of log_study_day, or the student's local today.

## tools_doc_test.go

### `func TestToolsDocumented`

docs/ai-connector.md's tool table must list every tool (and every action of
a grouped tool) with its scope, permission and logged operation name, so the
doc cannot silently drift from toolSpecs.

## toolset.go

### `const actionArg`

The tools a client sees are fewer than the operations behind them: related operations share one tool
and the caller picks one with the action argument. Each operation in tools keeps its own name (what the
action log records and a revert looks up; a grouped operation is not callable by it),
scope, permission, feature flag and confirm gate, so grouping changes no authorization. A group never
mixes read-only, writing and deleting operations, so its annotations and a client's approval prompt stay
honest.

### `type toolAction`

toolAction is one action of a grouped tool: Key is the action argument's value, Op the operation's name.

### `type toolSpec`

toolSpec is one tool of tools/list.

Description introduces a group; a single-operation tool uses its operation's description.

Actions is nil for a single-operation tool, which is the operation named Name.

### `func readOnlyOp`

readOnlyOp reports whether op belongs to a ReadOnly tool (get_learning_context
or an action of get). callOp writes no action-log row for it.

### `func (toolSpec) actions`

actions lists s's operations; a single-operation tool has one action with an empty Key.

### `func resolveOp`

resolveOp maps a tools/call name and its arguments to the operation to run: a group's action or a
single-operation tool. It removes the action argument, so the operation sees only its own arguments.

### `func (toolSpec) definition`

definition is s's tools/list entry, offering only the allowed actions (those the caller may run).
Each action is one line: key, argument names (optional ones end in ?) and the first sentence of its
operation's description. The schema itself carries only action (or apply's ops), so four tools stay
under a few thousand tokens; get help returns any action's full schema.

### `type toolSpec` Bulk

Bulk marks apply: it takes ops [{op, args}] instead of one action, and resolveOp hands the whole call
to Router.apply.

## toolset_test.go

### `func TestReadOnlyOpSkipsAuditForReadsOnly`

Reads write no audit row; writes and deletes keep theirs.

### `var pinnedTools`

The published tool surface, pinned: adding, renaming or regrouping a tool must be deliberate. Each entry
is "tool" or "tool: action=operation ...".

### `func TestToolSpecsCoverEveryOperation`

Every operation is published exactly once, a group's name never shadows an operation's, and a group
never mixes destructive with other operations or holds a mutating one under a read-only tool.

### `func TestResolveOp`

A grouped operation is not callable by its own name.

### `func TestToolDefinitionAnnotations`

tools/list annotations follow the group: reads are read-only, delete is destructive, other writes not.

### `func TestToolListStaysSmall`

tools/list must stay small: the whole point of grouping is that a connected client's context is not
spent on tool definitions.

## undo_db_test.go

### `func TestActionLogKeepsArgumentsForRevert`

A revert runs in a later request from the logged row alone, so the call's arguments must survive it.

## paging.go

### `func pageArgs`

pageArgs reads limit and offset for the paged get actions and rejects a value
out of range or not a whole number with an error that names it, instead of
silently using the default. The paged tools return `{items, next_offset}`;
next_offset is absent on the last page. Tools fetch limit+1 rows so the last
page is known without a count.

## course_view.go

### `func myCourses`

myCourses is list_my_courses' reply: one row per enrolled course with the
learner count and the instructor. The instructor's headline, bio and
profile_slug come only from a public profile, so they are left out rather than
sent as nulls when the instructor has none.

## question_tools.go

### `func checkSubject(concept, subject string) error`

Adding a question over MCP needs a subject that differs from the concept. When the AI left subject out for a new concept, the server fell back to the concept's own name and the notebook grew a one-concept subject (e.g. "Http-5xx-Status-Codes"). The app's own Add question form is not affected.
