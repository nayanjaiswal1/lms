# backend/internal/labauthor

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## candidates.go

### `var blockingCodes`

blockingCodes are composition issues that adding more blocks can never fix:
the wizard greys such a candidate out. Every other issue (an unmet
requirement, missing check coverage) is a "need" a later step satisfies.

### `type Candidate`

Candidate is a block the builder wizard can offer at a step, judged by the
real composition validator against the recipe as it is now.

VersionID is the pinned version when Selected, else the latest.

Blockers say why the block cannot join this recipe.

Needs are requirements the block brings that later steps must satisfy.

Suggested: adding the block satisfies a requirement the recipe has unmet.

ChainAfter, set on a fault that is only blocked by sharing a slot with a
fault already in the recipe, is the fault key it can be added chained
after (compatible=true); the wizard adds it with that chain.

### `func (Service) Candidates`

Candidates lists the org-visible blocks of one kind for a recipe's wizard
step. Unselected blocks are judged by validating the recipe with the
block's latest version added; selected ones by the recipe's own analysis.

block id -> pinned version id

A blocker is any blocking issue the block brings, whichever block
the validator reports it on (a slot conflict names the other fault).

### `func onlySlotConflicts`

onlySlotConflicts reports whether every blocking error the candidate brings
is a slot conflict - the one blocker an explicit chain lifts (rule 3).

### `func chainableAfter`

chainableAfter returns the key of a fault already in the recipe that the
candidate version can follow without any blocking error ("" if none).

## draft.go

### `const ticketDraftSystemPrompt`

ticketDraftSystemPrompt keeps the model to rewriting the student-facing
ticket. It is deliberately given no root cause, fix, hints or rubric, so
nothing it writes can leak them.

### `type Drafter`

Drafter generates AI ticket drafts under a per-user rate limit. The AI is
only called on a cache miss (docs/debug-labs.md B4 step 6).

### `func NewDrafter`

NewDrafter builds the ticket-draft dependency: max drafts per user per
window (cache hits are free and not counted).

### `func (Service) TicketDraft`

TicketDraft drafts a persona-voiced ticket for a valid recipe. Results are
cached in lab_ai_drafts by sha256(recipe_hash+persona), so the AI is called
at most once per (composition, persona).

### `func buildDraftPrompt`

buildDraftPrompt assembles the model input from student-visible facts only:
the faults' symptom variables, the ticket block's template/severity/red
herrings, and the persona.

## errors.go

### `var ErrBlockNotFound, ErrBlockKeyTaken, ErrBlockIdentity, ...`

Domain errors. Each maps to an HTTP status and a stable envelope `code`
(see errSpecs); clients switch on the code, never the message.

### `const CodeRecipeInvalid, CodeBlockYanked, CodeBlockVersionImmut, ...`

Machine-readable codes in the API error envelope. The frontend mirrors them
(frontend/lib/labauthor.ts, added with the builder UI) - keep in sync.

### `type InvalidRecipeError`

InvalidRecipeError carries the validation issues that made a recipe (or a
save of one) unacceptable.

## handler.go

### `type Handler`

Handler serves the lab-authoring API (docs/debug-labs.md Part 2 §B5).

### `func NewHandler`

NewHandler returns a Handler over svc.

### `func pathID`

pathID reads a UUID path parameter; a malformed one is a plain 404 (it can
never match a row) rather than a database error.

### `func writeErr`

writeErr maps domain errors to the envelope. A rejected recipe carries its
issues in `data`; when every issue is a yanked block the code is block_yanked.

### `func WriteError`

WriteError maps a lab-authoring domain error (including a rejected recipe)
to the API error envelope. Exported so the build pipeline's handlers report
authoring errors identically.

### `func invalidMessage`

invalidMessage is the envelope message of a rejected recipe or block: the
first error issue, so a form that shows only the message still says why.

### `func (Handler) HandleListBlocks`

─── blocks ─────────────────────────────────────────────────────────────────

HandleListBlocks: GET /api/instructor/lab-authoring/blocks?kind=&stack=&category=

### `func (Handler) HandleGetBlock`

HandleGetBlock: GET /api/instructor/lab-authoring/blocks/{id}

### `func (Handler) HandleCreateBlock`

HandleCreateBlock: POST /api/instructor/lab-authoring/blocks — an org-owned
text block (ticket/hints/rubric/preset); body is the block manifest.

### `func (Handler) HandleUpdateBlock`

HandleUpdateBlock: PUT /api/instructor/lab-authoring/blocks/{id} — appends a
new immutable version (blocks are never edited in place).

### `func (Handler) HandleDeleteBlock`

HandleDeleteBlock: DELETE /api/instructor/lab-authoring/blocks/{id}

### `func (Handler) HandleYankVersion`

HandleYankVersion: POST /api/admin/lab-authoring/blocks/{versionID}/yank
(platform super_admin). Blocks new builds from the version; never touches
live labs, and lists the ones built from it.

### `func (Handler) HandleAffectedLabs`

HandleAffectedLabs: GET /api/admin/lab-authoring/blocks/{versionID}/affected-labs
(platform super_admin) — the published labs built from a version, so the
yank dialog can show its blast radius before it is confirmed.

### `func (Handler) HandleListRecipes`

─── recipes ────────────────────────────────────────────────────────────────

HandleListRecipes: GET /api/instructor/lab-authoring/recipes

### `func (Handler) HandleCreateRecipe`

HandleCreateRecipe: POST /api/instructor/lab-authoring/recipes

### `func (Handler) HandleGetRecipe`

HandleGetRecipe: GET /api/instructor/lab-authoring/recipes/{id} — the recipe,
its pinned blocks, and "update available" info.

### `func (Handler) HandleUpdateRecipe`

HandleUpdateRecipe: PUT /api/instructor/lab-authoring/recipes/{id}

### `func (Handler) HandleDeleteRecipe`

HandleDeleteRecipe: DELETE /api/instructor/lab-authoring/recipes/{id}

### `func (Handler) HandleRecipeAnalysis`

HandleRecipeAnalysis: GET /api/instructor/lab-authoring/recipes/{id}/analysis
— the validator's verdict on the saved recipe. Always 200; an invalid
composition is a normal result with issues, not an HTTP error.

### `func (Handler) HandleRecipeCandidates`

HandleRecipeCandidates: GET /api/instructor/lab-authoring/recipes/{id}/candidates?kind=fault
— the blocks of one kind the builder wizard can add, with compatibility.

### `func (Handler) HandleTicketDraft`

HandleTicketDraft: POST /api/instructor/lab-authoring/recipes/{id}/ticket-draft
{"persona": "..."} — AI-drafted ticket, cached per (recipe hash, persona).

## literal.go

### `func RenderLiteral`

Language-aware literal rendering: the ONLY way a recipe parameter may enter
generated source (docs/debug-labs.md §B7). The renderer (phase 1c-ii) must
call RenderLiteral with the literal type the target `value` slot declares
(labblock.SlotDecl.Literal), and paste the returned text verbatim; it must
never interpolate a param into source any other way. The output of every
function here is a complete, self-delimited literal token: strings come back
already quoted, so an attacker-controlled value can never terminate the
literal or start new code.

RenderLiteral formats v as a source literal of type lit.

	python_str    'single-quoted' with Python repr escaping (\\ \' \n \r \t,
	              \xNN for other control chars, \uNNNN/\UNNNNNNNN for
	              non-printable code points; printable Unicode kept)
	python_int    decimal integer
	python_float  finite float, always with '.' or exponent
	python_bool   True | False
	json          compact JSON (HTML-safe: < > & U+2028 U+2029 escaped)
	js_string     "double-quoted" JS string; < > & and every non-printable or
	              non-ASCII-control code point escaped as \uNNNN, so the token
	              is also safe inside an inline <script>
	js_number     finite number
	js_bool       true | false

### `func PythonRepr`

PythonRepr renders s like Python's repr() but always single-quoted.

### `func JSString`

JSString renders s as a double-quoted JavaScript string literal that is safe
in a .js file and inside an inline <script>.

'`' and '$' keep the token inert if it is ever re-embedded in a template literal.

### `func JSONLiteral`

JSONLiteral renders v as compact, HTML-safe JSON (encoding/json escapes
< > & U+2028 U+2029 by default).

## manifest.go

### `func AllBlockKinds`

AllBlockKinds is the union of every registered lab kind's BlockKinds() and
the shared kinds (preset). Block kinds are validated in Go, never by a DB
enum, so a new lab kind adds its own without a migration.

### `func KindAllows`

KindAllows reports whether a recipe of labKind may contain blocks of
blockKind.

### `func IsTextKind`

IsTextKind reports whether blockKind may be authored by an org instructor.

### `func sectionCount`

sectionCount returns how many kind sections m carries and whether the one
named after m.Kind is among them.

### `func ValidateManifest`

ValidateManifest checks one block manifest structurally: identity fields,
enum-like fields, capability tokens, the params schema (incl. string-param
use rules and randomize), and the kind section. It does not check the
payload directory (see sync.go) or cross-block rules (see Validate).

a conflict names a capability token or another block's key.

## params.go

### `const maxTextParamLen, maxLiteralParamLen, maxRangeAxisValues`

Parameter rules (docs/debug-labs.md §B1, §B7).

A block's `params` is a JSON Schema object. On top of standard JSON Schema
the engine enforces:

  - every property has a scalar type (string|integer|number|boolean); check
    blocks may additionally declare array/object properties (probe configuration);
  - a string property declares how it may be used via `x-mf-use`:
    "text" (markdown/ticket only, never reaches code, maxLength <= 2000) or
    "literal:<type>" (may be pasted into a `value` slot; maxLength <= 200;
    <type> is one of the labblock.Lit* constants). Nothing else may put a
    string param into source;
  - `randomize` is {choices:[...]} or {range:{min,max,step}} (numeric only);
    every choice/endpoint must itself satisfy the property schema;
  - the recipe may not supply keys the schema does not declare.

maxRangeAxisValues bounds how many values a numeric range contributes
to one variant axis (evenly spaced, endpoints included).

### `var stringLiterals`

stringLiterals are the literal types a string param may declare.

### `var schemaCache`

schemaCache caches compiled schemas by the sha256 of their canonical JSON:
manifests are immutable per version, so the cache never goes stale.

### `func normalize`

string -> *jsonschema.Schema

normalize round-trips v through JSON so every number becomes json.Number and
every map/slice is a plain any-tree (the input shape jsonschema requires and
the canonical-hash step wants).

### `func schemaErrors`

schemaErrors flattens a jsonschema validation failure into "path: message" lines.

### `func properties`

properties returns the schema's declared property schemas.

### `func paramUse`

paramUse parses `x-mf-use`: ("text", "") or ("literal", "<lit>"); ("", "") if absent/invalid.

### `func validateParamsSchema`

validateParamsSchema checks a manifest's params schema at sync/authoring time.

A check block's params are a grader probe's JSON configuration (steps,
expectations, SQL lists): structured values are allowed there. They
only ever reach grader.json read by the root-owned probe library,
never source code, so the string-use rules below do not apply.

### `func (randomize) values`

values enumerates the axis values: the choices verbatim, or the range
discretised by step (evenly thinned to maxRangeAxisValues, endpoints kept).

### `func validateRandomize`

validateRandomize returns problem descriptions (without prefix).

### `func effectiveParams`

effectiveParams returns defaults <- preset values <- explicit params, with
every number normalised to json.Number. Unknown preset keys are ignored
here (validateParams rejects the merged object).

### `func validateParamValues`

validateParamValues validates effective params against the block's schema
and rejects keys the schema does not declare.

### `type axis`

axis is one variant dimension: a parameter of a block with `randomize` that
the recipe leaves unpinned.

### `func paramAxes`

reported by validateParamsSchema at sync time

## params_test.go

### `func TestCheckBlockParams_ArrayAndObjectPropertiesAccepted`

Regression (2026-09-30): check blocks configure grader probes with
structured params, but the schema validator rejected array/object
properties as "not a scalar type". Both the schema and concrete values
must be accepted.

## repo.go

### `type Repo`

Repo is the lab-authoring persistence layer (lab_blocks, lab_block_versions,
lab_recipes, lab_ai_drafts). Every query that returns block or recipe data
takes the caller's orgID and scopes by it: platform blocks (org_id NULL) are
visible to everyone, org blocks and recipes only to their org.

### `func NewRepo`

NewRepo returns a Repo over pool.

### `const pgUniqueViolation, pgForeignKeyViolation, semverOrder`

semverOrder sorts a lab_block_versions row by its semantic version.

### `type BlockSummary`

─── blocks ─────────────────────────────────────────────────────────────────

BlockSummary is one library row: a block and its newest non-yanked version.

OrgOwned is true for blocks the caller's org authored (editable text
blocks); false for platform-shipped blocks.

### `type BlockFilter`

BlockFilter narrows ListBlocks.

### `func (Repo) ListBlocks`

ListBlocks lists the blocks visible to orgID, each with its newest
non-yanked version (blocks whose every version is yanked are omitted).

### `type BlockVersionInfo`

BlockVersionInfo is one version row in a block's detail view.

RecipeCount is how many of the caller's org's recipes pin this
version; LabCount how many published labs were built from it.

### `type BlockDetail`

BlockDetail is a block with its full version history, newest first.

### `func (Repo) GetBlock`

GetBlock returns a block visible to orgID with all of its versions, or
ErrBlockNotFound.

### `func (Repo) ResolveVersions`

ResolveVersions loads block versions by id as ResolvedBlock templates,
restricted to blocks visible to orgID (platform + own org). Ids that do not
exist or belong to another org are simply absent from the result.

### `type VersionRef`

VersionRef is a lightweight (version id, semver, changelog) tuple.

### `func (Repo) LiveVersions`

LiveVersions returns every non-yanked version of the given blocks.

### `func (Repo) CreateTextBlock`

CreateTextBlock inserts an org-owned block and its first version in one
transaction. Returns ErrBlockKeyTaken if the org already has that key.

### `func (Repo) AddTextVersion`

AddTextVersion appends an immutable version to an org-owned text block.
ErrBlockNotFound if the block is not the org's; ErrVersionImmutable if the
version string already exists; ErrNoChange if the content equals an
existing version.

### `func (Repo) LatestManifest`

LatestManifest returns the newest version's manifest of an org-owned block
(used to default the next version number on edit).

### `func (Repo) DeleteTextBlock`

DeleteTextBlock removes an org-owned block and its versions, unless a
recipe pins one of its versions or a build used it (ErrBlockInUse).

### `type AffectedLab`

AffectedLab is a published lab built from a given block version.

### `func (Repo) YankVersion`

YankVersion marks a block version yanked (new builds refuse it) and returns
the published labs that were built from it. Live labs are never touched.
ErrBlockNotFound if the version does not exist; ErrAlreadyYanked if it was
yanked before.

### `func (Repo) AffectedLabs`

AffectedLabs lists the published labs built from a block version (any org).

### `type Recipe`

─── recipes ────────────────────────────────────────────────────────────────

Recipe is a lab_recipes row.

IsPlatform marks a recipe shipped as course content: CI verifies it and
deploys import it (labbuild.ImportLabset); it is never built in the app.

LatestBuild is the recipe's newest build (any hash); set by the list and
detail reads only.

UpdatesAvailable counts pinned blocks with a newer (or, when yanked, a
replacement) version; YankedBlocks counts pinned yanked versions. Set by
Service.ListRecipes and GetRecipeView.

### `type BuildRef`

BuildRef is a build's identity and status, for recipe lists and the wizard.

### `func (Repo) CreateRecipe`

CreateRecipe inserts a recipe.

### `func (Repo) GetRecipe`

GetRecipe returns the org's recipe or ErrRecipeNotFound.

### `func (Repo) AttachLatestBuilds`

AttachLatestBuilds sets LatestBuild on each recipe (one query).

### `func (Repo) ListRecipes`

ListRecipes lists the org's recipes, newest first.

### `func (Repo) UpdateRecipe`

UpdateRecipe replaces title/spec/placement if the stored revision equals
expectedRevision, bumping it. ErrRecipeNotFound / ErrRevisionConflict.

### `func (Repo) DeleteRecipe`

DeleteRecipe removes the org's recipe; ErrRecipeInUse when a published lab
still hangs off one of its builds.

### `func (Repo) GetDraft`

─── AI draft cache ─────────────────────────────────────────────────────────

GetDraft returns the cached draft response for cacheKey, or ("", false).

### `func (Repo) PutDraft`

PutDraft stores a draft (first writer wins) and returns the winning response.

### `type PayloadRef`

PayloadRef locates a block version's payload in the private store.

### `func (Repo) PayloadRefs`

PayloadRefs returns the payload key and sha256 of each given block version
(text-only versions are absent from the result).

## routes.go

### `const PermCompose, PermManageBlocks`

Permission codes (migration 047_lab_authoring_permissions.sql; mirrored in
frontend/lib/auth/permission-codes.ts). docs/debug-labs.md B7 names them
debuglabs.*; the generic names apply because composition is kind-agnostic.

### `func New`

New wires the lab-authoring dependency graph. aiProvider may be a no-op
provider; ticket drafting then reports ai_unavailable.

### `func (Handler) Service`

Service exposes the application service to the build/publish phase.

### `func (Handler) RegisterRoutes`

RegisterRoutes mounts the authoring API. The caller applies RequireAuth and
RequireCSRF first; org scoping is enforced inside every query.

## service.go

### `type Service`

Service is the lab-authoring application layer: it joins the repo to the
kind-agnostic engine (Analyze) and enforces the trust boundary on input.

### `func NewService`

NewService builds a Service. draft may be nil (ticket drafting then reports
ErrAIUnavailable).

### `func (Service) Repo`

Repo exposes the persistence layer to the build/publish phase.

### `type RecipeInput`

─── recipes ────────────────────────────────────────────────────────────────

RecipeInput is the writable part of a recipe.

Revision is required on update: the revision the client last saw.

### `func (Service) checkInput`

checkInput validates a recipe write: shape limits, registered lab kind, and
that every referenced block version is visible to the org (a foreign org's
block is reported as not found) and not newly pinned while yanked.

### `func (Service) CreateRecipe`

CreateRecipe saves a new recipe. Work-in-progress compositions are allowed
(validation runs separately, on every wizard step); only structurally
unacceptable input is refused.

### `func (Service) UpdateRecipe`

UpdateRecipe saves a recipe under optimistic concurrency (in.Revision).

### `func (Service) Resolve`

Resolve loads the recipe's pinned blocks and builds the engine model. The
returned issues cover refs that could not be resolved.

### `func (Service) Validate`

Validate runs the composition validator over a stored recipe. No side effects.

### `type BlockRefView`

BlockRefView describes one pinned block for the recipe GET response.

### `type UpdateAvailable`

UpdateAvailable says a pinned block should move to another version. Usually
a newer non-yanked version exists; when the pinned version was yanked it is
the newest non-yanked one even if older (a roll-back). Taking it means a new
recipe revision -> build -> verify -> republish.

### `type RecipeView`

RecipeView is the recipe GET payload.

### `func blockViews`

blockViews describes the blocks a spec pins (refs that cannot be resolved
are skipped; the validator reports them).

### `func (Service) updatesFor`

updatesFor computes the available updates of several recipes' pinned blocks
with a single query for the live versions. The result is parallel to groups.

### `func (Service) GetRecipeView`

GetRecipeView returns the recipe, its pinned blocks, and available updates.

### `func (Service) ListRecipes`

ListRecipes lists the org's recipes with their latest build and the number
of pending block updates / yanked pins (the list's "update available" badge).

### `func (Service) attachState`

attachState fills each recipe's latest build, update count and yanked count.

### `var slugRe, poolNameRe`

─── text blocks ────────────────────────────────────────────────────────────

### `func prepareTextManifest`

prepareTextManifest enforces the trust boundary for org-authored blocks:
only the text kinds, only markdown/params content, nothing executable
(no params schema, capability tokens or budgets), then structural validation.

### `func (Service) CreateTextBlock`

CreateTextBlock creates an org-owned text block with its first version.

### `func (Service) UpdateTextBlock`

UpdateTextBlock adds a new immutable version to an org-owned text block. The
version defaults to the previous one's patch bump; an existing version string
is refused (ErrVersionImmutable).

identity is fixed across versions

### `func (Service) DeleteTextBlock`

DeleteTextBlock removes an unused org-owned text block.

## sync.go

### `const ManifestFileName`

Block sync (repo -> DB), docs/debug-labs.md §B4. Platform code blocks live in
content/lab-blocks/**/block.yaml. LoadBlockTree parses + validates them,
PackDir builds a deterministic content hash and tar.gz payload, and
RenderSyncSQL emits the idempotent SQL fixture `coursegen blocks sync`
writes (it emits SQL, the seed script applies it). Payloads are uploaded to the private store before the SQL is applied.

ManifestFileName is the file that marks a directory as a block.

### `type LoadedBlock`

LoadedBlock is one block directory ready to sync.

ContentHash is sha256 over the sorted (path, file sha256) list of the
whole directory with line endings normalised - the block version's
stored identity.

Payload is the deterministic tar.gz of the directory; nil for a
text-only block (block.yaml is the only file).

### `func normalizeContent`

normalizeContent converts CRLF to LF in text files (no NUL byte) so a
Windows checkout hashes and packs identically to Linux CI.

### `func PackDir`

PackDir reads dir (recursively, in sorted path order, forward-slash
relative paths) and returns its content hash and, when the block ships more
than block.yaml, a deterministic tar.gz (zero mtimes, uid/gid, no names;
mode 0644, or 0755 for files with a shebang line).

level is valid; error impossible

### `func LoadBlockTree`

LoadBlockTree walks root for block.yaml files, parses and validates each
manifest, checks that a version's ids are unique across the tree, and
returns the blocks sorted by (key, version). All problems are collected
into one error so an author sees every mistake in one run.

### `func PlatformBlockID`

PlatformBlockID is the deterministic lab_blocks.id of a platform block
(UUIDv5 over the block key, same namespace as the content pipeline).

### `func PlatformVersionID`

PlatformVersionID is the deterministic lab_block_versions.id of a platform
block version.

### `func UploadPayloads`

UploadPayloads stores every block payload in the private bundle store
(content-addressed, idempotent), before the SQL that references the keys is
applied.

### `func RenderSyncSQL`

RenderSyncSQL renders the idempotent fixture for blocks: per block an
upsert of lab_blocks (org_id NULL) guarded against a changed kind/stack, and
per version an immutability check (same version with a different content
hash raises an exception: bump the version) followed by an insert that is a
no-op when the version already exists with the same hash. Version rows are
never updated. Runs in one transaction.

### `func sqlQuote`

sqlQuote renders s as a standard single-quoted SQL string literal.

## tokens.go

### `var tokenKinds`

Capability tokens (docs/debug-labs.md §B1): "<kind>:<name>" with kind one of
slot, cap, data, svc, env. A data token may carry a numeric predicate
(data:rows>=5000); a `>=` requirement is satisfied by any provided `>=`/`=`
bound of the same name that is at least as large.

### `func validToken`

validToken reports whether s is a well-formed capability token.

### `func providedTokens`

providedTokens is every token b provides: its declared provides plus the
ones implied by its kind section (an app's slots and services, a data
block's row count, a stub's process).

### `func tokenSatisfied`

tokenSatisfied reports whether req is met by any token in provided.

### `func checkCapabilities`

checkCapabilities implements rules 2 and 5 over one concrete block set:
every `requires` is met by the union of the other blocks' provides, and no
block's `conflicts` entry matches another block's key or provided token.

## validate.go

### `const MaxSetupSeconds, MaxWorkspaceBytes, MaxGraderBytes, ...`

Budget limits (rule 7, docs/debug-labs.md §B2). They are properties of the
build pipeline (sandbox setup time and bundle sizes the runtime tolerates),
not tenant settings, so they live here as named constants.

maxDifficultyGap is the widest difficulty spread a fault pool may have.

### `type Analysis`

Analysis is the full, side-effect-free result of validating a recipe.

Valid is true when no issue has error severity.

RecipeHash is sha256 of the canonical resolved spec ("" if the recipe
could not be resolved far enough to hash).

DerivedDifficulty is what the lab kind derives (rule 8); Difficulty is
the effective value (the author's override when set).

VariantCount is how many variants a build would materialise (<= 8);
VariantTotal is the full product before capping.

Budget is the worst-case estimated resource use across pool choices.

### `type issueSet`

issueSet collects issues de-duplicated by (code, block, message) - the same
finding is reported once even when several pool combinations trigger it.

### `func Analyze`

Analyze validates r and computes its hash, difficulty, variant count and
budget. Order of checks: block-level (yank, org scope, kind allowed,
section present) -> parameters -> pools -> per pool combination: stack and
app range (1), capabilities (2), conflicts (5), budgets (7), then the lab
kind's own rules (3, 4, 6 and difficulty 8 for debug).

### `func resolveParams`

resolveParams fills each block's effective params (defaults <- matching
preset <- explicit) and validates them against the block's JSON Schema.

### `func poolIssues`

poolIssues checks fault pools (docs/debug-labs.md §B6): >= 2 members, all of
one kind and category, difficulty within +-1.

### `func stackIssues`

stackIssues implements rule 1: every block's stack equals the app's stack or
"any", and the app's version satisfies the recipe's app range.

### `func budgetIssues`

budgetIssues implements rule 7.

### `func BuildRecipe`

BuildRecipe joins a spec's block refs to their stored versions. versions is
keyed by block_version_id and must contain only rows the caller's org may
see (platform + own-org); a ref with no row becomes a block_not_found issue,
which also covers another org's block (its existence is never revealed).

The recipe's chain replaces the manifest's, on private copies
(the resolved manifest is shared with other recipes).

## variants.go

### `const MaxVariants, maxPoolCombos, DefaultVariantKey`

MaxVariants caps how many variants one build materialises and verifies
(docs/debug-labs.md §B6).

maxPoolCombos bounds the fault-pool cross product the validator checks
exhaustively.

DefaultVariantKey names the single variant of a recipe with no axes.

### `type Variant`

Variant is one materialised member of a recipe's variant product: which
pool member is active for each pool, and the value of every unpinned
randomizable parameter.

Key is deterministic: "default" for an axis-free recipe, else "v" +
the first 10 hex chars of sha256(canonical Assignment).

Active are the block_version_ids that participate in this variant.

Assignment is {"pools": {pool: block_key}, "params": {"<block_key>.<param>": value}}.

Params overlays, per block key, the axis parameter values chosen for
this variant (on top of the block's effective params).

### `func activeSets`

activeSets expands pools: each returned set holds every unpooled block plus
exactly one member of each pool. Sets are ordered deterministically (pools
by name, members by block key).

### `func EnumerateVariants`

EnumerateVariants returns the recipe's variants (at most MaxVariants) and
the size of the full product before capping. The product spans fault-pool
choices and every unpinned `randomize` parameter of the active blocks; when
it exceeds the cap, MaxVariants members are picked at evenly spaced indices
so the sample is deterministic and spread across every axis. The recipe's
effective params must already be resolved.

saturate; only the sample matters past here

### `func canonicalJSON`

canonicalJSON is the deterministic encoding hashes are computed over: the
value is normalised (numbers to json.Number) and marshalled with sorted map
keys, no HTML escaping variance (encoding/json is stable across runs).

### `func RecipeHash`

RecipeHash is sha256 of the canonical JSON of the resolved recipe: lab kind,
seed, app range, difficulty override, and every block pinned by (key,
version, content_hash) with its role, pool and effective params, ordered by
(role, pool, key). Titles, org and owner are excluded, so identical
compositions hash identically. Effective params must already be resolved
(Analyze does this).

## yank_audit_db_test.go

### `func TestYankVersionIsAudited`

Yanking a block version is audited once; a repeat yank is refused and not audited.
