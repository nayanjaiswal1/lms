# backend/internal/labblock

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## issue.go

### `package`

Package labblock is the leaf (import-cycle-free) vocabulary of the lab
authoring engine: the block.yaml manifest types, the structured validation
Issue, the resolved-recipe model and a tiny semver implementation. It is
imported by both internal/labkinds (lab-kind plugins implement
ValidateRecipe over these types) and internal/labauthor (the engine), so it
must not import either. See docs/debug-labs.md Part 2 §B1-B2.

### `type Severity`

Severity of an Issue. Only SeverityError issues make a recipe invalid.

### `type Issue`

Issue is one structured validation finding, shaped for the builder UI to
render per wizard step: Code is stable and machine-readable, Block is the
block key (or "" for a recipe-level finding), Message is human text.

### `func Errf`

Errf builds an error-severity Issue.

### `func Warnf`

Warnf builds a warning-severity Issue.

### `func HasErrors`

HasErrors reports whether any issue is error-severity.

### `const CodeManifestInvalid, CodeUnknownKind, CodeStackMismatch, ...`

Issue codes emitted by the engine (labauthor) and by lab-kind plugins.
Stable: the frontend keys per-step messages off them.

## manifest.go

### `var Stacks, Difficulties`

Known stacks and difficulties. Stacks are Go constants (not a DB CHECK) so a
new lab kind can add one without a migration; difficulty is the platform's
closed 4-level rubric (lab_catalog_meta CHECK).

### `const KindPreset`

KindPreset is the block kind shared by every lab kind (the rest come from
Kind.BlockKinds()): a saved parameter preset for one other block.

### `var TextKinds`

TextKinds are the block kinds an org instructor may author in the UI: pure
markdown/params content that is rendered as text and never executed
(docs/debug-labs.md §B7 trust boundary). Every other kind is repo-only.

### `type Manifest`

Manifest is a parsed block.yaml (docs/debug-labs.md §B1). One kind-specific
section (named after Kind) carries the kind's fields; the ticket/hints/
rubric/preset text kinds carry their content inline in theirs.

Params is a JSON Schema (object) for the block's parameters. A property
may carry `randomize: {choices: [...]}` or `randomize: {range: {min,
max, step}}`, and string properties must declare `x-mf-use` (see
labauthor's param rules).

Budget is this block's contribution to the recipe's setup/size budgets
(rule 7). Zero values contribute nothing.

### `type Budget`

Budget is a block's estimated resource contribution (rule 7).

### `const SlotRegion, SlotValue, SlotFile, ...`

Slot types (docs/debug-labs.md §B2).

### `const LitPythonStr, LitPythonInt, LitPythonFloat, ...`

Literal types a `value` slot / string param may declare. The renderer must
format the value with labauthor.RenderLiteral for that type.

### `type SlotDecl`

SlotDecl is one named slot in an app's slot catalog.

Dir and Scheme are required for migration slots: the workspace
directory holding the app's migrations, and how new ones are numbered
and chained ("django": NNNN_name.py + dependencies on the previous
stem; "alembic": <rev>_name.py + down_revision = current head).

Literal is required for value slots: the literal type the slot's
position in source accepts (e.g. python_bool for `USE_TZ = {{slot}}`).

### `type HistoryCommit`

HistoryCommit is one app history/noise commit. Feature tags the regression
tests that cover the commit (rule 6's carrier coverage).

### `type AppSection`

AppSection is the kind=app payload description.

python | js | fullstack (python backend + js frontend) — picks the literal escaper family

Features lists the feature tags the app's regression suite covers.

Setup are shell commands run in the workspace root (DATABASE_URL and
MF_WORKDIR set) to prepare the app: migrations, static assets. They run
for the student's dev database at session start and inside every grader
mode, so the dev and graded environments are built identically.

ReadinessPath is polled on the first port to decide the app is up
(default "/").

TestGlobs select which changed files count as the student's own tests
for the student-test mode (fnmatch; default tests/*, */test_*.py, test_*.py).

### `type SlotOverride`

SlotOverride sets one slot to inline Value or the contents of File (a path
inside the block dir). Value may reference `{{params.<name>}}` only for
`value` slots (checked by the debug kind). A migration slot takes File only:
the file is inserted as the next migration in the slot's directory.

### `type FileOp`

FileOp adds/replaces one workspace file from a file in the block dir.

### `type Overrides`

Overrides is a set of slot overrides + file ops: the shape of a fault's
inject, fix, carrier, and each cheat. Migrations are slot overrides on
migration-type slots.

### `type Cheat`

Cheat is an override set that must still FAIL grading (verified by the build).

### `type Carrier`

Carrier is the real feature shipped in the fault commit so `git revert`
fails the regression suite. Feature must be tagged in the app's Features.

### `type CommitTemplate`

CommitTemplate describes the fault commit.

e.g. "late" (between the last 2-4 features)

### `const CheckSymptom, CheckRegression`

Check roles.

### `type CheckRef`

CheckRef references a check block by key with fault-specific params.

Label overrides the check block's title in the student-facing check name,
for a probe used for something its generic title does not describe (a
concurrent-invariant probe fired once to check a stored value).

### `func (CheckRef) DisplayTitle`

DisplayTitle is the student-facing name of the check: the ref's own label,
else the block's title.

### `type Symptom`

Symptom is the fault's ticket variables and expected log/trace signature.

traceback | slow_query_log | log_excerpt

### `const ChainMasks, ChainCompounds`

Chain modes.

### `type Chain`

Chain says fault B follows fault After: masks (B's symptom only appears once
A is fixed) or compounds (both visible at once).

### `type RubricDefaults`

RubricDefaults are the write-up rubric key points + misconceptions.

### `type FaultSection`

FaultSection is the kind=fault payload description.

RootCause is the debrief's root-cause explanation (Markdown), shown to
the student only after the session completes.

### `type DataSection`

DataSection is the kind=data description. Rows feeds the automatic
`data:rows>=N` provide.

### `type StubSection`

StubSection is the kind=stub description (a process with a fault API).

### `type EnvSection`

EnvSection is the kind=env description.

### `var ProbeKinds`

Probe kinds (docs/debug-labs.md §B1 check row): P/Q/C/M/L/H/T, plus J (hidden
vitest tests for React labs).

### `type CheckSection`

CheckSection is the kind=check description: a root-owned grader probe.

Entry is reserved: probes are the image's root-owned library selected
by Probe kind; a block only supplies parameters (never probe code).

### `type TicketSection`

TicketSection is the student brief. Exactly one of TemplateMD (inline; org
text blocks) or TemplateFile (repo blocks) is set.

### `type HintsSection`

HintsSection is the 3-level hint ladder.

### `type RubricSection`

RubricSection overrides/extends the fault's default rubric.

### `type PresetSection`

PresetSection is a saved parameter preset for one target block key.

### `type CustomSection`

CustomSection is the hand-made scenario escape hatch.

### `func ParseManifest`

ParseManifest decodes block.yaml strictly: unknown fields are errors, so a
typo'd key cannot silently drop authored content.

### `func (Manifest) CanonicalJSON`

CanonicalJSON is the deterministic JSON encoding of the manifest stored in
lab_block_versions.manifest (map keys sorted by encoding/json).

### `func ManifestFromJSON`

ManifestFromJSON decodes a lab_block_versions.manifest value.

## recipe.go

### `type BlockRef`

BlockRef is one pinned block in a recipe spec (lab_recipes.spec.blocks[]).
A recipe always pins an exact lab_block_versions row: a block update never
changes a recipe until the author takes it.

Role defaults to the block's kind; it exists so a builder step can
label a block (e.g. two faults) without changing its kind.

Pool groups interchangeable blocks: exactly one member of a pool is
picked per variant (a "fault pool", docs/debug-labs.md §B6).

Chain makes this fault follow another fault of the recipe, overriding
any chain its manifest declares (docs/debug-labs.md §B2 rule 4). Only
valid on fault blocks; `after` is the other fault's block key.

Params are the author's explicit parameter values. A randomizable
param that is set here is pinned; one that is absent becomes a
variant axis.

### `type Spec`

Spec is the authored recipe body stored in lab_recipes.spec.

AppRange constrains the app block's version (semver range, e.g. "^1").

Seed makes git-history dates and any seeded randomness deterministic.

DifficultyOverride lets the author override the derived difficulty.

### `type ResolvedBlock`

ResolvedBlock is a BlockRef joined to its stored version row.

manifest id (block_key)

nil = platform-shipped

Params are the effective parameter values: schema defaults, then a
matching preset, then the author's explicit values. Filled by the
engine before kind-specific validation runs.

### `func (ResolvedBlock) Role`

Role returns the block's role in the recipe.

### `type Recipe`

Recipe is a spec whose block refs have been resolved against the block
store. It is what Validate, the hasher and the variant enumerator consume.

### `func (Recipe) ByKind`

ByKind returns the blocks whose manifest kind is kind, in spec order.

### `func (Recipe) ByKey`

ByKey returns the block with manifest id key, or nil.

### `type ParamValidator`

ParamValidator validates a set of explicit parameter values against a
block's JSON Schema (defaults applied, unknown keys rejected). The engine
hands one to lab-kind plugins so they can validate kind-specific parameter
carriers (e.g. a fault's check-ref params) without importing the engine.

## semver.go

### `type Version`

Version is a strict MAJOR.MINOR.PATCH semantic version (no pre-release or
build metadata: block versions are plain releases, and yank handles retraction).

### `func ParseVersion`

ParseVersion parses "1.2.3".

### `func (Version) Compare`

Compare returns -1, 0 or 1.

### `func (Version) BumpPatch`

BumpPatch returns the next patch version.

### `type Range`

Range is a parsed version constraint: "" or "*" (any), "1" / "1.2" (x-range),
"1.2.3" (exact), "^1.2" (compatible: same major, or same minor when major is
0), "~1.2" (same major.minor).

half-open [lo, hi); any=true ignores both

### `func ParseRange`

ParseRange parses a constraint string.

exact

### `func (Range) Contains`

Contains reports whether v satisfies the range.
