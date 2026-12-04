# frontend/components/courses/wizard

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## certificate-rule-form.tsx

### `export function CertificateRuleForm({ courseId, initial }: CertificateRuleFormProps) {`

Threshold-based auto-issue is optional and independent of the final test
above — a course can award a certificate purely from completion percent
(paid courses additionally require a completed purchase, checked
server-side). Owns its own save button, same as FinalTestTab, since it's
a separate PUT saved independently of the rest of the wizard.

## final-test-tab.tsx

### `prompt: string;`

mcq

### `languages: string[];`

coding

### `export function FinalTestTab({ courseId, initial, certificateRule }: FinalTestTabProps) {`

Final Test is one-per-course and saved independently of the rest of the
course wizard (its own PUT /api/courses/:id/final-test) — it doesn't need
the multi-action diff-and-save flow the sections/modules tabs use, so this
tab owns its own form state and its own "Save" button.

## info-tab.tsx

### `export function InfoTab({ info, coverFile, onChange, onCoverFile }: InfoTabProps) {`

─── Info tab ───────────────────────────────────────────────────────────────

## structure-tab.tsx

### `interface ModuleRowProps {`

─── Module row ───────────────────────────────────────────────────────────────

### `interface SectionCardProps {`

─── Section card ─────────────────────────────────────────────────────────────

### `interface StructureTabProps {`

─── Structure tab ────────────────────────────────────────────────────────────
