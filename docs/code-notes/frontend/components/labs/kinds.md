# frontend/components/labs/kinds

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## debrief-registry.ts

### `export interface LabDebriefProps {`

Props every kind debrief section receives on the result page.

### `export const LAB_KIND_DEBRIEFS: Partial<Record<LabType, LabDebriefSection>> = {`

lab_type -> server-rendered debrief section (result page, completed
sessions only). Server-only, so it lives apart from the client workspace
registry. A new kind adds one entry here.

## kind-embed-notice.tsx

### `export function KindEmbedNotice({ sessionId }: KindEmbedNoticeProps) {`

Shown where a kind lab is embedded inline: the IDE workspace needs the full screen.

## workspace-registry.ts

### `export interface LabKindWorkspaceProps {`

Props every kind workspace receives from LabWorkspaceContent.

### `kindBlock: LabKindBlock`

The kind's student-safe block from GET /sessions/:id.

### `resetNonce: number`

Increment after a successful server-side reset; the workspace remounts its state.

### `onReset?: () => void`

Reset affordance for workspaces that replace the host's top bar (mission mode).

### `const LAB_KIND_WORKSPACES: Partial<Record<LabType, ComponentType<LabKindWorkspaceProps>...`

lab_type -> workspace component for lab kinds. A new kind adds one entry
here (plus its block in LabKindBlocks, its debrief in debrief-registry.tsx
and, if it is browsable, its catalog config in lib/labs/kinds/catalog.ts);
LabWorkspaceContent itself does not change.

### `const LAB_KIND_MISSION_WORKSPACES: Partial<Record<LabType, ComponentType<LabKindWorkspa...`

Alternative workspaces a kind offers when its org picks the new UI
(org_settings.labs.debug_ui = "new", resolved server-side into
GET /sessions/:id -> lab_ui). They bring their own top bar.

### `export function pickKindWorkspace(labType: LabType, labUi: DebugUiMode | undefined) {`

The workspace a kind lab renders for the org's UI mode; undefined for non-kind labs.

### `export function usesMissionWorkspace(labType: LabType, labUi: DebugUiMode | undefined) {`

True when the lab renders a mission workspace (which replaces the host's top bar).
