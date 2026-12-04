# frontend/components/tickets

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## create-ticket-dialog.tsx

### `export function CreateTicketDialog() {`

Category and priority are deliberately not asked here — a staff member
triages those after reading the ticket (see TicketPropertiesSelect), not
the reporter guessing from a dropdown before anyone's looked at it.

## support-queue-table.tsx

### `status?: string;`

Active status filter, so further pages stay filtered.

### `basePath: string;`

Queue URL (with its filter) that a row's ?ticket= link is appended to.

## ticket-chat-panel.tsx

### `basePath: string;`

Path to return to (strips the ?ticket= param) when the panel closes.

### `export function TicketChatPanel({ ticket, currentUserId, canManage, basePath }: TicketC...`

A support ticket's thread opens as a floating chat window — the same
corner-panel shell used by "My notes" and "AI Explanation"
(LessonFloatingPanel) — not its own page/route and not a full-height side
drawer, so replying feels like the chatbot widgets already used elsewhere
in the app. Support-ticket-only: mentorship tickets use a full chat page
instead (app/(app)/mentoring/tickets/[ticketId]/chat) since that surface
also carries a breadcrumb and a session-booking CTA.

## ticket-composer.tsx

### `action?: (id: string, body: string) => Promise<ActionResult<unknown>>;`

Defaults to sendTicketMessageAction (support/mentor ticket thread) —
the mentor DM page passes sendConversationMessageAction instead, since a
DM conversation isn't a ticket but shares the exact same reply form.

## ticket-properties-select.tsx

### `export function TicketPropertiesSelect({ ticketId, category, priority }: TicketProperti...`

Staff-only triage control, support tickets only — autosaves on change,
same pattern as TicketStatusSelect. Category and priority always update
together since the backend endpoint takes both at once.

## ticket-status-select.tsx

### `export function TicketStatusSelect({ ticketId, status }: TicketStatusSelectProps) {`

Staff-only status control — support tickets only (mentorship tickets
change status through claim/assign/close/change-request-approval instead,
see backend/internal/tickets service.SetStatus). Autosaves on change (no
separate submit button) since a queue is worked one status flip at a
time, not as a form.

## ticket-thread.tsx

### `export function TicketThread({ messages, currentUserId }: TicketThreadProps) {`

Shared message-bubble list — the support ticket floating panel, the mentor
ticket chat page, and the mentor DM chat page all render the exact same
bubble shape; this is the one implementation all three use.
