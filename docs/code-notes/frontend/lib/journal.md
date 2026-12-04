# frontend/lib/journal

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## tag-color.ts

### `const TAG_SWATCH_CLASSES = [`

Static literal classes (not string-templated) so Tailwind sees every class
at build time — same requirement components/habits/habit-color-picker.tsx
documents for its HABIT_SWATCH_CLASS map. Reuses the existing bg-habit-*
design tokens (global CSS vars, not habits-feature-owned) rather than
adding a new color set just for this.

### `export function journalTagSwatchClass(category: string, subcategory: string): string {`

Deterministic per category+subcategory pair — every entry in the same
"box" (e.g. Backend / Redis) always renders the same dot color, regardless
of list order. Plain string hash, not cryptographic.
