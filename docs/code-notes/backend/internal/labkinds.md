# backend/internal/labkinds

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## debug.go

### `const graderScript, graderWriteupReview, modeSymptom, ...`

Grader/mode literals duplicated here rather than imported from labs (which
imports labkinds — importing back would be a cycle) — same
"cmd/labproxy duplicates labs constants" pattern used elsewhere in this
codebase (see internal/labs/credential.go's doc comment). Must stay in
sync with labs.GraderScript/GraderWriteupReview and
labs.DebugGradeMode{Symptom,Regression,StudentTest}.

### `type DebugKind`

DebugKind is the "debug" lab kind (docs/debug-labs.md) — the platform's
first, and so far only, pluggable composition target. A student gets a
small broken Django/FastAPI/React app and debugs it: reproduce, root
cause, fix, prove it, write it up.

### `func (DebugKind) Name`

Name implements Kind.

### `func (DebugKind) BlockKinds`

BlockKinds implements Kind (docs/debug-labs.md Part 2 §B1).

### `func (DebugKind) Tasks`

Tasks implements Kind — the standard 4 tasks every debug scenario
publishes (docs/debug-labs.md §3's table). Completion + section unlock
need symptom+regression; student-test and writeup are optional/points-only.

### `func (DebugKind) CompletionPolicy`

CompletionPolicy implements Kind: the write-up (optional) can only happen
while the session is live, so the session waits for the student's Finish.

### `func (DebugKind) GradeModes`

GradeModes implements Kind.

### `const debugImage, debugFullFixSeeds, debugMaxSetupSeconds`

debugImage is the sandbox image debug builds render and verify in.

debugFullFixSeeds is how many distinct grader seeds the full-fix run
must pass under (catches flaky probes).

debugMaxSetupSeconds bounds the measured sandbox setup time of the broken run.

### `func (DebugKind) VerifyInput`

VerifyInput implements Kind: the renderer records per-issue info in the
variant payload (payload.issue_info).

### `const debugSetupScript`

debugSetupScript runs the workspace's generated .mf/setup.sh. Both runtimes
run it as the lab user (ExecSetup runs as the image user), so
nothing student-writable ever executes privileged.

### `func (DebugKind) SetupScript`

SetupScript implements Kind.

### `func (DebugKind) Image`

Image implements Kind.

### `func (DebugKind) VerifyMatrix`

VerifyMatrix implements Kind (docs/debug-labs.md §B3's verification table):
broken, each chain step, full fix across seeds, the student-test proof on the
fix, and each cheat. Every run goes through the clean-room grader.

### `type debugPayload`

debugPayload is lab_build_variants.payload's shape for lab_kind="debug".

### `func (DebugKind) SessionPayload`

SessionPayload implements Kind — never includes root cause/fix/rubric/
bundles (docs/debug-labs.md §8: GET /sessions/{id} "never root cause, fix,
rubric or bundles").

### `func (DebugKind) Debrief`

Debrief implements Kind — only reached once the session is completed
(enforced by the caller, labs.Service.GetDebrief).

### `func (DebugKind) HintContext`

HintContext implements Kind.

### `func (DebugKind) WriteupFilePath`

WriteupFilePath implements Kind.

### `func (DebugKind) WriteupRubric`

WriteupRubric implements Kind.

## debug_compose.go

### `const codeSlotUnknown, codeReferenceTest, codeCardinality, ...`

Debug-kind composition rules (docs/debug-labs.md Part 2 §B2 rules 3, 4, 6,
8 and the §B7 value-slot trust boundary). The generic engine
(internal/labauthor) has already run stack/capability/conflict/budget/param
checks; everything here is about faults, slots and chains.

Issue codes local to the debug kind.

### `var customCombinesDefault`

customCombinesDefault is what a `custom` (hand-made scenario) block may be
combined with when its manifest does not say otherwise.

### `func (DebugKind) ValidateRecipe`

ValidateRecipe implements Kind.

Cardinality.

### `func debugChains`

debugChains implements rule 4: chain targets exist, modes are valid, chains
are acyclic.

### `func debugSlots`

debugSlots implements rule 3: one fault per slot, except explicit chains;
migration slots are ordered insertion points and exempt.

### `func debugFaultRules`

debugFaultRules covers rule 6 (check + carrier coverage) and the value-slot
trust boundary for one fault.

Every fault ships a reference test in its fix (student-test verification).

Value-slot trust boundary: params only enter source through `value`
slots, and only with a matching literal type.

### `func checkParamSlot`

reported by debugSlots

### `func literalAccepts`

literalAccepts reports whether a param of JSON type paramType (and, for
strings, declared literal paramLit) may be rendered into a slot whose
declared literal type is slotLit.

### `func (DebugKind) DeriveDifficulty`

DeriveDifficulty implements Kind (rule 8): the hardest fault, +1 for a
`masks` chain, +1 for two or more red herrings, clamped to the top level.

### `var DefaultTestGlobs`

DefaultTestGlobs are the fnmatch patterns that identify a student's own test
files when the app does not declare test_globs (mirrors the grader engine).

### `func hasReferenceTest`

hasReferenceTest reports whether any fix file path matches the test globs.

### `func FnMatch`

FnMatch is Python's fnmatch.fnmatchcase: '*' matches any run of characters
including '/', '?' one character, '[seq]' a class.

## debug_render.go

### `const renderSchemaVersion, defaultBaseURLHost, defaultPort, ...`

The debug kind's renderer contract (docs/debug-labs.md Phase 1c-ii). The
pipeline streams one document per variant, built here, to
/opt/mindforge/mf-build in the lab-debug image. Everything that could be a
trust problem is finished on this side: parameters are already formatted as
source literals (labauthor.RenderLiteral) and ticket text is already
substituted, so the renderer only moves text around and never interprets a
parameter.

defaultBrief is used when a recipe has no ticket block.

### `type RenderOverrides`

RenderOverrides is a resolved override set: slot values are final source text.

### `type renderVariant`

Custom is set for a hand-made scenario: mf-build builds the variant from the
block's own workspace/solution/grader tree (scenario.json) instead of app + faults.

### `func (DebugKind) RenderSpec`

RenderSpec implements Kind.

Checks referenced by this fault.

Check blocks no fault references are extra recipe-level regression checks.

Ticket, hints, rubric.

### `func orderFaults`

orderFaults returns faults in chain order: a fault comes after the one it
chains after; ties break by block key so the order is deterministic.

cycle: validation rejects these; keep the loop finite

### `func resolveOverrides`

resolveOverrides pre-renders a fault's override set: `{{params.x}}` tokens in
slot values become source literals typed by the slot's declared literal.

### `func resolveParamRef`

resolveParamRef turns a check-ref param of the exact form "{{params.x}}" into
the fault's typed param value; every other value passes through unchanged.

### `func substituteText`

substituteText fills `{{symptom.x}}` (from symptom) and `{{params.x}}` (from
params) in Markdown text. `{{captured.*}}` placeholders are kept for the
verification step; anything else unresolved is an error.

### `func renderTicket`

renderTicket builds the final TICKET.md text (captured placeholders intact).

earlier faults win on a name clash

A symptom var may itself reference params.

### `func mergeHints`

mergeHints returns the hint ladder: a hints block wins; otherwise the faults'
own ladders merged level by level ("Issue N: ..." when there are several).

### `func renderCustom`

renderCustom is the render spec of a hand-made scenario (`custom` block): the
block carries the whole scenario under custom.root (see mf-build custom.py);
only the ticket, hints and rubric blocks of the recipe are merged in.

## kind.go

### `package`

Package labkinds is the pluggable "lab kind" registry — the seam that
keeps the core labs package generic as the platform grows more than one
composed lab type ("debug" first; "learn"/build-a-feature and others
later, per the architecture note in docs/debug-labs.md).

lab_definitions.lab_type (a closed, DB-enumerated set — see migration 045)
is the RUNTIME/WORKSPACE shape: it drives container image/profile
selection and which frontend workspace component renders. lab_recipes.
lab_kind is the open-ended AUTHORING-PLUGIN identity a Kind implementation
here answers to. For v1 there is a 1:1 mapping (lab_kind="debug" always
runs on lab_type="debug"), but the two are independent by design: nothing
stops a future lab_kind reusing the "debug" IDE workspace shape with
different composition rules, or a new lab_type existing with no composed
lab_kind behind it (every non-debug lab today).

The core labs package (backend/internal/labs) never special-cases "debug"
— everywhere it needs kind-specific behavior (which task templates a build
publishes, what the session's workspace block looks like, how the debrief
is built, which rubric backs a writeup_review task), it does exactly one
thing: labkinds.Get(lab.LabType), then calls through the Kind interface.
Adding a second kind means adding one file here (a Kind implementation
that self-registers via init()) and one CHECK-constraint value on
lab_type if it needs a genuinely new workspace shape — nothing in labs
itself changes.

### `const DefaultHintPenaltyPct`

DefaultHintPenaltyPct is the per-hint score penalty (percent of the task's
points) a debug lab gets unless its authoring says otherwise. The single
source for the content generator, labbuild publish and migration 003.

### `type TaskTemplate`

TaskTemplate is one task a lab kind's build publishes into lab_tasks/
lab_task_version_items.

Key is a stable, kind-scoped slug (e.g. "symptom") — never a database
id; the builder (a later phase) uses it to generate deterministic task
ids the same way coursegen derives content ids elsewhere.

Grader is "script" (dispatches through the generic exec-based grader —
see VariantView/GradeModes) or "writeup_review" (dispatches through the
generic AI-rubric review flow — see WriteupFilePath/WriteupRubric).

Mode is the grade.sh mode this task runs, e.g. "symptom" — only
meaningful when Grader == "script". Must be one of GradeModes().

### `type VerifyIssue`

VerifyIssue describes one authored problem ("issue": for debug, one fault)
of a built recipe, in chain order, so a kind can plan its verification.

Label is a short human name for reports (never shown to students).

Masked is true when this issue only surfaces once an earlier one is fixed.

Cheats are the names of this issue's cheat overlays.

### `type VerifyInput`

VerifyInput is what a kind needs to plan a build's verification runs.

Seeds is how many distinct grader seeds the full-fix run must pass.

### `const OverlayNone`

Overlay selectors: which editable overlay a verification run applies on top
of the pristine (broken) workspace. The renderer emits one overlay tarball
per selector. OverlayNone grades the broken workspace as-is.

### `func OverlayFix`

OverlayFix selects the reference fix of the first n issues, in chain order
(n == len(issues) is the full fix).

### `func OverlayCheat`

OverlayCheat selects cheat cheat of issue issue (0-based).

### `func IssueCheckPrefix`

IssueCheckPrefix is the check-name prefix the renderer gives every check of
issue i when a recipe has several issues, so verification can attribute
grader results to issues without seeing which fault they belong to.

### `func IssueOfCheck`

IssueOfCheck returns the 0-based issue a check name belongs to ("Issue 2: x"
-> 1). Unprefixed names belong to issue 0 (single-issue recipes).

### `type VerifyRun`

VerifyRun is one entry in a lab kind's build-verification matrix — a
grading run the build pipeline executes (through the same clean-room grader
students use) before a build may be marked verified.

Overlay is the editable overlay applied for the run (see OverlayNone,
OverlayFix, OverlayCheat).

Modes are the grade modes executed, in order.

Seeds is how many distinct grader seeds the run repeats under (0 = 1).

ExpectTasksPass/Fail are task keys (Kind.Tasks()): pass = every check of
the task passes; fail = at least one check fails.

ExpectAnyRequiredFail is satisfied when at least one non-optional task
fails (cheats: a cheat must not earn completion).

ExpectIssuesPass/Fail are 0-based issue indices: every check of a passing
issue passes; a failing issue has at least one failing check.

MaxSetupSeconds bounds the measured sandbox setup time (0 = unchecked).

Capture marks the run whose app output feeds {{captured.*}} placeholders.

### `type RenderInput`

RenderInput is everything a kind needs to turn one variant of a recipe into
the JSON its in-sandbox renderer consumes.

VariantKey/Seed identify the variant; ActiveIDs are the block_version_ids
active in it (pool members not picked are absent).

AxisParams overlays, per block key, the variant's randomized param values.

BlockDirs maps block_version_id to the directory the block payload is
unpacked under in the renderer's input tar.

ReadFile returns a file from a block's (already downloaded and verified)
payload, by block_version_id and payload-relative path.

Literal renders a parameter as a source literal of the given literal
type (labauthor.RenderLiteral) - the only sanctioned way a param enters code.

### `type VariantView`

VariantView is the generic projection of one lab_build_variants row a Kind
implementation is handed — everything the core labs package already knows
how to seed/grade/report without any kind-specific knowledge, plus the
kind-specific Payload it alone knows how to interpret.

WorkspaceBundle/GraderBundle are the raw tar.gz bytes downloaded from
the private bundle store (backend/internal/storage.PrivateStore) —
never serialized, never handed to a student-facing response.

ProtectedManifest is {path: sha256} — files the grader's clean-room
copy step must never pull from the student's container (see
labs.GradeInCleanRoom).

Payload is the kind-specific artifact JSON (for "debug":
{root_cause_md, fix_diff, rubric, hint_ladder, baseline_commit}) — a
new lab kind defines its own shape here without a migration.

### `type HintContext`

HintContext is the ground truth a kind gives the hint prompt (never shown
to the student verbatim).

GroundTruth is the authored root cause / expected diagnosis.

Ladder is the authored hint ladder (index 0 = level 1, static & free).

ReferenceFix is the reference solution diff, used ONLY by the leak
filter to reject AI output that reproduces its added lines.

BaselineRef is a git ref/commit in the workspace; the student's diff
against it is fed to the prompt. "" = no diff context.

### `type CompletionPolicy`

CompletionPolicy says when a session of a lab kind becomes 'completed'.

### `const CompleteOnRequiredPass, CompleteOnFinish`

CompleteOnRequiredPass completes the session the moment the last
required task passes (every hand-authored lab type; the default).

CompleteOnFinish credits the course module when the required tasks
pass but keeps the session active — so optional tasks (e.g. a write-up)
can still be done — until the student finishes (POST /end) or the
deadline closes it, both as 'completed' once required tasks passed.

### `type Kind`

Kind is one pluggable lab authoring/runtime behavior. See this package's
doc comment for the lab_type/lab_kind distinction.

Name is the lab_type this Kind handles — the registry key.

BlockKinds lists the lab_blocks.kind values this kind's builder
accepts when composing a recipe.

Tasks returns the standard task set a build of this kind publishes.

CompletionPolicy says when a session of this kind completes.

GradeModes lists the modes grade.sh accepts for this kind, in the
order grade.sh's own usage output should list them.

VerifyMatrix plans the build-verification runs the pipeline must
execute before a build can be marked verified.

VerifyInput describes a built variant (from its stored payload) to the
verification planner: how many issues, which are masked, which cheats.

SetupScript is the lab_definitions.setup_script published labs of this
kind run (as the image user, via ExecSetup) right after the pristine workspace is
seeded: it must prepare the dev environment the way the grader does.

Image is the sandbox image builds render and verify in (the same image
students' labs of this kind run).

RenderSpec builds the renderer's per-variant input document. It is
opaque to the pipeline, which streams it to the in-sandbox renderer.

ValidateRecipe runs this kind's composition rules over one concrete
recipe (pools already collapsed to a single member each, params
resolved). The engine (internal/labauthor) has already applied the
generic rules - stack, capability satisfaction, conflicts, budgets,
org scoping, parameter schemas - so implementations add only what is
specific to the kind (for debug: fault slot exclusivity, chains,
check/carrier coverage, value-slot literal safety). pv validates
parameter maps against a block's JSON Schema.

DeriveDifficulty returns the difficulty (one of labblock.Difficulties)
this kind derives for the recipe, or "" if it cannot derive one.

SessionPayload builds the student-safe workspace block for GET
/api/labs/sessions/{id} (e.g. debug's "debug": {brief, ide_port,
app_ports}) from a variant. Never includes root cause/fix/rubric/
bundles.

Debrief builds the post-completion debrief payload — root cause,
reference fix, etc. Only ever called once the session is completed.

HintContext extracts the hint-prompt ground truth from a variant.

WriteupFilePath is the in-workspace file a writeup_review task grades
(e.g. "INCIDENT.md"); "" if this kind has no writeup_review task.

WriteupRubric extracts this kind's rubric (key points to credit,
misconceptions to watch for) from a variant's payload, for the
writeup-review AI prompt and scoring.

## registry.go

### `type Registry`

Registry maps a lab_type string to the Kind implementation handling it.
Safe for concurrent use — Register only ever runs from package init()s at
process startup, but Get is called on every lab-kind session request.

### `func NewRegistry`

NewRegistry returns an empty Registry. Exported for tests that want an
isolated registry rather than mutating the process-wide Default.

### `func (Registry) Register`

Register adds k, keyed by k.Name(). A later call with the same name
overwrites the earlier one — there is exactly one Kind per lab_type.

### `func (Registry) Get`

Get returns the Kind registered for name, if any.

### `func (Registry) All`

All returns every registered Kind, ordered by name.

### `var Default`

Default is the process-wide registry every Kind implementation
self-registers into via an init() in its own file (see debug.go) — adding
a new lab kind needs no wiring in main.go beyond importing the package
(already imported transitively through labs) for that init() side effect.

### `func Register`

Register adds k to Default.

### `func Get`

Get looks up name in Default.
