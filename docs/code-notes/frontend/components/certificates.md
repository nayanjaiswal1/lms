# frontend/components/certificates

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## certificate-actions.tsx

### `export function CertificateActions({ certUuid }: Props) {`

Print-to-PDF via the browser's native "Save as PDF" destination — no PDF
library needed, and the print stylesheet below hides this action bar so
the exported/printed page is just the certificate card.
