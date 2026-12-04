# frontend/app/(standalone)/diary/journal

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const DEFAULT_LIMIT = 365;`

Backend defaults/caps this against entries.DefaultListLimit/MaxListLimit
(internal/entries/models.go) — kept in sync manually, there's no shared
constants source between the two languages for this.

### `getJournalEntries(isTopics ? { limit: MAX_LIMIT } : { category, subcategory, search: q,...`

Topics groups everything into its own tree with its own search, so it
ignores the timeline's category/subcategory/q filters and fetches the
full set (same "graph view wants every node" reasoning as
Handler.GetGraph on the backend) rather than the paginated feed.
