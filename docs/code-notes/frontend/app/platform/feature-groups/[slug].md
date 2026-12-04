# frontend/app/platform/feature-groups/[slug]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## group-features.tsx

### `heldElsewhere: string[];`

Keys other groups also hold: removing one of these does not release it.

### `export function GroupFeatures({ group, available, heldElsewhere }: GroupFeaturesProps) {`

Adds and removes preview features, confirming each since both change who can use them.

## page.tsx

### `<LoadMoreButton`

ponytail: shows at most MEMBER_PAGE.max people; page by next_cursor if a group outgrows that.
