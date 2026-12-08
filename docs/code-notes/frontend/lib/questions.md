# frontend/lib/questions

Design notes moved out of code comments. Keyed by file and declaration.
Update the entry when you change the code it describes.

## types.ts

### `function formText`

A trimmed text field of a submitted form ("" when missing or a file).

### `const isDue`

Due means the point's review date has passed; a hidden (suppressed) point is never due.

## actions.ts

### `export async function attemptAction`

A score means a self-rated attempt (/attempts); no score means AI grading (/grade).
