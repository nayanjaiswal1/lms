# frontend/app/(app)/groups/[groupId]/tests/[testId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## test-detail-breadcrumb.tsx

### `export function TestDetailBreadcrumb({ groupId, testTitle }: Props) {`

GroupBreadcrumb (rendered by the shared layout) skips this route since it
doesn't have the test's title — this renders the full trail instead, using
the group name from context so no duplicate group fetch is needed.
