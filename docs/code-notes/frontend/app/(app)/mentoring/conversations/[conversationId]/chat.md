# frontend/app/(app)/mentoring/conversations/[conversationId]/chat

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## message-thread.tsx

### `page: Page<DirectMessage>;`

Newest page first, as the API returns it.

### `export function MessageThread({ conversationId, page, currentUserId }: MessageThreadPro...`

The chat reads oldest-to-newest, so the sentinel sits above the bubbles and
 each scroll-up fetch appends an older page to the (newest-first) items.
