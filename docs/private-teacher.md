# Private teacher

A small version of the app for one teacher and their own students (for example spoken English). It is an organization with the type **Private teacher** (`org_type = 'tutor'`). It has its own short menu and reuses booking, credits, homework and invites. No new service and nothing extra to pay for.

## What each person gets

| Teacher | Student |
|---|---|
| **Students**: classes done, last and next class, paid classes left, homework done, to check and late | **My classes**: book, move or cancel, see what is paid, rates and how to pay |
| **One student**: every class with its date, homework, payments; record a payment, book a class for them | **Homework**: what the teacher gave them, and shared links |
| **Homework**: give work to everyone or to chosen students, or share a link and see who opened it | |
| **Classes**, **My times**, **Rates and booking** | |

`/dashboard` sends both to their own first page.

## Setting up a teacher

1. The teacher registers, then creates an organization and picks the type "Private teacher". An existing organization can change its type in Organization settings.
2. Platform staff activate the organization, as for any new one.
3. The Students page lists what is left: set the times (My times), add a permanent meeting link and "How to pay" (Rates and booking), add at least one rate.
4. **Add student** emails an invitation and shows the link, so it can also be sent on WhatsApp. It works for 7 days and only for that email address.
5. To make students pay first, turn on "Require credits to book".

## Rules

- **Who can be booked:** in this type, an active owner, admin or instructor hosts classes, not only a mentor (`sessions/repo_sessions.go`, `hostSQL`). They appear for students once they have open times.
- **Class group:** all active students are in one group, "My students" (`my-students`). `tutor.EnsureClass` creates it and keeps it equal to the active students each time the teacher or a student opens a page. Homework belongs to this group.
- **Chosen students:** `homework.for_everyone` is true, or `homework_students` lists who it is for. Other students cannot see it, hand it in, or get a message, and it does not count in their grade. If a chosen student is deleted, the homework does not become visible to everyone.
- **Shared links:** homework of the kind `material`. It has no points and cannot be handed in. `homework_opens` keeps the first time each student opened it. A teacher or an admin viewing as a student is not counted.
- **Rates** are credit packs. A pack of 1 class is the price of one class.
- **Payments** go straight to the teacher (cash, UPI, bank), so there is no online checkout in this mode. The teacher records the money and the number of classes (`reason = 'offline_payment'` in `session_credit_ledger`). Taking a payment back adds a second line with minus amounts; it cannot go below what was paid or what is left.
- **Classes done** counts completed classes, and scheduled ones whose end time has passed. The teacher only has to mark a missed class.
- **Cancelling:** the student gets the class back before the cutoff. When the teacher cancels, the student always gets it back.
- **Messages:** the other person gets a notification and an email when a one-to-one class is booked, moved or cancelled, with the time in their own time zone.

## API

| Route | Permission |
|---|---|
| `GET /api/tutor/class` | signed in, member of the teacher's organization |
| `GET /api/tutor/students`, `GET /api/tutor/students/{id}` | `mentoring.manage_session_booking` |
| `POST /api/session-booking/credits/payment` | `mentoring.manage_session_booking` |
| `GET /api/groups/{id}/homework/{id}/recipients` | mentor of the group |
