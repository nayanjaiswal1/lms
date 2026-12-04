# frontend/app/(app)/mentors/[mentorId]

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `const assignedTicket = myTickets.find(`

A student can be enrolled in several courses/groups at once, each with
its own mentor ticket — this mentor may be assigned on one of several.

### `const hasMentorshipHistory = myTickets.some((t) => t.assigned_to === mentorId);`

Approximates the backend's HasBeenMentoredBy check (which the feedback
service already enforces server-side) so we don't show a rating form or
"Report this mentor" to someone browsing a mentor they've never had.
A ticket's assigned_to is overwritten on reassignment rather than
preserved (see mentoring.Repo.HasBeenMentoredBy), so this misses the rare
case where a mentor was later swapped out — that edge case has no
student-facing endpoint to check today, and Submit() still rejects it
server-side if this approximation is ever too permissive.

### `<MentorHero`

Hero owns every primary action (book, message, ticket chat) so
they're the first thing on screen at every width.

### `<div className="grid grid-cols-1 gap-6 lg:grid-cols-12">`

Aside comes first in the DOM so stats follow the hero on mobile;
on lg it's placed into the right column and pinned while scrolling.
