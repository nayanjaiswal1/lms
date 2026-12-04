# frontend/lib/notifications

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## types.ts

### `type NotificationPriority = "low" | "normal" | "high";`

Mirrors backend/internal/notifications/models.go exactly — verified
directly against that file rather than guessed. Generic, cross-feature
domain (bell icon in the app shell), so these types live outside
lib/projects/ even though GitLab's checkpoint flows are its first caller.

### `export interface ListView {`

GET /api/notifications

### `export interface UnreadCountView {`

GET /api/notifications/unread-count
