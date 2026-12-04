# frontend/app/(app)/groups/[groupId]/mentoring

Design notes moved out of code comments. Keyed by file and the line of code each note sat above.
Update the entry when you change the code it describes.

## page.tsx

### `export default async function GroupMentoringPage({ params }: Props) {`

Mentoring tab: the viewer's sessions held for this group, plus the schedule
flow. Group scheduling is gated server-side (mentoring.manage_session_booking
+ group access), and the tab itself only shows when groupTabs allows it.

### `const [config, mentors, sessions] = await Promise.all([`

Either read failing must not take the tab down; without a mentor list
there is nobody to schedule against.
