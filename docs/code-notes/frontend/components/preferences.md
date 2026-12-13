# frontend/components/preferences

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## appearance-controls.tsx

### `export interface AppearanceDraft extends UiPreferences {`

The account appearance plus the theme, which is saved on this device only.

## appearance-dialog.tsx

### `saved: UiPreferences`

The appearance saved on the account.

### `export function AppearanceDialog({ saved, onSaved }: AppearanceDialogProps) {`

Customise appearance in a dialog, the way an editor's settings do: every
change shows live behind and inside the dialog, Save keeps it, Cancel (or
closing) puts the saved look back, Reset returns the choices to the defaults.

### `const [openedTheme, setOpenedTheme] = useState(DEFAULT_THEME)`

The theme as it was when the dialog opened; it is saved on this device, not the account.

### `}`

closed without saving: put the saved look back

## appearance-panel.tsx

### `saved: UiPreferences`

Appearance saved on the account.

## appearance-sample.tsx

### `export function AppearanceSample({ nav, roomy }: AppearanceSampleProps) {`

What the choices look like. The card is real text and real buttons, so it
follows the live text size, font, line spacing, corners and accent exactly
as the rest of the app does; only the navigation needs a drawing.

## interface-preview.tsx

### `roomy: boolean`

Larger text sizes give the rows more air.

### `export function InterfacePreview({ roomy, nav }: InterfacePreviewProps) {`

A miniature of the app that follows the choices beside it: navigation moves
between the side and the top, density tightens or loosens the rows, and the
accent and theme come for free because it is drawn with the real tokens.

## notifications-panel.tsx

### `const set = (key: string) => (value: boolean) => onChange({ notifications: { ...notific...`

Always sends the whole map: the backend replaces it, and keys the page never shows must survive.

### `<AccessGate feature={FEATURES.REVISION_DIGEST} mode="hide">`

Beta feature: only entitled students see this toggle (mode="hide" renders nothing for anyone else).

## pref-row.tsx

### `labelId: string`

`id` of the control (or its group) this row labels.

### `stacked?: boolean`

Put the control under the text instead of beside it (wide controls such as chip lists).

### `export function PrefRow({ label, description, labelId, stacked, children }: PrefRowProp...`

One setting: name and one-line explanation on the left, its control on the right.

## preferences-workspace.tsx

### `export function PreferencesWorkspace({ saved, ui, timezones }: PreferencesWorkspaceProp...`

Holds the editable copy of the account preferences; every change shows at once and saves in the background.

### `const values = failed ? { ...saved, ...confirmedPreferences() } : edited`

After a failed save the screen goes back to what the server holds.

## save-status.tsx

### `export function SaveStatus() {`

Single place that says whether changes are on the account yet.

## schedule-panel.tsx

### `timezones: readonly string[]`

IANA names, built on the server.

### `const sliderMax = Math.max(GOAL_SLIDER_MAX, goal ?? 0)`

A goal saved above the slider range stays editable instead of being clamped silently.

### `{goal === null || goal === undefined ? (`

No goal shows "Not set" with a button to start one, instead of a slider that looks like a saved 0 h (QA #626).

## segmented-option.tsx

### `value: string | null | undefined`

Active value; null/undefined while none is chosen or it is not known yet.

### `itemWidth?: string`

Equal width for every item so the sliding pill (translateX(i * 100%)) lines up with the active one.
