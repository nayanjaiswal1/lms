# frontend/app/(app)/mentors

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const PERSONAL_ROW = "card-base flex flex-col gap-3 p-4 border-l-4 border-l-primary sm:...`

Personal mentor rows carry an amber rail so "your people" read apart from
the directory grid below them at a glance.

### `function ticketIdByMentor(tickets: Ticket[]): Map<string, string> {`

A mentor only has a chat thread once they're the *assigned* mentor on one
of the student's tickets — group/directory listings have no ticket of
their own, so this is the only way to know whether "Chat" is offered.
