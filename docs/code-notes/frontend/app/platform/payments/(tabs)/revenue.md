# frontend/app/platform/payments/(tabs)/revenue

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const totals = new Map<string, { gross: number; refunds: number; net: number }>();`

Totals per currency: amounts in different currencies are never added together.
