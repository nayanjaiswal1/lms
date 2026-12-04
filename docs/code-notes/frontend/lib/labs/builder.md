# frontend/lib/labs/builder

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `export async function saveRecipeSpecAction(`

Saves a new spec under optimistic concurrency (409 when someone else saved first).

### `export async function createTextBlockAction(`

── Org text blocks (ticket / hints / rubric / preset) ───────────────────────

### `export async function updateTextBlockAction(`

Saves a new immutable version of an org text block.

### `export async function draftTicketAction(`

AI ticket draft for the recipe; cached server-side per (composition, persona).

### `const ADMIN_BASE = "/api/admin/lab-authoring/blocks";`

── Yank (platform super_admin) ──────────────────────────────────────────────

## build.ts

### `export function currentVerifiedBuild(recipe: Recipe, analysis: RecipeAnalysis): BuildRe...`

The recipe's latest build if it verified the composition as it is now (the only publishable one).

## library-params.ts

### `export const BLOCKS_ALL = "all";`

Block-library filters (app/(app)/teach/labs/blocks): shared by the
server page and the client filter bar so the URL is the single source of truth.
URL value meaning "no filter".

### `export const BLOCK_KIND_OPTIONS = ["app", "fault", "data", "stub", "env", "check", "tic...`

Mirrors labkinds DebugKind.BlockKinds() + the shared preset kind.

### `export const BLOCK_STACK_OPTIONS = [`

Mirrors labblock.Stacks.

## options.ts

### `export const CHAIN_MODE_OPTIONS: readonly { value: ChainMode; label: string; hint: stri...`

Option sets of the Phase 2 builder controls (docs/debug-labs.md B2/B4/B6).
Mirrors labblock.ChainMasks / ChainCompounds.

### `export const FAULT_POOL_OPTIONS: readonly { value: string; label: string }[] = [`

Fault pools are named here so a recipe can't invent unbounded names; one member of each pool is picked per variant.

### `export const TICKET_PERSONA_OPTIONS: readonly { value: string; label: string }[] = [`

Reporter voices offered for an AI-drafted ticket (the server accepts any <= 60 chars).

### `export const TEXT_BLOCK_KINDS: readonly { kind: TextBlockKind; label: string; descripti...`

Mirrors labblock.TextKinds: the kinds an org may author in the UI.

### `export const HINT_LEVELS = 3;`

Mirrors labauthor hintLadderLen.

## params.ts

### `export type ParamField =`

Block params are a small JSON Schema subset (labauthor/params.go). The
wizard edits each property as a string field; "" means "not set" (the
block's default, or a variant axis when the property is randomizable).

### `export function axisValues(schema: ParamSchema): (string | number | boolean)[] {`

The values a randomizable parameter varies over.

### `export function toFieldString(field: ParamField, value: unknown): string {`

Stored value -> form string.

### `export function fromFieldString(field: ParamField, raw: string): unknown {`

Form string -> stored value (undefined clears it). Throws on invalid input.

## server.ts

### `const BASE = "/api/instructor/lab-authoring";`

Server Component reads for the builder pages (app/(app)/teach/labs).

### `export async function requireLabAuthor(): Promise<string[]> {`

Page guard: the builder is for lab authors only (the API enforces it too).

### `export async function canManageBlocks(): Promise<boolean> {`

Whether the caller may author org text blocks. Mirrors the API gate, which
 requires both compose and manage_blocks.

### `export async function requireBlockManager(): Promise<void> {`

Page guard for the text-block editor.

### `export async function isPlatformAdmin(): Promise<boolean> {`

Only the Platform owner (not staff) may yank block versions and import labsets.

### `export async function getInstructorCourses(): Promise<CoursePickerOption[]> {`

The caller's courses, for the publish placement picker.

## spec.ts

### `export function withBlock(spec: RecipeSpec, versionId: string, replaceVersionIds: reado...`

Pure recipe-spec edits used by the wizard. The server re-validates every
saved spec; these only express the author's intent.
Adds a block; `replaceVersionIds` are removed first (single-per-kind steps).

### `export function withoutBlock(spec: RecipeSpec, versionId: string, blockKey?: string): R...`

Removes a block. Faults chained after it (`blockKey`) are released, since a chain to a missing fault is invalid.

### `export function withPool(spec: RecipeSpec, versionId: string, pool: string | undefined)...`

Puts a fault in a pool (one member is picked per variant), or with `undefined` takes it out.

### `export function withChain(spec: RecipeSpec, versionId: string, chain: BlockChain | unde...`

Chains a fault after another (`undefined` = independent).

### `export function withVersion(spec: RecipeSpec, fromVersionId: string, toVersionId: strin...`

Moves a pinned block to another version of the same block, keeping its role, pool, chain and params.

### `export function withParam(spec: RecipeSpec, versionId: string, name: string, value: unk...`

Sets (or, with `undefined`, clears) one parameter of one block. A cleared
randomizable parameter becomes a variant axis.

## steps.ts

### `type BlockStepMode = "single" | "multi";`

The builder wizard's steps (docs/debug-labs.md B4). Block steps pick blocks
of the listed kinds; "single" allows at most one block per kind.

### `panel?: "ticket-draft";`

Extra panel rendered under the candidates.

### `export function completedSteps(`

Keys of the steps that already hold what they need (shown as done in the stepper).

## text-blocks.ts

### `const MAX_TEMPLATE = 20000;`

Form <-> manifest mapping for org text blocks (labauthor prepareTextManifest).
Every list is edited as one block of text, one entry per line.
Mirrors labauthor maxTemplateLen / maxLadderItem.

### `export function textBlockSchema(kind: TextBlockKind) {`

The schema for one kind: the shared fields plus that kind's required content.

## types.ts

### `export type IssueSeverity = "error" | "warning" | "info";`

Wire types of the lab-authoring API (backend/internal/labauthor,
backend/internal/labbuild). Field names mirror the Go JSON tags.

### `export interface ParamSchema {`

JSON Schema subset used by block params (labauthor/params.go).

### `export interface BlockChain {`

A fault that follows another fault of the recipe (`after` = its block key).

### `chain_after?: string;`

Fault key this fault must be added chained after (it shares a slot with it).

### `export interface TextBlockManifest {`

The writable manifest of an org text block (labblock.Manifest subset).
