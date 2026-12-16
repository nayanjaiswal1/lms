# frontend/components/learning/days

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## day-card.tsx

### `function ItemRow({ item }: { item: DayItem }) {`

An item with text (`body`, else the `detail` preview) is a `<details>` row: the chevron expands it to the whole text, rendered as markdown with no height limit, followed by an "Open …" link. An item with no text gets no chevron, since there is nothing to expand: the whole row is a link to the item, marked with an open icon.
