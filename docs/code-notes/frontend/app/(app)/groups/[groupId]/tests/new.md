# frontend/app/(app)/groups/[groupId]/tests/new

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## enter-scores-form.tsx

### `const CREATE_NEW_VALUE = "__create_new__";`

Sentinel for "create a new test" — kept distinct from "" so an empty
template_id form value unambiguously means "no template picked yet" while
this value drives the Select's own placeholder state.

### `function todayIsoDate(): string {`

Outside the component so the render stays pure (react-hooks/purity).
