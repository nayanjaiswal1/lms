# frontend/components/labs/builder

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## axis-control.tsx

### `pinned: unknown;`

The pinned value, or undefined when the parameter varies.

### `export function AxisControl({ recipe, versionId, name, values, pinned }: AxisControlPro...`

Pins a randomizable parameter to one value, or lets it vary across variants.

## block-library-filters.tsx

### `export function BlockLibraryFilters() {`

Kind / stack filters for the block library, stored in the URL (the server re-fetches).

## block-step.tsx

### `valid: boolean;`

Whether the composition is buildable (gates AI ticket drafting).

### `function rank(c: Candidate): number {`

Selected first, then suggested, then compatible, then the greyed-out rest.

## build-report.tsx

### `export function BuildReport({ build }: BuildReportProps) {`

The live verification matrix of a build, per variant, plus each variant's final ticket.

## build-run-row.tsx

### `export function BuildRunRow({ run }: BuildRunRowProps) {`

One verification run: expectations, failures and the grader's stderr tail.

## build-step.tsx

### `export async function BuildStep({ recipe, analysis }: BuildStepProps) {`

Build & verify: start a build of the current composition and follow its matrix live.

## builder-stepper.tsx

### `done: ReadonlySet<string>;`

Keys of steps that already hold what they need.

### `export function BuilderStepper({ recipeId, current, done }: BuilderStepperProps) {`

Horizontal wizard navigation, scrollable on small screens; every step stays reachable.

## candidate-card.tsx

### `replaces: string[];`

Selected blocks this one replaces when added (single-per-kind steps).

### `faults?: FaultPeer[];`

The selected faults of the recipe (fault step only): enables chain and pool controls.

## course-picker.tsx

### `defaultCourseId: string;`

Fallback when the URL has no ?course= (the recipe's target placement).

### `export function CoursePicker({ options, defaultCourseId }: CoursePickerProps) {`

Course choice for publishing; kept in the URL so the server loads that course's sections.

## fault-links.tsx

### `const NONE = "__none";`

Select value meaning "none" (a Radix Select item can't be "").

### `peers: FaultPeer[];`

The other faults in the recipe this one can follow.

### `declaredChain: BlockChain | undefined;`

The chain the block's own manifest declares, if any.

### `export function FaultLinks({ recipe, versionId, peers, declaredChain }: FaultLinksProps) {`

Chain and pool controls of one selected fault (docs/debug-labs.md B2 rule 4, B6).

## param-editor.tsx

### `const UNSET = "__unset";`

Select value meaning "not set" (a Radix Select item can't be "").

### `export function ParamEditor({ recipe, versionId, fields }: ParamEditorProps) {`

Edits one selected block's parameters. Empty = the block default, or a variant axis if randomizable.

## preview-launcher.tsx

### `export function PreviewLauncher({ buildId, variantOptions }: PreviewLauncherProps) {`

Starts an is_test session on a chosen variant of a verified build.

## publish-step.tsx

### `courseParam: string | undefined;`

?course= from the URL (the course picker's state).

### `export async function PublishStep({ recipe, analysis, courseParam }: PublishStepProps) {`

Publish: one transaction on the backend, only for the verified build of the current composition.

## randomize-step.tsx

### `export async function RandomizeStep({ recipe, blocks, analysis }: RandomizeStepProps) {`

Variant axes: every randomizable parameter of the selected blocks (docs/debug-labs.md B6).

## text-block-fields.tsx

### `export function TextBlockFields({ kind, control }: TextBlockFieldsProps) {`

The kind-specific fields of the text block form.

## text-block-form.tsx

### `existing?: { blockId: string; manifest: BlockManifest };`

Set when editing: saving appends a new immutable version of this block.

## ticket-draft-panel.tsx

### `ticketVersionIds: string[];`

The recipe's current ticket block version(s); the new ticket replaces them.

### `canDraft: boolean;`

The server only drafts for a buildable composition (it feeds the faults' symptoms to the model).

### `canSave: boolean;`

Whether the caller may save the result as an org ticket block.

### `export function TicketDraftPanel({ recipe, ticketVersionIds, canDraft, canSave }: Ticke...`

AI ticket drafting (docs/debug-labs.md B4 step 6). The server calls the model once per (composition, persona) and caches it.

## update-list.tsx

### `export function UpdateList({ recipe, updates }: UpdateListProps) {`

Pinned blocks with a newer version, or a replacement for a yanked one. Taking one is a new recipe revision: rebuild, re-verify, republish.

## use-save-spec.ts

### `export function useSaveSpec(recipe: RecipeRef) {`

Saves a recipe spec and re-renders the server page (validation, candidates).

## validation-panel.tsx

### `export function ValidationPanel({ analysis, updates, recipe }: ValidationPanelProps) {`

Compact, collapsible validation summary above every wizard step (docs/debug-labs.md B4).

## yank-version-button.tsx

### `const YankSchema = z.object({ reason: z.string().trim().min(1, "Say why it is being yan...`

Mirrors labauthor maxYankReason.

### `export function YankVersionButton({ blockId, versionId, version }: YankVersionButtonPro...`

Platform super_admin only: blocks new builds from a version. Published labs keep running; the dialog lists them first.
