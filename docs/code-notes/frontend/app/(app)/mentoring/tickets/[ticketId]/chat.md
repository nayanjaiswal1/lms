# frontend/app/(app)/mentoring/tickets/[ticketId]/chat

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `getBookingConfig().catch(() => null),`

Booking may be off for this org, in which case the CTA simply doesn't
render — a failed config read must not take the chat page down with it.

### `{ticket.assigned_to && currentUser?.id === ticket.assigned_to && (`

Only the assigned mentor schedules from here, and only through the
booking flow — the old ad-hoc dialog wrote a calendar event
directly, skipping availability, the upcoming-session cap, and
credits entirely.
