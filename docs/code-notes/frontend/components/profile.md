# frontend/components/profile

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## difficulty-solved-chart.tsx

### `const segments = difficulty`

Each arc starts where the ones before it end.

## form-save-footer.tsx

### `export function FormSaveFooter({ label, hint }: Props) {`

Save bar for a form that is the last child of a <SettingsSection>. Bleeds to
the card edges and sticks to the viewport bottom on lg+ so long forms keep
their save button in reach (mobile has the bottom-nav there instead).

## profile-completion.tsx

### `return (`

Native <details>: the checklist stays one tap away without pushing the
forms below the fold on mobile.

## profile-header.tsx

### `const RING_RADIUS = 54`

Ring sits 8px outside the 96px avatar: 112px box, 4px stroke.

## profile-visibility-form.tsx

### `export function ProfileVisibilityForm({ profile }: { profile: Profile }) {`

Public-profile visibility toggles. Lives on Settings → Privacy alongside
data export and account deletion.

## public-profile-card.tsx

### `function CopyButton({ url }: { url: string }) {`

Inline client sub-component — only interactive piece in this file

### `{certificates && certificates.length > 0 && (`

Certificates — each one independently verifiable at its own cert_uuid link

## settings-section.tsx

### `action?: React.ReactNode`

Right-aligned header slot (count, status chip, secondary button).

### `export function SettingsSection({ id, title, description, action, className, children }...`

One section card for every settings surface: heading + description on the
left, optional action on the right, content below. A trailing
<FormSaveFooter> bleeds to the card edges.

## submission-activity-calendar.tsx

### `const labels = monthLabels(weeks)`

Month labels come from lib/profile/activity-calendar.ts. A week takes its
month from its last day (the leading week is padded back to Sunday and can
span two months). A label needs three week columns of room: when the next
month starts sooner, the earlier (partial) month's label is dropped, so the
labels never overlap on a phone.
