# frontend/app/(app)/settings/profile

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## actions.ts

### `await apiAction('POST', '/api/profile/me/skills', skill)`

best-effort — partial skill failures don't abort the apply
