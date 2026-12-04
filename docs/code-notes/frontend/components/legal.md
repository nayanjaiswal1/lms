# frontend/components/legal

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## legal-page.tsx

### `description?: string;`

Replaces the "Last updated" line, e.g. a one-line summary on a page that is not a policy.

### `export function LegalPage({ title, children, description }: LegalPageProps) {`

Shared shell for the standalone public legal pages.
