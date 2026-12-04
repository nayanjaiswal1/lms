# frontend/lib/public

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `const payload: Record<string, { selected: string[] }> = {};`

Convert {aqId: [optionId, ...]} to {aqId: {selected: [optionId, ...]}}
